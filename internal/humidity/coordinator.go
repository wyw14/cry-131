package humidity

import (
	"fmt"
	"sort"
	"time"

	"icearena/internal/model"
)

type Coordinator struct {
	state *State
}

func NewCoordinator(state *State) *Coordinator {
	return &Coordinator{state: state}
}

func (c *Coordinator) Record(reading model.HumidityReading) error {
	if reading.RinkID == "" || reading.SessionID == "" || reading.At.IsZero() {
		return fmt.Errorf("humidity reading identity is incomplete")
	}
	values := c.state.Window(reading.RinkID)
	values = append(values, reading)
	sort.SliceStable(values, func(i, j int) bool { return values[i].At.Before(values[j].At) })
	if len(values) > 360 {
		values = values[len(values)-360:]
	}
	c.state.replaceWindow(reading.RinkID, values)
	return nil
}

func (c *Coordinator) EvaluateWindow(rinkID, sessionID string, at time.Time) (time.Duration, bool) {
	policy := c.state.Policy()
	values := c.state.Window(rinkID)
	continuousStart := time.Time{}
	previous := time.Time{}
	for _, value := range values {
		if value.SessionID != sessionID || value.At.After(at) || !value.Online || value.DewpointC > policy.MaximumDewpointC {
			continuousStart = time.Time{}
			previous = time.Time{}
			continue
		}
		if continuousStart.IsZero() {
			continuousStart = value.At
		} else if value.At.Sub(previous) > policy.MaximumGap {
			// A sampling interruption longer than the tolerated telemetry gap (for
			// example a dehumidification probe dropping offline with no readings
			// recorded during the outage) breaks continuity: the dewpoint dwell must
			// re-accumulate from this reading instead of spanning the outage, so a
			// single recovered value cannot immediately satisfy the dwell.
			continuousStart = value.At
		}
		previous = value.At
	}
	if continuousStart.IsZero() || previous.IsZero() {
		return 0, false
	}
	dwell := previous.Sub(continuousStart)
	return dwell, dwell >= policy.MinimumDwell
}
