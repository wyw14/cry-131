package chiller

import (
	"fmt"
	"time"
)

func (c *Coordinator) Dispatch(rinkID, sessionID string, setpoint float64) (Unit, error) {
	units := c.state.Units()
	for _, value := range units {
		if value.RinkID == rinkID && value.SessionID == sessionID && value.State == "running" {
			if _, err := c.brine.SetSetpoint(rinkID, sessionID, setpoint); err != nil {
				return Unit{}, err
			}
			value.LoadKW = loadForSetpoint(setpoint)
			value.UpdatedAt = time.Now().UTC()
			c.put(value)
			return value, nil
		}
	}
	return Unit{}, fmt.Errorf("no running chiller owns this session")
}

func (c *Coordinator) SwitchLoop(unitID, sessionID, leakingLoop, standby string, pressureStable bool) (Unit, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	value, ok := c.state.units[unitID]
	if !ok || value.SessionID != sessionID {
		return Unit{}, fmt.Errorf("chiller session ownership changed")
	}
	if leakingLoop == "" || standby == "" || leakingLoop == standby {
		return Unit{}, fmt.Errorf("loop switch request is invalid")
	}
	if !pressureStable {
		return Unit{}, fmt.Errorf("leaking loop pressure has not stabilized")
	}
	if value.IsolatedLoops == nil {
		value.IsolatedLoops = map[string]bool{}
	}
	value.LeakingLoop = leakingLoop
	value.IsolatedLoops[leakingLoop] = true
	if !value.IsolatedLoops[leakingLoop] {
		return Unit{}, fmt.Errorf("leaking loop isolation not confirmed")
	}
	value.Loop = standby
	value.UpdatedAt = time.Now().UTC()
	c.state.units[unitID] = cloneUnit(value)
	return cloneUnit(value), nil
}

func loadForSetpoint(value float64) float64 {
	if value < -11 {
		return 95
	}
	if value < -8 {
		return 70
	}
	return 45
}
