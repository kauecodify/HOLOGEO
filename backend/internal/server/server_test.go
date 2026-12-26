package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hologeo/internal/model"
	"hologeo/internal/orbit"
	"hologeo/internal/simulator"
	"hologeo/internal/store"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	repository := store.NewMemory()
	engine, err := orbit.NewEngine(orbit.MockTLEEntries())
	if err != nil {
		t.Fatal(err)
	}
	simulated, err := simulator.New(repository, engine)
	if err != nil {
		t.Fatal(err)
	}
	return New(repository, simulated, NewSafety(false), t.TempDir())
}

func request(app *App, method, path string, body io.Reader) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(method, path, body))
	return recorder
}

func TestVesselsEndpointReturnsUniqueActiveMMSIs(t *testing.T) {
	app := newTestApp(t)
	response := request(app, http.MethodGet, "/api/vessels", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("unexpected status %d: %s", response.Code, response.Body.String())
	}
	var body struct {
		Vessels []model.Vessel `json:"vessels"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, vessel := range body.Vessels {
		if seen[vessel.MMSI] {
			t.Fatalf("duplicate active MMSI %s", vessel.MMSI)
		}
		seen[vessel.MMSI] = true
	}
	if len(body.Vessels) != 5 {
		t.Fatalf("expected five simulated contacts, got %d", len(body.Vessels))
	}
}

func TestIngestEndpointValidatesAndAcceptsNormalizedMessage(t *testing.T) {
	app := newTestApp(t)
	now := time.Now().UTC().Format(time.RFC3339)
	payload := fmt.Sprintf(`{"mmsi":"710000099","latitude":-20,"longitude":-40,"timestamp_utc":%q,"source":"BR_SGDC"}`, now)
	response := request(app, http.MethodPost, "/api/ingest", bytes.NewBufferString(payload))
	if response.Code != http.StatusCreated {
		t.Fatalf("unexpected status %d: %s", response.Code, response.Body.String())
	}
	response = request(app, http.MethodPost, "/api/ingest", bytes.NewBufferString(`{"latitude":-20}`))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid payload rejection, got %d", response.Code)
	}
}

func TestLinkFailureKeepsSnapshotAliveAndEmergencyStopsLaser(t *testing.T) {
	app := newTestApp(t)
	before := app.hub.Current().Sequence
	app.simulator.SetLinkDown(true)
	app.hub.publish(time.Now())
	degraded := app.hub.Current()
	if degraded.LinkStatus != "DEGRADED" || degraded.Sequence <= before || degraded.RateHz != 20 {
		t.Fatalf("snapshot did not remain deterministic: %+v", degraded)
	}
	response := request(app, http.MethodPost, "/api/safety/emergency-stop", bytes.NewBufferString(`{}`))
	if response.Code != http.StatusOK {
		t.Fatalf("unexpected emergency status %d", response.Code)
	}
	app.hub.publish(time.Now())
	if !app.hub.Current().Mcu.Interlock || app.hub.Current().Mcu.LaserEnabled {
		t.Fatal("emergency stop must trip interlock and disable laser")
	}
	response = request(app, http.MethodPost, "/api/safety/reset", bytes.NewBufferString(`{}`))
	if response.Code != http.StatusOK {
		t.Fatalf("expected safe reset, got %d: %s", response.Code, response.Body.String())
	}
}
