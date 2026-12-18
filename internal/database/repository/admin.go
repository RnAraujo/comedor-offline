package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"edu.unap.comedor/internal/domain/entities"
	domainrepo "edu.unap.comedor/internal/domain/repository"
)

var (
	_ domainrepo.OperatorRepository            = (*OperatorRepository)(nil)
	_ domainrepo.ProvisionalCategoryRepository = (*ProvisionalCategoryRepository)(nil)
	_ domainrepo.ProvisionalStudentRepository  = (*ProvisionalStudentRepository)(nil)
)

// OperatorRepository is the SQLite implementation of operator management.
type OperatorRepository struct{ db *sql.DB }

// NewOperatorRepository creates an operator repository.
func NewOperatorRepository(db *sql.DB) *OperatorRepository { return &OperatorRepository{db: db} }

// FindByID returns an operator by identifier.
func (r *OperatorRepository) FindByID(ctx context.Context, id int64) (entities.Operator, error) {
	return scanOperator(r.db.QueryRowContext(ctx, operatorSelect+` WHERE id = ?`, id))
}

func (r *OperatorRepository) FindByUsername(ctx context.Context, username string) (entities.Operator, error) {
	return scanOperator(r.db.QueryRowContext(ctx, operatorSelect+` WHERE username = ? COLLATE NOCASE`, username))
}

// List returns operators ordered by window name.
func (r *OperatorRepository) List(ctx context.Context) ([]entities.Operator, error) {
	rows, err := r.db.QueryContext(ctx, operatorSelect+` ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, fmt.Errorf("list operators: %w", err)
	}
	defer rows.Close()
	items := make([]entities.Operator, 0)
	for rows.Next() {
		item, err := scanOperator(rows)
		if err != nil {
			return nil, fmt.Errorf("scan operator: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read operators: %w", err)
	}
	return items, nil
}

// Create inserts an operator.
func (r *OperatorRepository) Create(ctx context.Context, item entities.Operator) (entities.Operator, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO operators(name, window_name, can_view_reports, active, username, role, credential_salt, credential_hash)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, item.Name, item.WindowName, item.CanViewReports, item.Active, item.Username, item.Role, item.CredentialSalt, item.CredentialHash)
	if err != nil {
		return entities.Operator{}, mapConflict(err)
	}
	item.ID, err = result.LastInsertId()
	if err != nil {
		return entities.Operator{}, fmt.Errorf("read created operator identifier: %w", err)
	}
	return r.FindByID(ctx, item.ID)
}

// Update changes an operator's name, window, permissions, and active state.
func (r *OperatorRepository) Update(ctx context.Context, item entities.Operator) (entities.Operator, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE operators SET name = ?, window_name = ?,
can_view_reports = ?, active = ?, username = ?, role = ?,
credential_salt = CASE WHEN length(?) > 0 THEN ? ELSE credential_salt END,
credential_hash = CASE WHEN length(?) > 0 THEN ? ELSE credential_hash END WHERE id = ?`, item.Name, item.WindowName,
		item.CanViewReports, item.Active, item.Username, item.Role,
		item.CredentialHash, item.CredentialSalt, item.CredentialHash, item.CredentialHash, item.ID)
	if err != nil {
		return entities.Operator{}, mapConflict(err)
	}
	if err := requireUpdatedRow(result); err != nil {
		return entities.Operator{}, err
	}
	return r.FindByID(ctx, item.ID)
}

// Delete removes an operator; historical attempts retain their captured window.
func (r *OperatorRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM operators WHERE id = ?`, id)
	if err != nil {
		return mapConflict(err)
	}
	return requireUpdatedRow(result)
}

const operatorSelect = `SELECT id, name, window_name, can_view_reports, active, username, role, credential_salt, credential_hash FROM operators`

func scanOperator(row rowScanner) (entities.Operator, error) {
	var item entities.Operator
	if err := row.Scan(&item.ID, &item.Name, &item.WindowName, &item.CanViewReports, &item.Active, &item.Username, &item.Role, &item.CredentialSalt, &item.CredentialHash); err != nil {
		return entities.Operator{}, mapNotFound(err)
	}
	return item, nil
}

// ProvisionalCategoryRepository is the SQLite implementation of category management.
type ProvisionalCategoryRepository struct{ db *sql.DB }

// NewProvisionalCategoryRepository creates a provisional category repository.
func NewProvisionalCategoryRepository(db *sql.DB) *ProvisionalCategoryRepository {
	return &ProvisionalCategoryRepository{db: db}
}

// FindCategoryByID returns a provisional category by identifier.
func (r *ProvisionalCategoryRepository) FindCategoryByID(ctx context.Context, id int64) (entities.ProvisionalCategory, error) {
	return scanProvisionalCategory(r.db.QueryRowContext(ctx, provisionalCategorySelect+` WHERE id = ?`, id))
}

// ListCategories returns provisional categories ordered by name.
func (r *ProvisionalCategoryRepository) ListCategories(ctx context.Context) ([]entities.ProvisionalCategory, error) {
	rows, err := r.db.QueryContext(ctx, provisionalCategorySelect+` ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list provisional categories: %w", err)
	}
	defer rows.Close()
	items := make([]entities.ProvisionalCategory, 0)
	for rows.Next() {
		item, err := scanProvisionalCategory(rows)
		if err != nil {
			return nil, fmt.Errorf("scan provisional category: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read provisional categories: %w", err)
	}
	return items, nil
}

