package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"edu.unap.comedor/internal/domain/entities"
	domainrepo "edu.unap.comedor/internal/domain/repository"
)

var (
	_ domainrepo.StudentRepository          = (*StudentRepository)(nil)
	_ domainrepo.AccessModalityRepository   = (*AccessModalityRepository)(nil)
	_ domainrepo.ServiceScheduleRepository  = (*ServiceScheduleRepository)(nil)
	_ domainrepo.MealRegistrationRepository = (*MealRegistrationRepository)(nil)
	_ domainrepo.MealAttemptLogRepository   = (*MealAttemptLogRepository)(nil)
)

// StudentRepository is the SQLite implementation of the student repository.
type StudentRepository struct{ db *sql.DB }

// NewStudentRepository creates a SQLite-backed student repository.
func NewStudentRepository(db *sql.DB) *StudentRepository { return &StudentRepository{db: db} }

// FindByIdentifier searches first by DNI and then by university code.
func (r *StudentRepository) FindByIdentifier(ctx context.Context, identifier string) (entities.Student, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return entities.Student{}, domainrepo.ErrNotFound
	}
	student, err := scanStudent(r.db.QueryRowContext(ctx, studentSelect+` WHERE dni = ?`, identifier))
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		return student, mapNotFound(err)
	}
	student, err = scanStudent(r.db.QueryRowContext(ctx, studentSelect+` WHERE student_code = ?`, identifier))
	return student, mapNotFound(err)
}

// AccessModalityRepository is the SQLite implementation of the modality repository.
type AccessModalityRepository struct{ db *sql.DB }

// NewAccessModalityRepository creates a SQLite-backed modality repository.
func NewAccessModalityRepository(db *sql.DB) *AccessModalityRepository {
	return &AccessModalityRepository{db: db}
}

// FindByID returns an access category by its database identifier.
func (r *AccessModalityRepository) FindByID(ctx context.Context, id int64) (entities.AccessModality, error) {
	var modality entities.AccessModality
	var createdAt, updatedAt string
	err := r.db.QueryRowContext(ctx, `SELECT id, alias, name, description, is_active, created_at, updated_at
FROM access_modalities WHERE id = ?`, id).Scan(
		&modality.ID, &modality.Alias, &modality.Name, &modality.Description,
		&modality.IsActive, &createdAt, &updatedAt,
	)
	if err != nil {
		return entities.AccessModality{}, mapNotFound(err)
	}
	modality.CreatedAt, err = parseSQLiteTime(createdAt)
	if err != nil {
		return entities.AccessModality{}, fmt.Errorf("parse modality created_at: %w", err)
	}
	modality.UpdatedAt, err = parseSQLiteTime(updatedAt)
	if err != nil {
		return entities.AccessModality{}, fmt.Errorf("parse modality updated_at: %w", err)
	}
	return modality, nil
}

const studentSelect = `SELECT id, student_uid, student_code, dni, first_name, last_name,
professional_school, academic_program, faculty, access_modality_id, is_beneficiary,
eligible_breakfast, eligible_lunch, eligible_dinner, annotations, created_at, updated_at
FROM students`

func scanStudent(row *sql.Row) (entities.Student, error) {
	var student entities.Student
	var createdAt, updatedAt string
	err := row.Scan(
		&student.ID, &student.UID, &student.Code, &student.DNI, &student.FirstName,
		&student.LastName, &student.ProfessionalSchool, &student.AcademicProgram,
		&student.Faculty, &student.AccessModalityID, &student.IsBeneficiary,
		&student.EligibleBreakfast, &student.EligibleLunch, &student.EligibleDinner,
		&student.Annotations, &createdAt, &updatedAt,
	)
	if err != nil {
		return entities.Student{}, err
	}
	student.CreatedAt, err = parseSQLiteTime(createdAt)
	if err != nil {
		return entities.Student{}, fmt.Errorf("parse student created_at: %w", err)
	}
	student.UpdatedAt, err = parseSQLiteTime(updatedAt)
	if err != nil {
		return entities.Student{}, fmt.Errorf("parse student updated_at: %w", err)
	}
	return student, nil
}

// ServiceScheduleRepository is the SQLite implementation of the schedule repository.
type ServiceScheduleRepository struct{ db *sql.DB }

