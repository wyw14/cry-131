package sensor

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"icearena/internal/model"
)

type Coordinator struct {
	state *State
}

func NewCoordinator(state *State) *Coordinator {
	return &Coordinator{state: state}
}

func (c *Coordinator) RecordThermal(rinkID, sessionID, runID, zone, sourceID, kind string, depth, temperature float64, available bool) (model.ThermalReading, error) {
	if rinkID == "" || sessionID == "" || zone == "" || sourceID == "" {
		return model.ThermalReading{}, fmt.Errorf("thermal reading identity is incomplete")
	}
	reading := model.ThermalReading{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, RunID: runID, Zone: zone, SourceID: sourceID, SourceKind: kind, DepthMM: depth, TempC: temperature, At: time.Now().UTC(), Available: available}
	c.state.AddThermal(reading)
	return reading, nil
}

func (c *Coordinator) RecordHumidity(rinkID, sessionID string, relative, dewpoint float64, online bool) (model.HumidityReading, error) {
	if rinkID == "" || sessionID == "" {
		return model.HumidityReading{}, fmt.Errorf("humidity reading identity is incomplete")
	}
	if relative < 0 || relative > 100 {
		return model.HumidityReading{}, fmt.Errorf("relative humidity is outside physical range")
	}
	reading := model.HumidityReading{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, Relative: relative, DewpointC: dewpoint, At: time.Now().UTC(), Online: online}
	c.state.AddHumidity(reading)
	return reading, nil
}

func (c *Coordinator) ZoneAvailability(rinkID, sessionID string, zones []string) map[string]bool {
	result := make(map[string]bool, len(zones))
	for _, zone := range zones {
		result[zone] = false
	}
	for _, reading := range c.state.Thermal(rinkID) {
		if reading.SessionID == sessionID && reading.Available {
			result[reading.Zone] = true
		}
	}
	return result
}
