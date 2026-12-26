package server

import (
	"context"
	"encoding/binary"
	"hash/crc32"
	"log/slog"
	"math"
	"sync"
	"time"

	"hologeo/internal/model"
	"hologeo/internal/simulator"
	"hologeo/internal/store"
)

const snapshotRateHz = 20

type Hub struct {
	store     store.Store
	simulator *simulator.Simulator
	safety    *Safety
	mu        sync.RWMutex
	latest    model.Snapshot
	sequence  uint64
	subs      map[chan model.Snapshot]struct{}
}

func NewHub(repository store.Store, simulated *simulator.Simulator, safety *Safety) *Hub {
	h := &Hub{
		store:     repository,
		simulator: simulated,
		safety:    safety,
		subs:      make(map[chan model.Snapshot]struct{}),
	}
	h.publish(time.Now())
	return h
}

func (h *Hub) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second / snapshotRateHz)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			h.publish(now)
		}
	}
}

func (h *Hub) Current() model.Snapshot {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.latest
}

func (h *Hub) Subscribe() (chan model.Snapshot, func()) {
	channel := make(chan model.Snapshot, 8)
	h.mu.Lock()
	h.subs[channel] = struct{}{}
	h.mu.Unlock()
	return channel, func() {
		h.mu.Lock()
		delete(h.subs, channel)
		h.mu.Unlock()
	}
}

func (h *Hub) publish(now time.Time) {
	vessels, err := h.store.Active(context.Background())
	if err != nil {
		slog.Error("read active vessels", "error", err)
		vessels = []model.Vessel{}
	}
	interlock := h.safety.Snapshot()
	h.mu.Lock()
	h.sequence++
	sequence := h.sequence
	linkStatus := "NOMINAL"
	if h.simulator.LinkDown() {
		linkStatus = "DEGRADED"
	}
	frame := makeMcuFrame(sequence, now, interlock)
	snapshot := model.Snapshot{
		Sequence:    sequence,
		GeneratedAt: now.UTC(),
		RateHz:      snapshotRateHz,
		LinkStatus:  linkStatus,
		Vessels:     vessels,
		Satellites:  h.simulator.Satellites(),
		Interlock:   interlock,
		Mcu:         frame,
		Simulated:   true,
	}
	h.latest = snapshot
	for channel := range h.subs {
		select {
		case channel <- snapshot:
		default:
		}
	}
	h.mu.Unlock()
}

func makeMcuFrame(sequence uint64, now time.Time, interlock model.Interlock) model.McuFrame {
	frame := model.McuFrame{
		Sequence:        sequence,
		TimestampUnixMS: now.UnixMilli(),
		RateHz:          snapshotRateHz,
		AzimuthDeg:      math.Mod(float64(sequence)*0.05, 360),
		ElevationDeg:    42 + math.Sin(float64(sequence)/120)*1.5,
		PrismDeg:        math.Mod(float64(sequence)*0.11, 360),
		Homing:          interlock.Homing,
		Interlock:       interlock.EmergencyStop || !interlock.DomeClosed || !interlock.RotationOK || !interlock.Homing,
		LaserEnabled:    interlock.LaserEnabled,
	}
	flags := uint32(0)
	if frame.Homing {
		flags |= 1 << 0
	}
	if frame.Interlock {
		flags |= 1 << 1
	}
	if frame.LaserEnabled {
		flags |= 1 << 2
	}
	payload := make([]byte, 40)
	binary.LittleEndian.PutUint64(payload[0:8], frame.Sequence)
	binary.LittleEndian.PutUint64(payload[8:16], uint64(frame.TimestampUnixMS))
	binary.LittleEndian.PutUint32(payload[16:20], uint32(frame.RateHz))
	binary.LittleEndian.PutUint32(payload[20:24], math.Float32bits(float32(frame.AzimuthDeg)))
	binary.LittleEndian.PutUint32(payload[24:28], math.Float32bits(float32(frame.ElevationDeg)))
	binary.LittleEndian.PutUint32(payload[28:32], math.Float32bits(float32(frame.PrismDeg)))
	binary.LittleEndian.PutUint32(payload[32:36], flags)
	frame.CRC32 = crc32.ChecksumIEEE(payload)
	return frame
}
