package humidity

import (
	"fmt"
	"time"

	"icearena/internal/model"
)

type ControlDecision struct {
	RinkID       string        `json:"rink_id"`
	SessionID    string        `json:"session_id"`
	Dehumidify   bool          `json:"dehumidify"`
	PermitStable bool          `json:"permit_stable"`
	Dwell        time.Duration `json:"dwell"`
	Reason       string        `json:"reason"`
}

func (c *Coordinator) Control(reading model.HumidityReading) (ControlDecision, error) {
	if err := c.Record(reading); err != nil {
		return ControlDecision{}, err
	}
	dwell, stable := c.EvaluateWindow(reading.RinkID, reading.SessionID, reading.At)
	policy := c.state.Policy()
	decision := ControlDecision{RinkID: reading.RinkID, SessionID: reading.SessionID, PermitStable: stable, Dwell: dwell}
	if !reading.Online {
		decision.Dehumidify = true
		decision.Reason = "humidity telemetry unavailable"
		return decision, nil
	}
	if reading.DewpointC > policy.MaximumDewpointC {
		decision.Dehumidify = true
		decision.Reason = fmt.Sprintf("dewpoint %.1f exceeds %.1f", reading.DewpointC, policy.MaximumDewpointC)
		return decision, nil
	}
	decision.Reason = "dewpoint controlled"
	return decision, nil
}

func (c *Coordinator) Status(rinkID, sessionID string, now time.Time) ControlDecision {
	dwell, stable := c.EvaluateWindow(rinkID, sessionID, now)
	return ControlDecision{RinkID: rinkID, SessionID: sessionID, PermitStable: stable, Dwell: dwell, Dehumidify: !stable, Reason: "derived from current evidence window"}
}

func (c *Coordinator) UpdatePolicy(policy Policy) error {
	if policy.MaximumDewpointC < -20 || policy.MaximumDewpointC > 10 {
		return fmt.Errorf("maximum dewpoint is outside operating range")
	}
	if policy.MinimumDwell < time.Minute || policy.MaximumGap < time.Second {
		return fmt.Errorf("humidity evidence durations are too short")
	}
	if policy.MaximumGap >= policy.MinimumDwell {
		return fmt.Errorf("maximum telemetry gap must be shorter than dwell")
	}
	c.state.SetPolicy(policy)
	return nil
}

func (c *Coordinator) Policy() Policy {
	return c.state.Policy()
}
