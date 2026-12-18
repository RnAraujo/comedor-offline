ALTER TABLE meal_registrations ADD COLUMN provisional_category_id INTEGER REFERENCES provisional_categories(id) ON DELETE RESTRICT;
UPDATE meal_registrations SET provisional_category_id = (
    SELECT category_id FROM provisional_students WHERE provisional_students.id = meal_registrations.provisional_student_id
) WHERE provisional_student_id IS NOT NULL;

CREATE TABLE provisional_students_new (
    id INTEGER PRIMARY KEY,
    dni TEXT CHECK (dni IS NULL OR (length(dni) = 8 AND dni NOT GLOB '*[^0-9]*')),
    student_code TEXT,
    first_name TEXT NOT NULL DEFAULT '',
    last_name TEXT NOT NULL DEFAULT '',
    meal_type TEXT CHECK (meal_type IS NULL OR meal_type IN ('breakfast', 'lunch', 'dinner')),
    registration_date TEXT,
    notes TEXT NOT NULL DEFAULT '' CHECK (length(notes) <= 1000),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK ((dni IS NOT NULL AND dni <> '') OR (student_code IS NOT NULL AND student_code <> '')),
    CHECK ((meal_type IS NULL AND registration_date IS NULL) OR (meal_type IS NOT NULL AND registration_date IS NOT NULL))
);

INSERT INTO provisional_students_new (id, dni, student_code, first_name, last_name, meal_type, registration_date, notes, created_at, updated_at)
SELECT id, dni, student_code, first_name, last_name, meal_type, registration_date, notes, created_at, updated_at FROM provisional_students;

DROP TABLE provisional_students;
ALTER TABLE provisional_students_new RENAME TO provisional_students;
CREATE INDEX idx_provisional_dni_service ON provisional_students(dni, meal_type, registration_date);
CREATE INDEX idx_provisional_code_service ON provisional_students(student_code, meal_type, registration_date);

CREATE INDEX idx_registration_provisional_category ON meal_registrations(provisional_category_id, schedule_id) WHERE provisional_category_id IS NOT NULL;
