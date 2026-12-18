package reports

import (
	"context"
	"fmt"
	"time"

	"edu.unap.comedor/internal/domain/entities"
	"edu.unap.comedor/internal/domain/repository"
)

// Summary combines all report views for one day.
type Summary struct {
	Daily      entities.DailyReport
	Modalities []entities.ModalityReport
	Schedules  []entities.ScheduleReport
	Free       []entities.FreeAttendanceReport
}

// Service contains attendance reporting use cases.
type Service struct{ reports repository.ReportRepository }

// NewService creates the report application service.
func NewService(reports repository.ReportRepository) *Service {
	return &Service{reports: reports}
}

// DailySummary builds the daily, modality, schedule, and free-attendance reports.
func (s *Service) DailySummary(ctx context.Context, date time.Time) (Summary, error) {
	daily, err := s.reports.Daily(ctx, date)
	if err != nil {
		return Summary{}, fmt.Errorf("load daily report: %w", err)
	}
	modalities, err := s.reports.ByModality(ctx, date)
	if err != nil {
		return Summary{}, fmt.Errorf("load modality report: %w", err)
	}
	schedules, err := s.reports.BySchedule(ctx, date)
	if err != nil {
		return Summary{}, fmt.Errorf("load schedule report: %w", err)
	}
	free, err := s.reports.FreeAttendance(ctx, date)
	if err != nil {
		return Summary{}, fmt.Errorf("load free-attendance report: %w", err)
	}
	return Summary{Daily: daily, Modalities: modalities, Schedules: schedules, Free: free}, nil
}

// StudentAttendances lists served beneficiary students for a date and optional meal.
func (s *Service) StudentAttendances(ctx context.Context, date time.Time, meal *entities.MealType) ([]entities.StudentAttendanceReport, error) {
	items, err := s.reports.StudentAttendances(ctx, date, meal)
	if err != nil {
		return nil, fmt.Errorf("load served students: %w", err)
	}
	return items, nil
}