// NewServiceScheduleRepository creates a SQLite-backed schedule repository.
func NewServiceScheduleRepository(db *sql.DB) *ServiceScheduleRepository {
	return &ServiceScheduleRepository{db: db}
}

// FindByDateAndMeal returns the schedule for a calendar date and meal type.
func (r *ServiceScheduleRepository) FindByDateAndMeal(ctx context.Context, date time.Time, meal entities.MealType) (entities.ServiceSchedule, error) {
	var schedule entities.ServiceSchedule
	var serviceDate, startTime, endTime string
	err := r.db.QueryRowContext(ctx, `SELECT id, service_date, meal_type, start_time, end_time,
is_enabled, free_mode_enabled FROM service_schedules WHERE service_date = ? AND meal_type = ?`,
		date.Format("2006-01-02"), string(meal)).Scan(
		&schedule.ID, &serviceDate, &schedule.Meal, &startTime, &endTime,
		&schedule.IsEnabled, &schedule.FreeModeEnabled,
	)
	if err != nil {
		return entities.ServiceSchedule{}, mapNotFound(err)
	}
	schedule.ServiceDate, err = time.ParseInLocation("2006-01-02", serviceDate, date.Location())
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("parse schedule service_date: %w", err)
	}
	schedule.StartTime, err = parseClockTime(startTime, date.Location())
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("parse schedule start_time: %w", err)
	}
	schedule.EndTime, err = parseClockTime(endTime, date.Location())
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("parse schedule end_time: %w", err)
	}
	return schedule, nil
}

