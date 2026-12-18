CREATE TABLE meal_registrations_new (
    id INTEGER PRIMARY KEY,
    schedule_id INTEGER NOT NULL REFERENCES service_schedules(id) ON DELETE RESTRICT,
    student_id INTEGER REFERENCES students(id) ON DELETE RESTRICT,
    provisional_student_id INTEGER REFERENCES provisional_students(id) ON DELETE RESTRICT,
    provisional_category_id INTEGER REFERENCES provisional_categories(id) ON DELETE RESTRICT,
    registration_type TEXT NOT NULL CHECK (registration_type IN ('beneficiary', 'free')),
    free_name TEXT NOT NULL DEFAULT '',
    free_identifier TEXT NOT NULL DEFAULT '',
    window_name TEXT NOT NULL,
    registered_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (
        (registration_type = 'beneficiary' AND student_id IS NOT NULL AND free_name = '') OR
        (registration_type = 'free' AND length(trim(free_name)) > 0)
    ),
    UNIQUE(schedule_id, student_id)
);
INSERT INTO meal_registrations_new
(id, schedule_id, student_id, provisional_student_id, provisional_category_id, registration_type, free_name, free_identifier, window_name, registered_at)
SELECT id, schedule_id, student_id, provisional_student_id, provisional_category_id, registration_type, free_name, free_identifier, window_name, registered_at
FROM meal_registrations;
DROP TABLE meal_registrations;
ALTER TABLE meal_registrations_new RENAME TO meal_registrations;
CREATE INDEX idx_registration_type ON meal_registrations(schedule_id, registration_type);
CREATE INDEX idx_registration_window ON meal_registrations(window_name, registered_at);
CREATE UNIQUE INDEX idx_registration_provisional_schedule ON meal_registrations(schedule_id, provisional_student_id) WHERE provisional_student_id IS NOT NULL;
CREATE INDEX idx_registration_provisional_category ON meal_registrations(provisional_category_id, schedule_id) WHERE provisional_category_id IS NOT NULL;
