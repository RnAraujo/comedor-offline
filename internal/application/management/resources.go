package management

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"edu.unap.comedor/internal/domain/entities"
)

// Resource identifies a data set that can be maintained from the application.
type Resource string

const (
	ResourceStudents              Resource = "students"
	ResourceModalities            Resource = "modalities"
	ResourceSchedules             Resource = "schedules"
	ResourceOperators             Resource = "operators"
	ResourceProvisionalCategories Resource = "provisional_categories"
	ResourceProvisionalStudents   Resource = "provisional_students"
)

// ResourceInfo describes a maintenance option.
type ResourceInfo struct {
	Key   Resource
	Title string
}

// Record is a compact row for the maintenance list.
type Record struct {
	ID           int64
	Title        string
	Description  string
	CreatedAt    time.Time
	GeneratedKey string
	HasStatus    bool
	Enabled      bool
	DNI          string
	Code         string
}

// Page contains one bounded list page and its total record count.
type Page struct {
	Records []Record
	Number  int
	Size    int
	Total   int
}

// Field describes a simple text form field.
type Field struct {
	Key   string
	Label string
	Value string
}

// Resources returns the editable resource list in display order.
func Resources() []ResourceInfo {
	return []ResourceInfo{
		{Key: ResourceStudents, Title: "Estudiantes"},
		{Key: ResourceModalities, Title: "Modalidades de acceso"},
		{Key: ResourceSchedules, Title: "Horarios de servicio"},
		{Key: ResourceOperators, Title: "Operadores"},
		{Key: ResourceProvisionalCategories, Title: "Categorías provisionales"},
		{Key: ResourceProvisionalStudents, Title: "Comensales provisionales"},
	}
}

// ListResource returns compact rows for a resource list screen.
func (s *Service) ListResource(ctx context.Context, resource Resource) ([]Record, error) {
	switch resource {
	case ResourceStudents:
		items, err := s.students.List(ctx)
		if err != nil {
			return nil, err
		}
		rows := make([]Record, 0, len(items))
		for _, item := range items {
			rows = append(rows, studentRecord(item))
		}
		return rows, nil
	case ResourceModalities:
		items, err := s.modalities.List(ctx)
		if err != nil {
			return nil, err
		}
		rows := make([]Record, 0, len(items))
		for _, item := range items {
			rows = append(rows, Record{ID: item.ID, Title: item.Name, Description: "Alias " + item.Alias, CreatedAt: item.CreatedAt, HasStatus: true, Enabled: item.IsActive})
		}
		return rows, nil
	case ResourceSchedules:
		items, err := s.schedules.List(ctx)
		if err != nil {
			return nil, err
		}
		rows := make([]Record, 0, len(items))
		for _, item := range items {
			rows = append(rows, Record{ID: item.ID, Title: string(item.Meal) + " · " + item.ServiceDate.Format("2006-01-02"), Description: item.StartTime.Format("15:04") + "–" + item.EndTime.Format("15:04"), HasStatus: true, Enabled: item.IsEnabled})
		}
		return rows, nil
	case ResourceOperators:
		items, err := s.operators.List(ctx)
		if err != nil {
			return nil, err
		}
		rows := make([]Record, 0, len(items))
		for _, item := range items {
			rows = append(rows, Record{ID: item.ID, Title: item.Name, Description: item.Username + " · " + item.Role + " · Ventanilla " + item.WindowName, HasStatus: true, Enabled: item.Active})
		}
		return rows, nil
	case ResourceProvisionalCategories:
		items, err := s.categories.ListCategories(ctx)
		if err != nil {
			return nil, err
		}
		rows := make([]Record, 0, len(items))
		for _, item := range items {
			rows = append(rows, Record{ID: item.ID, Title: item.Name, Description: "Código " + item.Code, HasStatus: true, Enabled: item.IsActive})
		}
		return rows, nil
	case ResourceProvisionalStudents:
		items, err := s.provisionals.ListProvisional(ctx)
		if err != nil {
			return nil, err
		}
		rows := make([]Record, 0, len(items))
		for _, item := range items {
			title := strings.TrimSpace(item.FirstName + " " + item.LastName)
			if title == "" {
				title = firstNonEmpty(item.DNI, item.StudentCode)
			}
			rows = append(rows, Record{ID: item.ID, Title: title, Description: "DNI " + firstNonEmpty(item.DNI, "—") + " · Código " + firstNonEmpty(item.StudentCode, "—")})
		}
		return rows, nil
	default:
		return nil, fmt.Errorf("unknown management resource %q", resource)
	}
}

