package defrost

import (
	"sort"
	"sync"
	"time"
)

type Task struct {
	ID        string    `json:"id"`
	RinkID    string    `json:"rink_id"`
	SessionID string    `json:"session_id"`
	LeaseID   string    `json:"lease_id"`
	Status    string    `json:"status"`
	Kilowatts float64   `json:"kilowatts"`
	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type State struct {
	mu    sync.RWMutex
	tasks map[string]Task
}

func NewState() *State {
	return &State{tasks: map[string]Task{}}
}

func (s *State) Put(value Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[value.ID] = value
}

func (s *State) Get(id string) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.tasks[id]
	return value, ok
}

func (s *State) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Task, 0, len(s.tasks))
	for _, value := range s.tasks {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartedAt.After(result[j].StartedAt) })
	return result
}
