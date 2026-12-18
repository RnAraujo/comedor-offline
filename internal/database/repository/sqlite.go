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

type rowScanner interface{ Scan(...any) error }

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

// FindByID returns a student by its database identifier.
func (r *StudentRepository) FindByID(ctx context.Context, id int64) (entities.Student, error) {
	student, err := scanStudent(r.db.QueryRowContext(ctx, studentSelect+` WHERE id = ?`, id))
	return student, mapNotFound(err)
}

// List returns students ordered by family and given name.
func (r *StudentRepository) List(ctx context.Context) ([]entities.Student, error) {
	rows, err := r.db.QueryContext(ctx, studentSelect+` ORDER BY last_name COLLATE NOCASE, first_name COLLATE NOCASE, id`)
	if err != nil {
		return nil, fmt.Errorf("list students: %w", err)
	}
	defer rows.Close()
	students := make([]entities.Student, 0)
	for rows.Next() {
		student, err := scanStudent(rows)
		if err != nil {
			return nil, fmt.Errorf("scan student: %w", err)
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read students: %w", err)
	}
	return students, nil
}

// ListPage returns a bounded student page and the total number of students.
func (r *StudentRepository) ListPage(ctx context.Context, page, pageSize int) ([]entities.Student, int, error) {
	if page < 0 {
		page = 0
	}
	if pageSize <= 0 {
		pageSize = 100
	}
	if pageSize > 200 {
		pageSize = 200
	}
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM students`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count students: %w", err)
	}
	maxPage := 0
	if total > 0 {
		maxPage = (total - 1) / pageSize
	}
	if page > maxPage {
		page = maxPage
	}
	offset := page * pageSize
	rows, err := r.db.QueryContext(ctx, studentSelect+` ORDER BY last_name COLLATE NOCASE, first_name COLLATE NOCASE, id LIMIT ? OFFSET ?`, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list student page: %w", err)
	}
	defer rows.Close()
	students := make([]entities.Student, 0, pageSize)
	for rows.Next() {
		student, err := scanStudent(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan student page: %w", err)
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("read student page: %w", err)
	}
	return students, total, nil
}

// SearchPage returns students whose DNI or university code contains the query.
func (r *StudentRepository) SearchPage(ctx context.Context, query string, page, pageSize int) ([]entities.Student, int, error) {
	query = strings.TrimSpace(query)
	if page < 0 {
		page = 0
	}
	if pageSize <= 0 {
		pageSize = 100
	}
	if pageSize > 200 {
		pageSize = 200
	}
	pattern := "%" + query + "%"
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM students WHERE dni LIKE ? OR student_code LIKE ?`, pattern, pattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count matching students: %w", err)
	}
	lastPage := 0
	if total > 0 {
		lastPage = (total - 1) / pageSize
	}
	if page > lastPage {
		page = lastPage
	}
	rows, err := r.db.QueryContext(ctx, studentSelect+` WHERE dni LIKE ? OR student_code LIKE ?
ORDER BY last_name COLLATE NOCASE, first_name COLLATE NOCASE, id LIMIT ? OFFSET ?`, pattern, pattern, pageSize, page*pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("search student page: %w", err)
	}
	defer rows.Close()
	students := make([]entities.Student, 0, pageSize)
	for rows.Next() {
		student, err := scanStudent(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan matching student: %w", err)
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("read matching students: %w", err)
	}
	return students, total, nil
}

// Create inserts a student and returns its generated fields.
func (r *StudentRepository) Create(ctx context.Context, student entities.Student) (entities.Student, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO students
(student_code, dni, first_name, last_name, professional_school,
academic_program, faculty, access_modality_id, is_beneficiary, eligible_breakfast,
eligible_lunch, eligible_dinner, annotations)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		student.Code, student.DNI, student.FirstName, student.LastName,
		student.ProfessionalSchool, student.AcademicProgram, student.Faculty,
		student.AccessModalityID, student.IsBeneficiary, student.EligibleBreakfast,
		student.EligibleLunch, student.EligibleDinner, student.Annotations)
	if err != nil {
		return entities.Student{}, mapConflict(err)
	}
	student.ID, err = result.LastInsertId()
	if err != nil {
		return entities.Student{}, fmt.Errorf("read created student identifier: %w", err)
	}
	return r.FindByID(ctx, student.ID)
}

