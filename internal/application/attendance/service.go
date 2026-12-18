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
	categories    repository.ProvisionalCategoryRepository
	provisionals  repository.ProvisionalStudentRepository
}

// NewService creates the attendance application service.
func NewService(
	students repository.StudentRepository,
	modalities repository.AccessModalityRepository,
	schedules repository.ServiceScheduleRepository,
	registrations repository.MealRegistrationRepository,
	attempts repository.MealAttemptLogRepository,
	categories repository.ProvisionalCategoryRepository,
	provisionals repository.ProvisionalStudentRepository,
) *Service {
	return &Service{students: students, modalities: modalities, schedules: schedules, registrations: registrations, attempts: attempts, categories: categories, provisionals: provisionals}
}

// ProvisionalSchedules returns enabled meal types for a date, ignoring their clock times.
func (s *Service) ProvisionalSchedules(ctx context.Context, date time.Time) ([]entities.ServiceSchedule, error) {
	schedules, err := s.schedules.FindByDate(ctx, date)
	if err != nil {
		return nil, fmt.Errorf("list provisional attendance schedules: %w", err)
	}
	available := make([]entities.ServiceSchedule, 0, len(schedules))
	for _, schedule := range schedules {
		if schedule.IsEnabled {
			available = append(available, schedule)
		}
	}
	return available, nil
}

// FindProvisional resolves a non-beneficiary for a service date; event categories are stored on attendance.
func (s *Service) FindProvisional(ctx context.Context, identifier string, meal entities.MealType, date time.Time) (entities.ProvisionalStudent, error) {
	return s.provisionals.FindProvisionalByIdentifier(ctx, strings.TrimSpace(identifier), meal, date)
}

// RegisterProvisional records an eligible provisional attendee without checking schedule clock time.
func (s *Service) RegisterProvisional(ctx context.Context, request ProvisionalRequest) (Result, error) {
	request.Identifier = strings.TrimSpace(request.Identifier)
	common := Request{Identifier: request.Identifier, Meal: request.Meal, At: request.At, WindowName: request.WindowName, OperatorID: request.OperatorID}
	if request.CategoryID <= 0 || request.Identifier == "" {
		return s.reject(ctx, common, nil, entities.AttemptError, "Seleccione categoría e ingrese DNI o código del comensal provisional.")
	}
	category, err := s.categories.FindCategoryByID(ctx, request.CategoryID)
	if err != nil {
		return s.fail(ctx, common, nil, fmt.Errorf("find provisional event category: %w", err))
	}
	if !category.IsActive {
		return s.reject(ctx, common, nil, entities.AttemptNotEligible, "La categoría provisional seleccionada está inactiva.")
	}
	provisional, err := s.FindProvisional(ctx, request.Identifier, request.Meal, request.At)
	if errors.Is(err, repository.ErrNotFound) {
		return s.reject(ctx, common, nil, entities.AttemptNotFound, "No se encontró el comensal provisional para esta fecha y servicio.")
	}
	if err != nil {
		return s.fail(ctx, common, nil, fmt.Errorf("find provisional attendee: %w", err))
	}
	schedule, err := s.schedules.FindByDateAndMeal(ctx, request.At, request.Meal)
	if errors.Is(err, repository.ErrNotFound) {
		return s.reject(ctx, common, nil, entities.AttemptNoSchedule, "No hay programación para este servicio en la fecha actual.")
	}
	if err != nil {
		return s.fail(ctx, common, nil, fmt.Errorf("find provisional service schedule: %w", err))
	}
	if !schedule.IsEnabled {
		return s.reject(ctx, common, nil, entities.AttemptNoSchedule, "El servicio seleccionado no está habilitado para la fecha actual.")
	}
	canonicalIdentifier := strings.TrimSpace(provisional.DNI)
	if canonicalIdentifier == "" {
		canonicalIdentifier = strings.TrimSpace(provisional.StudentCode)
	}
	previous, err := s.registrations.FindProvisionalAttendance(ctx, schedule.ID, provisional.ID)
	if errors.Is(err, repository.ErrNotFound) {
		previous, err = s.registrations.FindProvisionalAttendanceByIdentifier(ctx, schedule.ID, strings.ToUpper(request.Identifier))
	}
	if errors.Is(err, repository.ErrNotFound) {
		previous, err = s.registrations.FindProvisionalAttendanceByIdentifier(ctx, schedule.ID, strings.ToUpper(canonicalIdentifier))
	}
	if err == nil {
		result, logErr := s.reject(ctx, common, nil, entities.AttemptAlreadyRegistered, "El comensal ya fue atendido en este servicio.")
		result.Previous = &previous
		return result, logErr
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return s.fail(ctx, common, nil, fmt.Errorf("check previous provisional attendance: %w", err))
	}
	provisionalID := provisional.ID
	categoryID := request.CategoryID
	name := strings.TrimSpace(provisional.FirstName + " " + provisional.LastName)
	if name == "" {
		name = request.Identifier
	}
	registration, err := s.registrations.Create(ctx, entities.MealRegistration{
		ScheduleID: schedule.ID, ProvisionalStudentID: &provisionalID, ProvisionalCategoryID: &categoryID, Type: entities.RegistrationFree,
		FreeName: name, FreeIdentifier: strings.ToUpper(canonicalIdentifier), WindowName: request.WindowName,
	})
	if errors.Is(err, repository.ErrConflict) {
		previous, lookupErr := s.registrations.FindProvisionalAttendance(ctx, schedule.ID, provisional.ID)
		if errors.Is(lookupErr, repository.ErrNotFound) {
			previous, lookupErr = s.registrations.FindProvisionalAttendanceByIdentifier(ctx, schedule.ID, strings.ToUpper(request.Identifier))
		}
		if errors.Is(lookupErr, repository.ErrNotFound) {
			previous, lookupErr = s.registrations.FindProvisionalAttendanceByIdentifier(ctx, schedule.ID, strings.ToUpper(canonicalIdentifier))
		}
		if lookupErr == nil {
			result, logErr := s.reject(ctx, common, nil, entities.AttemptAlreadyRegistered, "El comensal ya fue atendido en este servicio.")
			result.Previous = &previous
			return result, logErr
		}
		return s.reject(ctx, common, nil, entities.AttemptAlreadyRegistered, "El comensal ya fue atendido en este servicio.")
	}
	if err != nil {
		return s.fail(ctx, common, nil, fmt.Errorf("create provisional attendance: %w", err))
	}
	result, err := s.accept(ctx, common, nil, registration, entities.AttemptFreeOK, "Atención del comensal provisional registrada.")
	result.Provisional = &provisional
	result.ProvisionalCategory = category.Name
	return result, err
}

