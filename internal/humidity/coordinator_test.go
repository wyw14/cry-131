package humidity

import (
	"testing"
	"time"

	"icearena/internal/model"
)

func TestEvaluateWindowResetsAfterSamplingInterruption(t *testing.T) {
	state := NewState(DefaultPolicy())
	coordinator := NewCoordinator(state)

	rink := "rink-a"
	session := "session-1"
	// 90s cadence keeps every reading inside the MaximumGap while online.
	cadence := 90 * time.Second
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)

	// Pre-outage readings: nine minutes of continuous online dewpoint evidence,
	// just under the ten-minute MinimumDwell.
	for i := 0; i < 7; i++ {
		if err := coordinator.Record(model.HumidityReading{
			RinkID: rink, SessionID: session, Relative: 60, DewpointC: -5,
			At: start.Add(time.Duration(i) * cadence), Online: true,
		}); err != nil {
			t.Fatalf("record pre-outage %d: %v", i, err)
		}
	}
	lastPre := start.Add(6 * cadence)

	// Probe drops offline for five minutes with NO readings recorded, so the
	// trend chart has a humidity gap in the middle. A single normal value
	// arrives when the probe recovers.
	outageEnd := lastPre.Add(5 * time.Minute)
	if err := coordinator.Record(model.HumidityReading{
		RinkID: rink, SessionID: session, Relative: 60, DewpointC: -5,
		At: outageEnd, Online: true,
	}); err != nil {
		t.Fatalf("record recovery: %v", err)
	}

	dwell, stable := coordinator.EvaluateWindow(rink, session, outageEnd)
	if stable {
		t.Fatalf("dewpoint window became stable on a single recovered value; dwell=%s", dwell)
	}
	// The outage resets the window to the single recovered reading, so dwell
	// re-accumulates from zero instead of spanning the five-minute gap.
	if dwell != 0 {
		t.Fatalf("dwell %s should be zero for a single recovered reading, not span the outage", dwell)
	}

	// After enough continuous post-recovery readings, the dwell re-accumulates
	// and the window becomes stable again.
	for i := 1; i <= 7; i++ {
		if err := coordinator.Record(model.HumidityReading{
			RinkID: rink, SessionID: session, Relative: 60, DewpointC: -5,
			At: outageEnd.Add(time.Duration(i) * cadence), Online: true,
		}); err != nil {
			t.Fatalf("record post-recovery %d: %v", i, err)
		}
	}
	stableAt := outageEnd.Add(7 * cadence)
	dwell, stable = coordinator.EvaluateWindow(rink, session, stableAt)
	if !stable {
		t.Fatalf("window should be stable after continuous recovery evidence; dwell=%s", dwell)
	}
	if dwell >= DefaultPolicy().MinimumDwell+cadence {
		t.Fatalf("dwell %s should re-accumulate from recovery, not span the outage", dwell)
	}
}

func TestEvaluateWindowContinuousWithinGap(t *testing.T) {
	state := NewState(DefaultPolicy())
	coordinator := NewCoordinator(state)

	rink := "rink-a"
	session := "session-1"
	cadence := 60 * time.Second
	start := time.Date(2026, 8, 26, 9, 0, 0, 0, time.UTC)
	for i := 0; i < 11; i++ {
		if err := coordinator.Record(model.HumidityReading{
			RinkID: rink, SessionID: session, Relative: 60, DewpointC: -5,
			At: start.Add(time.Duration(i) * cadence), Online: true,
		}); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}
	dwell, stable := coordinator.EvaluateWindow(rink, session, start.Add(10*cadence))
	if !stable {
		t.Fatalf("continuous readings within MaximumGap should be stable; dwell=%s", dwell)
	}
}
