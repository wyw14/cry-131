package alarm

import (
	"icearena/internal/journal"
	"icearena/internal/model"
)

func (m *Manager) Recover(state journal.ReplayState) {
	for _, incident := range state.Incidents {
		m.state.put(incident)
	}
}

func (m *Manager) Replace(values []model.Incident) {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	m.state.incidents = make(map[string]model.Incident, len(values))
	for _, value := range values {
		m.state.incidents[value.ID] = value
	}
}

func (m *Manager) Snapshot() []model.Incident {
	return m.state.List(false)
}
