package rink

import (
	"time"

	"icearena/internal/model"
)

func (c *Coordinator) Close(rinkID, sessionID, reason string) Status {
	status, _ := c.state.Get(rinkID)
	status.RinkID = rinkID
	status.SessionID = sessionID
	status.Open = false
	status.Mode = "cooling"
	status.UpdatedAt = time.Now().UTC()
	c.state.Put(status)
	c.permits.Revoke(rinkID, sessionID, reason)
	return status
}

func (c *Coordinator) ApplyPermit(decision model.PermitDecision) Status {
	status, _ := c.state.Get(decision.RinkID)
	status.RinkID = decision.RinkID
	status.SessionID = decision.SessionID
	status.Open = decision.Allowed && status.ProfileDurable
	if status.Open {
		status.Mode = "ready"
	} else {
		status.Mode = "cooling"
	}
	status.UpdatedAt = decision.DecidedAt
	c.state.Put(status)
	return status
}

func (c *Coordinator) List() []Status {
	return c.state.List()
}
