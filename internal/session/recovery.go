package session

import (
	"fmt"

	"icearena/internal/journal"
	"icearena/internal/model"
)

func (c *Coordinator) Recover(state journal.ReplayState) error {
	recovered := make(map[string]model.Session, len(state.Sessions))
	for rinkID, value := range state.Sessions {
		if _, err := model.NormalizeRinkID(rinkID); err != nil {
			return fmt.Errorf("recover session: %w", err)
		}
		if !value.Mode.Valid() {
			return fmt.Errorf("recover session %s: invalid mode", value.ID)
		}
		value.Epoch = max(value.Epoch, state.LastEpoch[rinkID])
		recovered[rinkID] = value
	}
	c.SetRecovered(recovered)
	return nil
}

func (c *Coordinator) RecoverySnapshot() map[string]model.Session {
	values := c.List()
	result := make(map[string]model.Session, len(values))
	for _, value := range values {
		result[value.RinkID] = value
	}
	return result
}

func (c *Coordinator) HasCurrentGeneration(rinkID, sessionID string) bool {
	current, ok := c.Current(rinkID)
	return ok && current.ID == sessionID
}
