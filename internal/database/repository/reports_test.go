package repository_test

import (
	"context"
	"testing"
	"time"

	"edu.unap.comedor/internal/database"
	"edu.unap.comedor/internal/database/repository"
	"edu.unap.comedor/internal/domain/entities"
)

func TestAttendanceDetailsFiltersByDateAndMeal(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	setup := []string{
		`INSERT INTO access_modalities (id, alias, name) VALUES (1, 'REG', 'Regular')`,
		`INSERT INTO students (id, student_code, dni, first_name, last_name, faculty, access_modality_id, is_beneficiary, eligible_lunch)
VALUES (1, '2026001', '12345678', 'Ana', 'Pérez', 'Salud', 1, 1, 1)`,
		`INSERT INTO provisional_categories (id, code, name) VALUES (1, 'INV', 'Invitado')`,
		`INSERT INTO provisional_students (id, dni, first_name, last_name, meal_type, registration_date)
VALUES (1, '11112222', 'Rosa', 'Mamani', 'lunch', '2026-12-19')`,
		`INSERT INTO service_schedules (id, service_date, meal_type, start_time, end_time, is_enabled)
VALUES (1, '2026-12-19', 'lunch', '12:00:00', '14:00:00', 1), (2, '2026-12-19', 'dinner', '18:00:00', '20:00:00', 1),
       (3, '2026-12-20', 'lunch', '12:00:00', '14:00:00', 1)`,
		`INSERT INTO meal_registrations (id, schedule_id, student_id, registration_type, window_name, registered_at)
VALUES (1, 1, 1, 'beneficiary', 'venta 001', '2026-12-19 12:10:00')`,
		`INSERT INTO meal_registrations (id, schedule_id, provisional_student_id, provisional_category_id, registration_type, free_name, free_identifier, window_name, registered_at)
VALUES (2, 1, 1, 1, 'free', 'Rosa Mamani', '11112222', 'venta 002', '2026-12-19 12:20:00')`,
		`INSERT INTO meal_registrations (id, schedule_id, student_id, registration_type, window_name, registered_at)
VALUES (3, 2, 1, 'beneficiary', 'venta 001', '2026-12-19 18:10:00'),
       (4, 3, 1, 'beneficiary', 'venta 001', '2026-12-20 12:10:00')`,
	}
	for _, statement := range setup {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("setup failed: %v\n%s", err, statement)
		}
	}

	repo := repository.NewReportsRepository(db)
	date := time.Date(2026, 12, 19, 0, 0, 0, 0, time.Local)
	items, err := repo.AttendanceDetails(context.Background(), date, entities.MealLunch)
	if err != nil {
		t.Fatalf("AttendanceDetails returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 lunch attendances for 2026-12-19, got %d", len(items))
	}
	first, second := items[0], items[1]
	if first.RegistrationID != 1 || first.Provisional || first.RegistrationType != entities.RegistrationBeneficiary ||
		first.DNI != "12345678" || first.StudentCode != "2026001" || first.LastName != "Pérez" ||
		first.AccessModality != "Regular" || first.WindowName != "venta 001" {
		t.Fatalf("unexpected beneficiary detail: %+v", first)
	}
	if second.RegistrationID != 2 || !second.Provisional || second.RegistrationType != entities.RegistrationFree ||
		second.DNI != "11112222" || second.FirstName != "Rosa" || second.LastName != "Mamani" ||
		second.ProvisionalCategory != "Invitado" || second.WindowName != "venta 002" {
		t.Fatalf("unexpected provisional detail: %+v", second)
	}
}
