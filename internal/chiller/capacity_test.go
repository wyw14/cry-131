package chiller

import (
	"sync"
	"testing"
	"time"
)

// TestReserveBoundsParallelDefrost reproduces the condenser overcommit that
// happened when rink A and rink B started defrost at the same instant. Before
// the arbitration held the lock across the limit check and the lease insert,
// each caller observed headroom the other was about to consume, both got
// granted, and the reserved total sailed past the 180 kW condenser limit.
func TestReserveBoundsParallelDefrost(t *testing.T) {
	const capacity = 180.0
	const demanders = 6
	const perDemand = 40.0 // 6 * 40 = 240 kW if unbounded -> must be capped at 180

	state := NewState(capacity)
	ttl := 15 * time.Minute

	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := make([]CapacityLease, 0)
	denied := 0
	start := make(chan struct{})

	for i := 0; i < demanders; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			rinkID := []string{"rink-a", "rink-b", "rink-c"}[index%3]
			<-start
			lease, err := state.Reserve(rinkID, "session", perDemand, ttl)
			if err != nil {
				mu.Lock()
				denied++
				mu.Unlock()
				return
			}
			mu.Lock()
			granted = append(granted, lease)
			mu.Unlock()
		}(i)
	}
	close(start)
	wg.Wait()

	total := 0.0
	for _, lease := range granted {
		total += lease.Kilowatts
	}
	if total > capacity {
		t.Fatalf("reserved %.1f kW exceeds condenser capacity %.1f kW (%d granted, %d denied)", total, capacity, len(granted), denied)
	}
	if len(granted) == 0 {
		t.Fatalf("expected at least one lease granted, all %d demanders denied", demanders)
	}
	// At most floor(capacity / perDemand) leases may be granted.
	ratio := float64(capacity) / float64(perDemand) // 180/40 = 4.5 -> 4
	maxGrants := int(ratio)
	if len(granted) > maxGrants {
		t.Fatalf("granted %d leases, ceiling is %d", len(granted), maxGrants)
	}
	if len(granted)+denied != demanders {
		t.Fatalf("bookkeeping mismatch: granted %d + denied %d != %d", len(granted), denied, demanders)
	}
}

// TestReserveRejectsUnapprovedNoSideEffect ensures a denied reservation leaves
// no lease behind, so the caller never proceeds to switch the brine circuit for
// a task that was not granted capacity.
func TestReserveRejectsUnapprovedNoSideEffect(t *testing.T) {
	state := NewState(100)
	if _, err := state.Reserve("rink-a", "session", 0, time.Minute); err == nil {
		t.Fatalf("zero-kilowatt reservation must be rejected")
	}
	if _, err := state.Reserve("rink-a", "session", 50, time.Minute); err != nil {
		t.Fatalf("first reservation within capacity should succeed: %v", err)
	}
	if _, err := state.Reserve("rink-b", "session", 60, time.Minute); err == nil {
		t.Fatalf("reservation exceeding remaining capacity must be rejected")
	}
	total, used := state.Capacity()
	if used != 50 {
		t.Fatalf("denied reservation leaked into ledger: used=%.1f, want 50 (total=%.1f)", used, total)
	}
}
