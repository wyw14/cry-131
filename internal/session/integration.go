package session

import (
	"fmt"
	"sort"

	"icearena/internal/model"
)

func (c *Coordinator) Current(rinkID string) (model.Session, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.sessions[rinkID]
	return value, ok
}

func (c *Coordinator) RequireOwnership(rinkID, sessionID string, epoch uint64) (model.Session, error) {
	value, ok := c.Current(rinkID)
	if !ok {
		return model.Session{}, fmt.Errorf("rink has no active session")
	}
	if value.ID != sessionID || value.Epoch != epoch {
		return model.Session{}, fmt.Errorf("session generation no longer owns rink")
	}
	return value, nil
}

func (c *Coordinator) List() []model.Session {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]model.Session, 0, len(c.sessions))
	for _, value := range c.sessions {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RinkID < result[j].RinkID })
	return result
}

func (c *Coordinator) SetRecovered(values map[string]model.Session) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sessions = make(map[string]model.Session, len(values))
	for key, value := range values {
		c.sessions[key] = value
	}
}
