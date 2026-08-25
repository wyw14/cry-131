package permit

import (
	"fmt"

	"icearena/internal/model"
)

func (c *Coordinator) deny(rinkID, sessionID string, reasons []string) model.PermitDecision {
	decision := model.PermitDecision{RinkID: rinkID, SessionID: sessionID, Allowed: false, Reasons: append([]string(nil), reasons...)}
	c.state.Put(decision)
	return decision
}

func (c *Coordinator) Require(rinkID, sessionID string) error {
	decision, ok := c.state.Current(rinkID)
	if !ok {
		return fmt.Errorf("open permit has not been evaluated")
	}
	if decision.SessionID != sessionID {
		return fmt.Errorf("open permit belongs to another session")
	}
	if !decision.Allowed {
		return fmt.Errorf("open permit denied: %v", decision.Reasons)
	}
	return nil
}

func (c *Coordinator) Revoke(rinkID, sessionID, reason string) model.PermitDecision {
	return c.deny(rinkID, sessionID, []string{reason})
}

func (c *Coordinator) List() []model.PermitDecision {
	return c.state.List()
}
