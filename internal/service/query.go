package service

import (
	"time"

	"icearena/internal/model"
)

type OperationsView struct {
	Sessions  []model.Session      `json:"sessions"`
	Rinks     any                  `json:"rinks"`
	Resurface []model.ResurfaceRun `json:"resurface"`
	Defrost   any                  `json:"defrost"`
	Capacity  map[string]float64   `json:"capacity"`
	At        time.Time            `json:"at"`
}

type EquipmentView struct {
	Equipment      []model.Equipment `json:"equipment"`
	AlarmSummary   map[string]int    `json:"alarm_summary"`
	CriticalActive bool              `json:"critical_active"`
	At             time.Time         `json:"at"`
}

type InterlockView struct {
	Permits any       `json:"permits"`
	Rinks   any       `json:"rinks"`
	At      time.Time `json:"at"`
}

func (r *Runtime) Operations() OperationsView {
	return OperationsView{Sessions: r.Sessions.List(), Rinks: r.Rinks.List(), Resurface: r.Resurface.List(), Defrost: r.Defrost.List(), Capacity: r.Defrost.Utilization(), At: time.Now().UTC()}
}

func (r *Runtime) Equipment() EquipmentView {
	values := make([]model.Equipment, 0)
	critical := false
	for _, unit := range r.ChillerState.Units() {
		values = append(values, model.Equipment{ID: unit.ID, Kind: "chiller", RinkID: unit.RinkID, State: unit.State, Setpoint: unit.LoadKW, Measured: unit.LoadKW, UpdatedAt: unit.UpdatedAt})
		critical = critical || r.Alarms.HasCritical(unit.RinkID)
	}
	for _, circuit := range r.Brine.List() {
		state := "closed"
		if circuit.ValveOpen {
			state = "open"
		}
		if circuit.Isolated {
			state = "isolated"
		}
		values = append(values, model.Equipment{ID: circuit.ID, Kind: "brine", RinkID: circuit.RinkID, State: state, Setpoint: circuit.SetpointC, Measured: circuit.FlowLitersMin, UpdatedAt: circuit.UpdatedAt})
		critical = critical || r.Alarms.HasCritical(circuit.RinkID)
	}
	return EquipmentView{Equipment: values, AlarmSummary: r.Alarms.Summary(), CriticalActive: critical, At: time.Now().UTC()}
}

func (r *Runtime) Interlocks() InterlockView {
	return InterlockView{Permits: r.Permits.List(), Rinks: r.Rinks.List(), At: time.Now().UTC()}
}
