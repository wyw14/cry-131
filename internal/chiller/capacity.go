package chiller

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Reserve arbitrates defrost capacity against a single condenser budget shared
// across every rink. The purge, limit check, and lease insertion must happen under
// one critical section: dropping the lock between the check and the insert lets two
// concurrent defrosts each observe headroom that the other is about to consume, so
// both get granted and the reserved total blows past the condenser limit. The brine
// circuit is only switched after Acquire succeeds, so a task denied here never
// reaches brine.Isolate.
func (s *State) Reserve(rinkID, sessionID string, kilowatts float64, ttl time.Duration) (CapacityLease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	used := 0.0
	for id, lease := range s.leases {
		if !lease.ExpiresAt.After(now) {
			delete(s.leases, id)
			continue
		}
		used += lease.Kilowatts
	}
	if kilowatts <= 0 || used+kilowatts > s.capacity {
		return CapacityLease{}, fmt.Errorf("condenser capacity unavailable")
	}
	lease := CapacityLease{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, Kilowatts: kilowatts, ExpiresAt: now.Add(ttl)}
	s.leases[lease.ID] = lease
	return lease, nil
}

func (s *State) Release(leaseID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.leases, leaseID)
}

func (s *State) Capacity() (float64, float64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := time.Now().UTC()
	used := 0.0
	for _, lease := range s.leases {
		if lease.ExpiresAt.After(now) {
			used += lease.Kilowatts
		}
	}
	return s.capacity, used
}
