package sensor

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"

	"icearena/internal/model"
)

func (c *Coordinator) BuildProfile(rinkID, sessionID, runID string) (model.IceProfile, error) {
	readings := c.state.RunReadings(rinkID, runID)
	filtered := make([]model.ThermalReading, 0, len(readings))
	for _, reading := range readings {
		if reading.SessionID == sessionID && reading.RunID == runID && reading.Available {
			filtered = append(filtered, reading)
		}
	}
	if len(filtered) == 0 {
		return model.IceProfile{}, fmt.Errorf("no current thermal readings")
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Zone == filtered[j].Zone {
			return filtered[i].DepthMM < filtered[j].DepthMM
		}
		return filtered[i].Zone < filtered[j].Zone
	})
	thickness := estimateThickness(filtered)
	return model.IceProfile{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, RunID: runID, ThicknessMM: thickness, Readings: filtered, RecordedAt: time.Now().UTC()}, nil
}

func estimateThickness(readings []model.ThermalReading) float64 {
	maximum := 0.0
	for _, reading := range readings {
		if reading.DepthMM > maximum {
			maximum = reading.DepthMM
		}
	}
	return math.Round(maximum*10) / 10
}

func ThermalGradient(readings []model.ThermalReading) float64 {
	if len(readings) < 2 {
		return 0
	}
	minimum, maximum := readings[0].TempC, readings[0].TempC
	for _, reading := range readings[1:] {
		minimum = math.Min(minimum, reading.TempC)
		maximum = math.Max(maximum, reading.TempC)
	}
	return maximum - minimum
}
