package alarm

import (
	"sort"
	"sync"

	"icearena/internal/model"
)

type State struct {
	mu        sync.RWMutex
	incidents map[string]model.Incident
}

func NewState() *State {
	return &State{incidents: map[string]model.Incident{}}
}

func (s *State) put(incident model.Incident) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.incidents[incident.ID] = incident
}

func (s *State) get(id string) (model.Incident, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.incidents[id]
	return value, ok
}

func (s *State) List(activeOnly bool) []model.Incident {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Incident, 0, len(s.incidents))
	for _, value := range s.incidents {
		if !activeOnly || value.Active {
			result = append(result, value)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	return result
}