// Update replaces editable student fields and returns the saved record.
func (r *StudentRepository) Update(ctx context.Context, student entities.Student) (entities.Student, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE students SET student_code = ?, dni = ?,
first_name = ?, last_name = ?, professional_school = ?, academic_program = ?, faculty = ?,
access_modality_id = ?, is_beneficiary = ?, eligible_breakfast = ?, eligible_lunch = ?,
eligible_dinner = ?, annotations = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		student.Code, student.DNI, student.FirstName, student.LastName,
		student.ProfessionalSchool, student.AcademicProgram, student.Faculty,
		student.AccessModalityID, student.IsBeneficiary, student.EligibleBreakfast,
		student.EligibleLunch, student.EligibleDinner, student.Annotations, student.ID)
	if err != nil {
		return entities.Student{}, mapConflict(err)
	}
	if err := requireUpdatedRow(result); err != nil {
		return entities.Student{}, err
	}
	return r.FindByID(ctx, student.ID)
}

// Delete removes a student if no attendance record refers to it.
func (r *StudentRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM students WHERE id = ?`, id)
	if err != nil {
		return mapConflict(err)
	}
	return requireUpdatedRow(result)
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

// List returns access modalities ordered by name.
func (r *AccessModalityRepository) List(ctx context.Context) ([]entities.AccessModality, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, alias, name, description, is_active, created_at, updated_at
FROM access_modalities ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list access modalities: %w", err)
	}
	defer rows.Close()
	modalities := make([]entities.AccessModality, 0)
	for rows.Next() {
		modality, err := scanModality(rows)
		if err != nil {
			return nil, fmt.Errorf("scan access modality: %w", err)
		}
		modalities = append(modalities, modality)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read access modalities: %w", err)
	}
	return modalities, nil
}

// Create inserts an access modality.
func (r *AccessModalityRepository) Create(ctx context.Context, modality entities.AccessModality) (entities.AccessModality, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO access_modalities(alias, name, description, is_active)
VALUES (?, ?, ?, ?)`, modality.Alias, modality.Name, modality.Description, modality.IsActive)
	if err != nil {
		return entities.AccessModality{}, mapConflict(err)
	}
	modality.ID, err = result.LastInsertId()
	if err != nil {
		return entities.AccessModality{}, fmt.Errorf("read created modality identifier: %w", err)
	}
	return r.FindByID(ctx, modality.ID)
}

// Update replaces editable access modality fields.
func (r *AccessModalityRepository) Update(ctx context.Context, modality entities.AccessModality) (entities.AccessModality, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE access_modalities SET alias = ?, name = ?, description = ?,
is_active = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		modality.Alias, modality.Name, modality.Description, modality.IsActive, modality.ID)
	if err != nil {
		return entities.AccessModality{}, mapConflict(err)
	}
	if err := requireUpdatedRow(result); err != nil {
		return entities.AccessModality{}, err
	}
	return r.FindByID(ctx, modality.ID)
}

