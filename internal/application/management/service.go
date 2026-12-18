package management

import (
	"context"
	"fmt"
	"strings"
	"time"

	"edu.unap.comedor/internal/domain/entities"
	"edu.unap.comedor/internal/domain/repository"
)

// Service exposes management use cases for editable catalog and attendee records.
type Service struct {
	students      repository.StudentRepository
	modalities    repository.AccessModalityRepository
	schedules     repository.ServiceScheduleRepository
	operators     repository.OperatorRepository
	categories    repository.ProvisionalCategoryRepository
	provisionals  repository.ProvisionalStudentRepository
	registrations repository.MealRegistrationRepository
	attempts      repository.MealAttemptLogRepository
}

// NewService creates the management application service.
func NewService(
	students repository.StudentRepository,
	modalities repository.AccessModalityRepository,
	schedules repository.ServiceScheduleRepository,
	operators repository.OperatorRepository,
	categories repository.ProvisionalCategoryRepository,
	provisionals repository.ProvisionalStudentRepository,
	registrations repository.MealRegistrationRepository,
	attempts repository.MealAttemptLogRepository,
) *Service {
	return &Service{
		students: students, modalities: modalities, schedules: schedules, operators: operators,
		categories: categories, provisionals: provisionals, registrations: registrations, attempts: attempts,
	}
}

// Students

func (s *Service) ListStudents(ctx context.Context) ([]entities.Student, error) {
	return s.students.List(ctx)
}

func (s *Service) GetStudent(ctx context.Context, id int64) (entities.Student, error) {
	return s.students.FindByID(ctx, id)
}

func (s *Service) CreateStudent(ctx context.Context, item entities.Student) (entities.Student, error) {
	if err := validateStudent(item); err != nil {
		return entities.Student{}, err
	}
	return s.students.Create(ctx, item)
}

func (s *Service) UpdateStudent(ctx context.Context, item entities.Student) (entities.Student, error) {
	if item.ID <= 0 {
		return entities.Student{}, errorsForID("student")
	}
	if err := validateStudent(item); err != nil {
		return entities.Student{}, err
	}
	return s.students.Update(ctx, item)
}

func (s *Service) DeleteStudent(ctx context.Context, id int64) error {
	if id <= 0 {
		return errorsForID("student")
	}
	return s.students.Delete(ctx, id)
}

// Access modalities

func (s *Service) ListModalities(ctx context.Context) ([]entities.AccessModality, error) {
	return s.modalities.List(ctx)
}

func (s *Service) GetModality(ctx context.Context, id int64) (entities.AccessModality, error) {
	return s.modalities.FindByID(ctx, id)
}

func (s *Service) CreateModality(ctx context.Context, item entities.AccessModality) (entities.AccessModality, error) {
	if err := validateModality(item); err != nil {
		return entities.AccessModality{}, err
	}
	return s.modalities.Create(ctx, item)
}

func (s *Service) UpdateModality(ctx context.Context, item entities.AccessModality) (entities.AccessModality, error) {
	if item.ID <= 0 {
		return entities.AccessModality{}, errorsForID("access modality")
	}
	if err := validateModality(item); err != nil {
		return entities.AccessModality{}, err
	}
	return s.modalities.Update(ctx, item)
}

func (s *Service) DeleteModality(ctx context.Context, id int64) error {
	if id <= 0 {
		return errorsForID("access modality")
	}
	return s.modalities.Delete(ctx, id)
}

// Service schedules

func (s *Service) ListSchedules(ctx context.Context) ([]entities.ServiceSchedule, error) {
	return s.schedules.List(ctx)
}

func (s *Service) GetSchedule(ctx context.Context, id int64) (entities.ServiceSchedule, error) {
	return s.schedules.FindByID(ctx, id)
}

func (s *Service) CreateSchedule(ctx context.Context, item entities.ServiceSchedule) (entities.ServiceSchedule, error) {
	if err := validateSchedule(item); err != nil {
		return entities.ServiceSchedule{}, err
	}
	return s.schedules.Create(ctx, item)
}

func (s *Service) UpdateSchedule(ctx context.Context, item entities.ServiceSchedule) (entities.ServiceSchedule, error) {
	if item.ID <= 0 {
		return entities.ServiceSchedule{}, errorsForID("service schedule")
	}
	if err := validateSchedule(item); err != nil {
		return entities.ServiceSchedule{}, err
	}
	return s.schedules.Update(ctx, item)
}