// CreateCategory inserts a provisional category.
func (r *ProvisionalCategoryRepository) CreateCategory(ctx context.Context, item entities.ProvisionalCategory) (entities.ProvisionalCategory, error) {
	result, err := r.db.ExecContext(ctx, `INSERT INTO provisional_categories(code, name, description, is_active)
VALUES (?, ?, ?, ?)`, item.Code, item.Name, item.Description, item.IsActive)
	if err != nil {
		return entities.ProvisionalCategory{}, mapConflict(err)
	}
	item.ID, err = result.LastInsertId()
	if err != nil {
		return entities.ProvisionalCategory{}, fmt.Errorf("read created provisional category identifier: %w", err)
	}
	return r.FindCategoryByID(ctx, item.ID)
}

// UpdateCategory changes editable provisional category fields.
func (r *ProvisionalCategoryRepository) UpdateCategory(ctx context.Context, item entities.ProvisionalCategory) (entities.ProvisionalCategory, error) {
	result, err := r.db.ExecContext(ctx, `UPDATE provisional_categories SET code = ?, name = ?, description = ?,
is_active = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, item.Code, item.Name, item.Description, item.IsActive, item.ID)
	if err != nil {
		return entities.ProvisionalCategory{}, mapConflict(err)
	}
	if err := requireUpdatedRow(result); err != nil {
		return entities.ProvisionalCategory{}, err
	}
	return r.FindCategoryByID(ctx, item.ID)
}

// DeleteCategory removes a category when it is not assigned to a provisional student.
func (r *ProvisionalCategoryRepository) DeleteCategory(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM provisional_categories WHERE id = ?`, id)
	if err != nil {
		return mapConflict(err)
	}
	return requireUpdatedRow(result)
}

const provisionalCategorySelect = `SELECT id, code, name, description, is_active, created_at, updated_at
FROM provisional_categories`

func scanProvisionalCategory(row rowScanner) (entities.ProvisionalCategory, error) {
	var item entities.ProvisionalCategory
	var createdAt, updatedAt string
	if err := row.Scan(&item.ID, &item.Code, &item.Name, &item.Description, &item.IsActive, &createdAt, &updatedAt); err != nil {
		return entities.ProvisionalCategory{}, mapNotFound(err)
	}
	var err error
	item.CreatedAt, err = parseSQLiteTime(createdAt)
	if err != nil {
		return entities.ProvisionalCategory{}, fmt.Errorf("parse category created_at: %w", err)
	}
	item.UpdatedAt, err = parseSQLiteTime(updatedAt)
	if err != nil {
		return entities.ProvisionalCategory{}, fmt.Errorf("parse category updated_at: %w", err)
	}
	return item, nil
}

// ProvisionalStudentRepository is the SQLite implementation of temporary attendee management.
type ProvisionalStudentRepository struct{ db *sql.DB }

// NewProvisionalStudentRepository creates a provisional student repository.
func NewProvisionalStudentRepository(db *sql.DB) *ProvisionalStudentRepository {
	return &ProvisionalStudentRepository{db: db}
}

// FindProvisionalByID returns a provisional student by identifier.
func (r *ProvisionalStudentRepository) FindProvisionalByID(ctx context.Context, id int64) (entities.ProvisionalStudent, error) {
	return scanProvisionalStudent(r.db.QueryRowContext(ctx, provisionalStudentSelect+` WHERE id = ?`, id))
}

func (r *ProvisionalStudentRepository) FindProvisionalByCategoryIdentifier(ctx context.Context, categoryID int64, identifier string, meal entities.MealType, date time.Time) (entities.ProvisionalStudent, error) {
	return scanProvisionalStudent(r.db.QueryRowContext(ctx, provisionalStudentSelect+` WHERE category_id = ?
AND (dni = ? OR student_code = ?)
AND (meal_type IS NULL OR meal_type = ?)
AND (registration_date IS NULL OR registration_date = ?)
ORDER BY (meal_type IS NOT NULL) DESC, (registration_date IS NOT NULL) DESC, last_name COLLATE NOCASE, first_name COLLATE NOCASE, id LIMIT 1`,
		categoryID, identifier, identifier, string(meal), date.Format("2006-01-02")))
}

