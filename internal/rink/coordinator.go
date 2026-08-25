package rink

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"icearena/internal/journal"
	"icearena/internal/model"
	"icearena/internal/permit"
)

type Coordinator struct {
	state   *State
	store   *journal.Store
	permits *permit.Coordinator
}

func NewCoordinator(state *State, store *journal.Store, permits *permit.Coordinator) *Coordinator {
	return &Coordinator{state: state, store: store, permits: permits}
}

func (c *Coordinator) CommitProfile(profile model.IceProfile) (Status, error) {
	data, err := json.Marshal(profile)
	if err != nil {
		return Status{}, err
	}
	snapshot := journal.Snapshot{Revision: uint64(time.Now().UTC().UnixNano()), Values: map[string]any{"profile": string(data), "profile_id": profile.ID, "session_id": profile.SessionID}}
	if err := c.store.SaveSnapshot("profile-"+profile.RinkID, snapshot); err != nil {
		return Status{}, fmt.Errorf("persist ice profile: %w", err)
	}
	profile.Durable = true
	status := Status{RinkID: profile.RinkID, SessionID: profile.SessionID, Mode: "cooling", ProfileID: profile.ID, ProfileDurable: true, UpdatedAt: time.Now().UTC()}
	c.state.Put(status)
	return status, nil
}

func (c *Coordinator) Open(rinkID, sessionID string) (Status, error) {
	status, ok := c.state.Get(rinkID)
	if !ok || status.SessionID != sessionID || !status.ProfileDurable {
		return Status{}, fmt.Errorf("durable current ice profile is required")
	}
	if err := c.permits.Require(rinkID, sessionID); err != nil {
		return Status{}, err
	}
	status.Open = true
	status.Mode = "ready"
	status.UpdatedAt = time.Now().UTC()
	event := model.Event{ID: uuid.NewString(), Kind: "rink.opened", RinkID: rinkID, SessionID: sessionID, At: status.UpdatedAt, Data: map[string]any{"profile_id": status.ProfileID}}
	if err := c.store.Append(event); err != nil {
		return Status{}, err
	}
	c.state.Put(status)
	return status, nil
}