// ListResourcePage returns a bounded page for the administration screen.
func (s *Service) ListResourcePage(ctx context.Context, resource Resource, page, pageSize int) (Page, error) {
	if page < 0 {
		page = 0
	}
	if pageSize <= 0 {
		pageSize = 100
	}
	if pageSize > 200 {
		pageSize = 200
	}
	if resource == ResourceStudents {
		items, total, err := s.students.ListPage(ctx, page, pageSize)
		if err != nil {
			return Page{}, err
		}
		last := 0
		if total > 0 {
			last = (total - 1) / pageSize
		}
		if page > last {
			page = last
		}
		records := make([]Record, 0, len(items))
		for _, item := range items {
			records = append(records, studentRecord(item))
		}
		return Page{Records: records, Number: page, Size: pageSize, Total: total}, nil
	}
	items, err := s.ListResource(ctx, resource)
	if err != nil {
		return Page{}, err
	}
	sort.SliceStable(items, func(i, j int) bool {
		left, right := strings.ToLower(strings.TrimSpace(items[i].Title)), strings.ToLower(strings.TrimSpace(items[j].Title))
		if left == right {
			return items[i].ID < items[j].ID
		}
		return left < right
	})
	total := len(items)
	last := 0
	if total > 0 {
		last = (total - 1) / pageSize
	}
	if page > last {
		page = last
	}
	start := page * pageSize
	end := start + pageSize
	if end > total {
		end = total
	}
	return Page{Records: items[start:end], Number: page, Size: pageSize, Total: total}, nil
}

// SearchStudentPage finds students by a DNI or university-code substring.
func (s *Service) SearchStudentPage(ctx context.Context, query string, page, pageSize int) (Page, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	if pageSize > 200 {
		pageSize = 200
	}
	items, total, err := s.students.SearchPage(ctx, strings.TrimSpace(query), page, pageSize)
	if err != nil {
		return Page{}, err
	}
	records := make([]Record, 0, len(items))
	for _, item := range items {
		records = append(records, studentRecord(item))
	}
	return Page{Records: records, Number: page, Size: pageSize, Total: total}, nil
}

func studentRecord(item entities.Student) Record {
	enabled := item.IsBeneficiary && (item.EligibleBreakfast || item.EligibleLunch || item.EligibleDinner)
	return Record{
		ID: item.ID, Title: strings.TrimSpace(item.LastName + ", " + item.FirstName),
		Description: "DNI " + item.DNI + " · Código " + item.Code,
		HasStatus:   true, Enabled: enabled, DNI: item.DNI, Code: item.Code,
	}
}

// FormFields returns blank fields for creation or a populated record for editing.
func (s *Service) FormFields(ctx context.Context, resource Resource, id int64) ([]Field, error) {
	if id == 0 {
		return blankFields(resource), nil
	}
	switch resource {
	case ResourceStudents:
		item, err := s.students.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		return fields(map[string]string{"student_code": item.Code, "dni": item.DNI, "first_name": item.FirstName, "last_name": item.LastName, "professional_school": item.ProfessionalSchool, "academic_program": item.AcademicProgram, "faculty": item.Faculty, "access_modality_id": strconv.FormatInt(item.AccessModalityID, 10), "is_beneficiary": strconv.FormatBool(item.IsBeneficiary), "eligible_breakfast": strconv.FormatBool(item.EligibleBreakfast), "eligible_lunch": strconv.FormatBool(item.EligibleLunch), "eligible_dinner": strconv.FormatBool(item.EligibleDinner), "annotations": item.Annotations}, ResourceStudents), nil
	case ResourceModalities:
		item, err := s.modalities.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		return fields(map[string]string{"alias": item.Alias, "name": item.Name, "description": item.Description, "is_active": strconv.FormatBool(item.IsActive)}, ResourceModalities), nil
	case ResourceSchedules:
		item, err := s.schedules.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		return fields(map[string]string{"service_date": item.ServiceDate.Format("2006-01-02"), "meal": string(item.Meal), "start_time": item.StartTime.Format("15:04"), "end_time": item.EndTime.Format("15:04"), "is_enabled": strconv.FormatBool(item.IsEnabled), "free_mode_enabled": strconv.FormatBool(item.FreeModeEnabled)}, ResourceSchedules), nil
	case ResourceOperators:
		item, err := s.operators.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		return fields(map[string]string{"name": item.Name, "username": item.Username, "role": item.Role, "window_name": item.WindowName, "active": strconv.FormatBool(item.Active)}, ResourceOperators), nil
	case ResourceProvisionalCategories:
		item, err := s.categories.FindCategoryByID(ctx, id)
		if err != nil {
			return nil, err
		}
		return fields(map[string]string{"code": item.Code, "name": item.Name, "description": item.Description, "is_active": strconv.FormatBool(item.IsActive)}, ResourceProvisionalCategories), nil
	case ResourceProvisionalStudents:
		item, err := s.provisionals.FindProvisionalByID(ctx, id)
		if err != nil {
			return nil, err
		}
		meal, registrationDate := "", ""
		if item.Meal != nil {
			meal = string(*item.Meal)
		}
		if item.RegistrationDate != nil {
			registrationDate = item.RegistrationDate.Format("2006-01-02")
		}
		return fields(map[string]string{"dni": item.DNI, "student_code": item.StudentCode, "first_name": item.FirstName, "last_name": item.LastName, "meal": meal, "registration_date": registrationDate, "notes": item.Notes}, ResourceProvisionalStudents), nil
	default:
		return nil, fmt.Errorf("unknown management resource %q", resource)
	}
}

