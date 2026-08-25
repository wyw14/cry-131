package resurface

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"icearena/internal/brine"
	"icearena/internal/journal"
	"icearena/internal/model"
	"icearena/internal/sensor"
)

type Coordinator struct {
	state   *State
	brine   *brine.Coordinator
	sensors *sensor.State
	store   *journal.Store
}

func NewCoordinator(state *State, brineControl *brine.Coordinator, sensors *sensor.State, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, brine: brineControl, sensors: sensors, store: store}
}

func (c *Coordinator) Start(parent context.Context, rinkID, sessionID string, waterLiters float64) (model.ResurfaceRun, error) {
	if waterLiters <= 0 || waterLiters > 1500 {
		return model.ResurfaceRun{}, fmt.Errorf("water volume is outside operating envelope")
	}
	now := time.Now().UTC()
	run := model.ResurfaceRun{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, Status: "running", WaterLiters: waterLiters, StartedAt: now, UpdatedAt: now}
	c.sensors.ResetRun(rinkID, run.ID)
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	c.state.setWorker(run.ID, worker{cancel: cancel, done: done})
	c.state.Put(run)
	if err := c.record("resurface.started", run); err != nil {
		cancel()
		c.state.takeWorker(run.ID)
		return model.ResurfaceRun{}, err
	}
	go c.coolingWorker(ctx, run, done)
	return run, nil
}

func (c *Coordinator) coolingWorker(ctx context.Context, run model.ResurfaceRun, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = c.brine.SetSetpoint(run.RinkID, run.SessionID, model.ModeResurface.TargetSetpoint())
		}
	}
}

func (c *Coordinator) record(kind string, run model.ResurfaceRun) error {
	return c.store.Append(model.Event{ID: uuid.NewString(), Kind: kind, RinkID: run.RinkID, SessionID: run.SessionID, At: run.UpdatedAt, Data: map[string]any{"run_id": run.ID, "status": run.Status, "water_liters": run.WaterLiters, "route_done": run.RouteDone}})
}
