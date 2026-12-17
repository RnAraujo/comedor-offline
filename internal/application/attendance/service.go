package attendance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"edu.unap.comedor/internal/domain/entities"
	"edu.unap.comedor/internal/domain/repository"
)

var (
	// ErrNoActiveSchedule means that no enabled meal schedule covers the current time.
	ErrNoActiveSchedule = errors.New("no active meal schedule")
	// ErrAmbiguousSchedule means multiple meal schedules are open at the same time.
	ErrAmbiguousSchedule = errors.New("multiple active meal schedules")
)

// Service coordinates attendance rules and persistence.
type Service struct {
	students      repository.StudentRepository
	modalities    repository.AccessModalityRepository
	schedules     repository.ServiceScheduleRepository
	registrations repository.MealRegistrationRepository
	attempts      repository.MealAttemptLogRepository
}

// NewService creates the attendance application service.
func NewService(
	students repository.StudentRepository,
	modalities repository.AccessModalityRepository,
	schedules repository.ServiceScheduleRepository,
	registrations repository.MealRegistrationRepository,
	attempts repository.MealAttemptLogRepository,
) *Service {
	return &Service{students: students, modalities: modalities, schedules: schedules, registrations: registrations, attempts: attempts}
}

// CurrentSchedule returns the unique enabled meal schedule open at the given time.
func (s *Service) CurrentSchedule(ctx context.Context, at time.Time) (entities.ServiceSchedule, error) {
	schedules, err := s.schedules.FindByDate(ctx, at)
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("list today's schedules: %w", err)
	}
	var active *entities.ServiceSchedule
	for index := range schedules {
		if !schedules[index].IsOpenAt(at) {
			continue
		}
		if active != nil {
			return entities.ServiceSchedule{}, ErrAmbiguousSchedule
		}
		active = &schedules[index]
	}
	if active == nil {
		return entities.ServiceSchedule{}, ErrNoActiveSchedule
	}
	return *active, nil
}

// Request contains the information shared by beneficiary and free attendance workflows.
type Request struct {
	Identifier string
	Meal       entities.MealType
	At         time.Time
	WindowName string
	OperatorID *int64
}

// FreeRequest contains the information needed to register a non-beneficiary attendee.
type FreeRequest struct {
	Name       string
	Identifier string
	Meal       entities.MealType
	At         time.Time
	WindowName string
	OperatorID *int64
}

// Result describes a completed or rejected attendance attempt.
type Result struct {
	Status       entities.AttemptResult
	Detail       string
	Student      *entities.Student
	Modality     *entities.AccessModality
	Registration *entities.MealRegistration
	Previous     *entities.MealRegistration
}

// RegisterStudent validates eligibility and records a beneficiary attendance.
func (s *Service) RegisterStudent(ctx context.Context, request Request) (Result, error) {
	identifier := strings.TrimSpace(request.Identifier)
	student, err := s.students.FindByIdentifier(ctx, identifier)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return s.reject(ctx, request, nil, entities.AttemptNotFound, "No se encontró al estudiante.")
		}
		return s.fail(ctx, request, nil, fmt.Errorf("find student: %w", err))
	}
	studentResult := &student
	modality, err := s.modalities.FindByID(ctx, student.AccessModalityID)
	if err != nil {
		return s.fail(ctx, request, studentResult, fmt.Errorf("find student access modality: %w", err))
	}
	withModality := func(result Result, err error) (Result, error) {
		result.Modality = &modality
		return result, err
	}
	schedule, result, err := s.loadOpenSchedule(ctx, request, studentResult)
	if err != nil || result != nil {
		if result != nil {
			result.Modality = &modality
		}
		return resultOrError(result, err)
	}
	if !modality.IsActive {
		return withModality(s.reject(ctx, request, studentResult, entities.AttemptNotEligible, "La modalidad de acceso del estudiante está inactiva."))
	}
	if !student.IsBeneficiary || !student.IsEligibleFor(request.Meal) {
		return withModality(s.reject(ctx, request, studentResult, entities.AttemptNotEligible, "El estudiante no es beneficiario elegible para este servicio."))
	}

	previous, err := s.registrations.FindBeneficiary(ctx, schedule.ID, student.ID)
	if err == nil {
		return withModality(s.rejectWithPrevious(ctx, request, studentResult, previous, "El estudiante ya fue atendido en este servicio."))
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return withModality(s.fail(ctx, request, studentResult, fmt.Errorf("check previous attendance: %w", err)))
	}

	studentID := student.ID
	registration, err := s.registrations.Create(ctx, entities.MealRegistration{
		ScheduleID: schedule.ID, StudentID: &studentID, Type: entities.RegistrationBeneficiary,
		WindowName: request.WindowName,
	})
	if errors.Is(err, repository.ErrConflict) {
		previous, lookupErr := s.registrations.FindBeneficiary(ctx, schedule.ID, student.ID)
		if lookupErr == nil {
			return withModality(s.rejectWithPrevious(ctx, request, studentResult, previous, "El estudiante ya fue atendido en este servicio."))
		}
		return withModality(s.fail(ctx, request, studentResult, fmt.Errorf("attendance conflict: %w", err)))
	}
	if err != nil {
		return withModality(s.fail(ctx, request, studentResult, fmt.Errorf("create attendance: %w", err)))
	}
	return withModality(s.accept(ctx, request, studentResult, registration, entities.AttemptBeneficiaryOK, "Atención registrada."))
}