// ProvisionalRequest identifies an attendee and the configured meal type for a calendar date.
type ProvisionalRequest struct {
	CategoryID int64
	Identifier string
	Meal       entities.MealType
	At         time.Time
	WindowName string
	OperatorID *int64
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

// FreeRequest identifies an official student who is not eligible for the selected meal.
type FreeRequest struct {
	Identifier string
	Meal       entities.MealType
	At         time.Time
	WindowName string
	OperatorID *int64
}

// Result describes a completed or rejected attendance attempt.
type Result struct {
	Status              entities.AttemptResult
	Detail              string
	Student             *entities.Student
	Modality            *entities.AccessModality
	Registration        *entities.MealRegistration
	Previous            *entities.MealRegistration
	Provisional         *entities.ProvisionalStudent
	ProvisionalCategory string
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

// RegisterFree records an official student who is not eligible for the selected meal.
func (s *Service) RegisterFree(ctx context.Context, request FreeRequest) (Result, error) {
	request.Identifier = strings.TrimSpace(request.Identifier)
	common := Request{Identifier: request.Identifier, Meal: request.Meal, At: request.At, WindowName: request.WindowName, OperatorID: request.OperatorID}
	if request.Identifier == "" {
		return s.reject(ctx, common, nil, entities.AttemptError, "Ingrese el DNI o código del estudiante.")
	}
	student, err := s.students.FindByIdentifier(ctx, request.Identifier)
	if errors.Is(err, repository.ErrNotFound) {
		return s.reject(ctx, common, nil, entities.AttemptNotFound, "El estudiante no figura en el padrón oficial.")
	}
	if err != nil {
		return s.fail(ctx, common, nil, fmt.Errorf("find free-attendance student: %w", err))
	}
	studentResult := &student
	schedule, result, err := s.loadOpenSchedule(ctx, common, studentResult)
	if err != nil || result != nil {
		return resultOrError(result, err)
	}
	if !schedule.FreeModeEnabled {
		return s.reject(ctx, common, studentResult, entities.AttemptNotEligible, "La atención libre no está habilitada para este servicio.")
	}
	if student.IsBeneficiary && student.IsEligibleFor(request.Meal) {
		return s.reject(ctx, common, studentResult, entities.AttemptNotEligible, "El estudiante está habilitado; use el registro de beneficiario.")
	}
	modality, err := s.modalities.FindByID(ctx, student.AccessModalityID)
	if err != nil {
		return s.fail(ctx, common, studentResult, fmt.Errorf("find student access modality: %w", err))
	}
	previous, err := s.registrations.FindBeneficiary(ctx, schedule.ID, student.ID)
	if err == nil {
		return s.rejectWithPrevious(ctx, common, studentResult, previous, "El estudiante ya fue atendido en este servicio.")
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return s.fail(ctx, common, studentResult, fmt.Errorf("check previous free attendance: %w", err))
	}
	studentID := student.ID
	name := strings.TrimSpace(student.FirstName + " " + student.LastName)
	registration, err := s.registrations.Create(ctx, entities.MealRegistration{
		ScheduleID: schedule.ID, StudentID: &studentID, Type: entities.RegistrationFree, FreeName: name,
		FreeIdentifier: request.Identifier, WindowName: request.WindowName,
	})
	if errors.Is(err, repository.ErrConflict) {
		previous, lookupErr := s.registrations.FindBeneficiary(ctx, schedule.ID, student.ID)
		if lookupErr == nil {
			return s.rejectWithPrevious(ctx, common, studentResult, previous, "El estudiante ya fue atendido en este servicio.")
		}
		return s.fail(ctx, common, studentResult, fmt.Errorf("free attendance conflict: %w", err))
	}
	if err != nil {
		return s.fail(ctx, common, studentResult, fmt.Errorf("create free attendance: %w", err))
	}
	accepted, err := s.accept(ctx, common, studentResult, registration, entities.AttemptFreeOK, "Atención libre registrada para estudiante no habilitado.")
	accepted.Modality = &modality
	return accepted, err
}

// FindStudent resolves an official student by DNI or university code.
func (s *Service) FindStudent(ctx context.Context, identifier string) (entities.Student, error) {
	return s.students.FindByIdentifier(ctx, strings.TrimSpace(identifier))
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
