package service

import (
	"context"
	"fmt"
	"time"

	"icearena/internal/defrost"
	"icearena/internal/model"
)

type StartSessionRequest struct {
	RinkID string            `json:"rink_id"`
	Owner  string            `json:"owner"`
	Mode   model.SessionMode `json:"mode"`
}

type EnvironmentRequest struct {
	RinkID      string  `json:"rink_id"`
	SessionID   string  `json:"session_id"`
	RunID       string  `json:"run_id"`
	Zone        string  `json:"zone"`
	SourceID    string  `json:"source_id"`
	SourceKind  string  `json:"source_kind"`
	DepthMM     float64 `json:"depth_mm"`
	Temperature float64 `json:"temperature_c"`
	Humidity    float64 `json:"humidity"`
	Dewpoint    float64 `json:"dewpoint_c"`
	Online      bool    `json:"online"`
}

func (r *Runtime) StartSession(request StartSessionRequest) (model.Session, error) {
	value, err := r.Sessions.Start(request.RinkID, request.Owner, request.Mode)
	if err != nil {
		return model.Session{}, err
	}
	r.Brine.EnsureCircuit(value.RinkID, value.ID)
	return value, nil
}

func (r *Runtime) StartCooling(ctx context.Context, rinkID, sessionID string) error {
	current, ok := r.Sessions.Current(rinkID)
	if !ok || current.ID != sessionID {
		return fmt.Errorf("cooling request has stale session")
	}
	oilReady := make(chan bool, 1)
	oilReady <- true
	unitID := "chiller-" + rinkID
	if !r.Chillers.RunningFor(rinkID, sessionID) {
		if _, err := r.Chillers.Start(ctx, unitID, rinkID, sessionID, oilReady); err != nil {
			return err
		}
	}
	_, err := r.Chillers.Dispatch(rinkID, sessionID, current.Mode.TargetSetpoint())
	return err
}

func (r *Runtime) RecordEnvironment(request EnvironmentRequest) error {
	if _, err := r.Sessions.RequireOwnership(request.RinkID, request.SessionID, currentEpoch(r.Sessions, request.RinkID)); err != nil {
		return err
	}
	thermal, err := r.Sensors.RecordThermal(request.RinkID, request.SessionID, request.RunID, request.Zone, request.SourceID, request.SourceKind, request.DepthMM, request.Temperature, request.Online)
	if err != nil {
		return err
	}
	_ = thermal
	humidityReading, err := r.Sensors.RecordHumidity(request.RinkID, request.SessionID, request.Humidity, request.Dewpoint, request.Online)
	if err != nil {
		return err
	}
	_, err = r.Humidity.Control(humidityReading)
	return err
}

func currentEpoch(coordinator interface {
	Current(string) (model.Session, bool)
}, rinkID string) uint64 {
	value, ok := coordinator.Current(rinkID)
	if !ok {
		return 0
	}
	return value.Epoch
}

func (r *Runtime) EvaluateAndOpen(rinkID, sessionID, runID string) (model.PermitDecision, error) {
	// Rink supervision starts from venue dehumidification evidence and then
	// confirms the open permit and rink session belong to the current session
	// generation. Verify ownership first so a stale session cannot drive the
	// dewpoint window, permit decision, or rink open with expired evidence.
	if _, err := r.Sessions.RequireOwnership(rinkID, sessionID, currentEpoch(r.Sessions, rinkID)); err != nil {
		return model.PermitDecision{}, err
	}
	profile, err := r.Sensors.BuildProfile(rinkID, sessionID, runID)
	if err != nil {
		return model.PermitDecision{}, err
	}
	if _, err := r.Rinks.CommitProfile(profile); err != nil {
		return model.PermitDecision{}, err
	}
	decision, err := r.Permits.Evaluate(rinkID, sessionID, runID, time.Now().UTC())
	if err != nil {
		return model.PermitDecision{}, err
	}
	r.Rinks.ApplyPermit(decision)
	if decision.Allowed {
		_, err = r.Rinks.Open(rinkID, sessionID)
	}
	return decision, err
}

func (r *Runtime) StartDefrost(rinkID, sessionID string, kilowatts float64) (defrost.Task, error) {
	return r.Defrost.Start(rinkID, sessionID, kilowatts)
}
