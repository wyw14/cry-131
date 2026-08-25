package defrost

import (
	"testing"

	"icearena/internal/brine"
	"icearena/internal/chiller"
	"icearena/internal/humidity"
	"icearena/internal/journal"
	"icearena/internal/model"
	"icearena/internal/permit"
	"icearena/internal/sensor"
	"icearena/internal/session"
)

func TestLateDefrostCompletionCannotAlterOpenSessionBrine(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sessions := session.NewCoordinator(store)
	oldSession, err := sessions.Start("rink-a", "night-maintenance", model.ModeMaintenance)
	if err != nil {
		t.Fatal(err)
	}
	brineState := brine.NewState()
	brineControl := brine.NewCoordinator(brineState, store)
	brineControl.EnsureCircuit("rink-a", oldSession.ID)
	sensors := sensor.NewCoordinator(sensor.NewState())
	humidityControl := humidity.NewCoordinator(humidity.NewState(humidity.DefaultPolicy()))
	permits := permit.NewCoordinator(permit.NewState(permit.DefaultRequirements()), sensors, humidityControl)
	control := NewCoordinator(NewState(), NewCapacityBroker(chiller.NewState(180)), brineControl, permits, sessions, store)
	task, err := control.Start("rink-a", oldSession.ID, 60)
	if err != nil {
		t.Fatal(err)
	}
	publicSession, err := sessions.Start("rink-a", "public-ops", model.ModeOccupied)
	if err != nil {
		t.Fatal(err)
	}
	brineControl.EnsureCircuit("rink-a", publicSession.ID)
	if _, err := control.Complete(task.ID, oldSession.ID); err == nil {
		t.Fatal("late defrost completion was accepted")
	}
	circuit, ok := brineState.Get("brine-rink-a")
	if !ok {
		t.Fatal("brine circuit disappeared")
	}
	if circuit.SessionID != publicSession.ID || circuit.Isolated || !circuit.ValveOpen {
		t.Fatalf("late completion altered public session brine: %+v", circuit)
	}
}
