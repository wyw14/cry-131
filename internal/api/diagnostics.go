package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (s *Server) diagnostics(writer http.ResponseWriter, request *http.Request) {
	value, err := s.runtime.Diagnose()
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) events(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	limit := 100
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			writeError(writer, http.StatusBadRequest, err)
			return
		}
		limit = parsed
	}
	after := time.Time{}
	if raw := query.Get("after"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeError(writer, http.StatusBadRequest, err)
			return
		}
		after = parsed
	}
	kinds := make([]string, 0)
	for _, value := range strings.Split(query.Get("kinds"), ",") {
		if value = strings.TrimSpace(value); value != "" {
			kinds = append(kinds, value)
		}
	}
	values, err := s.runtime.Events(query.Get("rink_id"), query.Get("session_id"), kinds, after, limit)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"events": values, "count": len(values), "at": time.Now().UTC()})
}
