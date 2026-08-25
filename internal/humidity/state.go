package humidity

import (
	"sync"
	"time"

	"icearena/internal/model"
)

type Policy struct {
	MaximumDewpointC float64
	MinimumDwell     time.Duration
	MaximumGap       time.Duration
}

type State struct {
	mu      sync.RWMutex
	policy  Policy
	windows map[string][]model.HumidityReading
}

func NewState(policy Policy) *State {
	return &State{policy: policy, windows: map[string][]model.HumidityReading{}}
}

func DefaultPolicy() Policy {
	return Policy{MaximumDewpointC: -2, MinimumDwell: 10 * time.Minute, MaximumGap: 90 * time.Second}
}

func (s *State) Policy() Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.policy
}

func (s *State) SetPolicy(policy Policy) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.policy = policy
}

func (s *State) Window(rinkID string) []model.HumidityReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.HumidityReading(nil), s.windows[rinkID]...)
}

func (s *State) replaceWindow(rinkID string, values []model.HumidityReading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.windows[rinkID] = append([]model.HumidityReading(nil), values...)
}
