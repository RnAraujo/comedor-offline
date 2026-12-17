package repository

import (
	"context"
	"errors"
	"time"

	"edu.unap.comedor/internal/domain/entities"
)

var (
	// ErrNotFound indicates that a requested domain record does not exist.
	ErrNotFound = errors.New("repository record not found")
	// ErrConflict indicates that a write violates a uniqueness rule.
	ErrConflict = errors.New("repository record conflict")
)

// StudentRepository reads registered students.
type StudentRepository interface {
	FindByIdentifier(context.Context, string) (entities.Student, error)
}

// AccessModalityRepository reads access categories assigned to students.
type AccessModalityRepository interface {
	FindByID(context.Context, int64) (entities.AccessModality, error)
}

// ServiceScheduleRepository reads configured meal schedules.
type ServiceScheduleRepository interface {
	FindByDateAndMeal(context.Context, time.Time, entities.MealType) (entities.ServiceSchedule, error)
	FindByDate(context.Context, time.Time) ([]entities.ServiceSchedule, error)
}

// MealRegistrationRepository reads and creates meal attendance records.
type MealRegistrationRepository interface {
	FindBeneficiary(context.Context, int64, int64) (entities.MealRegistration, error)
	Create(context.Context, entities.MealRegistration) (entities.MealRegistration, error)
}

// MealAttemptLogRepository stores every attendance attempt.
type MealAttemptLogRepository interface {
	Create(context.Context, entities.MealAttemptLog) (entities.MealAttemptLog, error)
}

// ReportRepository provides daily attendance summaries.
type ReportRepository interface {
	Daily(context.Context, time.Time) (entities.DailyReport, error)
	ByModality(context.Context, time.Time) ([]entities.ModalityReport, error)
	BySchedule(context.Context, time.Time) ([]entities.ScheduleReport, error)
	FreeAttendance(context.Context, time.Time) ([]entities.FreeAttendanceReport, error)
}
