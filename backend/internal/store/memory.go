package store

import (
	"context"
	"sort"
	"sync"

	"hologeo/internal/model"
)

const historyLimit = 2000

type Memory struct {
	mu      sync.RWMutex
	active  map[string]model.Vessel
	history map[string][]model.Vessel
	closed  bool
}

func NewMemory() *Memory {
	return &Memory{
		active:  make(map[string]model.Vessel),
		history: make(map[string][]model.Vessel),
	}
}

func (m *Memory) Ingest(_ context.Context, vessel model.Vessel) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return ErrClosed
	}
	m.history[vessel.MMSI] = append(m.history[vessel.MMSI], vessel)
	if len(m.history[vessel.MMSI]) > historyLimit {
		m.history[vessel.MMSI] = m.history[vessel.MMSI][len(m.history[vessel.MMSI])-historyLimit:]
	}
	current, ok := m.active[vessel.MMSI]
	if !ok || shouldReplace(vessel, current) {
		m.active[vessel.MMSI] = vessel
	}
	return nil
}

func (m *Memory) Active(_ context.Context) ([]model.Vessel, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]model.Vessel, 0, len(m.active))
	for _, vessel := range m.active {
		result = append(result, vessel)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].MMSI < result[j].MMSI })
	return result, nil
}

func (m *Memory) History(_ context.Context, mmsi string) ([]model.Vessel, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := append([]model.Vessel(nil), m.history[mmsi]...)
	sort.SliceStable(result, func(i, j int) bool { return result[i].TimestampUTC.Before(result[j].TimestampUTC) })
	return result, nil
}

func (m *Memory) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return nil
}

func shouldReplace(candidate, current model.Vessel) bool {
	if candidate.TimestampUTC.After(current.TimestampUTC) {
		return true
	}
	if candidate.TimestampUTC.Before(current.TimestampUTC) {
		return false
	}
	if candidate.LatencyMS != current.LatencyMS {
		return candidate.LatencyMS < current.LatencyMS
	}
	if candidate.Confidence != current.Confidence {
		return candidate.Confidence > current.Confidence
	}
	return candidate.Source.Local() && !current.Source.Local()
}

var ErrClosed = &storeClosedError{}

type storeClosedError struct{}

func (*storeClosedError) Error() string { return "store is closed" }