// Delete removes an access modality if no student refers to it.
func (r *AccessModalityRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM access_modalities WHERE id = ?`, id)
	if err != nil {
		return mapConflict(err)
	}
	return requireUpdatedRow(result)
}

func scanModality(row rowScanner) (entities.AccessModality, error) {
	var modality entities.AccessModality
	var createdAt, updatedAt string
	if err := row.Scan(&modality.ID, &modality.Alias, &modality.Name, &modality.Description,
		&modality.IsActive, &createdAt, &updatedAt); err != nil {
		return entities.AccessModality{}, err
	}
	var err error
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

const studentSelect = `SELECT id, student_code, dni, first_name, last_name,
professional_school, academic_program, faculty, access_modality_id, is_beneficiary,
eligible_breakfast, eligible_lunch, eligible_dinner, annotations, created_at, updated_at
FROM students`

func scanStudent(row rowScanner) (entities.Student, error) {
	var student entities.Student
	var createdAt, updatedAt string
	err := row.Scan(
		&student.ID, &student.Code, &student.DNI, &student.FirstName,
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

// FindByID returns a service schedule by its database identifier.
func (r *ServiceScheduleRepository) FindByID(ctx context.Context, id int64) (entities.ServiceSchedule, error) {
	schedule, err := scanSchedule(r.db.QueryRowContext(ctx, scheduleSelect+` WHERE id = ?`, id), time.Local)
	return schedule, mapNotFound(err)
}

// List returns all service schedules ordered by date and start time.
func (r *ServiceScheduleRepository) List(ctx context.Context) ([]entities.ServiceSchedule, error) {
	rows, err := r.db.QueryContext(ctx, scheduleSelect+` ORDER BY service_date DESC, start_time`)
	if err != nil {
		return nil, fmt.Errorf("list service schedules: %w", err)
	}
	defer rows.Close()
	schedules := make([]entities.ServiceSchedule, 0)
	for rows.Next() {
		schedule, err := scanSchedule(rows, time.Local)
		if err != nil {
			return nil, fmt.Errorf("scan service schedule: %w", err)
		}
		schedules = append(schedules, schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read service schedules: %w", err)
	}
	return schedules, nil
}

// Create inserts a service schedule and returns its generated identifier.
func (r *ServiceScheduleRepository) Create(ctx context.Context, schedule entities.ServiceSchedule) (entities.ServiceSchedule, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO service_schedules
(service_date, meal_type, start_time, end_time, is_enabled, free_mode_enabled)
VALUES (?, ?, ?, ?, ?, ?)`, schedule.ServiceDate.Format("2006-01-02"), string(schedule.Meal),
		schedule.StartTime.Format("15:04:05"), schedule.EndTime.Format("15:04:05"),
		schedule.IsEnabled, schedule.FreeModeEnabled)
	if err != nil {
		return entities.ServiceSchedule{}, mapConflict(err)
	}
	schedule.ID, err = result.LastInsertId()
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("read created schedule identifier: %w", err)
	}
	return r.FindByID(ctx, schedule.ID)
}

// Update replaces editable service schedule fields.
func (r *ServiceScheduleRepository) Update(ctx context.Context, schedule entities.ServiceSchedule) (entities.ServiceSchedule, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE service_schedules SET service_date = ?, meal_type = ?,
start_time = ?, end_time = ?, is_enabled = ?, free_mode_enabled = ? WHERE id = ?`,
		schedule.ServiceDate.Format("2006-01-02"), string(schedule.Meal),
		schedule.StartTime.Format("15:04:05"), schedule.EndTime.Format("15:04:05"),
		schedule.IsEnabled, schedule.FreeModeEnabled, schedule.ID)
	if err != nil {
		return entities.ServiceSchedule{}, mapConflict(err)
	}
	if err := requireUpdatedRow(result); err != nil {
		return entities.ServiceSchedule{}, err
	}
	return r.FindByID(ctx, schedule.ID)
}

// Delete removes a schedule when it has no attendance records.
func (r *ServiceScheduleRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM service_schedules WHERE id = ?`, id)
	if err != nil {
		return mapConflict(err)
	}
	return requireUpdatedRow(result)
}

const scheduleSelect = `SELECT id, service_date, meal_type, start_time, end_time,
is_enabled, free_mode_enabled FROM service_schedules`

