package brine

import (
	"testing"

	"icearena/internal/journal"
)

func TestBrineReversalRequiresCurrentZeroFlowProof(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	control := NewCoordinator(NewState(), store)
	first, err := control.BeginReversal("rink-a", "session-a")
	if err != nil {
		t.Fatal(err)
	}
	second, err := control.BeginReversal("rink-a", "session-a")
	if err != nil {
		t.Fatal(err)
	}
	if first.CommandEpoch == second.CommandEpoch {
		t.Fatal("reversal attempts did not advance command generation")
	}
	if _, err := control.ConfirmZeroFlow(second.ID, first.CommandEpoch, 0); err == nil {
		t.Fatal("stale zero-flow acknowledgement was accepted")
	}
	current, ok := control.state.Get(second.ID)
	if !ok {
		t.Fatal("brine circuit disappeared")
	}
	if current.ValveOpen || current.CommandEpoch != second.CommandEpoch {
		t.Fatalf("stale acknowledgement changed current circuit: %+v", current)
	}
}
