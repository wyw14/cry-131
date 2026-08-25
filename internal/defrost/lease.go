package defrost

import (
	"time"

	"icearena/internal/chiller"
)

type CapacityBroker struct {
	state *chiller.State
}

func NewCapacityBroker(state *chiller.State) *CapacityBroker {
	return &CapacityBroker{state: state}
}

func (b *CapacityBroker) Acquire(rinkID, sessionID string, kilowatts float64) (chiller.CapacityLease, error) {
	return b.state.Reserve(rinkID, sessionID, kilowatts, 15*time.Minute)
}

func (b *CapacityBroker) Release(leaseID string) {
	b.state.Release(leaseID)
}

func (b *CapacityBroker) Utilization() (float64, float64) {
	return b.state.Capacity()
}
