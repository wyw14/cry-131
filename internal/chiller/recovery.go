package chiller

func (c *Coordinator) Restore(units []Unit, leases []CapacityLease) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.units = map[string]Unit{}
	c.state.leases = map[string]CapacityLease{}
	for _, value := range units {
		c.state.units[value.ID] = cloneUnit(value)
	}
	for _, value := range leases {
		c.state.leases[value.ID] = value
	}
}

func (c *Coordinator) Snapshot() ([]Unit, []CapacityLease) {
	units := c.state.Units()
	c.state.mu.RLock()
	defer c.state.mu.RUnlock()
	leases := make([]CapacityLease, 0, len(c.state.leases))
	for _, value := range c.state.leases {
		leases = append(leases, value)
	}
	return units, leases
}

func (c *Coordinator) RunningFor(rinkID, sessionID string) bool {
	for _, value := range c.state.Units() {
		if value.RinkID == rinkID && value.SessionID == sessionID && value.State == "running" {
			return true
		}
	}
	return false
}