func scanSchedule(row rowScanner, location *time.Location) (entities.ServiceSchedule, error) {
	var schedule entities.ServiceSchedule
	var serviceDate, startTime, endTime string
	if err := row.Scan(&schedule.ID, &serviceDate, &schedule.Meal, &startTime, &endTime,
		&schedule.IsEnabled, &schedule.FreeModeEnabled); err != nil {
		return entities.ServiceSchedule{}, err
	}
	var err error
	schedule.ServiceDate, err = time.ParseInLocation("2006-01-02", serviceDate, location)
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("parse schedule service_date: %w", err)
	}
	schedule.StartTime, err = parseClockTime(startTime, location)
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("parse schedule start_time: %w", err)
	}
	schedule.EndTime, err = parseClockTime(endTime, location)
	if err != nil {
		return entities.ServiceSchedule{}, fmt.Errorf("parse schedule end_time: %w", err)
	}
	return schedule, nil
}

// MealRegistrationRepository is the SQLite implementation of the attendance repository.
type MealRegistrationRepository struct{ db *sql.DB }

// NewMealRegistrationRepository creates a SQLite-backed attendance repository.
func NewMealRegistrationRepository(db *sql.DB) *MealRegistrationRepository {
	return &MealRegistrationRepository{db: db}
}

// FindBeneficiary returns an existing attendance for a student and schedule.
func (r *MealRegistrationRepository) FindBeneficiary(ctx context.Context, scheduleID, studentID int64) (entities.MealRegistration, error) {
	return scanRegistration(r.db.QueryRowContext(ctx, registrationSelect+` WHERE r.schedule_id = ? AND r.student_id = ?`, scheduleID, studentID))
}

func (r *MealRegistrationRepository) FindProvisionalAttendance(ctx context.Context, scheduleID, provisionalStudentID int64) (entities.MealRegistration, error) {
	return scanRegistration(r.db.QueryRowContext(ctx, registrationSelect+` WHERE r.schedule_id = ? AND r.provisional_student_id = ?`, scheduleID, provisionalStudentID))
}

func (r *MealRegistrationRepository) FindProvisionalAttendanceByIdentifier(ctx context.Context, scheduleID int64, identifier string) (entities.MealRegistration, error) {
	return scanRegistration(r.db.QueryRowContext(ctx, registrationSelect+` WHERE r.schedule_id = ? AND r.free_identifier = ? COLLATE NOCASE AND r.provisional_student_id IS NOT NULL ORDER BY r.id LIMIT 1`, scheduleID, identifier))
}

// FindRegistrationByID returns a meal registration by identifier.
func (r *MealRegistrationRepository) FindRegistrationByID(ctx context.Context, id int64) (entities.MealRegistration, error) {
	return scanRegistration(r.db.QueryRowContext(ctx, registrationSelect+` WHERE r.id = ?`, id))
}

