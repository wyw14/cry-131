package defrost

import (
	"path/filepath"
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

func newFixture(t *testing.T) (*Coordinator, *brine.Coordinator, *brine.State, *session.Coordinator) {
	t.Helper()
	store, err := journal.NewStore(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatalf("journal: %v", err)
	}
	sessions := session.NewCoordinator(store)
	brineState := brine.NewState()
	brineControl := brine.NewCoordinator(brineState, store)
	chillerState := chiller.NewState(180)
	broker := NewCapacityBroker(chillerState)
	sensorControl := sensor.NewCoordinator(sensor.NewState())
	humidityControl := humidity.NewCoordinator(humidity.NewState(humidity.DefaultPolicy()))
	permits := permit.NewCoordinator(permit.NewState(permit.DefaultRequirements()), sensorControl, humidityControl)
	coordinator := NewCoordinator(NewState(), broker, brineControl, permits, sessions, store)
	return coordinator, brineControl, brineState, sessions
}

func currentSession(t *testing.T, sessions *session.Coordinator, rinkID string) model.Session {
	t.Helper()
	value, ok := sessions.Current(rinkID)
	if !ok {
		t.Fatalf("no active session for %s", rinkID)
	}
	return value
}

func circuitFor(t *testing.T, brineState *brine.State, rinkID string) brine.Circuit {
	t.Helper()
	value, ok := brineState.Get("brine-" + rinkID)
	if !ok {
		t.Fatalf("no brine circuit for %s", rinkID)
	}
	return value
}

func TestStartRejectsSessionThatDoesNotOwnRink(t *testing.T) {
	coordinator, _, _, _ := newFixture(t)
	if _, err := coordinator.Start("rink-a", "session-stale", 10); err == nil {
		t.Fatalf("expected stale-session rejection at start")
	}
}

// TestCompleteExpiredDoesNotRebindBrine reproduces the reported hazard: an
// expired defrost completion must not switch the brine path away from the
// session that now owns the rink during public open hours.
func TestCompleteExpiredDoesNotRebindBrine(t *testing.T) {
	coordinator, brineControl, brineState, sessions := newFixture(t)

	// Night session A starts a defrost: brine isolates onto session A.
	if _, err := sessions.Start("rink-a", "night-ops", model.ModeMaintenance); err != nil {
		t.Fatalf("start session A: %v", err)
	}
	sessionA := currentSession(t, sessions, "rink-a").ID
	task, err := coordinator.Start("rink-a", sessionA, 12)
	if err != nil {
		t.Fatalf("start defrost: %v", err)
	}

	circuit := circuitFor(t, brineState, "rink-a")
	if !circuit.Isolated || circuit.SessionID != sessionA {
		t.Fatalf("brine should be isolated onto session A, got %+v", circuit)
	}

	// Public-open session B takes over the rink; EnsureCircuit rebinds brine
	// to session B for normal cooling.
	if _, err := sessions.Start("rink-a", "public-open", model.ModeCooling); err != nil {
		t.Fatalf("start session B: %v", err)
	}
	sessionB := currentSession(t, sessions, "rink-a").ID
	brineControl.EnsureCircuit("rink-a", sessionB)
	circuit = circuitFor(t, brineState, "rink-a")
	if circuit.Isolated {
		t.Fatalf("brine should be restored for session B, got isolated")
	}

	// The stale "complete" from the night defrost arrives late. It must NOT
	// rebind the brine path back onto session A.
	if _, err := coordinator.Complete(task.ID, sessionA); err == nil {
		t.Fatalf("expected expired completion to be rejected, got nil")
	}

	circuit = circuitFor(t, brineState, "rink-a")
	if circuit.SessionID != sessionB || circuit.Isolated {
		t.Fatalf("expired completion mutated the current session brine path: %+v", circuit)
	}
}

// TestCompleteCurrentSessionReleasesBrine guards the happy path so the
// generation gate does not regress in-progress completions.
func TestCompleteCurrentSessionReleasesBrine(t *testing.T) {
	coordinator, _, brineState, sessions := newFixture(t)

	if _, err := sessions.Start("rink-a", "night-ops", model.ModeMaintenance); err != nil {
		t.Fatalf("start session: %v", err)
	}
	sessionID := currentSession(t, sessions, "rink-a").ID
	task, err := coordinator.Start("rink-a", sessionID, 12)
	if err != nil {
		t.Fatalf("start defrost: %v", err)
	}
	if _, err := coordinator.Complete(task.ID, sessionID); err != nil {
		t.Fatalf("complete defrost: %v", err)
	}

	circuit := circuitFor(t, brineState, "rink-a")
	if circuit.Isolated {
		t.Fatalf("brine should be de-isolated after completion, got %+v", circuit)
	}
	// The same session still owns the rink, so the circuit stays bound to it.
	if circuit.SessionID != sessionID {
		t.Fatalf("brine session unexpectedly changed to %q", circuit.SessionID)
	}
}
