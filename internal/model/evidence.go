package model

import "time"

type ThermalReading struct {
	ID         string    `json:"id"`
	RinkID     string    `json:"rink_id"`
	SessionID  string    `json:"session_id"`
	RunID      string    `json:"run_id"`
	Zone       string    `json:"zone"`
	SourceID   string    `json:"source_id"`
	SourceKind string    `json:"source_kind"`
	DepthMM    float64   `json:"depth_mm"`
	TempC      float64   `json:"temp_c"`
	At         time.Time `json:"at"`
	Available  bool      `json:"available"`
}

type HumidityReading struct {
	ID        string    `json:"id"`
	RinkID    string    `json:"rink_id"`
	SessionID string    `json:"session_id"`
	Relative  float64   `json:"relative"`
	DewpointC float64   `json:"dewpoint_c"`
	At        time.Time `json:"at"`
	Online    bool      `json:"online"`
}

type IceProfile struct {
	ID          string           `json:"id"`
	RinkID      string           `json:"rink_id"`
	SessionID   string           `json:"session_id"`
	RunID       string           `json:"run_id"`
	ThicknessMM float64          `json:"thickness_mm"`
	Readings    []ThermalReading `json:"readings"`
	RecordedAt  time.Time        `json:"recorded_at"`
	Durable     bool             `json:"durable"`
}

type PermitDecision struct {
	ID        string    `json:"id"`
	RinkID    string    `json:"rink_id"`
	SessionID string    `json:"session_id"`
	Allowed   bool      `json:"allowed"`
	Reasons   []string  `json:"reasons"`
	Sources   []string  `json:"sources"`
	DecidedAt time.Time `json:"decided_at"`
}

type ResurfaceRun struct {
	ID          string    `json:"id"`
	RinkID      string    `json:"rink_id"`
	SessionID   string    `json:"session_id"`
	Status      string    `json:"status"`
	WaterLiters float64   `json:"water_liters"`
	RouteDone   float64   `json:"route_done"`
	StartedAt   time.Time `json:"started_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
