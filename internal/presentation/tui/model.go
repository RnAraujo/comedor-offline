package tui

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"edu.unap.comedor/internal/application/attendance"
	"edu.unap.comedor/internal/application/management"
	"edu.unap.comedor/internal/application/reports"
	"edu.unap.comedor/internal/config"
	"edu.unap.comedor/internal/domain/entities"
)

type tickMsg time.Time

type scheduleMsg struct {
	schedule entities.ServiceSchedule
	err      error
}

type attendanceMsg struct {
	result attendance.Result
	err    error
}

type provisionalChoicesMsg struct {
	categories []entities.ProvisionalCategory
	schedules  []entities.ServiceSchedule
	err        error
}

type provisionalLookupMsg struct {
	student entities.Student
	err     error
}

type reportsMsg struct {
	summary reports.Summary
	err     error
}

type servedStudentsMsg struct {
	date  time.Time
	meal  *entities.MealType
	items []entities.StudentAttendanceReport
	err   error
}

type attendanceExportMsg struct {
	date  time.Time
	meal  entities.MealType
	path  string
	count int
	err   error
}

type authStateMsg struct {
	needsBootstrap bool
	accessKey      string
	username       string
	err            error
}

type loginMsg struct {
	operator entities.Operator
	err      error
}

type adminListMsg struct {
	resource management.Resource
	page     management.Page
	err      error
}

type adminFormMsg struct {
	resource management.Resource
	id       int64
	fields   []management.Field
	detail   bool
	err      error
}

type adminSavedMsg struct {
	record management.Record
	err    error
}

type adminDeletedMsg struct{ err error }

const (
	adminResourcesPage = "resources"
	adminListPage      = "list"
	adminFormPage      = "form"
	adminDetailPage    = "detail"
	adminDeletePage    = "delete"
)

type Model struct {
	config            *config.Config
	attendance        *attendance.Service
	management        *management.Service
	reports           *reports.Service
	search            []rune
	freeID            []rune
	freeMode          bool
	freeBusy          bool
	freeFocus         int
	freeCategoryIndex int
	freeMealIndex     int
	freeCategories    []entities.ProvisionalCategory
	freeSchedules     []entities.ServiceSchedule
	freeStudent       *entities.Student
	freeLookupBusy    bool
	keys              keyMap
	now               time.Time
	width             int
	height            int
	status            string
	loginMode         bool
	loginUser         []rune
	loginKey          []rune
	loginKeyFocus     bool
	loginError        string
	bootstrapKey      string
	bootstrapUsername string
	operator          *entities.Operator
	active            *entities.ServiceSchedule
	lastResult        *attendance.Result
	reportMode        bool
	currentReportMode bool
	reportData        *reports.Summary
	reportError       string
	reportBusy        bool
	reportOffset      int
	servedMode        bool
	servedDetailMode  bool
	servedDate        time.Time
	servedMeal        *entities.MealType
	servedItems       []entities.StudentAttendanceReport
	servedIndex       int
	servedBusy        bool
	servedError       string
	servedExporting   bool
	servedNotice      string
	servedNoticeError bool
	adminMode         bool
	adminPage         string
	adminResource     management.Resource
	adminSearch       []rune
	adminSearchMode   bool
	adminIndex        int
	adminRecords      []management.Record
	adminPageNumber   int
	adminPageSize     int
	adminTotal        int
	adminFields       []management.Field
	adminField        int
	adminID           int64
	adminBusy         bool
	adminStatus       string
	busy              bool
	quitting          bool
}

type keyMap struct {
	exit, search, free, reports, settings, backup, currentReport, served key.Binding
}

var (
	titleStyle               = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F4F4F5")).Background(lipgloss.Color("#14532D")).Padding(0, 2)
	labelStyle               = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#15803D"))
	mutedStyle               = lipgloss.NewStyle().Foreground(lipgloss.Color("#71717A"))
	boxStyle                 = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#4D7C5A")).Padding(1, 2)
	sectionStyle             = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#166534"))
	inputStyle               = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#86A98D")).Padding(0, 1)
	focusInputStyle          = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#16A34A")).Padding(0, 1)
	keyStyle                 = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#166534")).Background(lipgloss.Color("#DCFCE7")).Padding(0, 1)
	selectedStyle            = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2563EB"))
	rowSelectedStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2563EB"))
	rowDisabledSelectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2563EB"))
	statusStyle              = lipgloss.NewStyle().Foreground(lipgloss.Color("#854D0E")).Background(lipgloss.Color("#FEF9C3")).Padding(0, 1)
	successStyle             = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#166534")).Padding(0, 1)
	dangerStyle              = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#B91C1C")).Padding(0, 1)
	warningStyle             = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7C2D12")).Background(lipgloss.Color("#FED7AA")).Padding(0, 1)
	studentDisabledStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#C2410C"))
	enabledStyle             = lipgloss.NewStyle()
	disabledStyle            = studentDisabledStyle
)

// New creates the main screen model.
func New(cfg *config.Config, service *attendance.Service, reportService *reports.Service, managementService *management.Service) Model {
	now := time.Now()
	return Model{
		config:     cfg,
		attendance: service,
		management: managementService,
		reports:    reportService,
		now:        now,
		keys: keyMap{
			exit:          key.NewBinding(key.WithKeys("esc", "ctrl+c")),
			search:        key.NewBinding(key.WithKeys("f1")),
			free:          key.NewBinding(key.WithKeys("f2")),
			reports:       key.NewBinding(key.WithKeys("f3")),
			settings:      key.NewBinding(key.WithKeys("f4")),
			backup:        key.NewBinding(key.WithKeys("f5")),
			currentReport: key.NewBinding(key.WithKeys("f6")),
			served:        key.NewBinding(key.WithKeys("f7")),
		},
		status:    "Sistema listo. Busca por DNI o código y presiona ENTER para registrar.",
		loginMode: true,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tick(), loadSchedule(m.attendance, m.now), loadReports(m.reports, m.now), initializeAuth(m.management))
}

func (m Model) configuredPageSize() int {
	pageSize := m.config.Interface.RecordsPerPage
	if pageSize <= 0 {
		return 100
	}
	if pageSize > 200 {
		return 200
	}
	return pageSize
}

func initializeAuth(service *management.Service) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		operators, err := service.ListOperators(ctx)
		if err != nil {
			return authStateMsg{err: err}
		}
		for _, operator := range operators {
			if operator.Role == entities.RoleAdmin && operator.Active && operator.Username != "" && len(operator.CredentialHash) > 0 {
				return authStateMsg{}
			}
		}
		adminUsername := "admin"
		for suffix := 2; ; suffix++ {
			occupied := false
			for _, operator := range operators {
				if strings.EqualFold(operator.Username, adminUsername) {
					occupied = true
					break
				}
			}
			if !occupied {
				break
			}
			adminUsername = fmt.Sprintf("admin-inicial%d", suffix)
		}
		adminWindow := "Administración"
		for suffix := 2; ; suffix++ {
			occupied := false
			for _, operator := range operators {
				if strings.EqualFold(operator.WindowName, adminWindow) {
					occupied = true
					break
				}
			}
			if !occupied {
				break
			}
			adminWindow = fmt.Sprintf("Administración %d", suffix)
		}
		record, err := service.SaveResource(ctx, management.ResourceOperators, 0, map[string]string{
			"name": "Administrador", "username": adminUsername, "role": entities.RoleAdmin,
			"window_name": adminWindow, "active": "true",
		})
		return authStateMsg{needsBootstrap: err == nil, accessKey: record.GeneratedKey, username: adminUsername, err: err}
	}
}

func authenticate(service *management.Service, username, accessKey string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		operator, err := service.AuthenticateOperator(ctx, username, accessKey)
		return loginMsg{operator: operator, err: err}
	}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func loadSchedule(service *attendance.Service, at time.Time) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		schedule, err := service.CurrentSchedule(ctx, at)
		return scheduleMsg{schedule: schedule, err: err}
	}
}

func registerStudent(service *attendance.Service, request attendance.Request) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		result, err := service.RegisterStudent(ctx, request)
		return attendanceMsg{result: result, err: err}
	}
}

func loadProvisionalChoices(managementService *management.Service, attendanceService *attendance.Service, date time.Time) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		categories, err := managementService.ListCategories(ctx)
		if err != nil {
			return provisionalChoicesMsg{err: err}
		}
		schedules, err := attendanceService.ProvisionalSchedules(ctx, date)
		return provisionalChoicesMsg{categories: categories, schedules: schedules, err: err}
	}
}

func lookupProvisional(service *attendance.Service, identifier string, meal entities.MealType, date time.Time) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		student, err := service.FindStudent(ctx, identifier)
		return provisionalLookupMsg{student: student, err: err}
	}
}

func registerProvisional(service *attendance.Service, request attendance.ProvisionalRequest) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		result, err := service.RegisterProvisional(ctx, request)
		return attendanceMsg{result: result, err: err}
	}
}

func registerFreeStudent(service *attendance.Service, request attendance.FreeRequest) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		result, err := service.RegisterFree(ctx, request)
		return attendanceMsg{result: result, err: err}
	}
}

func loadReports(service *reports.Service, date time.Time) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		summary, err := service.DailySummary(ctx, date)
		return reportsMsg{summary: summary, err: err}
	}
}

func loadServedStudents(service *reports.Service, date time.Time, meal *entities.MealType) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		items, err := service.StudentAttendances(ctx, date, meal)
		return servedStudentsMsg{date: date, meal: meal, items: items, err: err}
	}
}

