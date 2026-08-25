package brine

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"icearena/internal/journal"
	"icearena/internal/model"
)

type Coordinator struct {
	state *State
	store *journal.Store
}

func NewCoordinator(state *State, store *journal.Store) *Coordinator {
	return &Coordinator{state: state, store: store}
}

func (c *Coordinator) EnsureCircuit(rinkID, sessionID string) Circuit {
	id := "brine-" + rinkID
	if current, ok := c.state.Get(id); ok {
		if current.SessionID != sessionID {
			current.SessionID = sessionID
			current.CommandEpoch++
			current.Direction = "forward"
			current.FlowLitersMin = 0
			current.ValveOpen = true
			current.Isolated = false
			current.UpdatedAt = time.Now().UTC()
			c.state.Put(current)
		}
		return current
	}
	value := Circuit{ID: id, RinkID: rinkID, SessionID: sessionID, Direction: "forward", SetpointC: -7, ValveOpen: true, UpdatedAt: time.Now().UTC()}
	c.state.Put(value)
	return value
}

func (c *Coordinator) BeginReversal(rinkID, sessionID string) (Circuit, error) {
	value, ok := c.state.Get("brine-" + rinkID)
	if !ok {
		value = c.EnsureCircuit(rinkID, sessionID)
	}
	if value.SessionID != sessionID {
		return Circuit{}, fmt.Errorf("brine circuit belongs to another session")
	}
	value.CommandEpoch++
	value.ValveOpen = false
	value.UpdatedAt = time.Now().UTC()
	if err := c.persist("brine.reversal.started", value); err != nil {
		return Circuit{}, err
	}
	c.state.Put(value)
	return value, nil
}

func (c *Coordinator) ConfirmZeroFlow(circuitID string, epoch uint64, measured float64) (Circuit, error) {
	value, ok := c.state.Get(circuitID)
	if !ok {
		return Circuit{}, fmt.Errorf("brine circuit not found")
	}
	// The zero-flow confirmation must belong to the current reversal cycle.
	// A confirmation left over from a previous (e.g. timed-out) round must not
	// authorize the reverse startup, otherwise the reversing valve can open
	// while the pump still has flow.
	if epoch != value.CommandEpoch {
		return Circuit{}, fmt.Errorf("reversal confirmation rejected for stale epoch")
	}
	if measured > 0.05 {
		return Circuit{}, fmt.Errorf("brine flow has not stopped")
	}
	value.FlowLitersMin = measured
	if value.Direction == "forward" {
		value.Direction = "reverse"
	} else {
		value.Direction = "forward"
	}
	value.ValveOpen = true
	value.UpdatedAt = time.Now().UTC()
	if err := c.persist("brine.reversal.completed", value); err != nil {
		return Circuit{}, err
	}
	c.state.Put(value)
	return value, nil
}

func (c *Coordinator) persist(kind string, value Circuit) error {
	return c.store.Append(model.Event{ID: uuid.NewString(), Kind: kind, RinkID: value.RinkID, SessionID: value.SessionID, Epoch: value.CommandEpoch, At: value.UpdatedAt, Data: map[string]any{"circuit_id": value.ID, "direction": value.Direction, "setpoint": value.SetpointC, "valve_open": value.ValveOpen}})
}
