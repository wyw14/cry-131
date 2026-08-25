package service

import (
	"sort"
	"time"

	"icearena/internal/journal"
	"icearena/internal/model"
)

type RinkDiagnostic struct {
	RinkID          string            `json:"rink_id"`
	SessionID       string            `json:"session_id,omitempty"`
	Owner           string            `json:"owner,omitempty"`
	Mode            model.SessionMode `json:"mode,omitempty"`
	Cooling         bool              `json:"cooling"`
	BrineAvailable  bool              `json:"brine_available"`
	PermitEvaluated bool              `json:"permit_evaluated"`
	PermitAllowed   bool              `json:"permit_allowed"`
	RinkOpen        bool              `json:"rink_open"`
	CriticalAlarm   bool              `json:"critical_alarm"`
	Issues          []string          `json:"issues"`
}

type RuntimeDiagnostic struct {
	Status       string               `json:"status"`
	Rinks        []RinkDiagnostic     `json:"rinks"`
	Evidence     []EvidenceDiagnostic `json:"evidence"`
	ActiveIssues int                  `json:"active_issues"`
	EventCount   int                  `json:"event_count"`
	CheckedAt    time.Time            `json:"checked_at"`
}

type EvidenceDiagnostic struct {
	RinkID           string    `json:"rink_id"`
	SessionID        string    `json:"session_id,omitempty"`
	ThermalReadings  int       `json:"thermal_readings"`
	HumidityReadings int       `json:"humidity_readings"`
	AvailableZones   []string  `json:"available_zones"`
	LastSeen         time.Time `json:"last_seen,omitempty"`
	Fresh            bool      `json:"fresh"`
}

func (r *Runtime) Diagnose() (RuntimeDiagnostic, error) {
	sessions := r.Sessions.List()
	byRink := make(map[string]model.Session, len(sessions))
	for _, value := range sessions {
		byRink[value.RinkID] = value
	}
	brineByRink := map[string]bool{}
	for _, circuit := range r.Brine.List() {
		brineByRink[circuit.RinkID] = circuit.SessionID == byRink[circuit.RinkID].ID && !circuit.Isolated
	}
	permits := map[string]model.PermitDecision{}
	for _, decision := range r.Permits.List() {
		permits[decision.RinkID] = decision
	}
	rinkStates := map[string]bool{}
	for _, value := range r.Rinks.List() {
		rinkStates[value.RinkID] = value.Open
	}
	result := RuntimeDiagnostic{Status: "operational", Rinks: make([]RinkDiagnostic, 0, 3), CheckedAt: time.Now().UTC()}
	for _, rinkID := range []string{"rink-a", "rink-b", "rink-c"} {
		sessionValue, hasSession := byRink[rinkID]
		decision, hasPermit := permits[rinkID]
		row := RinkDiagnostic{RinkID: rinkID, Cooling: r.Chillers.RunningFor(rinkID, sessionValue.ID), BrineAvailable: brineByRink[rinkID], PermitEvaluated: hasPermit, PermitAllowed: hasPermit && decision.SessionID == sessionValue.ID && decision.Allowed, RinkOpen: rinkStates[rinkID], CriticalAlarm: r.Alarms.HasCritical(rinkID), Issues: []string{}}
		if hasSession {
			row.SessionID = sessionValue.ID
			row.Owner = sessionValue.Owner
			row.Mode = sessionValue.Mode
		} else {
			row.Issues = append(row.Issues, "no active session")
		}
		if hasSession && sessionValue.Mode != model.ModeIdle && !row.Cooling && sessionValue.Mode != model.ModeMaintenance {
			row.Issues = append(row.Issues, "active session has no cooling owner")
		}
		if row.RinkOpen && !row.PermitAllowed {
			row.Issues = append(row.Issues, "rink is open without current permit")
		}
		if row.RinkOpen && row.CriticalAlarm {
			row.Issues = append(row.Issues, "rink is open while a critical alarm is active")
		}
		if hasSession && !row.BrineAvailable && sessionValue.Mode != model.ModeMaintenance {
			row.Issues = append(row.Issues, "current session has no available brine path")
		}
		result.ActiveIssues += len(row.Issues)
		result.Rinks = append(result.Rinks, row)
	}
	events, err := r.Journal.Query(journal.EventFilter{})
	if err != nil {
		return RuntimeDiagnostic{}, err
	}
	result.EventCount = len(events)
	result.Evidence = r.evidenceDiagnostics(byRink, result.CheckedAt)
	if result.ActiveIssues > 0 {
		result.Status = "attention"
	}
	sort.Slice(result.Rinks, func(i, j int) bool { return result.Rinks[i].RinkID < result.Rinks[j].RinkID })
	return result, nil
}

func (r *Runtime) evidenceDiagnostics(sessions map[string]model.Session, at time.Time) []EvidenceDiagnostic {
	snapshot := r.SensorState.Snapshot()
	result := make([]EvidenceDiagnostic, 0, 3)
	for _, rinkID := range []string{"rink-a", "rink-b", "rink-c"} {
		sessionID := sessions[rinkID].ID
		row := EvidenceDiagnostic{RinkID: rinkID, SessionID: sessionID, AvailableZones: []string{}}
		zones := map[string]bool{}
		for _, reading := range snapshot.Thermal[rinkID] {
			if reading.SessionID != sessionID {
				continue
			}
			row.ThermalReadings++
			if reading.Available {
				zones[reading.Zone] = true
			}
			if reading.At.After(row.LastSeen) {
				row.LastSeen = reading.At
			}
		}
		for _, reading := range snapshot.Humidity[rinkID] {
			if reading.SessionID != sessionID {
				continue
			}
			row.HumidityReadings++
			if reading.At.After(row.LastSeen) {
				row.LastSeen = reading.At
			}
		}
		for zone := range zones {
			row.AvailableZones = append(row.AvailableZones, zone)
		}
		sort.Strings(row.AvailableZones)
		row.Fresh = !row.LastSeen.IsZero() && at.Sub(row.LastSeen) <= 5*time.Minute
		result = append(result, row)
	}
	return result
}

func (r *Runtime) Events(rinkID, sessionID string, kinds []string, after time.Time, limit int) ([]model.Event, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return r.Journal.Query(journal.EventFilter{RinkID: rinkID, SessionID: sessionID, Kinds: journal.KindSet(kinds), After: after, Limit: limit})
}