func exportAttendanceCSV(service *reports.Service, date time.Time, meal entities.MealType, directory string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		result, err := service.ExportAttendanceCSV(ctx, date, meal, directory)
		return attendanceExportMsg{date: date, meal: meal, path: result.Path, count: result.Count, err: err}
	}
}

func loadAdminList(service *management.Service, resource management.Resource, pageSize int, query string) tea.Cmd {
	return loadAdminPage(service, resource, 0, pageSize, query)
}

func loadAdminPage(service *management.Service, resource management.Resource, pageNumber, pageSize int, query string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var page management.Page
		var err error
		if resource == management.ResourceStudents && strings.TrimSpace(query) != "" {
			page, err = service.SearchStudentPage(ctx, query, pageNumber, pageSize)
		} else {
			page, err = service.ListResourcePage(ctx, resource, pageNumber, pageSize)
		}
		return adminListMsg{resource: resource, page: page, err: err}
	}
}

func loadAdminForm(service *management.Service, resource management.Resource, id int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		fields, err := service.FormFields(ctx, resource, id)
		return adminFormMsg{resource: resource, id: id, fields: fields, err: err}
	}
}

func loadAdminDetail(service *management.Service, resource management.Resource, id int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		fields, err := service.FormFields(ctx, resource, id)
		return adminFormMsg{resource: resource, id: id, fields: fields, detail: true, err: err}
	}
}

func saveAdminForm(service *management.Service, resource management.Resource, id int64, fields []management.Field) tea.Cmd {
	values := make(map[string]string, len(fields))
	for _, field := range fields {
		values[field.Key] = field.Value
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		record, err := service.SaveResource(ctx, resource, id, values)
		return adminSavedMsg{record: record, err: err}
	}
}

