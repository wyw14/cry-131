package defrost

import (
	"sync"
	"testing"

	"icearena/internal/brine"
	"icearena/internal/chiller"
	"icearena/internal/humidity"
	"icearena/internal/journal"
	"icearena/internal/permit"
	"icearena/internal/sensor"
)

type acceptingOwner struct{}

func (acceptingOwner) HasCurrentGeneration(string, string) bool { return true }

func TestConcurrentDefrostsRespectCondenserCapacity(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	brineControl := brine.NewCoordinator(brine.NewState(), store)
	capacity := chiller.NewState(180)
	sensors := sensor.NewCoordinator(sensor.NewState())
	humidityControl := humidity.NewCoordinator(humidity.NewState(humidity.DefaultPolicy()))
	permits := permit.NewCoordinator(permit.NewState(permit.DefaultRequirements()), sensors, humidityControl)
	control := NewCoordinator(NewState(), NewCapacityBroker(capacity), brineControl, permits, acceptingOwner{}, store)
	start := make(chan struct{})
	results := make(chan error, 2)
	var ready sync.WaitGroup
	ready.Add(2)
	for _, item := range []struct{ rink, session string }{{"rink-a", "session-a"}, {"rink-b", "session-b"}} {
		item := item
		go func() {
			ready.Done()
			<-start
			_, err := control.Start(item.rink, item.session, 120)
			results <- err
		}()
	}
	ready.Wait()
	close(start)
	successes := 0
	for range 2 {
		if <-results == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected one capacity grant, got %d", successes)
	}
	total, used := capacity.Capacity()
	if used > total {
		t.Fatalf("capacity overbooked: %.1f of %.1f", used, total)
	}
}
