package rink

import (
	"sort"
	"sync"
	"time"
)

type Status struct {
	RinkID         string    `json:"rink_id"`
	SessionID      string    `json:"session_id"`
	Mode           string    `json:"mode"`
	ProfileID      string    `json:"profile_id"`
	ProfileDurable bool      `json:"profile_durable"`
	Open           bool      `json:"open"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type State struct {
	mu       sync.RWMutex
	statuses map[string]Status
}

func NewState() *State {
	return &State{statuses: map[string]Status{}}
}

func (s *State) Put(value Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statuses[value.RinkID] = value
}

func (s *State) Get(rinkID string) (Status, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.statuses[rinkID]
	return value, ok
}

func (s *State) List() []Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Status, 0, len(s.statuses))
	for _, value := range s.statuses {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RinkID < result[j].RinkID })
	return result
}