func deleteAdminRecord(service *management.Service, resource management.Resource, id int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := service.DeleteResource(ctx, resource, id)
		return adminDeletedMsg{err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		previousDate := m.now.Format("2006-01-02")
		m.now = time.Time(msg)
		commands := []tea.Cmd{tick(), loadSchedule(m.attendance, m.now)}
		if m.now.Format("2006-01-02") != previousDate {
			commands = append(commands, loadReports(m.reports, m.now))
		}
		return m, tea.Batch(commands...)
	case scheduleMsg:
		if msg.err == nil {
			m.active = &msg.schedule
		} else if msg.err == attendance.ErrNoActiveSchedule {
			m.active = nil
			m.status = "No hay un servicio activo en este horario."
		} else if msg.err == attendance.ErrAmbiguousSchedule {
			m.active = nil
			m.status = "Hay más de un servicio activo; revise los horarios configurados."
		} else {
			m.active = nil
			m.status = "No se pudo cargar el horario: " + msg.err.Error()
		}
	case provisionalChoicesMsg:
		m.freeBusy = false
		if msg.err != nil {
			m.status = "No se pudieron cargar categorías y servicios: " + msg.err.Error()
			break
		}
		m.freeCategories = m.freeCategories[:0]
		for _, category := range msg.categories {
			if category.IsActive {
				m.freeCategories = append(m.freeCategories, category)
			}
		}
		sort.SliceStable(m.freeCategories, func(i, j int) bool {
			return strings.ToLower(m.freeCategories[i].Name) < strings.ToLower(m.freeCategories[j].Name)
		})
		m.freeSchedules = msg.schedules
		m.freeCategoryIndex, m.freeMealIndex = 0, 0
		if len(m.freeCategories) == 0 {
			m.status = "No hay categorías provisionales activas."
		} else if len(m.freeSchedules) == 0 {
			m.status = "No hay servicios habilitados para la fecha de hoy."
		} else {
			m.status = "Seleccione categoría y servicio; luego busque por DNI o código."
		}
	case provisionalLookupMsg:
		m.freeLookupBusy = false
		if msg.err != nil {
			m.freeStudent = nil
			m.status = "El estudiante no figura en el padrón oficial."
		} else {
			m.freeStudent = &msg.student
			m.status = "Estudiante oficial encontrado. Presione ENTER para confirmar la atención libre."
		}
	case authStateMsg:
		m.loginMode = true
		if msg.err != nil {
			m.loginError = "No se pudo preparar el acceso: " + msg.err.Error()
		} else if msg.needsBootstrap {
			m.bootstrapKey = msg.accessKey
			m.bootstrapUsername = msg.username
			m.loginUser = []rune(msg.username)
		}
	case loginMsg:
		if msg.err != nil {
			m.loginError = "Usuario o clave incorrectos."
		} else {
			m.operator = &msg.operator
			m.loginMode = false
			m.loginKey = nil
			m.loginError = ""
			m.bootstrapKey = ""
			m.bootstrapUsername = ""
			m.status = "Sesión iniciada: " + msg.operator.Name + " · " + msg.operator.Role
		}
	case attendanceMsg:
		m.busy = false
		m.lastResult = &msg.result
		if msg.err != nil {
			m.status = "Error: " + msg.err.Error()
		} else {
			m.status = msg.result.Detail
			if msg.result.Status == entities.AttemptBeneficiaryOK || msg.result.Status == entities.AttemptFreeOK {
				m.search = nil
				m.freeID = nil
				m.freeMode = false
				m.freeFocus = 0
				m.freeStudent = nil
				m.freeCategories = nil
				m.freeSchedules = nil
				m.reportMode = false
				m.adminMode = false
				return m, loadReports(m.reports, m.now)
			}
		}
	case reportsMsg:
		m.reportBusy = false
		if msg.err != nil {
			m.reportError = msg.err.Error()
		} else {
			m.reportData = &msg.summary
			m.reportError = ""
		}
	case servedStudentsMsg:
		if sameCalendarDate(msg.date, m.servedDate) && sameMeal(msg.meal, m.servedMeal) {
			m.servedBusy = false
			if msg.err != nil {
				m.servedError = msg.err.Error()
			} else {
				m.servedItems = msg.items
				m.servedError = ""
				if m.servedIndex >= len(m.servedItems) {
					m.servedIndex = max(0, len(m.servedItems)-1)
				}
			}
		}
	case attendanceExportMsg:
		if sameCalendarDate(msg.date, m.servedDate) && m.servedMeal != nil && msg.meal == *m.servedMeal {
			m.servedExporting = false
			if msg.err != nil {
				m.servedNotice = "No se pudo exportar el CSV: " + msg.err.Error()
				m.servedNoticeError = true
			} else {
				m.servedNotice = fmt.Sprintf("Reporte CSV creado (%d atención(es)): %s", msg.count, msg.path)
				m.servedNoticeError = false
			}
		}
	case adminListMsg:
		m.adminBusy = false
		if msg.err != nil {
			m.adminStatus = "Error al cargar: " + msg.err.Error()
		} else if msg.resource == m.adminResource {
			m.adminRecords = msg.page.Records
			m.adminPageNumber = msg.page.Number
			m.adminPageSize = msg.page.Size
			m.adminTotal = msg.page.Total
			if m.adminIndex >= len(m.adminRecords) {
				m.adminIndex = len(m.adminRecords) - 1
			}
			if m.adminIndex < 0 {
				m.adminIndex = 0
			}
			if m.adminResource == management.ResourceStudents && strings.TrimSpace(string(m.adminSearch)) != "" {
				m.adminStatus = fmt.Sprintf("Coincidencias: %d estudiante(s).", msg.page.Total)
			} else {
				m.adminStatus = fmt.Sprintf("Registros encontrados: %d.", msg.page.Total)
			}
		}
	case adminFormMsg:
		m.adminBusy = false
		if msg.err != nil {
			m.adminStatus = "Error al abrir el formulario: " + msg.err.Error()
			m.adminPage = adminListPage
		} else {
			m.adminResource = msg.resource
			m.adminID = msg.id
			m.adminFields = msg.fields
			m.adminField = 0
			if msg.detail {
				m.adminStatus = "Vista de detalle completo. Presione ESC para volver."
				m.adminPage = adminDetailPage
			} else {
				m.adminStatus = "TAB cambia de campo; ENTER avanza; Ctrl+S guarda."
				m.adminPage = adminFormPage
			}
		}
	case adminSavedMsg:
		m.adminBusy = false
		if msg.err != nil {
			m.adminStatus = "No se guardó: " + msg.err.Error()
		} else {
			m.adminStatus = fmt.Sprintf("Registro guardado (ID %s).", formatRecordID(msg.record.ID))
			if msg.record.GeneratedKey != "" {
				m.adminStatus = "Clave generada (copiar ahora): " + msg.record.GeneratedKey
			}
			m.adminPage = adminListPage
			m.adminIndex = 0
			m.adminPageNumber = 0
			return m, loadAdminList(m.management, m.adminResource, m.configuredPageSize(), string(m.adminSearch))
		}
	case adminDeletedMsg:
		m.adminBusy = false
		if msg.err != nil {
			m.adminStatus = "No se eliminó: " + msg.err.Error()
		} else {
			m.adminStatus = "Registro eliminado."
			m.adminPage = adminListPage
			if len(m.adminRecords) == 1 && m.adminPageNumber > 0 {
				m.adminPageNumber--
			}
			return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber, m.adminPageSize, string(m.adminSearch))
		}
	case tea.KeyMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

func (m Model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.loginMode {
		return m.updateLoginKey(msg)
	}
	if key.Matches(msg, m.keys.exit) {
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		if m.adminMode {
			return m.updateAdminKey(msg)
		}
		if m.reportMode {
			m.reportMode = false
			return m, nil
		}
		if m.currentReportMode {
			m.currentReportMode = false
			return m, nil
		}
		if m.servedMode {
			if m.servedDetailMode {
				m.servedDetailMode = false
			} else {
				m.servedMode = false
			}
			return m, nil
		}
		if m.freeMode {
			m.freeMode = false
			m.freeID = nil
			m.freeStudent = nil
			m.status = "Atención provisional cancelada."
			return m, nil
		}
		m.quitting = true
		return m, tea.Quit
	}
	if m.adminMode {
		return m.updateAdminKey(msg)
	}
	if m.servedMode {
		return m.updateServedKey(msg)
	}
	if m.busy {
		return m, nil
	}
	if m.freeMode && (m.freeBusy || m.freeLookupBusy) {
		return m, nil
	}
	if m.currentReportMode {
		return m, nil
	}
	if m.reportMode {
		switch msg.String() {
		case "up":
			if m.reportOffset > 0 {
				m.reportOffset--
			}
			return m, nil
		case "down":
			m.reportOffset++
			return m, nil
		case "pgup":
			m.reportOffset -= 10
			if m.reportOffset < 0 {
				m.reportOffset = 0
			}
			return m, nil
		case "pgdown":
			m.reportOffset += 10
			return m, nil
		case "home":
			m.reportOffset = 0
			return m, nil
		}
	}

	switch {
	case key.Matches(msg, m.keys.search):
		m.freeMode = false
		m.status = "Escribe el DNI o código universitario y presiona ENTER para registrar."
		return m, nil
	case key.Matches(msg, m.keys.free):
		if strings.TrimSpace(m.config.Institution.Window) == "" {
			m.status = "Configure la ventanilla en config.json antes de registrar atenciones."
			return m, nil
		}
		m.freeMode = true
		m.freeFocus = 2
		m.freeID = nil
		m.freeStudent = nil
		m.freeBusy = false
		m.freeCategories, m.freeSchedules = nil, nil
		if m.active == nil {
			m.status = "No hay un servicio activo para registrar la atención libre."
		} else if !m.active.FreeModeEnabled {
			m.status = "La atención libre no está habilitada para este servicio."
		} else {
			m.status = "Ingrese el DNI o código del estudiante del padrón oficial."
		}
		return m, nil
	case key.Matches(msg, m.keys.reports):
		if m.operator != nil && !m.operator.CanViewReports {
			m.status = "Su rol no tiene permiso para consultar reportes."
			return m, nil
		}
		m.reportMode = true
		m.reportBusy = true
		m.reportOffset = 0
		m.reportError = ""
		return m, loadReports(m.reports, m.now)
	case key.Matches(msg, m.keys.currentReport):
		if m.operator != nil && !m.operator.CanViewReports {
			m.status = "Su rol no tiene permiso para consultar reportes."
			return m, nil
		}
		m.currentReportMode = true
		m.reportError = ""
		if m.reportData == nil {
			m.reportBusy = true
			return m, loadReports(m.reports, m.now)
		}
		return m, nil
	case key.Matches(msg, m.keys.served):
		if m.operator != nil && !m.operator.CanViewReports {
			m.status = "Su rol no tiene permiso para consultar atenciones registradas."
			return m, nil
		}
		m.servedMode = true
		m.servedDetailMode = false
		m.servedDate = dateOnly(m.now)
		m.servedMeal = nil
		m.servedIndex = 0
		m.servedItems = nil
		m.servedBusy = true
		m.servedError = ""
		m.servedExporting = false
		m.servedNotice = ""
		m.servedNoticeError = false
		return m, loadServedStudents(m.reports, m.servedDate, m.servedMeal)
	case key.Matches(msg, m.keys.settings):
		if m.operator != nil && m.operator.Role != entities.RoleAdmin {
			m.status = "Solo el administrador puede acceder a la administración."
			return m, nil
		}
		m.adminMode = true
		m.adminPage = adminResourcesPage
		m.adminIndex = 0
		m.adminStatus = "Elige el modelo que deseas administrar."
		return m, nil
	case key.Matches(msg, m.keys.backup):
		m.status = "El respaldo estará disponible en una siguiente etapa."
		return m, nil
	}

	switch msg.String() {
	case "tab":
		if m.freeMode {
			m.freeFocus = (m.freeFocus + 1) % 3
			m.status = []string{"Seleccione una categoría provisional.", "Seleccione el servicio habilitado.", "Ingrese el DNI o código para buscar."}[m.freeFocus]
		}
		return m, nil
	case "up", "down":
		if m.freeMode {
			delta := 1
			if msg.String() == "up" {
				delta = -1
			}
			if m.freeFocus == 0 && len(m.freeCategories) > 0 {
				m.freeCategoryIndex = (m.freeCategoryIndex + delta + len(m.freeCategories)) % len(m.freeCategories)
				m.freeStudent = nil
			} else if m.freeFocus == 1 && len(m.freeSchedules) > 0 {
				m.freeMealIndex = (m.freeMealIndex + delta + len(m.freeSchedules)) % len(m.freeSchedules)
				m.freeStudent = nil
			}
			return m, nil
		}
	case "backspace", "ctrl+h":
		if m.freeMode {
			if m.freeFocus == 2 && len(m.freeID) > 0 {
				m.freeID = m.freeID[:len(m.freeID)-1]
				m.freeStudent = nil
			}
		} else if len(m.search) > 0 {
			m.search = m.search[:len(m.search)-1]
		}
		return m, nil
	case "enter":
		if strings.TrimSpace(m.config.Institution.Window) == "" {
			m.status = "Configure la ventanilla en config.json antes de registrar atenciones."
			return m, nil
		}
		if m.freeMode {
			if m.active == nil || !m.active.FreeModeEnabled {
				m.status = "No hay servicio activo con atención libre habilitada."
				return m, nil
			}
			if m.freeStudent != nil {
				m.busy = true
				m.status = "Registrando atención libre..."
				return m, registerFreeStudent(m.attendance, attendance.FreeRequest{
					Identifier: string(m.freeID), Meal: m.active.Meal, At: m.now,
					WindowName: m.config.Institution.Window, OperatorID: m.operatorID(),
				})
			}
			if strings.TrimSpace(string(m.freeID)) == "" {
				m.status = "Ingrese el DNI o código del estudiante."
				return m, nil
			}
			m.freeLookupBusy = true
			m.status = "Buscando en el padrón oficial..."
			return m, lookupProvisional(m.attendance, string(m.freeID), m.active.Meal, m.now)
		}
		if m.active == nil {
			m.status = "No hay un horario activo. Configure los horarios del día para registrar atenciones."
			return m, nil
		}
		m.busy = true
		m.status = "Registrando atención..."
		if strings.TrimSpace(string(m.search)) == "" {
			m.busy = false
			m.status = "Ingresa un DNI o código universitario para buscar."
			return m, nil
		}
		return m, registerStudent(m.attendance, attendance.Request{
			Identifier: string(m.search), Meal: m.active.Meal, At: m.now,
			WindowName: m.config.Institution.Window, OperatorID: m.operatorID(),
		})
	default:
		if msg.Type == tea.KeyRunes {
			if m.freeMode {
				if m.freeFocus == 2 && len(m.freeID)+len(msg.Runes) <= 30 {
					m.freeID = append(m.freeID, filteredRunes(msg.Runes)...)
					m.freeStudent = nil
				}
			} else if len(m.search)+len(msg.Runes) <= 30 {
				m.search = append(m.search, filteredRunes(msg.Runes)...)
			}
		}
	}
	return m, nil
}

func (m Model) updateAdminKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.adminBusy {
		return m, nil
	}
	keyName := strings.ToLower(msg.String())
	if m.adminPage == adminListPage && m.adminSearchMode {
		switch keyName {
		case "esc":
			m.adminSearchMode = false
			m.adminSearch = nil
			m.adminPageNumber, m.adminIndex = 0, 0
			m.adminBusy = true
			return m, loadAdminList(m.management, m.adminResource, m.configuredPageSize(), "")
		case "enter":
			m.adminSearchMode = false
			m.adminPageNumber, m.adminIndex = 0, 0
			m.adminBusy = true
			m.adminStatus = "Buscando estudiantes..."
			return m, loadAdminPage(m.management, m.adminResource, 0, m.configuredPageSize(), string(m.adminSearch))
		case "backspace", "ctrl+h":
			if len(m.adminSearch) > 0 {
				m.adminSearch = m.adminSearch[:len(m.adminSearch)-1]
			}
			return m, nil
		case "ctrl+a":
			m.adminSearch = nil
			return m, nil
		default:
			if msg.Type == tea.KeyRunes && len(m.adminSearch)+len(msg.Runes) <= 40 {
				m.adminSearch = append(m.adminSearch, filteredRunes(msg.Runes)...)
			}
			return m, nil
		}
	}
	switch m.adminPage {
	case adminResourcesPage:
		resources := sortedResources()
		switch keyName {
		case "esc":
			m.adminMode = false
			return m, nil
		case "up", "k":
			if m.adminIndex > 0 {
				m.adminIndex--
			}
			return m, nil
		case "down", "j":
			if m.adminIndex < len(resources)-1 {
				m.adminIndex++
			}
			return m, nil
		case "enter":
			if len(resources) == 0 {
				return m, nil
			}
			m.adminResource = resources[m.adminIndex].Key
			m.adminSearch = nil
			m.adminSearchMode = false
			m.adminRecords = nil
			m.adminIndex = 0
			m.adminPageNumber = 0
			m.adminTotal = 0
			m.adminPage = adminListPage
			m.adminBusy = true
			return m, loadAdminList(m.management, m.adminResource, m.configuredPageSize(), "")
		}
	case adminListPage:
		switch keyName {
		case "esc":
			m.adminPage = adminResourcesPage
			m.adminIndex = 0
			m.adminSearchMode = false
			m.adminSearch = nil
			return m, nil
		case "/":
			if m.adminResource == management.ResourceStudents {
				m.adminSearch = nil
				m.adminSearchMode = true
				m.adminStatus = "Ingrese DNI o código y presione ENTER para buscar; ESC cancela."
			}
			return m, nil
		case "up", "k":
			if m.adminIndex > 0 {
				m.adminIndex--
			}
			return m, nil
		case "down", "j":
			if m.adminIndex < len(m.adminRecords)-1 {
				m.adminIndex++
			}
			return m, nil
		case "r":
			m.adminBusy = true
			return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber, m.adminPageSize, string(m.adminSearch))
		case "n", "pgdown":
			if (m.adminPageNumber+1)*m.adminPageSize < m.adminTotal {
				m.adminPageNumber++
				m.adminIndex = 0
				m.adminBusy = true
				return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber, m.adminPageSize, string(m.adminSearch))
			}
			return m, nil
		case "p", "pgup":
			if m.adminPageNumber > 0 {
				m.adminPageNumber--
				m.adminIndex = 0
				m.adminBusy = true
				return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber, m.adminPageSize, string(m.adminSearch))
			}
			return m, nil
		case "c", "a":
			m.adminID = 0
			m.adminBusy = true
			return m, loadAdminForm(m.management, m.adminResource, 0)
		case "e", "enter":
			if len(m.adminRecords) == 0 {
				return m, nil
			}
			m.adminID = m.adminRecords[m.adminIndex].ID
			m.adminBusy = true
			return m, loadAdminForm(m.management, m.adminResource, m.adminID)
		case "v":
			if len(m.adminRecords) == 0 {
				return m, nil
			}
			m.adminID = m.adminRecords[m.adminIndex].ID
			m.adminBusy = true
			return m, loadAdminDetail(m.management, m.adminResource, m.adminID)
		case "d":
			if len(m.adminRecords) == 0 {
				return m, nil
			}
			m.adminID = m.adminRecords[m.adminIndex].ID
			m.adminPage = adminDeletePage
			m.adminStatus = "Confirma el borrado del registro seleccionado."
			return m, nil
		}
	case adminFormPage:
		switch keyName {
		case "esc":
			m.adminPage = adminListPage
			m.adminFields = nil
			return m, nil
		case "tab", "down":
			if len(m.adminFields) > 0 {
				m.adminField = (m.adminField + 1) % len(m.adminFields)
			}
			return m, nil
		case "shift+tab", "up":
			if len(m.adminFields) > 0 {
				m.adminField = (m.adminField - 1 + len(m.adminFields)) % len(m.adminFields)
			}
			return m, nil
		case "backspace", "ctrl+h":
			m.deleteAdminRune()
			return m, nil
		case "ctrl+a":
			if m.adminField >= 0 && m.adminField < len(m.adminFields) {
				m.adminFields[m.adminField].Value = ""
			}
			return m, nil
		case "ctrl+s":
			m.adminBusy = true
			return m, saveAdminForm(m.management, m.adminResource, m.adminID, m.adminFields)
		case "enter":
			if m.adminField+1 < len(m.adminFields) {
				m.adminField++
				return m, nil
			}
			m.adminBusy = true
			return m, saveAdminForm(m.management, m.adminResource, m.adminID, m.adminFields)
		default:
			if msg.Type == tea.KeyRunes && m.adminField < len(m.adminFields) {
				m.adminFields[m.adminField].Value += printableRunes(msg.Runes)
			}
			return m, nil
		}
	case adminDetailPage:
		switch keyName {
		case "esc", "enter":
			m.adminPage = adminListPage
			m.adminFields = nil
			return m, nil
		case "up", "k":
			if m.adminField > 0 {
				m.adminField--
			}
		case "down", "j":
			if m.adminField < len(m.adminFields)-1 {
				m.adminField++
			}
		}
	case adminDeletePage:
		switch keyName {
		case "esc", "n":
			m.adminPage = adminListPage
			return m, nil
		case "y":
			m.adminBusy = true
			return m, deleteAdminRecord(m.management, m.adminResource, m.adminID)
		}
	}
	return m, nil
}

