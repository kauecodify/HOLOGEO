package simulator

import (
	"context"
	"log/slog"
	"math"
	"sync"
	"time"

	"hologeo/internal/model"
	"hologeo/internal/orbit"
	"hologeo/internal/store"
)

type Simulator struct {
	store      store.Store
	orbit      *orbit.Engine
	mu         sync.RWMutex
	satellites []model.Satellite
	linkDown   bool
	tick       uint64
}

type vesselSeed struct {
	mmsi string
	name string
	lat  float64
	lon  float64
	sog  float64
	cog  float64
}

var vesselSeeds = []vesselSeed{
	{mmsi: "710000001", name: "Albatroz [SIM]", lat: -23.9608, lon: -46.3336, sog: 12.4, cog: 84},
	{mmsi: "710000002", name: "Santa Teresa [SIM]", lat: -13.0105, lon: -38.5000, sog: 9.8, cog: 112},
	{mmsi: "710000003", name: "Atlântico Sul [SIM]", lat: -34.6068, lon: -58.3816, sog: 14.1, cog: 68},
	{mmsi: "710000004", name: "Pacífico Norte [SIM]", lat: 24.7136, lon: -70.6506, sog: 11.2, cog: 201},
	{mmsi: "710000005", name: "Índico Leste [SIM]", lat: -12.9749, lon: 40.5888, sog: 10.7, cog: 295},
}

func New(repository store.Store, engine *orbit.Engine) (*Simulator, error) {
	s := &Simulator{store: repository, orbit: engine}
	if err := s.refreshSatellites(time.Now()); err != nil {
		return nil, err
	}
	if err := s.emitBatch(time.Now()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Simulator) Run(ctx context.Context) {
	vesselTicker := time.NewTicker(500 * time.Millisecond)
	orbitTicker := time.NewTicker(30 * time.Second)
	defer vesselTicker.Stop()
	defer orbitTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-vesselTicker.C:
			if err := s.emitBatch(now); err != nil {
				slog.Error("simulator ingest failed", "error", err)
			}
		case now := <-orbitTicker.C:
			if err := s.refreshSatellites(now); err != nil {
				slog.Error("orbital refresh failed", "error", err)
			}
		}
	}
}

func (s *Simulator) Satellites() []model.Satellite {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Satellite(nil), s.satellites...)
}

func (s *Simulator) SetLinkDown(down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.linkDown = down
}

func (s *Simulator) LinkDown() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.linkDown
}

func (s *Simulator) refreshSatellites(now time.Time) error {
	satellites, err := s.orbit.SatellitesAt(now)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.satellites = satellites
	s.mu.Unlock()
	return nil
}

func (s *Simulator) emitBatch(now time.Time) error {
	s.mu.RLock()
	down := s.linkDown
	s.mu.RUnlock()
	if down {
		return nil
	}
	s.mu.Lock()
	s.tick++
	tick := s.tick
	s.mu.Unlock()
	for index, seed := range vesselSeeds {
		phase := float64(tick+uint64(index)*3) / 18
		vessel := model.Vessel{
			MMSI:         seed.mmsi,
			Name:         seed.name,
			Latitude:     seed.lat + math.Sin(phase)*0.08,
			Longitude:    seed.lon + math.Cos(phase)*0.08,
			TimestampUTC: now.UTC(),
			SOG:          seed.sog,
			COG:          seed.cog,
			Heading:      seed.cog,
			Source:       model.SourceGlobalSAIS,
			Confidence:   0.82,
			LatencyMS:    180 + index*17,
			RawPayload:   `{"simulated":true}`,
			Simulated:    true,
		}
		if err := s.store.Ingest(context.Background(), vessel); err != nil {
			return err
		}
		if index < 2 {
			localSource := model.SourceCoastalSDR
			if index == 1 {
				localSource = model.SourceBRSGDC
			}
			local := vessel
			local.Source = localSource
			local.Confidence = 0.96
			local.LatencyMS = 28 + index*9
			local.Latitude += 0.01
			local.RawPayload = `{"simulated":true,"adapter":"coastal"}`
			if err := s.store.Ingest(context.Background(), local); err != nil {
				return err
			}
		}
	}
	return nil
}
