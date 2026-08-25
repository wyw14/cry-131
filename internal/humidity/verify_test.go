package humidity

import (
	"testing"
	"time"

	"icearena/internal/model"
)

func TestDewpointWindowBreaksOnHumidityTelemetryGap(t *testing.T) {
	state := NewState(Policy{MaximumDewpointC: -2, MinimumDwell: 4 * time.Minute, MaximumGap: time.Minute})
	control := NewCoordinator(state)
	start := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	first := model.HumidityReading{ID: "h1", RinkID: "rink-a", SessionID: "session-a", Relative: 60, DewpointC: -4, At: start, Online: true}
	second := model.HumidityReading{ID: "h2", RinkID: "rink-a", SessionID: "session-a", Relative: 61, DewpointC: -4, At: start.Add(5 * time.Minute), Online: true}
	if err := control.Record(first); err != nil {
		t.Fatal(err)
	}
	if err := control.Record(second); err != nil {
		t.Fatal(err)
	}
	dwell, stable := control.EvaluateWindow("rink-a", "session-a", second.At)
	if stable {
		t.Fatalf("telemetry gap counted as stable dewpoint dwell: %s", dwell)
	}
	if dwell != 0 {
		t.Fatalf("dwell should restart after telemetry gap, got %s", dwell)
	}
}