func (m Model) updateLoginKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.quitting = true
		return m, tea.Quit
	case "tab":
		m.loginKeyFocus = !m.loginKeyFocus
	case "backspace", "ctrl+h":
		if m.loginKeyFocus && len(m.loginKey) > 0 {
			m.loginKey = m.loginKey[:len(m.loginKey)-1]
		} else if !m.loginKeyFocus && len(m.loginUser) > 0 {
			m.loginUser = m.loginUser[:len(m.loginUser)-1]
		}
	case "enter":
		if !m.loginKeyFocus {
			m.loginKeyFocus = true
			return m, nil
		}
		if strings.TrimSpace(string(m.loginUser)) == "" || len(m.loginKey) == 0 {
			m.loginError = "Ingrese el usuario y la clave de acceso."
			return m, nil
		}
		return m, authenticate(m.management, string(m.loginUser), string(m.loginKey))
	default:
		if msg.Type == tea.KeyRunes {
			if m.loginKeyFocus && len(m.loginKey)+len(msg.Runes) <= 64 {
				m.loginKey = append(m.loginKey, filteredRunes(msg.Runes)...)
			} else if !m.loginKeyFocus && len(m.loginUser)+len(msg.Runes) <= 40 {
				m.loginUser = append(m.loginUser, filteredRunes(msg.Runes)...)
			}
		}
	}
	return m, nil
}

func (m Model) operatorID() *int64 {
	if m.operator == nil {
		return nil
	}
	id := m.operator.ID
	return &id
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, value.Location())
}

func sameCalendarDate(left, right time.Time) bool {
	return left.Format("2006-01-02") == right.Format("2006-01-02")
}

func sameMeal(left, right *entities.MealType) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func (m Model) updateServedKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.servedDetailMode {
		if msg.String() == "esc" || msg.String() == "enter" {
			m.servedDetailMode = false
		}
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.servedMode = false
	case "up", "k":
		if m.servedIndex > 0 {
			m.servedIndex--
		}
	case "down", "j":
		if m.servedIndex+1 < len(m.servedItems) {
			m.servedIndex++
		}
	case "left", "-":
		m.servedDate = m.servedDate.AddDate(0, 0, -1)
		return m.reloadServedStudents()
	case "right", "+":
		m.servedDate = m.servedDate.AddDate(0, 0, 1)
		return m.reloadServedStudents()
	case "b":
		meal := entities.MealBreakfast
		m.servedMeal = &meal
		return m.reloadServedStudents()
	case "a":
		meal := entities.MealLunch
		m.servedMeal = &meal
		return m.reloadServedStudents()
	case "c":
		meal := entities.MealDinner
		m.servedMeal = &meal
		return m.reloadServedStudents()
	case "t":
		m.servedMeal = nil
		return m.reloadServedStudents()
	case "r":
		return m.reloadServedStudents()
	case "e":
		if m.servedExporting {
			return m, nil
		}
		if m.servedMeal == nil {
			m.servedNotice = "Seleccione un servicio (B Desayuno, A Almuerzo o C Cena) para exportar."
			m.servedNoticeError = true
			return m, nil
		}
		m.servedExporting = true
		m.servedNotice = ""
		m.servedNoticeError = false
		return m, exportAttendanceCSV(m.reports, m.servedDate, *m.servedMeal, m.config.Storage.ExportPath)
	case "v":
		if len(m.servedItems) > 0 && m.servedIndex >= 0 && m.servedIndex < len(m.servedItems) {
			m.servedDetailMode = true
		}
	}
	return m, nil
}

func (m Model) reloadServedStudents() (tea.Model, tea.Cmd) {
	m.servedBusy = true
	m.servedError = ""
	m.servedExporting = false
	m.servedNotice = ""
	m.servedNoticeError = false
	m.servedItems = nil
	m.servedIndex = 0
	return m, loadServedStudents(m.reports, m.servedDate, m.servedMeal)
}

func (m Model) systemHeader() string {
	width := m.width - 6
	if width < 1 {
		width = 66
	}
	name := truncateDisplayWidth(m.config.Application.Name, max(1, width-4))
	title := titleStyle.Render(name)
	meta := fmt.Sprintf("%s  %s   %s  %s", labelStyle.Render("FECHA"), m.now.Format("2006-01-02"), labelStyle.Render("HORA"), m.now.Format("15:04:05"))
	metaWidth := width - lipgloss.Width(title) - 1
	if m.width > 0 && m.width < 80 || metaWidth < lipgloss.Width(meta) {
		return lipgloss.JoinVertical(lipgloss.Left, title, lipgloss.NewStyle().Width(width).MaxWidth(width).Render(meta))
	}
	meta = lipgloss.NewStyle().Width(metaWidth).MaxWidth(metaWidth).Align(lipgloss.Right).Render(meta)
	return lipgloss.JoinHorizontal(lipgloss.Top, title, meta)
}

