package sensor

import "icearena/internal/model"

type Snapshot struct {
	Thermal  map[string][]model.ThermalReading  `json:"thermal"`
	Humidity map[string][]model.HumidityReading `json:"humidity"`
	RunIndex map[string]int                     `json:"run_index"`
}

func (s *State) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := Snapshot{Thermal: map[string][]model.ThermalReading{}, Humidity: map[string][]model.HumidityReading{}, RunIndex: map[string]int{}}
	for key, values := range s.thermal {
		result.Thermal[key] = append([]model.ThermalReading(nil), values...)
	}
	for key, values := range s.humidity {
		result.Humidity[key] = append([]model.HumidityReading(nil), values...)
	}
	for key, value := range s.runIndex {
		result.RunIndex[key] = value
	}
	return result
}

func (s *State) Restore(snapshot Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.thermal = map[string][]model.ThermalReading{}
	s.humidity = map[string][]model.HumidityReading{}
	s.runIndex = map[string]int{}
	for key, values := range snapshot.Thermal {
		s.thermal[key] = append([]model.ThermalReading(nil), values...)
	}
	for key, values := range snapshot.Humidity {
		s.humidity[key] = append([]model.HumidityReading(nil), values...)
	}
	for key, value := range snapshot.RunIndex {
		s.runIndex[key] = value
	}
}