// RegisterFree validates free mode and records an attendee outside the beneficiary list.
func (s *Service) RegisterFree(ctx context.Context, request FreeRequest) (Result, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Identifier = strings.TrimSpace(request.Identifier)
	common := Request{Identifier: request.Identifier, Meal: request.Meal, At: request.At, WindowName: request.WindowName, OperatorID: request.OperatorID}
	if request.Name == "" {
		return s.reject(ctx, common, nil, entities.AttemptError, "El nombre es obligatorio para el registro libre.")
	}

	schedule, result, err := s.loadOpenSchedule(ctx, common, nil)
	if err != nil || result != nil {
		return resultOrError(result, err)
	}
	if !schedule.FreeModeEnabled {
		return s.reject(ctx, common, nil, entities.AttemptNotEligible, "El registro libre no está habilitado para este servicio.")
	}
	registration, err := s.registrations.Create(ctx, entities.MealRegistration{
		ScheduleID: schedule.ID, Type: entities.RegistrationFree, FreeName: request.Name,
		FreeIdentifier: request.Identifier, WindowName: request.WindowName,
	})
	if err != nil {
		return s.fail(ctx, common, nil, fmt.Errorf("create free attendance: %w", err))
	}
	return s.accept(ctx, common, nil, registration, entities.AttemptFreeOK, "Atención libre registrada.")
}

func (s *Service) loadOpenSchedule(ctx context.Context, request Request, student *entities.Student) (entities.ServiceSchedule, *Result, error) {
	schedule, err := s.schedules.FindByDateAndMeal(ctx, request.At, request.Meal)
	if errors.Is(err, repository.ErrNotFound) {
		result, logErr := s.reject(ctx, request, student, entities.AttemptNoSchedule, "No hay un horario configurado para este servicio.")
		return entities.ServiceSchedule{}, &result, logErr
	}
	if err != nil {
		failed, failErr := s.fail(ctx, request, student, fmt.Errorf("find service schedule: %w", err))
		return entities.ServiceSchedule{}, &failed, failErr
	}
	if !schedule.IsEnabled {
		result, logErr := s.reject(ctx, request, student, entities.AttemptNoSchedule, "El servicio no está habilitado.")
		return entities.ServiceSchedule{}, &result, logErr
	}
	if !schedule.IsOpenAt(request.At) {
		result, logErr := s.reject(ctx, request, student, entities.AttemptOutsideWindow, "El servicio está fuera del horario de atención.")
		return entities.ServiceSchedule{}, &result, logErr
	}
	return schedule, nil, nil
}

func (s *Service) accept(ctx context.Context, request Request, student *entities.Student, registration entities.MealRegistration, status entities.AttemptResult, detail string) (Result, error) {
	result := Result{Status: status, Detail: detail, Student: student, Registration: &registration}
	if err := s.logAttempt(ctx, request, student, status, detail, true); err != nil {
		return result, fmt.Errorf("attendance persisted but attempt logging failed: %w", err)
	}
	return result, nil
}

func (s *Service) reject(ctx context.Context, request Request, student *entities.Student, status entities.AttemptResult, detail string) (Result, error) {
	result := Result{Status: status, Detail: detail, Student: student}
	if err := s.logAttempt(ctx, request, student, status, detail, false); err != nil {
		return result, fmt.Errorf("log rejected attendance attempt: %w", err)
	}
	return result, nil
}

func (s *Service) rejectWithPrevious(ctx context.Context, request Request, student *entities.Student, previous entities.MealRegistration, detail string) (Result, error) {
	result, err := s.reject(ctx, request, student, entities.AttemptAlreadyRegistered, detail)
	result.Previous = &previous
	return result, err
}

func (s *Service) fail(ctx context.Context, request Request, student *entities.Student, cause error) (Result, error) {
	logErr := s.logAttempt(ctx, request, student, entities.AttemptError, cause.Error(), false)
	if logErr != nil {
		return Result{Status: entities.AttemptError, Detail: cause.Error(), Student: student}, fmt.Errorf("%w; also failed to log attempt: %v", cause, logErr)
	}
	return Result{Status: entities.AttemptError, Detail: cause.Error(), Student: student}, cause
}

func (s *Service) logAttempt(ctx context.Context, request Request, student *entities.Student, status entities.AttemptResult, detail string, registered bool) error {
	attempt := entities.MealAttemptLog{
		RawIdentifier: request.Identifier, Meal: request.Meal, Result: status, Detail: detail,
		WindowName: request.WindowName, OperatorID: request.OperatorID, Registered: registered,
	}
	if student != nil {
		attempt.StudentID = &student.ID
		attempt.CapturedFirstName = student.FirstName
		attempt.CapturedLastName = student.LastName
		attempt.CapturedDNI = student.DNI
	}
	_, err := s.attempts.Create(ctx, attempt)
	return err
}

func resultOrError(result *Result, err error) (Result, error) {
	if result != nil {
		return *result, err
	}
	return Result{}, err
}