// ListRegistrationsByDate returns all registrations for a service date.
func (r *MealRegistrationRepository) ListRegistrationsByDate(ctx context.Context, date time.Time) ([]entities.MealRegistration, error) {
	rows, err := r.db.QueryContext(ctx, registrationSelect+` JOIN service_schedules s ON s.id = r.schedule_id
WHERE s.service_date = ? ORDER BY r.registered_at, r.id`, date.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("list meal registrations: %w", err)
	}
	defer rows.Close()
	items := make([]entities.MealRegistration, 0)
	for rows.Next() {
		item, err := scanRegistration(rows)
		if err != nil {
			return nil, fmt.Errorf("scan meal registration: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read meal registrations: %w", err)
	}
	return items, nil
}

const registrationSelect = `SELECT r.id, r.schedule_id, r.student_id, r.provisional_student_id, r.provisional_category_id, r.registration_type,
r.free_name, r.free_identifier, r.window_name, r.registered_at FROM meal_registrations r`

func scanRegistration(row rowScanner) (entities.MealRegistration, error) {
	var item entities.MealRegistration
	var studentID, provisionalStudentID, provisionalCategoryID sql.NullInt64
	var registeredAt string
	if err := row.Scan(&item.ID, &item.ScheduleID, &studentID, &provisionalStudentID, &provisionalCategoryID, &item.Type, &item.FreeName,
		&item.FreeIdentifier, &item.WindowName, &registeredAt); err != nil {
		return entities.MealRegistration{}, mapNotFound(err)
	}
	if studentID.Valid {
		item.StudentID = &studentID.Int64
	}
	if provisionalStudentID.Valid {
		item.ProvisionalStudentID = &provisionalStudentID.Int64
	}
	if provisionalCategoryID.Valid {
		item.ProvisionalCategoryID = &provisionalCategoryID.Int64
	}
	var err error
	item.RegisteredAt, err = parseSQLiteTime(registeredAt)
	if err != nil {
		return entities.MealRegistration{}, fmt.Errorf("parse registration registered_at: %w", err)
	}
	return item, nil
}

// Create writes an attendance and returns it with its generated identifier.
func (r *MealRegistrationRepository) Create(ctx context.Context, registration entities.MealRegistration) (entities.MealRegistration, error) {
	var studentID, provisionalStudentID, provisionalCategoryID any
	if registration.StudentID != nil {
		studentID = *registration.StudentID
	}
	if registration.ProvisionalStudentID != nil {
		provisionalStudentID = *registration.ProvisionalStudentID
	}
	if registration.ProvisionalCategoryID != nil {
		provisionalCategoryID = *registration.ProvisionalCategoryID
	}
	result, err := r.db.ExecContext(ctx, `INSERT INTO meal_registrations
(schedule_id, student_id, provisional_student_id, provisional_category_id, registration_type, free_name, free_identifier, window_name)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, registration.ScheduleID, studentID, provisionalStudentID, provisionalCategoryID, string(registration.Type),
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

// FindAttemptByID returns an immutable attempt log by identifier.
func (r *MealAttemptLogRepository) FindAttemptByID(ctx context.Context, id int64) (entities.MealAttemptLog, error) {
	return scanAttempt(r.db.QueryRowContext(ctx, attemptSelect+` WHERE id = ?`, id))
}

// ListAttemptsByDate returns attempt logs for a UTC calendar date.
func (r *MealAttemptLogRepository) ListAttemptsByDate(ctx context.Context, date time.Time) ([]entities.MealAttemptLog, error) {
	rows, err := r.db.QueryContext(ctx, attemptSelect+` WHERE date(created_at) = ? ORDER BY created_at, id`, date.UTC().Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("list meal attempt logs: %w", err)
	}
	defer rows.Close()
	items := make([]entities.MealAttemptLog, 0)
	for rows.Next() {
		item, err := scanAttempt(rows)
		if err != nil {
			return nil, fmt.Errorf("scan meal attempt log: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read meal attempt logs: %w", err)
	}
	return items, nil
}

const attemptSelect = `SELECT id, raw_identifier, meal_type, student_id, captured_first_name,
captured_last_name, captured_dni, result, detail, window_name, operator_id, registered, created_at
FROM meal_attempt_logs`

func scanAttempt(row rowScanner) (entities.MealAttemptLog, error) {
	var item entities.MealAttemptLog
	var studentID, operatorID sql.NullInt64
	var createdAt string
	if err := row.Scan(&item.ID, &item.RawIdentifier, &item.Meal, &studentID,
		&item.CapturedFirstName, &item.CapturedLastName, &item.CapturedDNI, &item.Result,
		&item.Detail, &item.WindowName, &operatorID, &item.Registered, &createdAt); err != nil {
		return entities.MealAttemptLog{}, mapNotFound(err)
	}
	if studentID.Valid {
		item.StudentID = &studentID.Int64
	}
	if operatorID.Valid {
		item.OperatorID = &operatorID.Int64
	}
	var err error
	item.CreatedAt, err = parseSQLiteTime(createdAt)
	if err != nil {
		return entities.MealAttemptLog{}, fmt.Errorf("parse attempt created_at: %w", err)
	}
	return item, nil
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
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "constraint failed") || strings.Contains(lower, "not null constraint") {
		return fmt.Errorf("%w: %v", domainrepo.ErrConflict, err)
	}
	return fmt.Errorf("database write: %w", err)
}