func (m *Model) deleteAdminRune() {
	if m.adminField >= 0 && m.adminField < len(m.adminFields) && len(m.adminFields[m.adminField].Value) > 0 {
		value := []rune(m.adminFields[m.adminField].Value)
		m.adminFields[m.adminField].Value = string(value[:len(value)-1])
	}
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}
	if m.loginMode {
		return m.loginView()
	}
	if m.adminMode {
		return m.adminView()
	}
	if m.currentReportMode {
		return m.currentServiceReportView()
	}
	if m.servedMode {
		return m.servedStudentsView()
	}
	if m.reportMode {
		return m.reportView()
	}

	headerRow := m.systemHeader()
	serviceName := "SIN SERVICIO ACTIVO"
	serviceStyle := dangerStyle
	if m.active != nil {
		serviceName = strings.ToUpper(mealName(m.active.Meal))
		serviceStyle = successStyle
	}
	window := m.config.Institution.Window
	if window == "" {
		window = "No configurada"
	}

	width := 66
	if m.width > 0 {
		width = m.width - 6
		if width < 1 {
			width = 1
		}
	}
	content := []string{headerRow, "", fmt.Sprintf("%s  %s   %s  %s", serviceStyle.Render(serviceName), mutedStyle.Render("VENTANILLA"), window, mutedStyle.Render("· "+spanishWeekday(m.now))), ""}
	if m.freeMode {
		content = append(content,
			sectionStyle.Render("ATENCIÓN LIBRE A ESTUDIANTE OFICIAL"),
			mutedStyle.Render("Para estudiantes del padrón que no están habilitados para este servicio."),
			"",
		)
		content = append(content,
			fieldLine("Servicio activo", serviceName),
			mutedStyle.Render("La atención se vincula al estudiante oficial y se valida contra duplicados."),
			"",
			freeInputLine("DNI o código", m.freeID, "Escriba el identificador", true, width),
		)
		if m.freeLookupBusy {
			content = append(content, mutedStyle.Render("Buscando comensal..."))
		} else if m.freeStudent != nil {
			name := strings.TrimSpace(m.freeStudent.FirstName + " " + m.freeStudent.LastName)
			content = append(content, "", sectionStyle.Render("COMENSAL ENCONTRADO"),
				fieldLine("Nombre", name), fieldLine("DNI", nonEmptyValue(m.freeStudent.DNI, "No registrado")),
				fieldLine("Código", nonEmptyValue(m.freeStudent.Code, "No registrado")),
				warningStyle.Render("Presione ENTER nuevamente para registrar la atención."))
		}
		content = append(content, mutedStyle.Render("ENTER buscar / confirmar · ESC cancelar"), "")
	} else {
		content = append(content,
			sectionStyle.Render("BUSCAR Y REGISTRAR ESTUDIANTE"),
			inputStyle.Render(textInput(m.search, true)),
			"",
		)
	}
	if !m.freeMode {
		content = append(content, sectionStyle.Render("FICHA DEL ESTUDIANTE"))
		content = append(content, m.studentDetails()...)
	}
	content = append(content, "")
	content = append(content, sectionStyle.Render("HOY"))
	if m.reportData != nil {
		content = append(content, fmt.Sprintf("%s  %d   %s  %d   %s  %d", keyStyle.Render("ATENCIONES"), m.reportData.Daily.Total, keyStyle.Render("BENEFICIARIOS"), m.reportData.Daily.BeneficiaryCount, keyStyle.Render("LIBRES"), m.reportData.Daily.FreeCount))
	} else {
		content = append(content, mutedStyle.Render("Sin datos disponibles"))
	}
	actions := []string{}
	if m.freeMode {
		actions = append(actions, keyStyle.Render("F1 Buscar"), keyStyle.Render("ESC Cancelar"))
	} else {
		actions = append(actions, keyStyle.Render("F1 Buscar"), keyStyle.Render("F2 Provisional"))
		if m.operator != nil && m.operator.CanViewReports {
			actions = append(actions, keyStyle.Render("F3 Reportes"), keyStyle.Render("F6 Resumen"), keyStyle.Render("F7 Atendidos"))
		}
		if m.operator != nil && m.operator.Role == entities.RoleAdmin {
			actions = append(actions, keyStyle.Render("F4 Admin"))
		}
		actions = append(actions, keyStyle.Render("ESC Salir"))
	}
	content = append(content, "", mutedStyle.Render("ACCIONES"), lipgloss.JoinHorizontal(lipgloss.Top, joinWithSpaces(actions)...))

	body := lipgloss.JoinVertical(lipgloss.Left, content...)
	bodyHeight := m.height - 7
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	body = lipgloss.NewStyle().Width(width).MaxWidth(width).Height(bodyHeight).Render(body)
	footer := m.homeStatusBar(width)
	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body, footer))
}

func joinWithSpaces(items []string) []string {
	joined := make([]string, 0, len(items)*2-1)
	for index, item := range items {
		if index > 0 {
			joined = append(joined, " ")
		}
		joined = append(joined, item)
	}
	return joined
}

func (m Model) loginView() string {
	width := m.width - 6
	if width < 1 {
		width = 1
	}
	rows := []string{m.systemHeader(), "", titleStyle.Render("Acceso al comedor"), "", sectionStyle.Render("INICIAR SESIÓN"),
		"Usuario", inputStyle.Render(textInput(m.loginUser, !m.loginKeyFocus)),
		"Clave de acceso", inputStyle.Render(maskedInput(m.loginKey, m.loginKeyFocus)), "",
		mutedStyle.Render("TAB cambia de campo · ENTER continúa"),
	}
	if m.loginError != "" {
		rows = append(rows, "", warningStyle.Render(truncateDisplayWidth(m.loginError, max(1, width-2))))
	}
	if m.bootstrapKey != "" {
		rows = append(rows, "", warningStyle.Render("Administrador inicial creado · usuario: "+m.bootstrapUsername), warningStyle.Render("Clave generada (guárdela ahora): "+m.bootstrapKey))
	} else if m.operator == nil && m.loginError == "" {
		rows = append(rows, "", mutedStyle.Render("Acceda con las credenciales asignadas por el administrador."))
	}
	body := lipgloss.JoinVertical(lipgloss.Left, rows...)
	height := m.height - 7
	if height < 1 {
		height = 1
	}
	body = lipgloss.NewStyle().Width(width).MaxWidth(width).Height(height).Render(body)
	footer := lipgloss.NewStyle().Width(width).MaxWidth(width).BorderTop(true).BorderForeground(lipgloss.Color("#A1A1AA")).PaddingTop(1).Render("Acceso local · ESC/CTRL+C salir")
	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body, footer))
}

func maskedInput(value []rune, focused bool) string {
	masked := make([]rune, len(value))
	for i := range masked {
		masked[i] = '•'
	}
	return textInput(masked, focused)
}

func freeInputLine(label string, value []rune, placeholder string, focused bool, width int) string {
	labelWidth := 20
	if width < 52 {
		labelWidth = width / 3
		if labelWidth < 10 {
			labelWidth = 10
		}
	}
	inputWidth := width - labelWidth - 5
	if inputWidth < 8 {
		inputWidth = 8
	}
	text := "› " + placeholder
	if len(value) > 0 {
		text = textInput(value, focused)
	} else if focused {
		text = "▏ " + placeholder
	}
	style := inputStyle.Width(inputWidth)
	if focused {
		style = focusInputStyle.Width(inputWidth)
	}
	input := style.Render(mutedStyle.Render(text))
	labelView := lipgloss.NewStyle().Width(labelWidth).Render(labelStyle.Render(label))
	if width < 52 {
		return lipgloss.JoinVertical(lipgloss.Left, labelView, input)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, labelView, " ", input)
}

