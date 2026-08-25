package brine

import (
	"path/filepath"
	"testing"

	"icearena/internal/journal"
)

func newTestCoordinator(t *testing.T) (*Coordinator, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := journal.NewStore(filepath.Join(dir, "journal"))
	if err != nil {
		t.Fatalf("journal store: %v", err)
	}
	return NewCoordinator(NewState(), store), dir
}

// TestConfirmZeroFlow_RejectsStaleEpoch reproduces the reversing-valve feedback
// attribution defect: a zero-flow confirmation left over from a previous
// (timed-out) reversal round must not authorize the reverse startup of the
// current round while the pump still has flow.
func TestConfirmZeroFlow_RejectsStaleEpoch(t *testing.T) {
	coordinator, _ := newTestCoordinator(t)
	const rinkID, sessionID = "rink-a", "session-1"

	// First reversal round times out before its zero-flow confirmation lands.
	first, err := coordinator.BeginReversal(rinkID, sessionID)
	if err != nil {
		t.Fatalf("first begin reversal: %v", err)
	}
	staleEpoch := first.CommandEpoch

	// Operator retries; a new reversal round starts. Valve closes again and the
	// command epoch advances. The pump still has flow at this point.
	second, err := coordinator.BeginReversal(rinkID, sessionID)
	if err != nil {
		t.Fatalf("second begin reversal: %v", err)
	}
	if second.CommandEpoch == staleEpoch {
		t.Fatalf("command epoch did not advance between reversal rounds")
	}
	if second.ValveOpen {
		t.Fatalf("valve should be closed while waiting for zero-flow confirmation")
	}

	// The stale confirmation from round one arrives. It must be rejected so the
	// reversing valve cannot open for the current round.
	if _, err := coordinator.ConfirmZeroFlow(second.ID, staleEpoch, 0); err == nil {
		t.Fatalf("stale zero-flow confirmation must not authorize reverse startup")
	}

	// The current round remains awaiting confirmation: valve closed, direction
	// unchanged, no reverse startup.
	current, ok := coordinator.state.Get(second.ID)
	if !ok {
		t.Fatalf("circuit missing")
	}
	if current.ValveOpen {
		t.Fatalf("valve must stay closed when stale confirmation is rejected")
	}
	if current.Direction != "forward" {
		t.Fatalf("direction must remain forward when stale confirmation is rejected, got %q", current.Direction)
	}
}

// TestConfirmZeroFlow_AcceptsCurrentEpoch confirms that a zero-flow
// confirmation carrying the current command epoch still authorizes the reverse
// startup once flow has actually stopped.
func TestConfirmZeroFlow_AcceptsCurrentEpoch(t *testing.T) {
	coordinator, _ := newTestCoordinator(t)
	const rinkID, sessionID = "rink-a", "session-1"

	started, err := coordinator.BeginReversal(rinkID, sessionID)
	if err != nil {
		t.Fatalf("begin reversal: %v", err)
	}

	completed, err := coordinator.ConfirmZeroFlow(started.ID, started.CommandEpoch, 0)
	if err != nil {
		t.Fatalf("current zero-flow confirmation: %v", err)
	}
	if !completed.ValveOpen {
		t.Fatalf("valve should open after current-epoch zero-flow confirmation")
	}
	if completed.Direction != "reverse" {
		t.Fatalf("direction should flip to reverse, got %q", completed.Direction)
	}
}

// TestConfirmZeroFlow_RejectsFlow ensures the flow-stopped guard still applies
// even when the epoch is current.
func TestConfirmZeroFlow_RejectsFlow(t *testing.T) {
	coordinator, _ := newTestCoordinator(t)
	const rinkID, sessionID = "rink-a", "session-1"

	started, err := coordinator.BeginReversal(rinkID, sessionID)
	if err != nil {
		t.Fatalf("begin reversal: %v", err)
	}

	if _, err := coordinator.ConfirmZeroFlow(started.ID, started.CommandEpoch, 2.5); err == nil {
		t.Fatalf("zero-flow confirmation must be rejected while pump still has flow")
	}

	current, ok := coordinator.state.Get(started.ID)
	if !ok {
		t.Fatalf("circuit missing")
	}
	if current.ValveOpen {
		t.Fatalf("valve must stay closed while flow is present")
	}
	if current.Direction != "forward" {
		t.Fatalf("direction must remain forward while flow is present, got %q", current.Direction)
	}
}
