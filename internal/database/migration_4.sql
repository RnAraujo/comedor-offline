ALTER TABLE meal_registrations ADD COLUMN provisional_student_id INTEGER REFERENCES provisional_students(id) ON DELETE RESTRICT;
CREATE UNIQUE INDEX idx_registration_provisional_schedule ON meal_registrations(schedule_id, provisional_student_id) WHERE provisional_student_id IS NOT NULL;
