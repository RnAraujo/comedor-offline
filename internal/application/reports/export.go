package reports

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"edu.unap.comedor/internal/domain/entities"
)

// ExportResult describes a generated attendance CSV file.
type ExportResult struct {
	Path  string
	Count int
}

var exportHeaders = []string{
	"Registro", "Fecha y hora", "Servicio", "Tipo de atención", "DNI",
	"Código universitario", "Apellidos", "Nombres", "Escuela profesional",
	"Programa académico", "Facultad", "Modalidad de acceso",
	"Categoría provisional", "Ventanilla",
}

// ExportAttendanceCSV writes all attendances for a date and meal to a UTF-8 CSV file.
func (s *Service) ExportAttendanceCSV(ctx context.Context, date time.Time, meal entities.MealType, directory string) (ExportResult, error) {
	mealSlug, mealLabel, ok := exportMeal(meal)
	if !ok {
		return ExportResult{}, fmt.Errorf("servicio no válido: %q", meal)
	}
	directory = strings.TrimSpace(directory)
	if directory == "" {
		return ExportResult{}, fmt.Errorf("configure storage.export_path para exportar reportes")
	}
	items, err := s.reports.AttendanceDetails(ctx, date, meal)
	if err != nil {
		return ExportResult{}, fmt.Errorf("load attendance details: %w", err)
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return ExportResult{}, fmt.Errorf("create export directory: %w", err)
	}

	var buffer bytes.Buffer
	buffer.WriteString("\ufeff")
	writer := csv.NewWriter(&buffer)
	writer.UseCRLF = true
	if err := writer.Write(exportHeaders); err != nil {
		return ExportResult{}, fmt.Errorf("write CSV header: %w", err)
	}
	for _, item := range items {
		record := []string{
			fmt.Sprintf("%d", item.RegistrationID),
			item.RegisteredAt.Local().Format("2006-01-02 15:04:05"),
			mealLabel,
			attendanceKind(item),
			item.DNI,
			item.StudentCode,
			item.LastName,
			item.FirstName,
			item.ProfessionalSchool,
			item.AcademicProgram,
			item.Faculty,
			item.AccessModality,
			item.ProvisionalCategory,
			item.WindowName,
		}
		if err := writer.Write(record); err != nil {
			return ExportResult{}, fmt.Errorf("write CSV record: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return ExportResult{}, fmt.Errorf("flush CSV: %w", err)
	}

	name := fmt.Sprintf("atenciones_%s_%s.csv", date.Format("2006-01-02"), mealSlug)
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
		return ExportResult{}, fmt.Errorf("write CSV file: %w", err)
	}
	return ExportResult{Path: path, Count: len(items)}, nil
}

func exportMeal(meal entities.MealType) (string, string, bool) {
	switch meal {
	case entities.MealBreakfast:
		return "desayuno", "Desayuno", true
	case entities.MealLunch:
		return "almuerzo", "Almuerzo", true
	case entities.MealDinner:
		return "cena", "Cena", true
	default:
		return "", "", false
	}
}

func attendanceKind(item entities.AttendanceDetail) string {
	if item.Provisional {
		return "Provisional"
	}
	switch item.RegistrationType {
	case entities.RegistrationBeneficiary:
		return "Beneficiario"
	case entities.RegistrationFree:
		return "Libre"
	default:
		return string(item.RegistrationType)
	}
}
