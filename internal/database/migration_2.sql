CREATE TABLE students_new (
    id INTEGER PRIMARY KEY,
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

INSERT INTO students_new (
    id, student_code, dni, first_name, last_name, professional_school,
    academic_program, faculty, access_modality_id, is_beneficiary,
    eligible_breakfast, eligible_lunch, eligible_dinner, annotations,
    created_at, updated_at
)
SELECT
    id, student_code, dni, first_name, last_name, professional_school,
    academic_program, faculty, access_modality_id, is_beneficiary,
    eligible_breakfast, eligible_lunch, eligible_dinner, annotations,
    created_at, updated_at
FROM students;

DROP TABLE students;
ALTER TABLE students_new RENAME TO students;
CREATE INDEX idx_students_full_name ON students(last_name, first_name);
CREATE INDEX idx_students_modality ON students(access_modality_id);
