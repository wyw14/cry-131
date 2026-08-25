package alarm

import "fmt"

type EquipmentFailure struct {
	RinkID   string
	System   string
	Code     string
	Message  string
	Critical bool
}

func (m *Manager) RecordEquipmentFailure(failure EquipmentFailure) error {
	severity := "warning"
	if failure.Critical {
		severity = "critical"
	}
	message := fmt.Sprintf("%s %s: %s", failure.System, failure.Code, failure.Message)
	_, err := m.Open(failure.RinkID, severity, message)
	return err
}

func (m *Manager) HasCritical(rinkID string) bool {
	for _, incident := range m.List(true) {
		if incident.RinkID == rinkID && incident.Severity == "critical" {
			return true
		}
	}
	return false
}

func (m *Manager) Summary() map[string]int {
	result := map[string]int{"critical": 0, "warning": 0, "info": 0}
	for _, incident := range m.List(true) {
		result[incident.Severity]++
	}
	return result
}