func nonEmptyValue(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func (m Model) homeStatusBar(width int) string {
	message := m.statusView()
	if width > 0 {
		message = truncateDisplayWidth(m.status, width-2)
		if m.lastResult != nil && m.status == m.lastResult.Detail {
			switch m.lastResult.Status {
			case entities.AttemptBeneficiaryOK, entities.AttemptFreeOK:
				message = successStyle.Render(truncateDisplayWidth(m.status, width-2))
			case entities.AttemptAlreadyRegistered, entities.AttemptOutsideWindow, entities.AttemptNoSchedule:
				message = warningStyle.Render(truncateDisplayWidth(m.status, width-2))
			case entities.AttemptNotFound, entities.AttemptNotEligible, entities.AttemptError:
				message = dangerStyle.Render(truncateDisplayWidth(m.status, width-2))
			default:
				message = statusStyle.Render(truncateDisplayWidth(m.status, width-2))
			}
		} else if strings.HasPrefix(m.status, "Error:") || strings.HasPrefix(m.status, "No se pudo") {
			message = dangerStyle.Render(truncateDisplayWidth(m.status, width-2))
		} else if strings.Contains(m.status, "No hay") || strings.Contains(m.status, "Configure") {
			message = warningStyle.Render(truncateDisplayWidth(m.status, width-2))
		} else {
			message = statusStyle.Render(truncateDisplayWidth(m.status, width-2))
		}
	}
	return lipgloss.NewStyle().Width(width).MaxWidth(width).BorderTop(true).BorderForeground(lipgloss.Color("#A1A1AA")).PaddingTop(1).Render("ESTADO  " + message)
}

func (m Model) currentServiceReportView() string {
	rows := []string{m.systemHeader(), "", titleStyle.Render("Resumen de la atención actual"), mutedStyle.Render(spanishWeekday(m.now) + ", " + m.now.Format("02-01-2006")), ""}
	meal, window := "Sin servicio activo", m.config.Institution.Window
	if m.active != nil {
		meal = mealName(m.active.Meal)
	}
	rows = append(rows, sectionStyle.Render("SERVICIO"), fmt.Sprintf("%s   ·   Ventanilla: %s", meal, window), "")
	if m.reportBusy && m.reportData == nil {
		rows = append(rows, mutedStyle.Render("Calculando cantidades..."))
	} else if m.reportError != "" && m.reportData == nil {
		rows = append(rows, dangerStyle.Render("No se pudo cargar el reporte: "+m.reportError))
	} else if m.active == nil || m.reportData == nil {
		rows = append(rows, warningStyle.Render("No hay un servicio activo para resumir."))
	} else {
		count := entities.ScheduleReport{ScheduleID: m.active.ID}
		for _, item := range m.reportData.Schedules {
			if item.ScheduleID == m.active.ID {
				count = item
				break
			}
		}
		rows = append(rows, sectionStyle.Render("CANTIDADES REGISTRADAS"),
			fmt.Sprintf("Total de atenciones: %d", count.Total),
			fmt.Sprintf("Estudiantes beneficiarios: %d", count.BeneficiaryCount),
			fmt.Sprintf("Atenciones libres: %d", count.FreeCount))
	}
	body := lipgloss.JoinVertical(lipgloss.Left, rows...)
	width := m.width - 6
	if width < 1 {
		width = 1
	}
	height := m.height - 7
	if height < 1 {
		height = 1
	}
	body = lipgloss.NewStyle().Width(width).MaxWidth(width).Height(height).Render(body)
	footer := lipgloss.NewStyle().Width(width).MaxWidth(width).BorderTop(true).BorderForeground(lipgloss.Color("#A1A1AA")).PaddingTop(1).Render("F6 / ESC  Volver")
	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body, footer))
}

func (m Model) adminView() string {
	rows := []string{m.systemHeader(), "", titleStyle.Render("Administración de datos"), ""}
	help := ""
	switch m.adminPage {
	case adminResourcesPage:
		rows = append(rows, labelStyle.Render("Selecciona un modelo"), "")
		for index, resource := range sortedResources() {
			prefix := "  "
			line := resource.Title
			if index == m.adminIndex {
				prefix = "› "
				line = selectedStyle.Render(line)
			}
			rows = append(rows, prefix+line)
		}
		help = "↑/↓ seleccionar   ENTER abrir   ESC volver"
	case adminListPage:
		rows = append(rows, labelStyle.Render(resourceTitle(m.adminResource)), "")
		if m.adminResource == management.ResourceStudents {
			searchLabel := "Buscar por DNI o código:"
			if m.adminSearchMode {
				searchLabel = "DNI o código · ENTER buscar · ESC cancelar:"
			}
			query := string(m.adminSearch)
			if query == "" {
				query = "(sin filtro)"
			}
			if m.adminSearchMode {
				rows = append(rows, inputStyle.Render(searchLabel+" "+query+"▏"), "")
			} else {
				rows = append(rows, mutedStyle.Render(searchLabel+" "+query), "")
			}
		}
		if m.adminBusy && len(m.adminRecords) == 0 {
			rows = append(rows, mutedStyle.Render("Cargando registros..."))
		} else if len(m.adminRecords) == 0 {
			rows = append(rows, mutedStyle.Render("No hay registros."))
		} else {
			visibleHeight := m.height - 18
			if visibleHeight < 1 {
				visibleHeight = 1
			}
			start := 0
			if m.adminIndex >= visibleHeight {
				start = m.adminIndex - visibleHeight + 1
			}
			end := start + visibleHeight
			if end > len(m.adminRecords) {
				end = len(m.adminRecords)
			}
			for index := start; index < end; index++ {
				item := m.adminRecords[index]
				prefix := "  "
				if index == m.adminIndex {
					prefix = "› "
				}
				maxWidth := 58
				if m.width > 0 {
					maxWidth = m.width - 8
				}
				if maxWidth < 1 {
					maxWidth = 1
				}
				detailsText := item.Description
				if m.adminResource == management.ResourceStudents {
					detailsText = fmt.Sprintf("DNI %s · Código %s", item.DNI, item.Code)
				}
				if item.HasStatus {
					detailsText += "   ·   " + statusLabel(item.Enabled)
				}
				line := ""
				if m.adminResource == management.ResourceModalities {
					created := "—"
					if !item.CreatedAt.IsZero() {
						created = item.CreatedAt.Format("02-01-2006 15:04")
					}
					line = fmt.Sprintf("%s[%s] %s   Creado: %s   %s", prefix, formatRecordID(item.ID), fixedDisplayWidth(item.Title, 45), created, statusLabel(item.Enabled))
				} else if m.adminResource == management.ResourceStudents {
					line = fmt.Sprintf("%s[%s] %s   ", prefix, formatRecordID(item.ID), fixedDisplayWidth(item.Title, 45))
				} else {
					nameWidth := max(8, maxWidth*45/100)
					line = truncateDisplayWidth(fmt.Sprintf("%s[%s] %s", prefix, formatRecordID(item.ID), item.Title), nameWidth)
				}
				remaining := maxWidth - lipgloss.Width(line)
				if remaining > 0 && strings.TrimSpace(detailsText) != "" {
					line += strings.Repeat(" ", min(3, remaining))
					remaining = maxWidth - lipgloss.Width(line)
					if remaining > 0 {
						line += truncateDisplayWidth(detailsText, remaining)
					}
				}
				line = lipgloss.NewStyle().Width(maxWidth).Render(truncateDisplayWidth(line, maxWidth))
				if item.HasStatus && !item.Enabled {
					if index == m.adminIndex {
						line = rowDisabledSelectedStyle.Render(line)
					} else {
						line = studentDisabledStyle.Render(line)
					}
				} else if index == m.adminIndex {
					line = rowSelectedStyle.Render(line)
				}
				rows = append(rows, line)
			}
		}
		pageCount := 1
		if m.adminPageSize > 0 && m.adminTotal > 0 {
			pageCount = (m.adminTotal + m.adminPageSize - 1) / m.adminPageSize
		}
		rows = append(rows, "", mutedStyle.Render(fmt.Sprintf("Página %d/%d · %d por página · Total %d", m.adminPageNumber+1, pageCount, m.adminPageSize, m.adminTotal)))
		help = "V Ver detalle   C Crear   E/ENTER Editar   D Eliminar   N/P Páginas   R Actualizar   ESC Modelos"
		if m.adminResource == management.ResourceStudents {
			help = "/ Buscar DNI/Código   V Detalle   C Crear   E/ENTER Editar   D Eliminar   N/P Páginas   ESC Modelos"
		}
	case adminDetailPage:
		rows = append(rows, labelStyle.Render(fmt.Sprintf("%s · Detalle completo · #%s", resourceTitle(m.adminResource), formatRecordID(m.adminID))), "")
		visibleHeight := m.height - 12
		if visibleHeight < 1 {
			visibleHeight = 1
		}
		start := 0
		if m.adminField >= visibleHeight {
			start = m.adminField - visibleHeight + 1
		}
		end := min(start+visibleHeight, len(m.adminFields))
		for _, field := range m.adminFields[start:end] {
			value := strings.TrimSpace(field.Value)
			if strings.HasSuffix(field.Key, "_id") {
				if id, err := strconv.ParseInt(value, 10, 64); err == nil {
					value = formatRecordID(id)
				}
			}
			if value == "" {
				value = "—"
			} else if value == "true" {
				value = "Habilitado"
			} else if value == "false" {
				value = "Inhabilitado"
			}
			available := max(1, m.width-48)
			line := lipgloss.NewStyle().Width(28).Render(labelStyle.Render(field.Label)) + "  " + truncateDisplayWidth(value, available)
			rows = append(rows, line)
		}
		help = "↑/↓ Desplazar detalle   ESC/ENTER Volver a la lista"
	case adminFormPage:
		verb := "Nuevo"
		if m.adminID != 0 {
			verb = fmt.Sprintf("Editar #%s", formatRecordID(m.adminID))
		}
		rows = append(rows, labelStyle.Render(resourceTitle(m.adminResource)+" · "+verb), "")
		visibleHeight := m.height - 10
		if visibleHeight < 5 {
			visibleHeight = 8
		}
		start := 0
		if m.adminField >= visibleHeight {
			start = m.adminField - visibleHeight + 1
		}
		end := start + visibleHeight
		if end > len(m.adminFields) {
			end = len(m.adminFields)
		}
		for index := start; index < end; index++ {
			field := m.adminFields[index]
			prefix := "  "
			if index == m.adminField {
				prefix = "› "
			}
			value := field.Value
			if value == "" {
				value = "(vacío)"
			}
			if strings.HasSuffix(field.Key, "_id") {
				if id, err := strconv.ParseInt(value, 10, 64); err == nil {
					value = formatRecordID(id)
				}
			}
			if field.Key == "access_key" && field.Value != "" {
				value = strings.Repeat("•", len([]rune(field.Value)))
			}
			line := lipgloss.NewStyle().Width(34).Render(labelStyle.Render(field.Label)) + "  " + value
			if m.adminResource == management.ResourceStudents && (strings.HasPrefix(field.Key, "eligible_") || field.Key == "is_beneficiary") {
				if field.Value == "true" {
					line = lipgloss.NewStyle().Width(34).Render(labelStyle.Render(field.Label)) + "  " + enabledStyle.Render("Habilitado")
				} else if field.Value == "false" {
					line = lipgloss.NewStyle().Width(34).Render(labelStyle.Render(field.Label)) + "  " + studentDisabledStyle.Render("No habilitado")
				}
			}
			if index == m.adminField {
				line = selectedStyle.Render(line)
			}
			rows = append(rows, prefix+line)
		}
		help = "TAB/↑/↓ cambiar   ENTER avanzar/guardar   Ctrl+S guardar   ESC cancelar"
	case adminDeletePage:
		var selected management.Record
		for _, record := range m.adminRecords {
			if record.ID == m.adminID {
				selected = record
				break
			}
		}
		rows = append(rows, statusStyle.Render(fmt.Sprintf("¿Eliminar [%s] %s?", formatRecordID(selected.ID), selected.Title)))
		help = "Y confirmar   N/ESC cancelar"
	}
	body := lipgloss.JoinVertical(lipgloss.Left, rows...)
	width := m.width - 6
	if width < 1 {
		width = 1
	}
	if m.width > 0 {
		body = lipgloss.NewStyle().Width(width).MaxWidth(width).Height(max(1, m.height-8)).Render(body)
	}
	footer := lipgloss.NewStyle().Width(width).MaxWidth(width).BorderTop(true).BorderForeground(lipgloss.Color("#A1A1AA")).PaddingTop(1).Render(statusStyle.Render(truncateDisplayWidth(m.adminStatus, max(1, width-2))) + "\n" + mutedStyle.Render(help))
	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body, footer))
}

