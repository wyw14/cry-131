package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"icearena/internal/humidity"
	"icearena/internal/model"
	"icearena/internal/service"
)

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok", "service": "icearena", "time": time.Now().UTC()})
}

func (s *Server) operations(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Operations())
}

func (s *Server) equipment(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Equipment())
}

func (s *Server) interlocks(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Interlocks())
}

func (s *Server) incidents(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"incidents": s.runtime.Alarms.List(false), "summary": s.runtime.Alarms.Summary(), "at": time.Now().UTC()})
}

func (s *Server) startSession(writer http.ResponseWriter, request *http.Request) {
	var input service.StartSessionRequest
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.StartSession(input)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, value)
}

func (s *Server) transitionSession(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		SessionID string            `json:"session_id"`
		Mode      model.SessionMode `json:"mode"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Sessions.Transition(chi.URLParam(request, "rinkID"), input.SessionID, input.Mode)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) startCooling(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RinkID    string `json:"rink_id"`
		SessionID string `json:"session_id"`
	}
	if !decode(writer, request, &input) {
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
	defer cancel()
	if err := s.runtime.StartCooling(ctx, input.RinkID, input.SessionID); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]string{"status": "cooling"})
}

func (s *Server) environment(writer http.ResponseWriter, request *http.Request) {
	var input service.EnvironmentRequest
	if !decode(writer, request, &input) {
		return
	}
	if err := s.runtime.RecordEnvironment(input); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]string{"status": "recorded"})
}

func (s *Server) evaluatePermit(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RinkID    string `json:"rink_id"`
		SessionID string `json:"session_id"`
		RunID     string `json:"run_id"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.EvaluateAndOpen(input.RinkID, input.SessionID, input.RunID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) startResurface(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RinkID      string  `json:"rink_id"`
		SessionID   string  `json:"session_id"`
		WaterLiters float64 `json:"water_liters"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Resurface.Start(request.Context(), input.RinkID, input.SessionID, input.WaterLiters)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, value)
}

func (s *Server) cancelResurface(writer http.ResponseWriter, request *http.Request) {
	value, err := s.runtime.Resurface.Cancel(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) updateResurface(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RouteDone float64 `json:"route_done"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Resurface.UpdateProgress(chi.URLParam(request, "runID"), input.RouteDone)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) completeResurface(writer http.ResponseWriter, request *http.Request) {
	value, err := s.runtime.Resurface.Complete(chi.URLParam(request, "runID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) startDefrost(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		RinkID    string  `json:"rink_id"`
		SessionID string  `json:"session_id"`
		Kilowatts float64 `json:"kilowatts"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.StartDefrost(input.RinkID, input.SessionID, input.Kilowatts)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, value)
}

func (s *Server) completeDefrost(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		SessionID string `json:"session_id"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Defrost.Complete(chi.URLParam(request, "taskID"), input.SessionID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) cancelDefrost(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		SessionID string `json:"session_id"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Defrost.Cancel(chi.URLParam(request, "taskID"), input.SessionID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) beginBrineReverse(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		SessionID string `json:"session_id"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Brine.BeginReversal(chi.URLParam(request, "rinkID"), input.SessionID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, value)
}

func (s *Server) confirmBrineReverse(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Epoch    uint64  `json:"epoch"`
		FlowRate float64 `json:"flow_rate"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Brine.ConfirmZeroFlow(chi.URLParam(request, "circuitID"), input.Epoch, input.FlowRate)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) switchChillerLoop(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		SessionID      string `json:"session_id"`
		LeakingLoop    string `json:"leaking_loop"`
		StandbyLoop    string `json:"standby_loop"`
		PressureStable bool   `json:"pressure_stable"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value, err := s.runtime.Chillers.SwitchLoop(chi.URLParam(request, "unitID"), input.SessionID, input.LeakingLoop, input.StandbyLoop, input.PressureStable)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) updateHumidityPolicy(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		MaximumDewpointC float64 `json:"maximum_dewpoint_c"`
		MinimumDwellSec  int64   `json:"minimum_dwell_seconds"`
		MaximumGapSec    int64   `json:"maximum_gap_seconds"`
	}
	if !decode(writer, request, &input) {
		return
	}
	policy := humidity.Policy{MaximumDewpointC: input.MaximumDewpointC, MinimumDwell: time.Duration(input.MinimumDwellSec) * time.Second, MaximumGap: time.Duration(input.MaximumGapSec) * time.Second}
	if err := s.runtime.Humidity.UpdatePolicy(policy); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, s.runtime.Humidity.Policy())
}

func (s *Server) closeRink(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		SessionID string `json:"session_id"`
		Reason    string `json:"reason"`
	}
	if !decode(writer, request, &input) {
		return
	}
	value := s.runtime.Rinks.Close(chi.URLParam(request, "rinkID"), input.SessionID, input.Reason)
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) clearIncident(writer http.ResponseWriter, request *http.Request) {
	value, err := s.runtime.Alarms.Clear(chi.URLParam(request, "incidentID"))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}