// SaveResource creates a record when id is zero and updates it otherwise.
func (s *Service) SaveResource(ctx context.Context, resource Resource, id int64, values map[string]string) (Record, error) {
	parseErr := func(err error) (Record, error) { return Record{}, err }
	text := func(key string) string {
		clean := strings.Map(func(character rune) rune {
			if unicode.IsControl(character) {
				return -1
			}
			return character
		}, values[key])
		return strings.TrimSpace(clean)
	}
	boolean := func(key string) (bool, error) { return strconv.ParseBool(text(key)) }
	switch resource {
	case ResourceStudents:
		modalityID, err := strconv.ParseInt(text("access_modality_id"), 10, 64)
		if err != nil {
			return parseErr(fmt.Errorf("access modality ID: %w", err))
		}
		isBeneficiary, err := boolean("is_beneficiary")
		if err != nil {
			return parseErr(err)
		}
		breakfast, err := boolean("eligible_breakfast")
		if err != nil {
			return parseErr(err)
		}
		lunch, err := boolean("eligible_lunch")
		if err != nil {
			return parseErr(err)
		}
		dinner, err := boolean("eligible_dinner")
		if err != nil {
			return parseErr(err)
		}
		item := entities.Student{ID: id, Code: text("student_code"), DNI: text("dni"), FirstName: text("first_name"), LastName: text("last_name"), ProfessionalSchool: text("professional_school"), AcademicProgram: text("academic_program"), Faculty: text("faculty"), AccessModalityID: modalityID, IsBeneficiary: isBeneficiary, EligibleBreakfast: breakfast, EligibleLunch: lunch, EligibleDinner: dinner, Annotations: text("annotations")}
		var saved entities.Student
		if id == 0 {
			saved, err = s.CreateStudent(ctx, item)
		} else {
			saved, err = s.UpdateStudent(ctx, item)
		}
		if err != nil {
			return parseErr(err)
		}
		return Record{ID: saved.ID, Title: strings.TrimSpace(saved.FirstName + " " + saved.LastName), Description: "DNI " + saved.DNI + " · Código " + saved.Code}, nil
	case ResourceModalities:
		active, err := boolean("is_active")
		if err != nil {
			return parseErr(err)
		}
		item := entities.AccessModality{ID: id, Alias: text("alias"), Name: text("name"), Description: text("description"), IsActive: active}
		var saved entities.AccessModality
		if id == 0 {
			saved, err = s.CreateModality(ctx, item)
		} else {
			saved, err = s.UpdateModality(ctx, item)
		}
		if err != nil {
			return parseErr(err)
		}
		return Record{ID: saved.ID, Title: saved.Name, Description: "Alias " + saved.Alias}, nil
	case ResourceSchedules:
		date, err := time.ParseInLocation("2006-01-02", text("service_date"), time.Local)
		if err != nil {
			return parseErr(fmt.Errorf("service date: %w", err))
		}
		start, err := time.ParseInLocation("15:04", text("start_time"), time.Local)
		if err != nil {
			return parseErr(fmt.Errorf("start time: %w", err))
		}
		end, err := time.ParseInLocation("15:04", text("end_time"), time.Local)
		if err != nil {
			return parseErr(fmt.Errorf("end time: %w", err))
		}
		enabled, err := boolean("is_enabled")
		if err != nil {
			return parseErr(err)
		}
		freeEnabled, err := boolean("free_mode_enabled")
		if err != nil {
			return parseErr(err)
		}
		item := entities.ServiceSchedule{ID: id, ServiceDate: date, Meal: entities.MealType(text("meal")), StartTime: start, EndTime: end, IsEnabled: enabled, FreeModeEnabled: freeEnabled}
		var saved entities.ServiceSchedule
		if id == 0 {
			saved, err = s.CreateSchedule(ctx, item)
		} else {
			saved, err = s.UpdateSchedule(ctx, item)
		}
		if err != nil {
			return parseErr(err)
		}
		return Record{ID: saved.ID, Title: string(saved.Meal) + " · " + saved.ServiceDate.Format("2006-01-02"), Description: saved.StartTime.Format("15:04") + "–" + saved.EndTime.Format("15:04")}, nil
	case ResourceOperators:
		active, err := boolean("active")
		if err != nil {
			return parseErr(err)
		}
		role := text("role")
		if role == "" {
			role = entities.RoleRegistrar
		}
		key := text("access_key")
		generatedKey := ""
		var salt, hash []byte
		if key != "" && len([]rune(key)) < 10 {
			return parseErr(fmt.Errorf("access key must contain at least 10 characters"))
		}
		if id == 0 || key != "" {
			if key == "" {
				key, err = GenerateAccessKey()
				if err != nil {
					return parseErr(fmt.Errorf("generate access key: %w", err))
				}
				generatedKey = key
			}
			salt, hash, err = hashAccessKey(key)
			if err != nil {
				return parseErr(err)
			}
		}
		item := entities.Operator{ID: id, Name: text("name"), WindowName: text("window_name"), CanViewReports: role == entities.RoleAdmin, Active: active, Username: text("username"), Role: role, CredentialSalt: salt, CredentialHash: hash}
		var saved entities.Operator
		if id == 0 {
			saved, err = s.CreateOperator(ctx, item)
		} else {
			saved, err = s.UpdateOperator(ctx, item)
		}
		if err != nil {
			return parseErr(err)
		}
		return Record{ID: saved.ID, Title: saved.Name, Description: "Ventanilla " + saved.WindowName, GeneratedKey: generatedKey}, nil
	case ResourceProvisionalCategories:
		active, err := boolean("is_active")
		if err != nil {
			return parseErr(err)
		}
		item := entities.ProvisionalCategory{ID: id, Code: text("code"), Name: text("name"), Description: text("description"), IsActive: active}
		var saved entities.ProvisionalCategory
		if id == 0 {
			saved, err = s.CreateCategory(ctx, item)
		} else {
			saved, err = s.UpdateCategory(ctx, item)
		}
		if err != nil {
			return parseErr(err)
		}
		return Record{ID: saved.ID, Title: saved.Name, Description: "Código " + saved.Code}, nil
	case ResourceProvisionalStudents:
		item := entities.ProvisionalStudent{ID: id, DNI: text("dni"), StudentCode: text("student_code"), FirstName: text("first_name"), LastName: text("last_name"), Notes: text("notes")}
		if text("meal") != "" {
			meal := entities.MealType(text("meal"))
			item.Meal = &meal
		}
		if text("registration_date") != "" {
			date, err := time.ParseInLocation("2006-01-02", text("registration_date"), time.Local)
			if err != nil {
				return parseErr(fmt.Errorf("registration date: %w", err))
			}
			item.RegistrationDate = &date
		}
		var saved entities.ProvisionalStudent
		var err error
		if id == 0 {
			saved, err = s.CreateProvisionalStudent(ctx, item)
		} else {
			saved, err = s.UpdateProvisionalStudent(ctx, item)
		}
		if err != nil {
			return parseErr(err)
		}
		title := strings.TrimSpace(saved.FirstName + " " + saved.LastName)
		if title == "" {
			title = firstNonEmpty(saved.DNI, saved.StudentCode)
		}
		return Record{ID: saved.ID, Title: title, Description: "DNI " + firstNonEmpty(saved.DNI, "—") + " · Código " + firstNonEmpty(saved.StudentCode, "—")}, nil
	default:
		return Record{}, fmt.Errorf("unknown management resource %q", resource)
	}
}

