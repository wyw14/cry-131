package brine

import (
	"sort"
	"sync"
	"time"
)

type Circuit struct {
	ID            string    `json:"id"`
	RinkID        string    `json:"rink_id"`
	SessionID     string    `json:"session_id"`
	CommandEpoch  uint64    `json:"command_epoch"`
	Direction     string    `json:"direction"`
	FlowLitersMin float64   `json:"flow_liters_min"`
	SetpointC     float64   `json:"setpoint_c"`
	ValveOpen     bool      `json:"valve_open"`
	Isolated      bool      `json:"isolated"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type State struct {
	mu       sync.RWMutex
	circuits map[string]Circuit
}

func NewState() *State {
	return &State{circuits: map[string]Circuit{}}
}

func (s *State) Get(id string) (Circuit, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.circuits[id]
	return value, ok
}

func (s *State) Put(value Circuit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.circuits[value.ID] = value
}

func (s *State) List() []Circuit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Circuit, 0, len(s.circuits))
	for _, value := range s.circuits {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
