package entities

import "time"

// ServiceSchedule defines when a meal service is available.
type ServiceSchedule struct {
	ID              int64
	ServiceDate     time.Time
	Meal            MealType
	StartTime       time.Time
	EndTime         time.Time
	IsEnabled       bool
	FreeModeEnabled bool
}

// IsOpenAt reports whether the schedule is enabled and the time falls within
// its inclusive start and exclusive end boundaries.
func (s ServiceSchedule) IsOpenAt(at time.Time) bool {
	if !s.IsEnabled {
		return false
	}
	if s.ServiceDate.Format("2006-01-02") != at.Format("2006-01-02") {
		return false
	}
	start := time.Date(s.ServiceDate.Year(), s.ServiceDate.Month(), s.ServiceDate.Day(), s.StartTime.Hour(), s.StartTime.Minute(), s.StartTime.Second(), 0, at.Location())
	end := time.Date(s.ServiceDate.Year(), s.ServiceDate.Month(), s.ServiceDate.Day(), s.EndTime.Hour(), s.EndTime.Minute(), s.EndTime.Second(), 0, at.Location())
	return !at.Before(start) && at.Before(end)
}