func resourceTitle(resource management.Resource) string {
	for _, info := range management.Resources() {
		if info.Key == resource {
			return info.Title
		}
	}
	return string(resource)
}

func statusLabel(enabled bool) string {
	if enabled {
		return "HABILITADO"
	}
	return "NO HABILITADO"
}

func sortedResources() []management.ResourceInfo {
	resources := management.Resources()
	sort.SliceStable(resources, func(i, j int) bool {
		return strings.ToLower(resources[i].Title) < strings.ToLower(resources[j].Title)
	})
	return resources
}

func truncateDisplayWidth(value string, maxWidth int) string {
	if maxWidth <= 0 || lipgloss.Width(value) <= maxWidth {
		return value
	}
	result := make([]rune, 0, len(value))
	width := 0
	for _, character := range value {
		characterWidth := lipgloss.Width(string(character))
		if width+characterWidth > maxWidth-1 {
			break
		}
		result = append(result, character)
		width += characterWidth
	}
	return string(result) + "…"
}

func fixedDisplayWidth(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(value) > width {
		if width <= 3 {
			return strings.Repeat(".", width)
		}
		return truncateDisplayWidthWithSuffix(value, width-3) + "..."
	}
	return value + strings.Repeat(" ", width-lipgloss.Width(value))
}

func formatRecordID(id int64) string {
	return fmt.Sprintf("%07d", id)
}

func truncateDisplayWidthWithSuffix(value string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	result := make([]rune, 0, len(value))
	width := 0
	for _, character := range value {
		characterWidth := lipgloss.Width(string(character))
		if width+characterWidth > maxWidth {
			break
		}
		result = append(result, character)
		width += characterWidth
	}
	return string(result) + strings.Repeat(" ", maxWidth-width)
}

func printableRunes(value []rune) string { return string(filteredRunes(value)) }

func filteredRunes(value []rune) []rune {
	filtered := make([]rune, 0, len(value))
	for _, character := range value {
		if !unicode.IsControl(character) {
			filtered = append(filtered, character)
		}
	}
	return filtered
}

func (m Model) reportView() string {
	date := m.now.Format("2006-01-02")
	if m.reportData != nil {
		date = m.reportData.Daily.Date.Format("2006-01-02")
	}
	meta := fmt.Sprintf("%s   %s", labelStyle.Render("Fecha"), date)
	rows := []string{titleStyle.Render("Reporte diario"), meta, ""}
	if m.reportBusy && m.reportData == nil {
		rows = append(rows, mutedStyle.Render("Cargando reportes..."))
	} else if m.reportError != "" && m.reportData == nil {
		rows = append(rows, statusStyle.Render("No se pudieron cargar los reportes: "+m.reportError))
	} else if m.reportData != nil {
		rows = append(rows, m.reportRows()...)
		if m.reportError != "" {
			rows = append(rows, statusStyle.Render("Actualización fallida: "+m.reportError))
		}
	}

	visibleHeight := m.height - 12
	if visibleHeight < 6 {
		visibleHeight = 6
	}
	maxStart := len(rows) - visibleHeight
	if maxStart < 0 {
		maxStart = 0
	}
	start := m.reportOffset
	if start > maxStart {
		start = maxStart
	}
	end := start + visibleHeight
	if end > len(rows) {
		end = len(rows)
	}
	body := lipgloss.JoinVertical(lipgloss.Left, m.systemHeader(), "", strings.Join(rows[start:end], "\n"))
	footer := mutedStyle.Render("↑/↓ o PgUp/PgDn desplazar   F3 Actualizar   ESC Volver")
	if m.width > 0 {
		width := m.width - 6
		if width < 1 {
			width = 1
		}
		height := m.height - 7
		if height < 1 {
			height = 1
		}
		body = lipgloss.NewStyle().Width(width).MaxWidth(width).Height(height).Render(body)
		footer = lipgloss.NewStyle().Width(width).MaxWidth(width).Render(footer)
	}
	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body, "", footer))
}

func (m Model) servedStudentsView() string {
	mealFilter := "Todos los servicios"
	if m.servedMeal != nil {
		mealFilter = mealName(*m.servedMeal)
	}
	rows := []string{
		m.systemHeader(), "",
		titleStyle.Render("Estudiantes atendidos"),
		fmt.Sprintf("Fecha de servicio: %s   ·   Servicio: %s", m.servedDate.Format("02-01-2006"), mealFilter),
		"",
	}
	if m.servedBusy {
		rows = append(rows, mutedStyle.Render("Consultando atenciones registradas..."))
	} else if m.servedError != "" {
		rows = append(rows, warningStyle.Render("No se pudieron cargar las atenciones: "+m.servedError))
	} else if len(m.servedItems) == 0 {
		rows = append(rows, mutedStyle.Render("No hay estudiantes atendidos para esta fecha y servicio."))
	} else {
		rows = append(rows, mutedStyle.Render(fmt.Sprintf("%d atención(es) · seleccione una fila para consultar su detalle", len(m.servedItems))), "")
		maxWidth := max(1, m.width-8)
		visibleHeight := max(1, m.height-20)
		start := 0
		if m.servedIndex >= visibleHeight {
			start = m.servedIndex - visibleHeight + 1
		}
		end := min(start+visibleHeight, len(m.servedItems))
		for index := start; index < end; index++ {
			item := m.servedItems[index]
			prefix := "  "
			if index == m.servedIndex {
				prefix = "› "
			}
			name := strings.TrimSpace(item.LastName + ", " + item.FirstName)
			line := fmt.Sprintf("%s[%s] %s   DNI %s · Código %s · %s · %s",
				prefix, formatRecordID(item.RegistrationID), fixedDisplayWidth(name, 45), item.DNI, item.StudentCode,
				mealName(item.Meal), item.RegisteredAt.Format("15:04:05"))
			line = lipgloss.NewStyle().Width(maxWidth).Render(truncateDisplayWidth(line, maxWidth))
			if index == m.servedIndex {
				line = rowSelectedStyle.Render(line)
			}
			rows = append(rows, line)
		}
	}
	if m.servedDetailMode && len(m.servedItems) > 0 && m.servedIndex < len(m.servedItems) {
		item := m.servedItems[m.servedIndex]
		rows = []string{
			m.systemHeader(), "",
			labelStyle.Render("Detalle completo de atención · Registro #" + formatRecordID(item.RegistrationID)), "",
			fieldLine("Fecha de atención", item.RegisteredAt.Format("02-01-2006 15:04:05")),
			fieldLine("Servicio", mealName(item.Meal)),
			fieldLine("Estudiante ID", formatRecordID(item.StudentID)),
			fieldLine("DNI", item.DNI),
			fieldLine("Código universitario", item.StudentCode),
			fieldLine("Apellidos", item.LastName),
			fieldLine("Nombres", item.FirstName),
			fieldLine("Escuela profesional", item.ProfessionalSchool),
			fieldLine("Programa académico", item.AcademicProgram),
			fieldLine("Facultad", item.Faculty),
			fieldLine("Modalidad de acceso", item.AccessModality),
			fieldLine("Ventanilla", item.WindowName),
			fieldLine("Programación ID", formatRecordID(item.ScheduleID)),
		}
	}
	help := "←/→ Fecha   B Desayuno   A Almuerzo   C Cena   T Todos   ↑/↓ Seleccionar   V Detalle   R Actualizar   E Exportar CSV   ESC Volver"
	if m.servedDetailMode {
		help = "ESC/ENTER Volver al listado"
	}
	width := max(1, m.width-6)
	height := max(1, m.height-8)
	body := lipgloss.NewStyle().Width(width).MaxWidth(width).Height(height).Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
	statusText, statusRender := m.servedStatus()
	statusLine := statusRender.Render(truncateDisplayWidth(statusText, max(1, width-2)))
	footer := lipgloss.NewStyle().Width(width).MaxWidth(width).BorderTop(true).BorderForeground(lipgloss.Color("#A1A1AA")).PaddingTop(1).Render(statusLine + "\n" + mutedStyle.Render(truncateDisplayWidth(help, max(1, width-2))))
	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body, footer))
}