func (s *Service) DeleteSchedule(ctx context.Context, id int64) error {
	if id <= 0 {
		return errorsForID("service schedule")
	}
	return s.schedules.Delete(ctx, id)
}

// Operators

func (s *Service) ListOperators(ctx context.Context) ([]entities.Operator, error) {
	return s.operators.List(ctx)
}

func (s *Service) GetOperator(ctx context.Context, id int64) (entities.Operator, error) {
	return s.operators.FindByID(ctx, id)
}

func (s *Service) CreateOperator(ctx context.Context, item entities.Operator) (entities.Operator, error) {
	if err := validateOperator(item); err != nil {
		return entities.Operator{}, err
	}
	return s.operators.Create(ctx, item)
}

func (s *Service) UpdateOperator(ctx context.Context, item entities.Operator) (entities.Operator, error) {
	if item.ID <= 0 {
		return entities.Operator{}, errorsForID("operator")
	}
	if err := validateOperator(item); err != nil {
		return entities.Operator{}, err
	}
	return s.operators.Update(ctx, item)
}

func (s *Service) DeleteOperator(ctx context.Context, id int64) error {
	if id <= 0 {
		return errorsForID("operator")
	}
	return s.operators.Delete(ctx, id)
}

// Provisional categories

func (s *Service) ListCategories(ctx context.Context) ([]entities.ProvisionalCategory, error) {
	return s.categories.ListCategories(ctx)
}

func (s *Service) GetCategory(ctx context.Context, id int64) (entities.ProvisionalCategory, error) {
	return s.categories.FindCategoryByID(ctx, id)
}

func (s *Service) CreateCategory(ctx context.Context, item entities.ProvisionalCategory) (entities.ProvisionalCategory, error) {
	if err := validateCategory(item); err != nil {
		return entities.ProvisionalCategory{}, err
	}
	return s.categories.CreateCategory(ctx, item)
}

func (s *Service) UpdateCategory(ctx context.Context, item entities.ProvisionalCategory) (entities.ProvisionalCategory, error) {
	if item.ID <= 0 {
		return entities.ProvisionalCategory{}, errorsForID("provisional category")
	}
	if err := validateCategory(item); err != nil {
		return entities.ProvisionalCategory{}, err
	}
	return s.categories.UpdateCategory(ctx, item)
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) error {
	if id <= 0 {
		return errorsForID("provisional category")
	}
	return s.categories.DeleteCategory(ctx, id)
}

// Provisional students

func (s *Service) ListProvisionalStudents(ctx context.Context) ([]entities.ProvisionalStudent, error) {
	return s.provisionals.ListProvisional(ctx)
}

func (s *Service) GetProvisionalStudent(ctx context.Context, id int64) (entities.ProvisionalStudent, error) {
	return s.provisionals.FindProvisionalByID(ctx, id)
}

func (s *Service) CreateProvisionalStudent(ctx context.Context, item entities.ProvisionalStudent) (entities.ProvisionalStudent, error) {
	if err := validateProvisionalStudent(item); err != nil {
		return entities.ProvisionalStudent{}, err
	}
	return s.provisionals.CreateProvisional(ctx, item)
}

func (s *Service) UpdateProvisionalStudent(ctx context.Context, item entities.ProvisionalStudent) (entities.ProvisionalStudent, error) {
	if item.ID <= 0 {
		return entities.ProvisionalStudent{}, errorsForID("provisional student")
	}
	if err := validateProvisionalStudent(item); err != nil {
		return entities.ProvisionalStudent{}, err
	}
	return s.provisionals.UpdateProvisional(ctx, item)
}

func (s *Service) DeleteProvisionalStudent(ctx context.Context, id int64) error {
	if id <= 0 {
		return errorsForID("provisional student")
	}
	return s.provisionals.DeleteProvisional(ctx, id)
}

// Operational history is intentionally append-only and only exposes read/create methods.

func (s *Service) GetRegistration(ctx context.Context, id int64) (entities.MealRegistration, error) {
	return s.registrations.FindRegistrationByID(ctx, id)
}

func (s *Service) ListRegistrations(ctx context.Context, date time.Time) ([]entities.MealRegistration, error) {
	return s.registrations.ListRegistrationsByDate(ctx, date)
}

