package model

import "time"

type SessionMode string

const (
	ModeIdle        SessionMode = "idle"
	ModeCooling     SessionMode = "cooling"
	ModeReady       SessionMode = "ready"
	ModeOccupied    SessionMode = "occupied"
	ModeResurface   SessionMode = "resurfacing"
	ModeRecovering  SessionMode = "recovering"
	ModeMaintenance SessionMode = "maintenance"
)

type Session struct {
	ID        string      `json:"id"`
	RinkID    string      `json:"rink_id"`
	Owner     string      `json:"owner"`
	Mode      SessionMode `json:"mode"`
	Epoch     uint64      `json:"epoch"`
	StartedAt time.Time   `json:"started_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type Equipment struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	RinkID    string    `json:"rink_id"`
	State     string    `json:"state"`
	Setpoint  float64   `json:"setpoint"`
	Measured  float64   `json:"measured"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Event struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	RinkID    string         `json:"rink_id"`
	SessionID string         `json:"session_id"`
	Epoch     uint64         `json:"epoch"`
	At        time.Time      `json:"at"`
	Data      map[string]any `json:"data"`
}

type Incident struct {
	ID        string    `json:"id"`
	RinkID    string    `json:"rink_id"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
