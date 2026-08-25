package rink

import "icearena/internal/model"

func (c *Coordinator) Restore(values []Status, sessions map[string]model.Session) {
	for _, value := range values {
		current, ok := sessions[value.RinkID]
		if !ok || current.ID != value.SessionID || !value.ProfileDurable {
			value.Open = false
			value.Mode = "recovering"
		}
		c.state.Put(value)
	}
}

func (c *Coordinator) Snapshot() []Status {
	return c.state.List()
}
