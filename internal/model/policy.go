package model

import (
	"errors"
	"fmt"
)

func (m SessionMode) Valid() bool {
	switch m {
	case ModeIdle, ModeCooling, ModeReady, ModeOccupied, ModeResurface, ModeRecovering, ModeMaintenance:
		return true
	default:
		return false
	}
}

func (m SessionMode) TargetSetpoint() float64 {
	switch m {
	case ModeOccupied:
		return -10.5
	case ModeCooling:
		return -11.5
	case ModeResurface:
		return -12.0
	case ModeReady:
		return -9.0
	case ModeMaintenance:
		return -4.0
	default:
		return -7.0
	}
}

func ValidateTransition(from, to SessionMode) error {
	if !from.Valid() || !to.Valid() {
		return errors.New("invalid session mode")
	}
	allowed := map[SessionMode]map[SessionMode]bool{
		ModeIdle:        {ModeCooling: true, ModeMaintenance: true, ModeRecovering: true},
		ModeCooling:     {ModeReady: true, ModeMaintenance: true, ModeRecovering: true},
		ModeReady:       {ModeOccupied: true, ModeResurface: true, ModeMaintenance: true},
		ModeOccupied:    {ModeResurface: true, ModeCooling: true, ModeMaintenance: true},
		ModeResurface:   {ModeCooling: true, ModeReady: true, ModeMaintenance: true},
		ModeRecovering:  {ModeCooling: true, ModeReady: true, ModeOccupied: true, ModeMaintenance: true},
		ModeMaintenance: {ModeIdle: true, ModeCooling: true, ModeRecovering: true},
	}
	if !allowed[from][to] {
		return fmt.Errorf("transition %s to %s is not allowed", from, to)
	}
	return nil
}

func NormalizeRinkID(value string) (string, error) {
	switch value {
	case "rink-a", "rink-b", "rink-c":
		return value, nil
	default:
		return "", fmt.Errorf("unknown rink %q", value)
	}
}
