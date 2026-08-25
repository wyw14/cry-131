package permit

import "icearena/internal/model"

func (c *Coordinator) Restore(values []model.PermitDecision, activeSessions map[string]string) {
	for _, value := range values {
		if activeSessions[value.RinkID] != value.SessionID {
			value.Allowed = false
			value.Reasons = append(value.Reasons, "permit generation is stale after recovery")
		}
		c.state.Put(value)
	}
}

func (c *Coordinator) Snapshot() []model.PermitDecision {
	return c.state.List()
}
