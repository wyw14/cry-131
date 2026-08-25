package resurface

import (
	"context"
	"testing"
	"time"

	"icearena/internal/brine"
	"icearena/internal/journal"
	"icearena/internal/model"
	"icearena/internal/sensor"
)

func TestNewResurfaceRunDoesNotReusePriorThicknessEvidence(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sensorState := sensor.NewState()
	sensorControl := sensor.NewCoordinator(sensorState)
	sensorState.AddThermal(model.ThermalReading{ID: "old", RinkID: "rink-a", SessionID: "session-a", RunID: "old-run", Zone: "center", SourceID: "probe-a", SourceKind: "slab", DepthMM: 31, TempC: -5, At: time.Now().UTC(), Available: true})
	brineControl := brine.NewCoordinator(brine.NewState(), store)
	control := NewCoordinator(NewState(), brineControl, sensorState, store)
	run, err := control.Start(context.Background(), "rink-a", "session-a", 700)
	if err != nil {
		t.Fatal(err)
	}
	defer control.Cancel(run.ID)
	if _, err := sensorControl.RecordThermal("rink-a", "session-a", run.ID, "center", "probe-a", "slab", 12, -4.5, true); err != nil {
		t.Fatal(err)
	}
	profile, err := sensorControl.BuildProfile("rink-a", "session-a", run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if profile.ThicknessMM != 12 || len(profile.Readings) != 1 {
		t.Fatalf("new run reused old thickness evidence: %+v", profile)
	}
}