// DeleteResource deletes an editable record, respecting database relationships.
func (s *Service) DeleteResource(ctx context.Context, resource Resource, id int64) error {
	switch resource {
	case ResourceStudents:
		return s.DeleteStudent(ctx, id)
	case ResourceModalities:
		return s.DeleteModality(ctx, id)
	case ResourceSchedules:
		return s.DeleteSchedule(ctx, id)
	case ResourceOperators:
		return s.DeleteOperator(ctx, id)
	case ResourceProvisionalCategories:
		return s.DeleteCategory(ctx, id)
	case ResourceProvisionalStudents:
		return s.DeleteProvisionalStudent(ctx, id)
	default:
		return fmt.Errorf("unknown management resource %q", resource)
	}
}

func blankFields(resource Resource) []Field {
	switch resource {
	case ResourceStudents:
		return fields(map[string]string{"is_beneficiary": "false", "eligible_breakfast": "false", "eligible_lunch": "false", "eligible_dinner": "false"}, resource)
	case ResourceModalities:
		return fields(map[string]string{"is_active": "true"}, resource)
	case ResourceSchedules:
		return fields(map[string]string{"service_date": time.Now().Format("2006-01-02"), "meal": "lunch", "start_time": "12:00", "end_time": "13:00", "is_enabled": "true", "free_mode_enabled": "false"}, resource)
	case ResourceOperators:
		return fields(map[string]string{"role": entities.RoleRegistrar, "active": "true"}, resource)
	case ResourceProvisionalCategories:
		return fields(map[string]string{"is_active": "true"}, resource)
	case ResourceProvisionalStudents:
		return fields(map[string]string{}, resource)
	default:
		return nil
	}
}

