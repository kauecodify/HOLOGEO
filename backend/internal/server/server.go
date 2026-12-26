package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"hologeo/internal/ingest"
	"hologeo/internal/model"
	"hologeo/internal/simulator"
	"hologeo/internal/store"
)

type App struct {
	store     store.Store
	simulator *simulator.Simulator
	hub       *Hub
	safety    *Safety
	webDir    string
	upgrader  websocket.Upgrader
	handler   http.Handler
	started   time.Time
}

func New(repository store.Store, simulated *simulator.Simulator, safety *Safety, webDir string) *App {
	app := &App{
		store:     repository,
		simulator: simulated,
		hub:       NewHub(repository, simulated, safety),
		safety:    safety,
		webDir:    webDir,
		started:   time.Now(),
	}
	app.upgrader = websocket.Upgrader{CheckOrigin: checkOrigin}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", app.health)
	mux.HandleFunc("GET /api/meta", app.meta)
	mux.HandleFunc("GET /api/vessels", app.vessels)
	mux.HandleFunc("GET /api/vessels/{mmsi}/history", app.history)
	mux.HandleFunc("POST /api/ingest", app.ingest)
	mux.HandleFunc("GET /api/satellites", app.satellites)
	mux.HandleFunc("GET /api/snapshot", app.snapshot)
	mux.HandleFunc("GET /api/mcu/snapshot", app.mcuSnapshot)
	mux.HandleFunc("GET /api/events", app.events)
	mux.HandleFunc("GET /ws", app.websocket)
	mux.HandleFunc("POST /api/simulation/link", app.simulationLink)
	mux.HandleFunc("POST /api/safety/emergency-stop", app.emergencyStop)
	mux.HandleFunc("POST /api/safety/reset", app.resetSafety)
	mux.HandleFunc("GET /api/metrics", app.metrics)
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(webDir, "assets")))))
	mux.HandleFunc("GET /", app.index)
	app.handler = cors(mux)
	return app
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) RunSnapshots(ctx context.Context) {
	a.hub.Run(ctx)
}

func (a *App) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "mock": true, "time_utc": time.Now().UTC(), "version": "0.1.0",
	})
}

func (a *App) meta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"simulated": true,
		"sources": []map[string]string{
			{"id": "BR_SGDC", "role": "backhaul soberano e telemetria costeira", "coverage": "território e águas jurisdicionais brasileiras; validar enlace real"},
			{"id": "INPE_CBERS", "role": "coleta ambiental e validação óptica regional", "coverage": "passagens e áreas monitoradas; não tempo real global"},
			{"id": "GLOBAL_SAIS", "role": "feeds orbitais globais de AIS", "coverage": "depende do provedor e da geometria orbital"},
			{"id": "COASTAL_SDR", "role": "recepção VHF costeira local", "coverage": "alcance horizontal do receptor"},
		},
		"warning": "Não existe constelação brasileira dedicada a AIS global em tempo real.",
	})
}

func (a *App) vessels(w http.ResponseWriter, r *http.Request) {
	active, err := a.store.Active(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	source := r.URL.Query().Get("source")
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	filtered := make([]model.Vessel, 0, len(active))
	for _, vessel := range active {
		if source != "" && string(vessel.Source) != source {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(vessel.Name+" "+vessel.MMSI), query) {
			continue
		}
		filtered = append(filtered, vessel)
	}
	writeJSON(w, http.StatusOK, map[string]any{"vessels": filtered, "count": len(filtered), "simulated": true})
}

func (a *App) history(w http.ResponseWriter, r *http.Request) {
	mmsi := r.PathValue("mmsi")
	readings, err := a.store.History(r.Context(), mmsi)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mmsi": mmsi, "history": readings, "count": len(readings)})
}

func (a *App) ingest(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	vessel, err := ingest.Normalize(body, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.store.Ingest(r.Context(), vessel); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"status": "accepted", "vessel": vessel})
}

func (a *App) satellites(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"satellites": a.simulator.Satellites(), "simulated": true})
}

func (a *App) snapshot(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.hub.Current())
}

func (a *App) mcuSnapshot(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.hub.Current().Mcu)
}

func (a *App) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming is unavailable"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	updates, cancel := a.hub.Subscribe()
	defer cancel()
	fmt.Fprint(w, "retry: 1000\n\n")
	writeEvent(w, a.hub.Current())
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case snapshot := <-updates:
			writeEvent(w, snapshot)
			flusher.Flush()
		}
	}
}

func (a *App) websocket(w http.ResponseWriter, r *http.Request) {
	connection, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer connection.Close()
	updates, cancel := a.hub.Subscribe()
	defer cancel()
	if err := connection.WriteJSON(a.hub.Current()); err != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := connection.ReadMessage(); err != nil {
				return
			}
		}
	}()
	for {
		select {
		case <-done:
			return
		case snapshot := <-updates:
			if err := connection.WriteJSON(snapshot); err != nil {
				return
			}
		}
	}
}

func (a *App) simulationLink(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Down bool `json:"down"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	a.simulator.SetLinkDown(input.Down)
	writeJSON(w, http.StatusOK, map[string]any{"link_status": map[bool]string{true: "DEGRADED", false: "NOMINAL"}[input.Down]})
}

func (a *App) emergencyStop(w http.ResponseWriter, _ *http.Request) {
	a.safety.EmergencyStop()
	writeJSON(w, http.StatusOK, map[string]any{"interlock": a.safety.Snapshot()})
}

func (a *App) resetSafety(w http.ResponseWriter, _ *http.Request) {
	if !a.safety.Reset() {
		writeError(w, http.StatusConflict, fmt.Errorf("safety reset rejected by hardware interlock"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"interlock": a.safety.Snapshot()})
}

func (a *App) metrics(w http.ResponseWriter, _ *http.Request) {
	active, err := a.store.Active(context.Background())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"uptime_seconds":    time.Since(a.started).Seconds(),
		"active_vessels":    len(active),
		"snapshot_sequence": a.hub.Current().Sequence,
		"snapshot_rate_hz":  snapshotRateHz,
	})
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(a.webDir, "index.html"))
}

func writeEvent(w http.ResponseWriter, snapshot model.Snapshot) {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", data)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "null" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	requestHost := r.Host
	if host, _, splitErr := net.SplitHostPort(requestHost); splitErr == nil {
		requestHost = host
	}
	return parsed.Hostname() == requestHost
}

func ResolveWebDir(configured string) string {
	if configured != "" {
		return configured
	}
	for _, candidate := range []string{"../", ".", "/app"} {
		if _, err := os.Stat(filepath.Join(candidate, "index.html")); err == nil {
			return candidate
		}
	}
	return "."
}
