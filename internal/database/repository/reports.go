package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"edu.unap.comedor/internal/domain/entities"
	domainrepo "edu.unap.comedor/internal/domain/repository"
)

// ReportsRepository is the SQLite implementation of daily report queries.
type ReportsRepository struct{ db *sql.DB }

// NewReportsRepository creates a SQLite-backed reports repository.
func NewReportsRepository(db *sql.DB) *ReportsRepository { return &ReportsRepository{db: db} }

// Daily returns daily totals and totals grouped by meal.
func (r *ReportsRepository) Daily(ctx context.Context, date time.Time) (entities.DailyReport, error) {
	day := date.Format("2006-01-02")
	report := entities.DailyReport{Date: date}
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*),
COALESCE(SUM(CASE WHEN registration_type = 'beneficiary' THEN 1 ELSE 0 END), 0),
COALESCE(SUM(CASE WHEN registration_type = 'free' THEN 1 ELSE 0 END), 0)
FROM meal_registrations r JOIN service_schedules s ON s.id = r.schedule_id
WHERE s.service_date = ?`, day).Scan(&report.Total, &report.BeneficiaryCount, &report.FreeCount)
	if err != nil {
		return entities.DailyReport{}, fmt.Errorf("query daily attendance totals: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT s.meal_type, COUNT(r.id),
COALESCE(SUM(CASE WHEN r.registration_type = 'beneficiary' THEN 1 ELSE 0 END), 0),
COALESCE(SUM(CASE WHEN r.registration_type = 'free' THEN 1 ELSE 0 END), 0)
FROM service_schedules s LEFT JOIN meal_registrations r ON r.schedule_id = s.id
WHERE s.service_date = ? GROUP BY s.id, s.meal_type ORDER BY s.start_time`, day)
	if err != nil {
		return entities.DailyReport{}, fmt.Errorf("query daily meal totals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var meal entities.MealCount
		if err := rows.Scan(&meal.Meal, &meal.Total, &meal.BeneficiaryCount, &meal.FreeCount); err != nil {
			return entities.DailyReport{}, fmt.Errorf("scan daily meal totals: %w", err)
		}
		report.Meals = append(report.Meals, meal)
	}
	if err := rows.Err(); err != nil {
		return entities.DailyReport{}, fmt.Errorf("read daily meal totals: %w", err)
	}
	return report, nil
}

// ByModality groups successful beneficiary registrations by access modality.
func (r *ReportsRepository) ByModality(ctx context.Context, date time.Time) ([]entities.ModalityReport, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT a.name, COUNT(*)
FROM meal_registrations r
JOIN service_schedules s ON s.id = r.schedule_id
JOIN students st ON st.id = r.student_id
JOIN access_modalities a ON a.id = st.access_modality_id
WHERE s.service_date = ? AND r.registration_type = 'beneficiary'
GROUP BY a.id, a.name ORDER BY a.name`, date.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("query attendance by modality: %w", err)
	}
	defer rows.Close()

	reports := make([]entities.ModalityReport, 0)
	for rows.Next() {
		var report entities.ModalityReport
		if err := rows.Scan(&report.ModalityName, &report.Count); err != nil {
			return nil, fmt.Errorf("scan modality report: %w", err)
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read modality report: %w", err)
	}
	return reports, nil
}

// BySchedule groups daily registrations by configured meal schedule.
func (r *ReportsRepository) BySchedule(ctx context.Context, date time.Time) ([]entities.ScheduleReport, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT s.id, s.meal_type, s.start_time, s.end_time, COUNT(r.id),
COALESCE(SUM(CASE WHEN r.registration_type = 'beneficiary' THEN 1 ELSE 0 END), 0),
COALESCE(SUM(CASE WHEN r.registration_type = 'free' THEN 1 ELSE 0 END), 0)
FROM service_schedules s LEFT JOIN meal_registrations r ON r.schedule_id = s.id
WHERE s.service_date = ?
GROUP BY s.id, s.meal_type, s.start_time, s.end_time ORDER BY s.start_time`, date.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("query attendance by schedule: %w", err)
	}
	defer rows.Close()

	reports := make([]entities.ScheduleReport, 0)
	for rows.Next() {
		var report entities.ScheduleReport
		if err := rows.Scan(&report.ScheduleID, &report.Meal, &report.StartTime, &report.EndTime,
			&report.Total, &report.BeneficiaryCount, &report.FreeCount); err != nil {
			return nil, fmt.Errorf("scan schedule report: %w", err)
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read schedule report: %w", err)
	}
	return reports, nil
}

