package service

import (
	"fmt"
	"path/filepath"

	"icearena/internal/alarm"
	"icearena/internal/brine"
	"icearena/internal/chiller"
	"icearena/internal/defrost"
	"icearena/internal/humidity"
	"icearena/internal/journal"
	"icearena/internal/permit"
	"icearena/internal/resurface"
	"icearena/internal/rink"
	"icearena/internal/sensor"
	"icearena/internal/session"
)

type Runtime struct {
	DataDir      string
	Journal      *journal.Store
	Sessions     *session.Coordinator
	Brine        *brine.Coordinator
	Chillers     *chiller.Coordinator
	ChillerState *chiller.State
	Sensors      *sensor.Coordinator
	SensorState  *sensor.State
	Humidity     *humidity.Coordinator
	Permits      *permit.Coordinator
	Rinks        *rink.Coordinator
	Resurface    *resurface.Coordinator
	Defrost      *defrost.Coordinator
	Alarms       *alarm.Manager
}

func NewRuntime(dataDir string) (*Runtime, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("data directory is required")
	}
	store, err := journal.NewStore(filepath.Clean(dataDir))
	if err != nil {
		return nil, err
	}
	sessionControl := session.NewCoordinator(store)
	alarmState := alarm.NewState()
	alarmManager := alarm.NewManager(alarmState, store)
	brineState := brine.NewState()
	brineControl := brine.NewCoordinator(brineState, store)
	chillerState := chiller.NewState(180)
	chillerControl := chiller.NewCoordinator(chillerState, brineControl, alarmManager)
	sensorState := sensor.NewState()
	sensorControl := sensor.NewCoordinator(sensorState)
	humidityState := humidity.NewState(humidity.DefaultPolicy())
	humidityControl := humidity.NewCoordinator(humidityState)
	permitState := permit.NewState(permit.DefaultRequirements())
	permitControl := permit.NewCoordinator(permitState, sensorControl, humidityControl)
	rinkState := rink.NewState()
	rinkControl := rink.NewCoordinator(rinkState, store, permitControl)
	resurfaceState := resurface.NewState()
	resurfaceControl := resurface.NewCoordinator(resurfaceState, brineControl, sensorState, store)
	defrostState := defrost.NewState()
	defrostBroker := defrost.NewCapacityBroker(chillerState)
	defrostControl := defrost.NewCoordinator(defrostState, defrostBroker, brineControl, permitControl, sessionControl, store)
	return &Runtime{DataDir: dataDir, Journal: store, Sessions: sessionControl, Brine: brineControl, Chillers: chillerControl, ChillerState: chillerState, Sensors: sensorControl, SensorState: sensorState, Humidity: humidityControl, Permits: permitControl, Rinks: rinkControl, Resurface: resurfaceControl, Defrost: defrostControl, Alarms: alarmManager}, nil
}
