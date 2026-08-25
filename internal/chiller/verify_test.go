package chiller

import (
	"context"
	"strings"
	"testing"

	"icearena/internal/alarm"
	"icearena/internal/brine"
	"icearena/internal/journal"
)

func TestChillerStartPreservesOilPressureTimeout(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	brineControl := brine.NewCoordinator(brine.NewState(), store)
	alarms := alarm.NewManager(alarm.NewState(), store)
	control := NewCoordinator(NewState(180), brineControl, alarms)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = control.Start(ctx, "unit-a", "rink-a", "session-a", make(chan bool))
	if err == nil || !strings.Contains(err.Error(), "oil pressure timeout") {
		t.Fatalf("oil pressure timeout was not preserved: %v", err)
	}
	if control.RunningFor("rink-a", "session-a") {
		t.Fatal("cooling success replaced equipment start failure")
	}
	if !alarms.HasCritical("rink-a") {
		t.Fatal("oil pressure timeout did not reach incident state")
	}
}
