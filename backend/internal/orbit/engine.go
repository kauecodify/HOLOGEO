package orbit

import (
	"fmt"
	"math"
	"time"

	"github.com/akhenakh/sgp4"

	"hologeo/internal/model"
)

const earthRadiusKM = 6378.137

type Entry struct {
	Name            string
	NoradID         int
	Source          model.Source
	TLE             string
	Simulated       bool
	StaticGeo       bool
	StaticLongitude float64
}

type parsedEntry struct {
	Entry Entry
	tle   *sgp4.TLE
}

type Engine struct {
	entries []parsedEntry
}

func NewEngine(entries []Entry) (*Engine, error) {
	parsed := make([]parsedEntry, 0, len(entries))
	for _, entry := range entries {
		tle, err := sgp4.ParseTLE(entry.TLE)
		if err != nil {
			return nil, fmt.Errorf("parse TLE for %s: %w", entry.Name, err)
		}
		parsed = append(parsed, parsedEntry{Entry: entry, tle: tle})
	}
	return &Engine{entries: parsed}, nil
}

func (e *Engine) SatellitesAt(now time.Time) ([]model.Satellite, error) {
	now = now.UTC()
	result := make([]model.Satellite, 0, len(e.entries))
	for _, entry := range e.entries {
		satellite := model.Satellite{
			Name:      entry.Entry.Name,
			NoradID:   entry.Entry.NoradID,
			Source:    entry.Entry.Source,
			Simulated: entry.Entry.Simulated,
		}
		if entry.Entry.StaticGeo {
			satellite.Position = model.GeoPosition{Latitude: 0, Longitude: entry.Entry.StaticLongitude, Altitude: 35786}
		} else {
			eci, err := entry.tle.FindPositionAtTime(now)
			if err != nil {
				return nil, fmt.Errorf("propagate %s: %w", entry.Entry.Name, err)
			}
			latitude, longitude, altitude := eci.ToGeodetic()
			satellite.Position = model.GeoPosition{Latitude: latitude, Longitude: longitude, Altitude: altitude}
		}
		satellite.Footprint = model.Footprint{
			Center:   satellite.Position,
			RadiusKM: footprintRadius(satellite.Position.Altitude),
		}
		if !entry.Entry.StaticGeo && !entry.tle.IsGeostationary() {
			pass, err := nextPass(entry.tle, now)
			if err == nil && pass != nil {
				satellite.NextPass = pass
			}
		}
		result = append(result, satellite)
	}
	return result, nil
}

func footprintRadius(altitudeKM float64) float64 {
	if altitudeKM <= 0 {
		return 0
	}
	ratio := earthRadiusKM / (earthRadiusKM + altitudeKM)
	if ratio > 1 {
		ratio = 1
	}
	return earthRadiusKM * math.Acos(ratio)
}

func nextPass(tle *sgp4.TLE, now time.Time) (*model.Pass, error) {
	passes, err := tle.GeneratePasses(0, 0, 0, now, now.Add(6*time.Hour), 120)
	if err != nil {
		return nil, err
	}
	for _, pass := range passes {
		if pass.AOS.Before(now) {
			continue
		}
		return &model.Pass{AOS: pass.AOS.UTC(), LOS: pass.LOS.UTC(), MaxElevation: pass.MaxElevation}, nil
	}
	return nil, nil
}

func MockTLEEntries() []Entry {
	return []Entry{
		{
			Name: "S-AIS Global [MOCK]", NoradID: 70001, Source: model.SourceGlobalSAIS, Simulated: true,
			TLE: "S-AIS Global [MOCK]\n1 70001U 98067A   26360.50000000  .00007749  00000+0  14567-3 0  9992\n2 70001  51.6400 120.0000 0001000  80.0000  40.0000 15.50000000100004",
		},
		{
			Name: "SCD-1 [MOCK]", NoradID: 70002, Source: model.SourceINPE, Simulated: true,
			TLE: "SCD-1 [MOCK]\n1 70002U 98067A   26360.50000000  .00007749  00000+0  14567-3 0  9993\n2 70002  98.2000 185.0000 0001000 100.0000 259.0000 14.70000000100016",
		},
		{
			Name: "SCD-2 [MOCK]", NoradID: 70003, Source: model.SourceINPE, Simulated: true,
			TLE: "SCD-2 [MOCK]\n1 70003U 98067A   26360.50000000  .00007749  00000+0  14567-3 0  9994\n2 70003  97.8000 280.0000 0001000  40.0000 120.0000 14.60000000100028",
		},
		{
			Name: "CBERS-4 [MOCK]", NoradID: 70004, Source: model.SourceINPE, Simulated: true,
			TLE: "CBERS-4 [MOCK]\n1 70004U 98067A   26360.50000000  .00007749  00000+0  14567-3 0  9995\n2 70004  63.4000  30.0000 0001000 210.0000 300.0000 14.90000000100034",
		},
		{
			Name: "CBERS-4A [MOCK]", NoradID: 70005, Source: model.SourceINPE, Simulated: true,
			TLE: "CBERS-4A [MOCK]\n1 70005U 98067A   26360.50000000  .00007749  00000+0  14567-3 0  9996\n2 70005  98.0000  10.0000 0001000 130.0000 220.0000 14.80000000100050",
		},
		{
			Name: "Amazonia-1 [MOCK]", NoradID: 70006, Source: model.SourceINPE, Simulated: true,
			TLE: "Amazonia-1 [MOCK]\n1 70006U 98067A   26360.50000000  .00007749  00000+0  14567-3 0  9997\n2 70006  97.9000 350.0000 0001000 250.0000  20.0000 14.65000000100061",
		},
		{
			Name: "SGDC-1 GEO [MOCK]", NoradID: 70007, Source: model.SourceBRSGDC, Simulated: true, StaticGeo: true, StaticLongitude: -45,
			TLE: "SGDC-1 GEO [MOCK]\n1 70007U 98067A   26360.50000000  .00007749  00000+0  14567-3 0  9998\n2 70007   0.0500  75.0000 0001000   0.0000 180.0000  1.00270000100048",
		},
	}
}
