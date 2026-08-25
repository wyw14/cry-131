package resurface

import (
	"fmt"
	"time"

	"icearena/internal/model"
)

func (c *Coordinator) UpdateProgress(runID string, routeDone float64) (model.ResurfaceRun, error) {
	run, ok := c.state.Get(runID)
	if !ok || run.Status != "running" {
		return model.ResurfaceRun{}, fmt.Errorf("resurface run is not active")
	}
	if routeDone < run.RouteDone || routeDone > 1 {
		return model.ResurfaceRun{}, fmt.Errorf("route progress is invalid")
	}
	run.RouteDone = routeDone
	run.UpdatedAt = time.Now().UTC()
	c.state.Put(run)
	if err := c.record("resurface.progress", run); err != nil {
		return model.ResurfaceRun{}, err
	}
	return run, nil
}

func (c *Coordinator) Cancel(runID string) (model.ResurfaceRun, error) {
	run, ok := c.state.Get(runID)
	if !ok {
		return model.ResurfaceRun{}, fmt.Errorf("resurface run not found")
	}
	if value, exists := c.state.takeWorker(runID); exists {
		value.cancel()
		select {
		case <-value.done:
		case <-time.After(2 * time.Second):
			return model.ResurfaceRun{}, fmt.Errorf("cooling worker did not stop")
		}
	}
	run.Status = "cancelled"
	run.UpdatedAt = time.Now().UTC()
	c.state.Put(run)
	_, setpointErr := c.brine.SetSetpoint(run.RinkID, run.SessionID, model.ModeCooling.TargetSetpoint())
	recordErr := c.record("resurface.cancelled", run)
	if setpointErr != nil {
		return run, setpointErr
	}
	return run, recordErr
}

func (c *Coordinator) Complete(runID string) (model.ResurfaceRun, error) {
	run, ok := c.state.Get(runID)
	if !ok || run.Status != "running" || run.RouteDone < 1 {
		return model.ResurfaceRun{}, fmt.Errorf("resurface route is incomplete")
	}
	if value, exists := c.state.takeWorker(runID); exists {
		value.cancel()
		<-value.done
	}
	run.Status = "completed"
	run.UpdatedAt = time.Now().UTC()
	c.state.Put(run)
	return run, c.record("resurface.completed", run)
}

func (c *Coordinator) List() []model.ResurfaceRun {
	return c.state.List()
}
