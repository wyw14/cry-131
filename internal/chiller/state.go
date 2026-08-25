package chiller

import (
	"sort"
	"sync"
	"time"
)

type Unit struct {
	ID            string          `json:"id"`
	RinkID        string          `json:"rink_id"`
	SessionID     string          `json:"session_id"`
	State         string          `json:"state"`
	OilReady      bool            `json:"oil_ready"`
	Loop          string          `json:"loop"`
	LeakingLoop   string          `json:"leaking_loop"`
	IsolatedLoops map[string]bool `json:"isolated_loops"`
	LoadKW        float64         `json:"load_kw"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type CapacityLease struct {
	ID        string    `json:"id"`
	RinkID    string    `json:"rink_id"`
	SessionID string    `json:"session_id"`
	Kilowatts float64   `json:"kilowatts"`
	ExpiresAt time.Time `json:"expires_at"`
}

type State struct {
	mu       sync.RWMutex
	units    map[string]Unit
	leases   map[string]CapacityLease
	capacity float64
}

func NewState(capacity float64) *State {
	return &State{units: map[string]Unit{}, leases: map[string]CapacityLease{}, capacity: capacity}
}

func (s *State) Units() []Unit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Unit, 0, len(s.units))
	for _, value := range s.units {
		result = append(result, cloneUnit(value))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func cloneUnit(value Unit) Unit {
	original := value.IsolatedLoops
	value.IsolatedLoops = make(map[string]bool, len(original))
	for key, isolated := range original {
		value.IsolatedLoops[key] = isolated
	}
	return value
}
