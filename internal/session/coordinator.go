package session

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"icearena/internal/journal"
	"icearena/internal/model"
)

type Coordinator struct {
	mu       sync.RWMutex
	store    *journal.Store
	sessions map[string]model.Session
}

func NewCoordinator(store *journal.Store) *Coordinator {
	return &Coordinator{store: store, sessions: map[string]model.Session{}}
}

func (c *Coordinator) Start(rinkID, owner string, mode model.SessionMode) (model.Session, error) {
	if _, err := model.NormalizeRinkID(rinkID); err != nil {
		return model.Session{}, err
	}
	if owner == "" || !mode.Valid() {
		return model.Session{}, fmt.Errorf("owner and valid mode are required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now().UTC()
	previous := c.sessions[rinkID]
	next := model.Session{ID: uuid.NewString(), RinkID: rinkID, Owner: owner, Mode: mode, Epoch: previous.Epoch + 1, StartedAt: now, UpdatedAt: now}
	if err := c.appendLocked(next); err != nil {
		return model.Session{}, err
	}
	c.sessions[rinkID] = next
	return next, nil
}

func (c *Coordinator) Transition(rinkID, sessionID string, mode model.SessionMode) (model.Session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.sessions[rinkID]
	if !ok || current.ID != sessionID {
		return model.Session{}, fmt.Errorf("session ownership changed")
	}
	if err := model.ValidateTransition(current.Mode, mode); err != nil {
		return model.Session{}, err
	}
	current.Mode = mode
	current.Epoch++
	current.UpdatedAt = time.Now().UTC()
	if err := c.appendLocked(current); err != nil {
		return model.Session{}, err
	}
	c.sessions[rinkID] = current
	return current, nil
}

func (c *Coordinator) appendLocked(value model.Session) error {
	return c.store.Append(model.Event{ID: uuid.NewString(), Kind: "session.changed", RinkID: value.RinkID, SessionID: value.ID, Epoch: value.Epoch, At: value.UpdatedAt, Data: map[string]any{"owner": value.Owner, "mode": string(value.Mode)}})
}
