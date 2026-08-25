package alarm

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"icearena/internal/journal"
	"icearena/internal/model"
)

type Manager struct {
	state *State
	store *journal.Store
}

func NewManager(state *State, store *journal.Store) *Manager {
	return &Manager{state: state, store: store}
}

func (m *Manager) Open(rinkID, severity, message string) (model.Incident, error) {
	if message == "" {
		return model.Incident{}, fmt.Errorf("incident message is required")
	}
	now := time.Now().UTC()
	incident := model.Incident{ID: uuid.NewString(), RinkID: rinkID, Severity: severity, Message: message, Active: true, CreatedAt: now, UpdatedAt: now}
	event := model.Event{ID: incident.ID, Kind: "incident.opened", RinkID: rinkID, At: now, Data: map[string]any{"severity": severity, "message": message}}
	if err := m.store.Append(event); err != nil {
		return model.Incident{}, err
	}
	m.state.put(incident)
	return incident, nil
}

func (m *Manager) Clear(id string) (model.Incident, error) {
	incident, ok := m.state.get(id)
	if !ok {
		return model.Incident{}, fmt.Errorf("incident not found")
	}
	now := time.Now().UTC()
	event := model.Event{ID: id, Kind: "incident.cleared", RinkID: incident.RinkID, At: now, Data: map[string]any{}}
	if err := m.store.Append(event); err != nil {
		return model.Incident{}, err
	}
	incident.Active = false
	incident.UpdatedAt = now
	m.state.put(incident)
	return incident, nil
}

func (m *Manager) List(activeOnly bool) []model.Incident {
	return m.state.List(activeOnly)
}
