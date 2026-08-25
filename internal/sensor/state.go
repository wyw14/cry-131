package sensor

import (
	"sort"
	"sync"

	"icearena/internal/model"
)

type State struct {
	mu       sync.RWMutex
	thermal  map[string][]model.ThermalReading
	humidity map[string][]model.HumidityReading
	runIndex map[string]int
}

func NewState() *State {
	return &State{thermal: map[string][]model.ThermalReading{}, humidity: map[string][]model.HumidityReading{}, runIndex: map[string]int{}}
}

func (s *State) AddThermal(reading model.ThermalReading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := append(s.thermal[reading.RinkID], reading)
	sort.SliceStable(values, func(i, j int) bool { return values[i].At.Before(values[j].At) })
	s.thermal[reading.RinkID] = values
}

func (s *State) AddHumidity(reading model.HumidityReading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := append(s.humidity[reading.RinkID], reading)
	sort.SliceStable(values, func(i, j int) bool { return values[i].At.Before(values[j].At) })
	s.humidity[reading.RinkID] = values
}

func (s *State) Thermal(rinkID string) []model.ThermalReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.ThermalReading(nil), s.thermal[rinkID]...)
}


func (s *State) ResetRun(rinkID, runID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := s.thermal[rinkID]
	s.runIndex[runID] = len(values)
}

func (s *State) RunReadings(rinkID, runID string) []model.ThermalReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	start := s.runIndex[runID]
	values := s.thermal[rinkID]
	if start < 0 || start > len(values) {
		return []model.ThermalReading{}
	}
	return append([]model.ThermalReading(nil), values[start:]...)
}
