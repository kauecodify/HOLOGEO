package server

import (
	"sync"

	"hologeo/internal/model"
)

type Safety struct {
	mu            sync.RWMutex
	domeClosed    bool
	rotationOK    bool
	homing        bool
	emergencyStop bool
	laserEnabled  bool
}

func NewSafety(laserEnabled bool) *Safety {
	return &Safety{domeClosed: true, rotationOK: true, homing: true, laserEnabled: laserEnabled}
}

func (s *Safety) Snapshot() model.Interlock {
	s.mu.RLock()
	defer s.mu.RUnlock()
	safe := s.domeClosed && s.rotationOK && s.homing && !s.emergencyStop
	return model.Interlock{
		DomeClosed:    s.domeClosed,
		RotationOK:    s.rotationOK,
		EmergencyStop: s.emergencyStop,
		Homing:        s.homing,
		LaserEnabled:  safe && s.laserEnabled,
	}
}

func (s *Safety) EmergencyStop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emergencyStop = true
}

func (s *Safety) Reset() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.domeClosed || !s.rotationOK || !s.homing {
		return false
	}
	s.emergencyStop = false
	return true
}

func (s *Safety) Safe() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.domeClosed && s.rotationOK && s.homing && !s.emergencyStop
}
