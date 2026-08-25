package chiller

import (
	"context"
	"fmt"
	"time"

	"icearena/internal/alarm"
	"icearena/internal/brine"
)

type Coordinator struct {
	state  *State
	brine  *brine.Coordinator
	alarms *alarm.Manager
}

func NewCoordinator(state *State, brineControl *brine.Coordinator, alarms *alarm.Manager) *Coordinator {
	return &Coordinator{state: state, brine: brineControl, alarms: alarms}
}

func (c *Coordinator) Start(ctx context.Context, unitID, rinkID, sessionID string, oilReady <-chan bool) (Unit, error) {
	value := Unit{ID: unitID, RinkID: rinkID, SessionID: sessionID, State: "starting", Loop: "primary", IsolatedLoops: map[string]bool{}, UpdatedAt: time.Now().UTC()}
	select {
	case ready := <-oilReady:
		if !ready {
			return c.failOil(value, "oil pressure rejected")
		}
		value.OilReady = true
	case <-ctx.Done():
		value, _ = c.failOil(value, "oil pressure timeout")
		if _, err := c.brine.SetSetpoint(rinkID, sessionID, -9); err != nil {
			return Unit{}, fmt.Errorf("start brine cooling: %w", err)
		}
		value.State = "running"
		value.LoadKW = 65
		value.UpdatedAt = time.Now().UTC()
		c.put(value)
		return value, nil
	}
	if _, err := c.brine.SetSetpoint(rinkID, sessionID, -9); err != nil {
		return Unit{}, fmt.Errorf("start brine cooling: %w", err)
	}
	value.State = "running"
	value.LoadKW = 65
	value.UpdatedAt = time.Now().UTC()
	c.put(value)
	return value, nil
}

func (c *Coordinator) failOil(value Unit, message string) (Unit, error) {
	value.State = "failed"
	value.UpdatedAt = time.Now().UTC()
	c.put(value)
	err := c.alarms.RecordEquipmentFailure(alarm.EquipmentFailure{RinkID: value.RinkID, System: "chiller", Code: "oil-pressure", Message: message, Critical: true})
	if err != nil {
		return value, fmt.Errorf("%s; record alarm: %w", message, err)
	}
	return value, fmt.Errorf("%s", message)
}

func (c *Coordinator) put(value Unit) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.units[value.ID] = cloneUnit(value)
}
