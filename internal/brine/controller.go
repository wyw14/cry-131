package brine

import (
	"fmt"
	"time"
)

func (c *Coordinator) SetSetpoint(rinkID, sessionID string, temperature float64) (Circuit, error) {
	value, ok := c.state.Get("brine-" + rinkID)
	if !ok {
		value = c.EnsureCircuit(rinkID, sessionID)
	}
	if value.SessionID != sessionID {
		return Circuit{}, fmt.Errorf("setpoint rejected for stale session")
	}
	if value.Isolated {
		return Circuit{}, fmt.Errorf("circuit is isolated")
	}
	if temperature < -16 || temperature > 2 {
		return Circuit{}, fmt.Errorf("setpoint is outside operating envelope")
	}
	value.SetpointC = temperature
	value.UpdatedAt = time.Now().UTC()
	if err := c.persist("brine.setpoint.changed", value); err != nil {
		return Circuit{}, err
	}
	c.state.Put(value)
	return value, nil
}

func (c *Coordinator) Isolate(rinkID, sessionID string, isolated bool) (Circuit, error) {
	value, ok := c.state.Get("brine-" + rinkID)
	if !ok {
		value = c.EnsureCircuit(rinkID, sessionID)
	}
	if value.SessionID != sessionID {
		return Circuit{}, fmt.Errorf("isolation rejected for stale session")
	}
	value.Isolated = isolated
	value.ValveOpen = !isolated
	value.UpdatedAt = time.Now().UTC()
	if err := c.persist("brine.isolation.changed", value); err != nil {
		return Circuit{}, err
	}
	c.state.Put(value)
	return value, nil
}

func (c *Coordinator) Restore(values []Circuit) {
	for _, value := range values {
		c.state.Put(value)
	}
}

func (c *Coordinator) List() []Circuit {
	return c.state.List()
}