// FindByDate lists all configured meal schedules for a calendar date.
func (r *ServiceScheduleRepository) FindByDate(ctx context.Context, date time.Time) ([]entities.ServiceSchedule, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, service_date, meal_type, start_time, end_time,
is_enabled, free_mode_enabled FROM service_schedules WHERE service_date = ? ORDER BY start_time`,
		date.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("list service schedules: %w", err)
	}
	defer rows.Close()

	schedules := make([]entities.ServiceSchedule, 0)
	for rows.Next() {
		var schedule entities.ServiceSchedule
		var serviceDate, startTime, endTime string
		if err := rows.Scan(&schedule.ID, &serviceDate, &schedule.Meal, &startTime, &endTime,
			&schedule.IsEnabled, &schedule.FreeModeEnabled); err != nil {
			return nil, fmt.Errorf("scan service schedule: %w", err)
		}
		schedule.ServiceDate, err = time.ParseInLocation("2006-01-02", serviceDate, date.Location())
		if err != nil {
			return nil, fmt.Errorf("parse schedule service_date: %w", err)
		}
		schedule.StartTime, err = parseClockTime(startTime, date.Location())
		if err != nil {
			return nil, fmt.Errorf("parse schedule start_time: %w", err)
		}
		schedule.EndTime, err = parseClockTime(endTime, date.Location())
		if err != nil {
			return nil, fmt.Errorf("parse schedule end_time: %w", err)
		}
		schedules = append(schedules, schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read service schedules: %w", err)
	}
	return schedules, nil
}

// MealRegistrationRepository is the SQLite implementation of the attendance repository.
type MealRegistrationRepository struct{ db *sql.DB }

// NewMealRegistrationRepository creates a SQLite-backed attendance repository.
func NewMealRegistrationRepository(db *sql.DB) *MealRegistrationRepository {
	return &MealRegistrationRepository{db: db}
}

// FindBeneficiary returns an existing attendance for a student and schedule.
func (r *MealRegistrationRepository) FindBeneficiary(ctx context.Context, scheduleID, studentID int64) (entities.MealRegistration, error) {
	var registration entities.MealRegistration
	var registeredAt string
	err := r.db.QueryRowContext(ctx, `SELECT id, schedule_id, student_id, registration_type,
free_name, free_identifier, window_name, registered_at FROM meal_registrations
WHERE schedule_id = ? AND student_id = ?`, scheduleID, studentID).Scan(
		&registration.ID, &registration.ScheduleID, &studentID, &registration.Type,
		&registration.FreeName, &registration.FreeIdentifier, &registration.WindowName, &registeredAt,
	)
	if err != nil {
		return entities.MealRegistration{}, mapNotFound(err)
	}
	registration.StudentID = &studentID
	registration.RegisteredAt, err = parseSQLiteTime(registeredAt)
	if err != nil {
		return entities.MealRegistration{}, fmt.Errorf("parse registration registered_at: %w", err)
	}
	return registration, nil
}

// Create writes an attendance and returns it with its generated identifier.
func (r *MealRegistrationRepository) Create(ctx context.Context, registration entities.MealRegistration) (entities.MealRegistration, error) {
	var studentID any
	if registration.StudentID != nil {
		studentID = *registration.StudentID
	}
	result, err := r.db.ExecContext(ctx, `INSERT INTO meal_registrations
(schedule_id, student_id, registration_type, free_name, free_identifier, window_name)
VALUES (?, ?, ?, ?, ?, ?)`, registration.ScheduleID, studentID, string(registration.Type),
		registration.FreeName, registration.FreeIdentifier, registration.WindowName)
	if err != nil {
		return entities.MealRegistration{}, mapConflict(err)
	}
	registration.ID, err = result.LastInsertId()
	if err != nil {
		return entities.MealRegistration{}, fmt.Errorf("read meal registration identifier: %w", err)
	}
	var registeredAt string
	if err := r.db.QueryRowContext(ctx, `SELECT registered_at FROM meal_registrations WHERE id = ?`, registration.ID).Scan(&registeredAt); err != nil {
		return entities.MealRegistration{}, fmt.Errorf("read meal registration timestamp: %w", err)
	}
	registration.RegisteredAt, err = parseSQLiteTime(registeredAt)
	if err != nil {
		return entities.MealRegistration{}, fmt.Errorf("parse registration registered_at: %w", err)
	}
	return registration, nil
}

// MealAttemptLogRepository is the SQLite implementation of the attempt log repository.
type MealAttemptLogRepository struct{ db *sql.DB }

// NewMealAttemptLogRepository creates a SQLite-backed attempt log repository.
func NewMealAttemptLogRepository(db *sql.DB) *MealAttemptLogRepository {
	return &MealAttemptLogRepository{db: db}
}

// Create writes an attempt log and returns it with its generated identifier.
func (r *MealAttemptLogRepository) Create(ctx context.Context, attempt entities.MealAttemptLog) (entities.MealAttemptLog, error) {
	var studentID, operatorID any
	if attempt.StudentID != nil {
		studentID = *attempt.StudentID
	}
	if attempt.OperatorID != nil {
		operatorID = *attempt.OperatorID
	}
	result, err := r.db.ExecContext(ctx, `INSERT INTO meal_attempt_logs
(raw_identifier, meal_type, student_id, captured_first_name, captured_last_name, captured_dni,
result, detail, window_name, operator_id, registered)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, attempt.RawIdentifier, string(attempt.Meal), studentID,
		attempt.CapturedFirstName, attempt.CapturedLastName, attempt.CapturedDNI,
		string(attempt.Result), attempt.Detail, attempt.WindowName, operatorID, attempt.Registered)
	if err != nil {
		return entities.MealAttemptLog{}, fmt.Errorf("create meal attempt log: %w", err)
	}
	attempt.ID, err = result.LastInsertId()
	if err != nil {
		return entities.MealAttemptLog{}, fmt.Errorf("read meal attempt identifier: %w", err)
	}
	var createdAt string
	if err := r.db.QueryRowContext(ctx, `SELECT created_at FROM meal_attempt_logs WHERE id = ?`, attempt.ID).Scan(&createdAt); err != nil {
		return entities.MealAttemptLog{}, fmt.Errorf("read meal attempt timestamp: %w", err)
	}
	attempt.CreatedAt, err = parseSQLiteTime(createdAt)
	if err != nil {
		return entities.MealAttemptLog{}, fmt.Errorf("parse meal attempt created_at: %w", err)
	}
	return attempt, nil
}

func parseSQLiteTime(value string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339Nano, "2006-01-02T15:04:05Z07:00"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported SQLite timestamp %q", value)
}

func parseClockTime(value string, location *time.Location) (time.Time, error) {
	for _, layout := range []string{"15:04:05", "15:04"} {
		if parsed, err := time.ParseInLocation(layout, value, location); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported SQLite time %q", value)
}

func mapNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domainrepo.ErrNotFound
	}
	return err
}

func mapConflict(err error) error {
	if strings.Contains(strings.ToLower(err.Error()), "unique constraint failed") {
		return fmt.Errorf("%w: %v", domainrepo.ErrConflict, err)
	}
	return fmt.Errorf("create meal registration: %w", err)
}
