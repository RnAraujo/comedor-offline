package reports

import (
	"bytes"
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"edu.unap.comedor/internal/domain/entities"
	"edu.unap.comedor/internal/domain/repository"
)

type fakeReportRepository struct {
	repository.ReportRepository
	details []entities.AttendanceDetail
	calls   int
	gotDate time.Time
	gotMeal entities.MealType
}

func (f *fakeReportRepository) AttendanceDetails(_ context.Context, date time.Time, meal entities.MealType) ([]entities.AttendanceDetail, error) {
	f.calls++
	f.gotDate = date
	f.gotMeal = meal
	return f.details, nil
}

func TestExportAttendanceCSVWritesAllAttendanceKinds(t *testing.T) {
	at := func(hour, minute int) time.Time {
		return time.Date(2026, 12, 19, hour, minute, 5, 0, time.Local)
	}
	repo := &fakeReportRepository{details: []entities.AttendanceDetail{
		{
			RegistrationID: 10, RegisteredAt: at(12, 1), Meal: entities.MealLunch,
			RegistrationType: entities.RegistrationBeneficiary, WindowName: "venta 001",
			DNI: "12345678", StudentCode: "2026001", FirstName: "Ana, María", LastName: "Pérez",
			ProfessionalSchool: "Medicina", AcademicProgram: "Pregrado", Faculty: "Salud",
			AccessModality: "Regular",
		},
		{
			RegistrationID: 11, RegisteredAt: at(12, 2), Meal: entities.MealLunch,
			RegistrationType: entities.RegistrationFree, WindowName: "venta 001",
			DNI: "87654321", StudentCode: "2026002", FirstName: "Luis", LastName: "Quispe",
			AccessModality: "Egresado",
		},
		{
			RegistrationID: 12, RegisteredAt: at(12, 3), Meal: entities.MealLunch,
			RegistrationType: entities.RegistrationFree, Provisional: true, WindowName: "venta 002",
			DNI: "11112222", StudentCode: "EXT-9", FirstName: "Rosa", LastName: "Mamani",
			ProvisionalCategory: "Invitado",
		},
	}}
	service := NewService(repo)
	dir := filepath.Join(t.TempDir(), "exports")
	date := time.Date(2026, 12, 19, 0, 0, 0, 0, time.Local)

	result, err := service.ExportAttendanceCSV(context.Background(), date, entities.MealLunch, dir)
	if err != nil {
		t.Fatalf("ExportAttendanceCSV returned error: %v", err)
	}
	if result.Count != 3 {
		t.Fatalf("expected count 3, got %d", result.Count)
	}
	if repo.calls != 1 || repo.gotMeal != entities.MealLunch || repo.gotDate.Format("2006-01-02") != "2026-12-19" {
		t.Fatalf("unexpected repository call: calls=%d meal=%s date=%s", repo.calls, repo.gotMeal, repo.gotDate.Format("2006-01-02"))
	}
	wantPath := filepath.Join(dir, "atenciones_2026-12-19_almuerzo.csv")
	if result.Path != wantPath {
		t.Fatalf("expected path %q, got %q", wantPath, result.Path)
	}
	content, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read exported file: %v", err)
	}
	if !bytes.HasPrefix(content, []byte("\ufeff")) {
		t.Fatalf("expected UTF-8 BOM at start of CSV")
	}
	records, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(content, []byte("\ufeff")))).ReadAll()
	if err != nil {
		t.Fatalf("parse exported CSV: %v", err)
	}
	if len(records) != 4 {
		t.Fatalf("expected header plus 3 rows, got %d rows", len(records))
	}
	if len(records[0]) != len(exportHeaders) {
		t.Fatalf("header column count mismatch: %v", records[0])
	}
	if records[1][3] != "Beneficiario" || records[1][6] != "Pérez" || records[1][7] != "Ana, María" || records[1][2] != "Almuerzo" {
		t.Fatalf("unexpected beneficiary row: %v", records[1])
	}
	if records[2][3] != "Libre" || records[2][11] != "Egresado" {
		t.Fatalf("unexpected free row: %v", records[2])
	}
	if records[3][3] != "Provisional" || records[3][12] != "Invitado" || records[3][13] != "venta 002" {
		t.Fatalf("unexpected provisional row: %v", records[3])
	}
}

func TestExportAttendanceCSVMealFileNames(t *testing.T) {
	cases := []struct {
		meal entities.MealType
		slug string
	}{
		{entities.MealBreakfast, "desayuno"},
		{entities.MealLunch, "almuerzo"},
		{entities.MealDinner, "cena"},
	}
	date := time.Date(2026, 12, 19, 0, 0, 0, 0, time.Local)
	for _, tc := range cases {
		t.Run(tc.slug, func(t *testing.T) {
			service := NewService(&fakeReportRepository{})
			dir := t.TempDir()
			result, err := service.ExportAttendanceCSV(context.Background(), date, tc.meal, dir)
			if err != nil {
				t.Fatalf("ExportAttendanceCSV returned error: %v", err)
			}
			if filepath.Base(result.Path) != "atenciones_2026-12-19_"+tc.slug+".csv" {
				t.Fatalf("unexpected file name %q", filepath.Base(result.Path))
			}
			content, err := os.ReadFile(result.Path)
			if err != nil {
				t.Fatalf("read exported file: %v", err)
			}
			lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(string(content), "\ufeff")), "\n")
			if len(lines) != 1 {
				t.Fatalf("expected only header for empty report, got %d lines", len(lines))
			}
		})
	}
}

func TestExportAttendanceCSVRejectsInvalidMeal(t *testing.T) {
	repo := &fakeReportRepository{}
	service := NewService(repo)
	if _, err := service.ExportAttendanceCSV(context.Background(), time.Now(), entities.MealType("snack"), t.TempDir()); err == nil {
		t.Fatal("expected error for invalid meal type")
	}
	if repo.calls != 0 {
		t.Fatal("repository should not be queried for invalid meal type")
	}
}
