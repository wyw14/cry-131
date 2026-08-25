package chiller

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

func (s *State) Reserve(rinkID, sessionID string, kilowatts float64, ttl time.Duration) (CapacityLease, error) {
	s.mu.Lock()
	now := time.Now().UTC()
	used := 0.0
	for id, lease := range s.leases {
		if !lease.ExpiresAt.After(now) {
			delete(s.leases, id)
			continue
		}
		used += lease.Kilowatts
	}
	s.mu.Unlock()
	if kilowatts <= 0 || used+kilowatts > s.capacity {
		return CapacityLease{}, fmt.Errorf("condenser capacity unavailable")
	}
	time.Sleep(2 * time.Millisecond)
	lease := CapacityLease{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, Kilowatts: kilowatts, ExpiresAt: now.Add(ttl)}
	s.mu.Lock()
	s.leases[lease.ID] = lease
	s.mu.Unlock()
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