// FreeAttendance lists all free attendees registered on the given day.
func (r *ReportsRepository) FreeAttendance(ctx context.Context, date time.Time) ([]entities.FreeAttendanceReport, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT r.registered_at, s.meal_type, r.free_name,
r.free_identifier, r.window_name, COALESCE(c.name, '') FROM meal_registrations r
JOIN service_schedules s ON s.id = r.schedule_id
LEFT JOIN provisional_categories c ON c.id = r.provisional_category_id
WHERE s.service_date = ? AND r.registration_type = 'free'
ORDER BY r.registered_at, r.id`, date.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("query free attendance report: %w", err)
	}
	defer rows.Close()

	reports := make([]entities.FreeAttendanceReport, 0)
	for rows.Next() {
		var report entities.FreeAttendanceReport
		var registeredAt string
		if err := rows.Scan(&registeredAt, &report.Meal, &report.Name, &report.Identifier, &report.WindowName, &report.CategoryName); err != nil {
			return nil, fmt.Errorf("scan free attendance report: %w", err)
		}
		report.RegisteredAt, err = parseSQLiteTime(registeredAt)
		if err != nil {
			return nil, fmt.Errorf("parse free attendance timestamp: %w", err)
		}
		reports = append(reports, report)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read free attendance report: %w", err)
	}
	return reports, nil
}

// StudentAttendances lists successfully served beneficiary students for one day.
func (r *ReportsRepository) StudentAttendances(ctx context.Context, date time.Time, meal *entities.MealType) ([]entities.StudentAttendanceReport, error) {
	query := `SELECT r.id, r.schedule_id, r.registered_at, s.meal_type, st.id, st.student_code, st.dni,
st.first_name, st.last_name, st.professional_school, st.academic_program, st.faculty, a.name, r.window_name
FROM meal_registrations r
JOIN service_schedules s ON s.id = r.schedule_id
JOIN students st ON st.id = r.student_id
JOIN access_modalities a ON a.id = st.access_modality_id
WHERE s.service_date = ? AND r.registration_type = 'beneficiary'`
	args := []any{date.Format("2006-01-02")}
	if meal != nil {
		query += ` AND s.meal_type = ?`
		args = append(args, string(*meal))
	}
	query += ` ORDER BY st.last_name COLLATE NOCASE, st.first_name COLLATE NOCASE, r.registered_at, r.id`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query served students: %w", err)
	}
	defer rows.Close()
	items := make([]entities.StudentAttendanceReport, 0)
	for rows.Next() {
		var item entities.StudentAttendanceReport
		var registeredAt string
		if err := rows.Scan(&item.RegistrationID, &item.ScheduleID, &registeredAt, &item.Meal, &item.StudentID,
			&item.StudentCode, &item.DNI, &item.FirstName, &item.LastName, &item.ProfessionalSchool,
			&item.AcademicProgram, &item.Faculty, &item.AccessModality, &item.WindowName); err != nil {
			return nil, fmt.Errorf("scan served student: %w", err)
		}
		item.RegisteredAt, err = parseSQLiteTime(registeredAt)
		if err != nil {
			return nil, fmt.Errorf("parse served-student timestamp: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read served students: %w", err)
	}
	return items, nil
}

// AttendanceDetails lists every successful attendance registration for one date and meal.
func (r *ReportsRepository) AttendanceDetails(ctx context.Context, date time.Time, meal entities.MealType) ([]entities.AttendanceDetail, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT r.id, r.registered_at, s.meal_type, r.registration_type,
CASE WHEN r.provisional_student_id IS NOT NULL THEN 1 ELSE 0 END, r.window_name,
COALESCE(NULLIF(st.dni, ''), NULLIF(ps.dni, ''), ''),
COALESCE(NULLIF(st.student_code, ''), NULLIF(ps.student_code, ''), r.free_identifier),
COALESCE(NULLIF(st.first_name, ''), NULLIF(ps.first_name, ''), r.free_name),
COALESCE(NULLIF(st.last_name, ''), NULLIF(ps.last_name, ''), ''),
COALESCE(st.professional_school, ''), COALESCE(st.academic_program, ''), COALESCE(st.faculty, ''),
COALESCE(a.name, ''), COALESCE(c.name, '')
FROM meal_registrations r
JOIN service_schedules s ON s.id = r.schedule_id
LEFT JOIN students st ON st.id = r.student_id
LEFT JOIN access_modalities a ON a.id = st.access_modality_id
LEFT JOIN provisional_students ps ON ps.id = r.provisional_student_id
LEFT JOIN provisional_categories c ON c.id = r.provisional_category_id
WHERE s.service_date = ? AND s.meal_type = ?
ORDER BY r.registered_at, r.id`, date.Format("2006-01-02"), string(meal))
	if err != nil {
		return nil, fmt.Errorf("query attendance details: %w", err)
	}
	defer rows.Close()

	items := make([]entities.AttendanceDetail, 0)
	for rows.Next() {
		var item entities.AttendanceDetail
		var registeredAt string
		var provisional int
		if err := rows.Scan(&item.RegistrationID, &registeredAt, &item.Meal, &item.RegistrationType,
			&provisional, &item.WindowName, &item.DNI, &item.StudentCode, &item.FirstName,
			&item.LastName, &item.ProfessionalSchool, &item.AcademicProgram, &item.Faculty,
			&item.AccessModality, &item.ProvisionalCategory); err != nil {
			return nil, fmt.Errorf("scan attendance detail: %w", err)
		}
		item.Provisional = provisional != 0
		item.RegisteredAt, err = parseSQLiteTime(registeredAt)
		if err != nil {
			return nil, fmt.Errorf("parse attendance detail timestamp: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read attendance details: %w", err)
	}
	return items, nil
}

var _ domainrepo.ReportRepository = (*ReportsRepository)(nil)