// ListProvisional returns temporary attendees ordered by most recent update.
func (r *ProvisionalStudentRepository) ListProvisional(ctx context.Context) ([]entities.ProvisionalStudent, error) {
	rows, err := r.db.QueryContext(ctx, provisionalStudentSelect+` ORDER BY updated_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list provisional students: %w", err)
	}
	defer rows.Close()
	items := make([]entities.ProvisionalStudent, 0)
	for rows.Next() {
		item, err := scanProvisionalStudent(rows)
		if err != nil {
			return nil, fmt.Errorf("scan provisional student: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read provisional students: %w", err)
	}
	return items, nil
}

// CreateProvisional inserts a temporary attendee.
func (r *ProvisionalStudentRepository) CreateProvisional(ctx context.Context, item entities.ProvisionalStudent) (entities.ProvisionalStudent, error) {
	dni, code, meal, registrationDate := provisionalValues(item)
	result, err := r.db.ExecContext(ctx, `INSERT INTO provisional_students
(dni, student_code, first_name, last_name, category_id, meal_type, registration_date, notes)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, dni, code, item.FirstName, item.LastName, item.CategoryID, meal, registrationDate, item.Notes)
	if err != nil {
		return entities.ProvisionalStudent{}, mapConflict(err)
	}
	item.ID, err = result.LastInsertId()
	if err != nil {
		return entities.ProvisionalStudent{}, fmt.Errorf("read created provisional student identifier: %w", err)
	}
	return r.FindProvisionalByID(ctx, item.ID)
}

// UpdateProvisional replaces editable temporary attendee fields.
func (r *ProvisionalStudentRepository) UpdateProvisional(ctx context.Context, item entities.ProvisionalStudent) (entities.ProvisionalStudent, error) {
	dni, code, meal, registrationDate := provisionalValues(item)
	result, err := r.db.ExecContext(ctx, `UPDATE provisional_students SET dni = ?, student_code = ?,
first_name = ?, last_name = ?, category_id = ?, meal_type = ?, registration_date = ?, notes = ?,
updated_at = CURRENT_TIMESTAMP WHERE id = ?`, dni, code, item.FirstName, item.LastName,
		item.CategoryID, meal, registrationDate, item.Notes, item.ID)
	if err != nil {
		return entities.ProvisionalStudent{}, mapConflict(err)
	}
	if err := requireUpdatedRow(result); err != nil {
		return entities.ProvisionalStudent{}, err
	}
	return r.FindProvisionalByID(ctx, item.ID)
}

// DeleteProvisional removes a temporary attendee record.
func (r *ProvisionalStudentRepository) DeleteProvisional(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM provisional_students WHERE id = ?`, id)
	if err != nil {
		return mapConflict(err)
	}
	return requireUpdatedRow(result)
}

const provisionalStudentSelect = `SELECT id, dni, student_code, first_name, last_name, category_id,
meal_type, registration_date, notes, created_at, updated_at FROM provisional_students`

func scanProvisionalStudent(row rowScanner) (entities.ProvisionalStudent, error) {
	var item entities.ProvisionalStudent
	var dni, code, meal, registrationDate sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&item.ID, &dni, &code, &item.FirstName, &item.LastName, &item.CategoryID,
		&meal, &registrationDate, &item.Notes, &createdAt, &updatedAt); err != nil {
		return entities.ProvisionalStudent{}, mapNotFound(err)
	}
	if dni.Valid {
		item.DNI = dni.String
	}
	if code.Valid {
		item.StudentCode = code.String
	}
	if meal.Valid {
		value := entities.MealType(meal.String)
		item.Meal = &value
	}
	if registrationDate.Valid {
		value, err := time.ParseInLocation("2006-01-02", registrationDate.String, time.Local)
		if err != nil {
			return entities.ProvisionalStudent{}, fmt.Errorf("parse provisional registration date: %w", err)
		}
		item.RegistrationDate = &value
	}
	var err error
	item.CreatedAt, err = parseSQLiteTime(createdAt)
	if err != nil {
		return entities.ProvisionalStudent{}, fmt.Errorf("parse provisional created_at: %w", err)
	}
	item.UpdatedAt, err = parseSQLiteTime(updatedAt)
	if err != nil {
		return entities.ProvisionalStudent{}, fmt.Errorf("parse provisional updated_at: %w", err)
	}
	return item, nil
}

func provisionalValues(item entities.ProvisionalStudent) (any, any, any, any) {
	var dni, code, meal, registrationDate any
	if strings.TrimSpace(item.DNI) != "" {
		dni = strings.TrimSpace(item.DNI)
	}
	if strings.TrimSpace(item.StudentCode) != "" {
		code = strings.TrimSpace(item.StudentCode)
	}
	if item.Meal != nil {
		meal = string(*item.Meal)
	}
	if item.RegistrationDate != nil {
		registrationDate = item.RegistrationDate.Format("2006-01-02")
	}
	return dni, code, meal, registrationDate
}

func requireUpdatedRow(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected row count: %w", err)
	}
	if count == 0 {
		return domainrepo.ErrNotFound
	}
	return nil
}
