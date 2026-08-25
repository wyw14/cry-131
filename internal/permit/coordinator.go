package permit

import (
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"icearena/internal/humidity"
	"icearena/internal/model"
	"icearena/internal/sensor"
)

type Coordinator struct {
	state    *State
	sensors  *sensor.Coordinator
	humidity *humidity.Coordinator
}

func NewCoordinator(state *State, sensors *sensor.Coordinator, humidityControl *humidity.Coordinator) *Coordinator {
	return &Coordinator{state: state, sensors: sensors, humidity: humidityControl}
}

func (c *Coordinator) Evaluate(rinkID, sessionID, runID string, at time.Time) (model.PermitDecision, error) {
	profile, err := c.sensors.BuildProfile(rinkID, sessionID, runID)
	if err != nil {
		return c.deny(rinkID, sessionID, []string{err.Error()}), nil
	}
	reasons := make([]string, 0)
	if profile.ThicknessMM < c.state.requirements.MinimumThicknessMM {
		reasons = append(reasons, fmt.Sprintf("ice thickness %.1f is below minimum", profile.ThicknessMM))
	}
	if gradient := sensor.ThermalGradient(profile.Readings); gradient > c.state.requirements.MaximumGradientC {
		reasons = append(reasons, fmt.Sprintf("thermal gradient %.1f is too high", gradient))
	}
	zones := c.sensors.ZoneAvailability(rinkID, sessionID, c.state.requirements.Zones)
	for _, zone := range c.state.requirements.Zones {
		if !zones[zone] {
			reasons = append(reasons, "thermal evidence unavailable for "+zone)
		}
	}
	sources := independentSources(profile.Readings)
	if len(sources) < c.state.requirements.MinimumIndependentSources {
		reasons = append(reasons, "insufficient independent thermal sources")
	}
	if status := c.humidity.Status(rinkID, sessionID, at); !status.PermitStable {
		reasons = append(reasons, "dewpoint dwell is not stable")
	}
	decision := model.PermitDecision{ID: uuid.NewString(), RinkID: rinkID, SessionID: sessionID, Allowed: len(reasons) == 0, Reasons: reasons, Sources: sources, DecidedAt: at}
	c.state.Put(decision)
	return decision, nil
}

func independentSources(readings []model.ThermalReading) []string {
	unique := map[string]bool{}
	for _, reading := range readings {
		if reading.Available {
			unique[reading.SourceID] = true
		}
	}
	result := make([]string, 0, len(unique))
	for source := range unique {
		result = append(result, source)
	}
	sort.Strings(result)
	return result
}
