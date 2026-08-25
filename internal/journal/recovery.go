package journal

import (
	"sort"

	"icearena/internal/model"
)

type ReplayState struct {
	Sessions  map[string]model.Session
	LastEpoch map[string]uint64
	Incidents map[string]model.Incident
}

func (s *Store) Replay() (ReplayState, error) {
	events, err := s.Events()
	if err != nil {
		return ReplayState{}, err
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].At.Equal(events[j].At) {
			return events[i].ID < events[j].ID
		}
		return events[i].At.Before(events[j].At)
	})
	state := ReplayState{Sessions: map[string]model.Session{}, LastEpoch: map[string]uint64{}, Incidents: map[string]model.Incident{}}
	for _, event := range events {
		if event.Epoch > state.LastEpoch[event.RinkID] {
			state.LastEpoch[event.RinkID] = event.Epoch
		}
		if event.Kind == "session.changed" {
			state.Sessions[event.RinkID] = sessionFromEvent(event)
		}
		if event.Kind == "incident.opened" {
			state.Incidents[event.ID] = incidentFromEvent(event)
		}
		if event.Kind == "incident.cleared" {
			incident := state.Incidents[event.ID]
			incident.Active = false
			incident.UpdatedAt = event.At
			state.Incidents[event.ID] = incident
		}
	}
	return state, nil
}

func sessionFromEvent(event model.Event) model.Session {
	mode, _ := event.Data["mode"].(string)
	owner, _ := event.Data["owner"].(string)
	return model.Session{ID: event.SessionID, RinkID: event.RinkID, Owner: owner, Mode: model.SessionMode(mode), Epoch: event.Epoch, StartedAt: event.At, UpdatedAt: event.At}
}

func incidentFromEvent(event model.Event) model.Incident {
	severity, _ := event.Data["severity"].(string)
	message, _ := event.Data["message"].(string)
	return model.Incident{ID: event.ID, RinkID: event.RinkID, Severity: severity, Message: message, Active: true, CreatedAt: event.At, UpdatedAt: event.At}
}
