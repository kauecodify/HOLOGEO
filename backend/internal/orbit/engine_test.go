package orbit

import (
	"testing"
	"time"
)

func TestMockEnginePropagatesLEOSatellitesAndKeepsGEOMockExplicit(t *testing.T) {
	engine, err := NewEngine(MockTLEEntries())
	if err != nil {
		t.Fatalf("NewEngine returned error: %v", err)
	}
	satellites, err := engine.SatellitesAt(time.Date(2026, 12, 26, 17, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("SatellitesAt returned error: %v", err)
	}
	if len(satellites) != 7 {
		t.Fatalf("expected 7 mock satellites, got %d", len(satellites))
	}
	for _, satellite := range satellites {
		if satellite.Position.Altitude <= 0 || satellite.Footprint.RadiusKM <= 0 {
			t.Fatalf("invalid orbital position for %s: %+v", satellite.Name, satellite)
		}
		if !satellite.Simulated {
			t.Fatalf("mock satellite marked as operational: %s", satellite.Name)
		}
		if satellite.Name == "SGDC-1 GEO [MOCK]" && satellite.Position.Altitude != 35786 {
			t.Fatalf("GEO mock should use explicit geostationary altitude: %+v", satellite.Position)
		}
	}
}

func TestFootprintRadiusIncreasesWithAltitude(t *testing.T) {
	if footprintRadius(500) >= footprintRadius(35786) {
		t.Fatal("footprint should grow with altitude")
	}
}
