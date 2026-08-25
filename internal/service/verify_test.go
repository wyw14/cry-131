package service

import (
	"context"
	"testing"

	"icearena/internal/model"
)

func TestRecoveryLoadsRinkSessionBeforeCoolingDispatch(t *testing.T) {
	dir := t.TempDir()
	first, err := NewRuntime(dir)
	if err != nil {
		t.Fatal(err)
	}
	active, err := first.StartSession(StartSessionRequest{RinkID: "rink-a", Owner: "event-ops", Mode: model.ModeOccupied})
	if err != nil {
		t.Fatal(err)
	}
	if err := first.SaveRuntime(); err != nil {
		t.Fatal(err)
	}
	if _, err := first.StartSession(StartSessionRequest{RinkID: "rink-a", Owner: "maintenance", Mode: model.ModeMaintenance}); err != nil {
		t.Fatal(err)
	}
	recovered, err := NewRuntime(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := recovered.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	current, ok := recovered.Sessions.Current("rink-a")
	if !ok || current.ID != active.ID || current.Owner != "event-ops" {
		t.Fatalf("snapshot ownership was not restored first: %+v", current)
	}
	if !recovered.Chillers.RunningFor("rink-a", active.ID) {
		t.Fatal("cooling did not start with restored event owner")
	}
}
