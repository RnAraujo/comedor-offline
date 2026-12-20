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
	FindByID(context.Context, int64) (entities.Student, error)
	List(context.Context) ([]entities.Student, error)
	ListPage(context.Context, int, int) ([]entities.Student, int, error)
	SearchPage(context.Context, string, int, int) ([]entities.Student, int, error)
	Create(context.Context, entities.Student) (entities.Student, error)
	Update(context.Context, entities.Student) (entities.Student, error)
	Delete(context.Context, int64) error
}

// AccessModalityRepository reads access categories assigned to students.
type AccessModalityRepository interface {
	FindByID(context.Context, int64) (entities.AccessModality, error)
	List(context.Context) ([]entities.AccessModality, error)
	Create(context.Context, entities.AccessModality) (entities.AccessModality, error)
	Update(context.Context, entities.AccessModality) (entities.AccessModality, error)
	Delete(context.Context, int64) error
}

// ServiceScheduleRepository reads configured meal schedules.
type ServiceScheduleRepository interface {
	FindByID(context.Context, int64) (entities.ServiceSchedule, error)
	List(context.Context) ([]entities.ServiceSchedule, error)
	FindByDateAndMeal(context.Context, time.Time, entities.MealType) (entities.ServiceSchedule, error)
	FindByDate(context.Context, time.Time) ([]entities.ServiceSchedule, error)
	Create(context.Context, entities.ServiceSchedule) (entities.ServiceSchedule, error)
	Update(context.Context, entities.ServiceSchedule) (entities.ServiceSchedule, error)
	Delete(context.Context, int64) error
}

// OperatorRepository manages operators assigned to service windows.
type OperatorRepository interface {
	FindByID(context.Context, int64) (entities.Operator, error)
	FindByUsername(context.Context, string) (entities.Operator, error)
	List(context.Context) ([]entities.Operator, error)
	Create(context.Context, entities.Operator) (entities.Operator, error)
	Update(context.Context, entities.Operator) (entities.Operator, error)
	Delete(context.Context, int64) error
}

// ProvisionalCategoryRepository manages temporary attendee categories.
type ProvisionalCategoryRepository interface {
	FindCategoryByID(context.Context, int64) (entities.ProvisionalCategory, error)
	ListCategories(context.Context) ([]entities.ProvisionalCategory, error)
	CreateCategory(context.Context, entities.ProvisionalCategory) (entities.ProvisionalCategory, error)
	UpdateCategory(context.Context, entities.ProvisionalCategory) (entities.ProvisionalCategory, error)
	DeleteCategory(context.Context, int64) error
}

// ProvisionalStudentRepository manages temporary attendee records.
type ProvisionalStudentRepository interface {
	FindProvisionalByID(context.Context, int64) (entities.ProvisionalStudent, error)
	FindProvisionalByIdentifier(context.Context, string, entities.MealType, time.Time) (entities.ProvisionalStudent, error)
	ListProvisional(context.Context) ([]entities.ProvisionalStudent, error)
	CreateProvisional(context.Context, entities.ProvisionalStudent) (entities.ProvisionalStudent, error)
	UpdateProvisional(context.Context, entities.ProvisionalStudent) (entities.ProvisionalStudent, error)
	DeleteProvisional(context.Context, int64) error
}

// MealRegistrationRepository reads and creates meal attendance records.
type MealRegistrationRepository interface {
	FindRegistrationByID(context.Context, int64) (entities.MealRegistration, error)
	FindBeneficiary(context.Context, int64, int64) (entities.MealRegistration, error)
	FindProvisionalAttendance(context.Context, int64, int64) (entities.MealRegistration, error)
	FindProvisionalAttendanceByIdentifier(context.Context, int64, string) (entities.MealRegistration, error)
	ListRegistrationsByDate(context.Context, time.Time) ([]entities.MealRegistration, error)
	Create(context.Context, entities.MealRegistration) (entities.MealRegistration, error)
}

// MealAttemptLogRepository stores every attendance attempt.
type MealAttemptLogRepository interface {
	FindAttemptByID(context.Context, int64) (entities.MealAttemptLog, error)
	ListAttemptsByDate(context.Context, time.Time) ([]entities.MealAttemptLog, error)
	Create(context.Context, entities.MealAttemptLog) (entities.MealAttemptLog, error)
}

// ReportRepository provides daily attendance summaries.
type ReportRepository interface {
	Daily(context.Context, time.Time) (entities.DailyReport, error)
	ByModality(context.Context, time.Time) ([]entities.ModalityReport, error)
	BySchedule(context.Context, time.Time) ([]entities.ScheduleReport, error)
	FreeAttendance(context.Context, time.Time) ([]entities.FreeAttendanceReport, error)
	StudentAttendances(context.Context, time.Time, *entities.MealType) ([]entities.StudentAttendanceReport, error)
	AttendanceDetails(context.Context, time.Time, entities.MealType) ([]entities.AttendanceDetail, error)
}
