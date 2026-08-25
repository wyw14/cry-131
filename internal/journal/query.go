package journal

import (
	"sort"
	"time"

	"icearena/internal/model"
)

type EventFilter struct {
	RinkID    string
	SessionID string
	Kinds     map[string]bool
	After     time.Time
	Limit     int
}

func (s *Store) Query(filter EventFilter) ([]model.Event, error) {
	events, err := s.Events()
	if err != nil {
		return nil, err
	}
	result := make([]model.Event, 0)
	for _, event := range events {
		if filter.RinkID != "" && event.RinkID != filter.RinkID {
			continue
		}
		if filter.SessionID != "" && event.SessionID != filter.SessionID {
			continue
		}
		if len(filter.Kinds) > 0 && !filter.Kinds[event.Kind] {
			continue
		}
		if !filter.After.IsZero() && !event.At.After(filter.After) {
			continue
		}
		result = append(result, event)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].At.Equal(result[j].At) {
			return result[i].ID > result[j].ID
		}
		return result[i].At.After(result[j].At)
	})
	if filter.Limit > 0 && len(result) > filter.Limit {
		result = result[:filter.Limit]
	}
	return result, nil
}

func KindSet(values []string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		if value != "" {
			result[value] = true
		}
	}
	return result
}