func fields(values map[string]string, resource Resource) []Field {
	keys := map[Resource][][2]string{
		ResourceStudents:              {{"student_code", "Código universitario"}, {"dni", "DNI (8 dígitos)"}, {"first_name", "Nombres"}, {"last_name", "Apellidos"}, {"professional_school", "Escuela profesional"}, {"academic_program", "Programa académico"}, {"faculty", "Facultad"}, {"access_modality_id", "ID de modalidad"}, {"is_beneficiary", "Es beneficiario (true/false)"}, {"eligible_breakfast", "Elegible desayuno (true/false)"}, {"eligible_lunch", "Elegible almuerzo (true/false)"}, {"eligible_dinner", "Elegible cena (true/false)"}, {"annotations", "Observaciones"}},
		ResourceModalities:            {{"alias", "Alias"}, {"name", "Nombre"}, {"description", "Descripción"}, {"is_active", "Activa (true/false)"}},
		ResourceSchedules:             {{"service_date", "Fecha (AAAA-MM-DD)"}, {"meal", "Servicio (breakfast/lunch/dinner)"}, {"start_time", "Hora inicio (HH:MM)"}, {"end_time", "Hora fin (HH:MM)"}, {"is_enabled", "Habilitado (true/false)"}, {"free_mode_enabled", "Registro libre (true/false)"}},
		ResourceOperators:             {{"name", "Nombre"}, {"username", "Usuario de acceso"}, {"role", "Rol (administrador/registrador)"}, {"window_name", "Ventanilla"}, {"access_key", "Nueva clave (vacío = generar)"}, {"active", "Activo (true/false)"}},
		ResourceProvisionalCategories: {{"code", "Código"}, {"name", "Nombre"}, {"description", "Descripción"}, {"is_active", "Activa (true/false)"}},
		ResourceProvisionalStudents:   {{"dni", "DNI (opcional, 8 dígitos)"}, {"student_code", "Código (opcional)"}, {"first_name", "Nombres"}, {"last_name", "Apellidos"}, {"meal", "Servicio opcional (breakfast/lunch/dinner)"}, {"registration_date", "Fecha opcional (AAAA-MM-DD)"}, {"notes", "Observaciones (máx. 1000 caracteres)"}},
	}
	result := make([]Field, 0, len(keys[resource]))
	for _, field := range keys[resource] {
		result = append(result, Field{Key: field[0], Label: field[1], Value: values[field[0]]})
	}
	return result
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