func (m Model) servedStatus() (string, lipgloss.Style) {
	switch {
	case m.servedExporting:
		return "Exportando reporte de atenciones a CSV...", statusStyle
	case m.servedNotice != "" && m.servedNoticeError:
		return m.servedNotice, warningStyle
	case m.servedNotice != "":
		return m.servedNotice, successStyle
	case m.servedError != "":
		return "No se pudieron cargar las atenciones: " + m.servedError, warningStyle
	case m.servedBusy:
		return "Consultando atenciones registradas...", statusStyle
	default:
		return "Seleccione fecha y servicio (B/A/C) y presione E para exportar CSV.", statusStyle
	}
}

func (m Model) reportRows() []string {
	data := m.reportData
	rows := []string{
		labelStyle.Render("Resumen"),
		fmt.Sprintf("Total: %d   Beneficiarios: %d   Libres: %d", data.Daily.Total, data.Daily.BeneficiaryCount, data.Daily.FreeCount),
		"",
		labelStyle.Render("Por servicio"),
	}
	if len(data.Daily.Meals) == 0 {
		rows = append(rows, mutedStyle.Render("Sin horarios configurados para esta fecha."))
	} else {
		for _, meal := range data.Daily.Meals {
			rows = append(rows, fmt.Sprintf("%s: %d (beneficiarios %d, libres %d)", mealName(meal.Meal), meal.Total, meal.BeneficiaryCount, meal.FreeCount))
		}
	}
	rows = append(rows, "", labelStyle.Render("Por modalidad"))
	if len(data.Modalities) == 0 {
		rows = append(rows, mutedStyle.Render("Sin atenciones de beneficiarios."))
	} else {
		for _, modality := range data.Modalities {
			rows = append(rows, fmt.Sprintf("%s: %d", modality.ModalityName, modality.Count))
		}
	}
	rows = append(rows, "", labelStyle.Render("Por horario"))
	if len(data.Schedules) == 0 {
		rows = append(rows, mutedStyle.Render("Sin horarios configurados para esta fecha."))
	} else {
		for _, schedule := range data.Schedules {
			rows = append(rows, fmt.Sprintf("%s %s–%s: %d (beneficiarios %d, libres %d)", mealName(schedule.Meal), schedule.StartTime, schedule.EndTime, schedule.Total, schedule.BeneficiaryCount, schedule.FreeCount))
		}
	}
	rows = append(rows, "", labelStyle.Render("Atenciones libres"))
	if len(data.Free) == 0 {
		rows = append(rows, mutedStyle.Render("Sin atenciones libres."))
	} else {
		freeEntries := append([]entities.FreeAttendanceReport(nil), data.Free...)
		sort.SliceStable(freeEntries, func(i, j int) bool {
			left, right := strings.ToLower(strings.TrimSpace(freeEntries[i].Name)), strings.ToLower(strings.TrimSpace(freeEntries[j].Name))
			if left == right {
				return freeEntries[i].RegisteredAt.Before(freeEntries[j].RegisteredAt)
			}
			return left < right
		})
		for _, free := range freeEntries {
			identifier := free.Identifier
			if identifier == "" {
				identifier = "sin identificador"
			}
			line := fmt.Sprintf("%s %s · %s · %s · %s", free.RegisteredAt.Local().Format("15:04:05"), mealName(free.Meal), free.Name, identifier, free.WindowName)
			if free.CategoryName != "" {
				line += " · Categoría " + free.CategoryName
			}
			rows = append(rows, line)
		}
	}
	return rows
}

func (m Model) studentDetails() []string {
	if m.lastResult == nil {
		return []string{mutedStyle.Render("Sin búsqueda activa")}
	}
	result := m.lastResult
	if result.Student != nil {
		student := result.Student
		lines := []string{
			fieldLine("Nombre", student.FirstName+" "+student.LastName),
			fieldLine("DNI", student.DNI),
			fieldLine("Código", student.Code),
		}
		lines = append(lines, detailLine("Escuela", student.ProfessionalSchool))
		lines = append(lines, detailLine("Programa", student.AcademicProgram))
		lines = append(lines, detailLine("Facultad", student.Faculty))
		if result.Modality != nil {
			state, style := eligibilityState(result.Modality.IsActive)
			modality := result.Modality.Name
			if result.Modality.Alias != "" {
				modality += " (" + result.Modality.Alias + ")"
			}
			lines = append(lines, fieldLine("Modalidad de acceso", modality+" · "+style.Render(state)))
		}
		beneficiaryState, beneficiaryStyle := eligibilityState(student.IsBeneficiary)
		lines = append(lines, fieldLine("Beneficiario", beneficiaryStyle.Render(beneficiaryState)))
		for _, item := range []struct {
			label string
			meal  entities.MealType
		}{
			{label: "Desayuno", meal: entities.MealBreakfast},
			{label: "Almuerzo", meal: entities.MealLunch},
			{label: "Cena", meal: entities.MealDinner},
		} {
			state, style := eligibilityState(student.IsEligibleFor(item.meal))
			lines = append(lines, fieldLine(item.label, style.Render(state)))
		}
		if result.Registration != nil {
			lines = append(lines, fieldLine("Atención registrada", result.Registration.RegisteredAt.Local().Format("2006-01-02 15:04:05")+" · Ventanilla "+result.Registration.WindowName))
		}
		if result.Previous != nil {
			lines = append(lines, fieldLine("Atención previa", result.Previous.RegisteredAt.Local().Format("2006-01-02 15:04:05")+" · Ventanilla "+result.Previous.WindowName))
		}
		return lines
	}
	if result.Registration != nil && result.Registration.Type == entities.RegistrationFree {
		if result.Student != nil {
			return []string{
				fieldLine("Estudiante oficial", strings.TrimSpace(result.Student.FirstName+" "+result.Student.LastName)),
				fieldLine("DNI", result.Student.DNI), fieldLine("Código", result.Student.Code),
				fieldLine("Atención libre", result.Registration.RegisteredAt.Local().Format("2006-01-02 15:04:05")+" · Ventanilla "+result.Registration.WindowName),
			}
		}
		if result.Provisional != nil {
			provisional := result.Provisional
			name := strings.TrimSpace(provisional.FirstName + " " + provisional.LastName)
			return []string{
				fieldLine("Comensal provisional", nonEmptyValue(name, "Sin nombre")),
				fieldLine("Categoría del evento", nonEmptyValue(result.ProvisionalCategory, "No registrada")),
				fieldLine("DNI", nonEmptyValue(provisional.DNI, "No registrado")),
				fieldLine("Código", nonEmptyValue(provisional.StudentCode, "No registrado")),
				fieldLine("Atención registrada", result.Registration.RegisteredAt.Local().Format("2006-01-02 15:04:05")+" · Ventanilla "+result.Registration.WindowName),
			}
		}
		return []string{
			fmt.Sprintf("Registro libre: %s", result.Registration.FreeName),
			fmt.Sprintf("Atención registrada: %s · Ventanilla %s", result.Registration.RegisteredAt.Local().Format("2006-01-02 15:04:05"), result.Registration.WindowName),
		}
	}
	return []string{mutedStyle.Render("No se encontró información del estudiante")}
}

func (m Model) statusView() string {
	if m.lastResult == nil || m.status != m.lastResult.Detail {
		if strings.HasPrefix(m.status, "Error:") {
			return dangerStyle.Render(m.status)
		}
		return statusStyle.Render(m.status)
	}
	switch m.lastResult.Status {
	case entities.AttemptBeneficiaryOK, entities.AttemptFreeOK:
		return successStyle.Render(m.status)
	case entities.AttemptAlreadyRegistered, entities.AttemptOutsideWindow, entities.AttemptNoSchedule:
		return warningStyle.Render(m.status)
	case entities.AttemptNotFound, entities.AttemptNotEligible, entities.AttemptError:
		return dangerStyle.Render(m.status)
	default:
		return statusStyle.Render(m.status)
	}
}

func eligibilityState(enabled bool) (string, lipgloss.Style) {
	if enabled {
		return "Habilitado", enabledStyle
	}
	return "No habilitado", disabledStyle
}

func detailLine(label, value string) string {
	if strings.TrimSpace(value) == "" {
		value = "No registrada"
	}
	return fieldLine(label, value)
}

func fieldLine(label, value string) string {
	return lipgloss.NewStyle().Width(25).Render(labelStyle.Render(label)) + "  " + value
}

func textInput(value []rune, focused bool) string {
	text := string(value)
	if text == "" {
		text = "›"
	} else {
		text = "› " + text
	}
	if focused {
		text += "▏"
	}
	return text
}

func mealName(meal entities.MealType) string {
	switch meal {
	case entities.MealBreakfast:
		return "Desayuno"
	case entities.MealLunch:
		return "Almuerzo"
	case entities.MealDinner:
		return "Cena"
	default:
		return string(meal)
	}
}

func spanishWeekday(at time.Time) string {
	return [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}[at.Weekday()]
}
