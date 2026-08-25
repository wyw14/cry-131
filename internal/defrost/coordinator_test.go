package defrost

import (
	"testing"
	"time"

	"icearena/internal/brine"
	"icearena/internal/chiller"
	"icearena/internal/humidity"
	"icearena/internal/journal"
	"icearena/internal/permit"
	"icearena/internal/sensor"
)

// stubOwner is a minimal SessionOwner for rink-a only.
type stubOwner struct {
	sessionID string
}

func (s stubOwner) HasCurrentGeneration(rinkID, sessionID string) bool {
	return rinkID == "rink-a" && sessionID == s.sessionID
}

// TestStartDeniedCapacityDoesNotIsolate reproduces the report: when capacity
// arbitration denies the defrost lease, the brine circuit must not be switched.
// The evaporator defrost starts from the session-ownership check, then capacity
// is arbitrated; only on a granted lease does brine.Isolate run. A denied task
// returning early leaves the circuit valve open and forwarding.
func TestStartDeniedCapacityDoesNotIsolate(t *testing.T) {
	store := t.TempDir()
	journalStore, err := journal.NewStore(store)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	brineState := brine.NewState()
	brineControl := brine.NewCoordinator(brineState, journalStore)
	brineControl.EnsureCircuit("rink-a", "session-a")

	chillerState := chiller.NewState(100) // tight budget
	broker := NewCapacityBroker(chillerState)
	sensorControl := sensor.NewCoordinator(sensor.NewState())
	humidityControl := humidity.NewCoordinator(humidity.NewState(humidity.DefaultPolicy()))
	permitControl := permit.NewCoordinator(permit.NewState(permit.DefaultRequirements()), sensorControl, humidityControl)
	coordinator := NewCoordinator(NewState(), broker, brineControl, permitControl, stubOwner{sessionID: "session-a"}, journalStore)

	// Exhaust the condenser budget so the next defrost is denied.
	if _, err := chillerState.Reserve("rink-a", "session-a", 100, time.Minute); err != nil {
		t.Fatalf("seed reservation failed: %v", err)
	}

	_, err = coordinator.Start("rink-a", "session-a", 40)
	if err == nil {
		t.Fatalf("defrost start should be denied when capacity is unavailable")
	}

	circuit, ok := brineState.Get("brine-rink-a")
	if !ok {
		t.Fatalf("brine circuit missing")
	}
	if circuit.Isolated {
		t.Fatalf("brine circuit was isolated for a task denied capacity; valve_open=%v", circuit.ValveOpen)
	}
	if !circuit.ValveOpen {
		t.Fatalf("brine valve must remain open for an unapproved task")
	}
}

// TestParallelStartBoundsTotalCapacity starts defrost on rink-a and rink-b at
// the same instant and confirms the combined reserved capacity never exceeds the
// condenser limit, so both tasks cannot simultaneously drain the condenser past
// its envelope.
func TestParallelStartBoundsTotalCapacity(t *testing.T) {
	store := t.TempDir()
	journalStore, err := journal.NewStore(store)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	brineState := brine.NewState()
	brineControl := brine.NewCoordinator(brineState, journalStore)
	brineControl.EnsureCircuit("rink-a", "session-a")
	brineControl.EnsureCircuit("rink-b", "session-b")

	const capacity = 180.0
	chillerState := chiller.NewState(capacity)
	broker := NewCapacityBroker(chillerState)
	sensorControl := sensor.NewCoordinator(sensor.NewState())
	humidityControl := humidity.NewCoordinator(humidity.NewState(humidity.DefaultPolicy()))
	permitControl := permit.NewCoordinator(permit.NewState(permit.DefaultRequirements()), sensorControl, humidityControl)

	owner := multiOwner{}
	coordA := NewCoordinator(NewState(), broker, brineControl, permitControl, owner, journalStore)
	coordB := NewCoordinator(NewState(), broker, brineControl, permitControl, owner, journalStore)

	const perDemand = 150.0 // 2 * 150 = 300 kW if unbounded -> must be capped at 180
	type result struct {
		err error
	}
	results := make([]result, 2)
	start := make(chan struct{})
	done := make(chan struct{}, 2)

	go func() {
		<-start
		_, err := coordA.Start("rink-a", "session-a", perDemand)
		results[0] = result{err: err}
		done <- struct{}{}
	}()
	go func() {
		<-start
		_, err := coordB.Start("rink-b", "session-b", perDemand)
		results[1] = result{err: err}
		done <- struct{}{}
	}()
	close(start)
	<-done
	<-done

	_, used := chillerState.Capacity()
	if used > capacity {
		t.Fatalf("reserved %.1f kW exceeds condenser capacity %.1f kW", used, capacity)
	}
	// At most one of the two 150 kW demands can fit in the 180 kW budget.
	granted := 0
	for _, r := range results {
		if r.err == nil {
			granted++
		}
	}
	if granted > 1 {
		t.Fatalf("expected at most one parallel defrost granted, got %d", granted)
	}
}

type multiOwner struct{}

func (multiOwner) HasCurrentGeneration(rinkID, sessionID string) bool {
	switch {
	case rinkID == "rink-a" && sessionID == "session-a":
		return true
	case rinkID == "rink-b" && sessionID == "session-b":
		return true
	default:
		return false
	}
}