func (s *Service) RecordRegistration(ctx context.Context, item entities.MealRegistration) (entities.MealRegistration, error) {
	return s.registrations.Create(ctx, item)
}

func (s *Service) GetAttempt(ctx context.Context, id int64) (entities.MealAttemptLog, error) {
	return s.attempts.FindAttemptByID(ctx, id)
}

func (s *Service) ListAttempts(ctx context.Context, date time.Time) ([]entities.MealAttemptLog, error) {
	return s.attempts.ListAttemptsByDate(ctx, date)
}

func (s *Service) RecordAttempt(ctx context.Context, item entities.MealAttemptLog) (entities.MealAttemptLog, error) {
	return s.attempts.Create(ctx, item)
}

func validateStudent(item entities.Student) error {
	if strings.TrimSpace(item.Code) == "" ||
		strings.TrimSpace(item.FirstName) == "" || strings.TrimSpace(item.LastName) == "" || item.AccessModalityID <= 0 {
		return fmt.Errorf("student requires code, first name, last name, and access modality")
	}
	if !validDNI(item.DNI) {
		return fmt.Errorf("student DNI must contain exactly eight digits")
	}
	return nil
}

func validateModality(item entities.AccessModality) error {
	if strings.TrimSpace(item.Alias) == "" || strings.TrimSpace(item.Name) == "" {
		return fmt.Errorf("access modality requires alias and name")
	}
	return nil
}

func validateSchedule(item entities.ServiceSchedule) error {
	if item.ServiceDate.IsZero() {
		return fmt.Errorf("service schedule requires a service date")
	}
	if item.Meal != entities.MealBreakfast && item.Meal != entities.MealLunch && item.Meal != entities.MealDinner {
		return fmt.Errorf("service schedule meal must be breakfast, lunch, or dinner")
	}
	if item.EndTime.IsZero() || item.StartTime.IsZero() || !clockAfter(item.EndTime, item.StartTime) {
		return fmt.Errorf("service schedule end time must be later than start time")
	}
	return nil
}

func validateOperator(item entities.Operator) error {
	if strings.TrimSpace(item.Name) == "" || strings.TrimSpace(item.WindowName) == "" {
		return fmt.Errorf("operator requires name and window")
	}
	if strings.TrimSpace(item.Username) == "" {
		return fmt.Errorf("operator requires an access username")
	}
	if item.Role != entities.RoleAdmin && item.Role != entities.RoleRegistrar {
		return fmt.Errorf("operator role must be administrador or registrador")
	}
	return nil
}

func validateCategory(item entities.ProvisionalCategory) error {
	if strings.TrimSpace(item.Code) == "" || strings.TrimSpace(item.Name) == "" {
		return fmt.Errorf("provisional category requires code and name")
	}
	return nil
}

func validateProvisionalStudent(item entities.ProvisionalStudent) error {
	if strings.TrimSpace(item.DNI) == "" && strings.TrimSpace(item.StudentCode) == "" {
		return fmt.Errorf("provisional student requires a DNI or student code")
	}
	if strings.TrimSpace(item.DNI) != "" && !validDNI(item.DNI) {
		return fmt.Errorf("provisional student DNI must contain exactly eight digits")
	}
	if item.CategoryID <= 0 {
		return fmt.Errorf("provisional student requires a category")
	}
	if (item.Meal == nil) != (item.RegistrationDate == nil) {
		return fmt.Errorf("provisional student's meal and registration date must be set together")
	}
	if item.Meal != nil && *item.Meal != entities.MealBreakfast && *item.Meal != entities.MealLunch && *item.Meal != entities.MealDinner {
		return fmt.Errorf("provisional student's meal must be breakfast, lunch, or dinner")
	}
	if len(item.Notes) > 1000 {
		return fmt.Errorf("provisional student notes cannot exceed 1000 characters")
	}
	return nil
}

func validDNI(value string) bool {
	if len(value) != 8 {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func clockAfter(left, right time.Time) bool {
	leftSeconds := left.Hour()*3600 + left.Minute()*60 + left.Second()
	rightSeconds := right.Hour()*3600 + right.Minute()*60 + right.Second()
	return leftSeconds > rightSeconds
}

func errorsForID(entity string) error { return fmt.Errorf("%s identifier must be positive", entity) }
