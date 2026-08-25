package defrost

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"icearena/internal/brine"
	"icearena/internal/journal"
	"icearena/internal/model"
	"icearena/internal/permit"
)

type SessionOwner interface {
	HasCurrentGeneration(rinkID, sessionID string) bool
}

type Coordinator struct {
	state    *State
	broker   *CapacityBroker
	brine    *brine.Coordinator
	permits  *permit.Coordinator
	sessions SessionOwner
	store    *journal.Store
}

func NewCoordinator(state *State, broker *CapacityBroker, brineControl *brine.Coordinator, permits *permit.Coordinator, sessions SessionOwner, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, broker: broker, brine: brineControl, permits: permits, sessions: sessions, store: store}
}

func (c *Coordinator) Start(rinkID, sessionID string, kilowatts float64) (Task, error) {
	if !c.sessions.HasCurrentGeneration(rinkID, sessionID) {
		return Task{}, fmt.Errorf("defrost session does not own rink")
	}
	lease, err := c.broker.Acquire(rinkID, sessionID, kilowatts)
	if err != nil {
		return Task{}, err
	}
	if _, err := c.brine.Isolate(rinkID, sessionID, true); err != nil {
		c.broker.Release(lease.ID)
		return Task{}, err
	}
	now := time.Now().UTC()
	task := Task{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, LeaseID: lease.ID, Status: "running", Kilowatts: kilowatts, StartedAt: now, UpdatedAt: now}
	if err := c.record("defrost.started", task); err != nil {
		c.broker.Release(lease.ID)
		return Task{}, err
	}
	c.state.Put(task)
	c.permits.Revoke(rinkID, sessionID, "defrost in progress")
	return task, nil
}

func (c *Coordinator) Complete(taskID, sessionID string) (Task, error) {
	task, ok := c.state.Get(taskID)
	if !ok || task.Status != "running" {
		return Task{}, fmt.Errorf("defrost task is not active")
	}
	if task.SessionID != sessionID {
		return Task{}, fmt.Errorf("defrost completion belongs to a stale session")
	}
	// An expired completion arrives after the rink has moved on to a newer
	// session. It must not rebind the brine path now owned by the current
	// session, so reject before touching the defrost circuit.
	if !c.sessions.HasCurrentGeneration(task.RinkID, task.SessionID) {
		return Task{}, fmt.Errorf("defrost completion expired: session no longer owns rink")
	}
	if _, err := c.brine.Isolate(task.RinkID, task.SessionID, false); err != nil {
		return Task{}, err
	}
	c.broker.Release(task.LeaseID)
	task.Status = "completed"
	task.UpdatedAt = time.Now().UTC()
	if err := c.record("defrost.completed", task); err != nil {
		return Task{}, err
	}
	c.state.Put(task)
	return task, nil
}

func (c *Coordinator) record(kind string, task Task) error {
	return c.store.Append(model.Event{ID: uuid.NewString(), Kind: kind, RinkID: task.RinkID, SessionID: task.SessionID, At: task.UpdatedAt, Data: map[string]any{"task_id": task.ID, "lease_id": task.LeaseID, "status": task.Status, "kilowatts": task.Kilowatts}})
}
