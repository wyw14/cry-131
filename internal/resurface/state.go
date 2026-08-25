package resurface

import (
	"context"
	"sort"
	"sync"

	"icearena/internal/model"
)

type worker struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type State struct {
	mu      sync.RWMutex
	runs    map[string]model.ResurfaceRun
	workers map[string]worker
}

func NewState() *State {
	return &State{runs: map[string]model.ResurfaceRun{}, workers: map[string]worker{}}
}

func (s *State) Put(value model.ResurfaceRun) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs[value.ID] = value
}

func (s *State) Get(id string) (model.ResurfaceRun, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.runs[id]
	return value, ok
}

func (s *State) List() []model.ResurfaceRun {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.ResurfaceRun, 0, len(s.runs))
	for _, value := range s.runs {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartedAt.After(result[j].StartedAt) })
	return result
}

func (s *State) setWorker(id string, value worker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workers[id] = value
}

func (s *State) takeWorker(id string) (worker, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.workers[id]
	delete(s.workers, id)
	return value, ok
}
