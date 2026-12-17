CREATE TABLE access_modalities (
    id INTEGER PRIMARY KEY,
    alias TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE students (
    id INTEGER PRIMARY KEY,
    student_uid TEXT NOT NULL UNIQUE,
    student_code TEXT NOT NULL UNIQUE,
    dni TEXT NOT NULL UNIQUE CHECK (length(dni) = 8 AND dni NOT GLOB '*[^0-9]*'),
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    professional_school TEXT NOT NULL DEFAULT '',
    academic_program TEXT NOT NULL DEFAULT '',
    faculty TEXT NOT NULL DEFAULT '',
    access_modality_id INTEGER NOT NULL REFERENCES access_modalities(id) ON DELETE RESTRICT,
    is_beneficiary INTEGER NOT NULL DEFAULT 0 CHECK (is_beneficiary IN (0, 1)),
    eligible_breakfast INTEGER NOT NULL DEFAULT 0 CHECK (eligible_breakfast IN (0, 1)),
    eligible_lunch INTEGER NOT NULL DEFAULT 0 CHECK (eligible_lunch IN (0, 1)),
    eligible_dinner INTEGER NOT NULL DEFAULT 0 CHECK (eligible_dinner IN (0, 1)),
    annotations TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_students_full_name ON students(last_name, first_name);
CREATE INDEX idx_students_modality ON students(access_modality_id);

CREATE TABLE operators (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    window_name TEXT NOT NULL UNIQUE,
    can_view_reports INTEGER NOT NULL DEFAULT 1 CHECK (can_view_reports IN (0, 1)),
    active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1))
);

CREATE TABLE service_schedules (
    id INTEGER PRIMARY KEY,
    service_date TEXT NOT NULL,
    meal_type TEXT NOT NULL CHECK (meal_type IN ('breakfast', 'lunch', 'dinner')),
    start_time TEXT NOT NULL,
    end_time TEXT NOT NULL,
    is_enabled INTEGER NOT NULL DEFAULT 1 CHECK (is_enabled IN (0, 1)),
    free_mode_enabled INTEGER NOT NULL DEFAULT 0 CHECK (free_mode_enabled IN (0, 1)),
    UNIQUE(service_date, meal_type),
    CHECK (end_time > start_time)
);
CREATE INDEX idx_schedule_lookup ON service_schedules(service_date, meal_type, is_enabled);

CREATE TABLE meal_registrations (
    id INTEGER PRIMARY KEY,
    schedule_id INTEGER NOT NULL REFERENCES service_schedules(id) ON DELETE RESTRICT,
    student_id INTEGER REFERENCES students(id) ON DELETE RESTRICT,
    registration_type TEXT NOT NULL CHECK (registration_type IN ('beneficiary', 'free')),
    free_name TEXT NOT NULL DEFAULT '',
    free_identifier TEXT NOT NULL DEFAULT '',
    window_name TEXT NOT NULL,
    registered_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (
        (registration_type = 'beneficiary' AND student_id IS NOT NULL AND free_name = '') OR
        (registration_type = 'free' AND student_id IS NULL AND length(trim(free_name)) > 0)
    ),
    UNIQUE(schedule_id, student_id)
);
CREATE INDEX idx_registration_type ON meal_registrations(schedule_id, registration_type);
CREATE INDEX idx_registration_window ON meal_registrations(window_name, registered_at);

CREATE TABLE meal_attempt_logs (
    id INTEGER PRIMARY KEY,
    raw_identifier TEXT NOT NULL,
    meal_type TEXT NOT NULL CHECK (meal_type IN ('breakfast', 'lunch', 'dinner')),
    student_id INTEGER REFERENCES students(id) ON DELETE SET NULL,
    captured_first_name TEXT NOT NULL DEFAULT '',
    captured_last_name TEXT NOT NULL DEFAULT '',
    captured_dni TEXT NOT NULL DEFAULT '',
    result TEXT NOT NULL CHECK (result IN ('not_found', 'beneficiary_ok', 'free_ok', 'already_registered', 'outside_window', 'not_eligible', 'no_schedule', 'error')),
    detail TEXT NOT NULL DEFAULT '',
    window_name TEXT NOT NULL DEFAULT '',
    operator_id INTEGER REFERENCES operators(id) ON DELETE SET NULL,
    registered INTEGER NOT NULL DEFAULT 0 CHECK (registered IN (0, 1)),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_attempt_result_date ON meal_attempt_logs(result, created_at);
CREATE INDEX idx_attempt_student_date ON meal_attempt_logs(student_id, created_at);
CREATE INDEX idx_attempt_identifier ON meal_attempt_logs(raw_identifier);

CREATE TABLE provisional_categories (
    id INTEGER PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE provisional_students (
    id INTEGER PRIMARY KEY,
    dni TEXT CHECK (dni IS NULL OR (length(dni) = 8 AND dni NOT GLOB '*[^0-9]*')),
    student_code TEXT,
    first_name TEXT NOT NULL DEFAULT '',
    last_name TEXT NOT NULL DEFAULT '',
    category_id INTEGER NOT NULL REFERENCES provisional_categories(id) ON DELETE RESTRICT,
    meal_type TEXT CHECK (meal_type IS NULL OR meal_type IN ('breakfast', 'lunch', 'dinner')),
    registration_date TEXT,
    notes TEXT NOT NULL DEFAULT '' CHECK (length(notes) <= 1000),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK ((dni IS NOT NULL AND dni <> '') OR (student_code IS NOT NULL AND student_code <> '')),
    CHECK ((meal_type IS NULL AND registration_date IS NULL) OR (meal_type IS NOT NULL AND registration_date IS NOT NULL))
);
CREATE UNIQUE INDEX idx_provisional_dni_service ON provisional_students(dni, meal_type, registration_date) WHERE dni IS NOT NULL;
CREATE UNIQUE INDEX idx_provisional_code_service ON provisional_students(student_code, meal_type, registration_date) WHERE student_code IS NOT NULL;
