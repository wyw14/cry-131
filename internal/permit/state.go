package permit

import (
	"sort"
	"sync"

	"icearena/internal/model"
)

type Requirements struct {
	Zones                     []string
	MinimumIndependentSources int
	MaximumGradientC          float64
	MinimumThicknessMM        float64
}

type State struct {
	mu           sync.RWMutex
	decisions    map[string]model.PermitDecision
	requirements Requirements
}

func NewState(requirements Requirements) *State {
	return &State{decisions: map[string]model.PermitDecision{}, requirements: requirements}
}

func DefaultRequirements() Requirements {
	return Requirements{Zones: []string{"west", "center", "east"}, MinimumIndependentSources: 2, MaximumGradientC: 2.5, MinimumThicknessMM: 24}
}

func (s *State) Put(value model.PermitDecision) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.decisions[value.RinkID] = value
}

func (s *State) Current(rinkID string) (model.PermitDecision, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.decisions[rinkID]
	return value, ok
}

func (s *State) List() []model.PermitDecision {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.PermitDecision, 0, len(s.decisions))
	for _, value := range s.decisions {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RinkID < result[j].RinkID })
	return result
}
