package permit

import (
	"strings"
	"testing"
	"time"

	"icearena/internal/humidity"
	"icearena/internal/model"
	"icearena/internal/sensor"
)

func TestOpenPermitDoesNotIgnoreUnknownIceZone(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	sensorState := sensor.NewState()
	sensorState.ResetRun("rink-a", "run-a")
	sensorState.AddThermal(model.ThermalReading{ID: "west", RinkID: "rink-a", SessionID: "session-a", RunID: "run-a", Zone: "west", SourceID: "probe-west", SourceKind: "slab", DepthMM: 25, TempC: -5, At: start, Available: true})
	sensorState.AddThermal(model.ThermalReading{ID: "center", RinkID: "rink-a", SessionID: "session-a", RunID: "run-a", Zone: "center", SourceID: "probe-center", SourceKind: "slab", DepthMM: 25.1, TempC: -4.9, At: start, Available: true})
	sensorControl := sensor.NewCoordinator(sensorState)
	humidityControl := humidity.NewCoordinator(humidity.NewState(humidity.Policy{MaximumDewpointC: -2, MinimumDwell: time.Minute, MaximumGap: 2 * time.Minute}))
	for _, at := range []time.Time{start, start.Add(time.Minute)} {
		if err := humidityControl.Record(model.HumidityReading{ID: at.String(), RinkID: "rink-a", SessionID: "session-a", Relative: 50, DewpointC: -4, At: at, Online: true}); err != nil {
			t.Fatal(err)
		}
	}
	control := NewCoordinator(NewState(DefaultRequirements()), sensorControl, humidityControl)
	decision, err := control.Evaluate("rink-a", "session-a", "run-a", start.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if decision.Allowed {
		t.Fatal("permit ignored unknown east ice zone")
	}
	if !strings.Contains(strings.Join(decision.Reasons, " "), "east") {
		t.Fatalf("missing zone was not preserved in decision: %+v", decision)
	}
}
