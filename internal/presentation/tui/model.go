package tui

import (
	"context"
	"fmt"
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

type reportsMsg struct {
	summary reports.Summary
	err     error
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
	adminDeletePage    = "delete"
)

type Model struct {
	config          *config.Config
	attendance      *attendance.Service
	management      *management.Service
	reports         *reports.Service
	search          []rune
	freeName        []rune
	freeID          []rune
	freeMode        bool
	freeIDFocus     bool
	keys            keyMap
	now             time.Time
	width           int
	height          int
	status          string
	active          *entities.ServiceSchedule
	lastResult      *attendance.Result
	reportMode      bool
	reportData      *reports.Summary
	reportError     string
	reportBusy      bool
	reportOffset    int
	adminMode       bool
	adminPage       string
	adminResource   management.Resource
	adminIndex      int
	adminRecords    []management.Record
	adminPageNumber int
	adminPageSize   int
	adminTotal      int
	adminFields     []management.Field
	adminField      int
	adminID         int64
	adminBusy       bool
	adminStatus     string
	busy            bool
	quitting        bool
}

type keyMap struct {
	exit, search, free, reports, settings, backup key.Binding
}

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F4F4F5")).Background(lipgloss.Color("#166534")).Padding(0, 2)
	labelStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#166534"))
	mutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#71717A"))
	boxStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#A1A1AA")).Padding(1, 2)
	statusStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#854D0E")).Background(lipgloss.Color("#FEF9C3")).Padding(0, 1)
	successStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#166534")).Padding(0, 1)
	dangerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#B91C1C")).Padding(0, 1)
	warningStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7C2D12")).Background(lipgloss.Color("#FED7AA")).Padding(0, 1)
	enabledStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#15803D")).Bold(true)
	disabledStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#B91C1C")).Bold(true)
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
			exit:     key.NewBinding(key.WithKeys("esc", "ctrl+c")),
			search:   key.NewBinding(key.WithKeys("f1")),
			free:     key.NewBinding(key.WithKeys("f2")),
			reports:  key.NewBinding(key.WithKeys("f3")),
			settings: key.NewBinding(key.WithKeys("f4")),
			backup:   key.NewBinding(key.WithKeys("f5")),
		},
		status: "Sistema listo. Busca por DNI o código y presiona ENTER para registrar.",
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tick(), loadSchedule(m.attendance, m.now), loadReports(m.reports, m.now))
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

func registerFree(service *attendance.Service, request attendance.FreeRequest) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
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

func loadAdminList(service *management.Service, resource management.Resource) tea.Cmd {
	return loadAdminPage(service, resource, 0)
}

func loadAdminPage(service *management.Service, resource management.Resource, pageNumber int) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		page, err := service.ListResourcePage(ctx, resource, pageNumber, 100)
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
	case attendanceMsg:
		m.busy = false
		m.lastResult = &msg.result
		if msg.err != nil {
			m.status = "Error: " + msg.err.Error()
		} else {
			m.status = msg.result.Detail
			if msg.result.Status == entities.AttemptBeneficiaryOK || msg.result.Status == entities.AttemptFreeOK {
				m.search = nil
				m.freeName = nil
				m.freeID = nil
				m.freeMode = false
				m.freeIDFocus = false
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
			m.adminStatus = "TAB cambia de campo; ENTER avanza; Ctrl+S guarda."
			m.adminPage = adminFormPage
		}
	case adminSavedMsg:
		m.adminBusy = false
		if msg.err != nil {
			m.adminStatus = "No se guardó: " + msg.err.Error()
		} else {
			m.adminStatus = fmt.Sprintf("Registro guardado (ID %d).", msg.record.ID)
			m.adminPage = adminListPage
			m.adminIndex = 0
			m.adminPageNumber = 0
			return m, loadAdminList(m.management, m.adminResource)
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
			return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber)
		}
	case tea.KeyMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

func (m Model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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
		if m.freeMode {
			m.freeMode = false
			m.freeName, m.freeID = nil, nil
			m.status = "Registro libre cancelado."
			return m, nil
		}
		m.quitting = true
		return m, tea.Quit
	}
	if m.adminMode {
		return m.updateAdminKey(msg)
	}
	if m.busy {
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
		if m.active == nil {
			m.status = "No hay un servicio activo para registrar la atención libre."
			return m, nil
		}
		m.freeMode = true
		m.freeIDFocus = false
		m.freeName, m.freeID = nil, nil
		m.status = "Completa el nombre; TAB cambia al identificador opcional y ENTER registra."
		return m, nil
	case key.Matches(msg, m.keys.reports):
		m.reportMode = true
		m.reportBusy = true
		m.reportOffset = 0
		m.reportError = ""
		return m, loadReports(m.reports, m.now)
	case key.Matches(msg, m.keys.settings):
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
			m.freeIDFocus = !m.freeIDFocus
		}
		return m, nil
	case "backspace", "ctrl+h":
		if m.freeMode {
			if m.freeIDFocus && len(m.freeID) > 0 {
				m.freeID = m.freeID[:len(m.freeID)-1]
			} else if !m.freeIDFocus && len(m.freeName) > 0 {
				m.freeName = m.freeName[:len(m.freeName)-1]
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
		if m.active == nil {
			m.status = "No hay un horario activo. Configure los horarios del día para registrar atenciones."
			return m, nil
		}
		m.busy = true
		m.status = "Registrando atención..."
		if m.freeMode {
			return m, registerFree(m.attendance, attendance.FreeRequest{
				Name: string(m.freeName), Identifier: string(m.freeID), Meal: m.active.Meal,
				At: m.now, WindowName: m.config.Institution.Window,
			})
		}
		if strings.TrimSpace(string(m.search)) == "" {
			m.busy = false
			m.status = "Ingresa un DNI o código universitario para buscar."
			return m, nil
		}
		return m, registerStudent(m.attendance, attendance.Request{
			Identifier: string(m.search), Meal: m.active.Meal, At: m.now,
			WindowName: m.config.Institution.Window,
		})
	default:
		if msg.Type == tea.KeyRunes {
			if m.freeMode {
				if m.freeIDFocus && len(m.freeID)+len(msg.Runes) <= 30 {
					m.freeID = append(m.freeID, filteredRunes(msg.Runes)...)
				} else if !m.freeIDFocus && len(m.freeName)+len(msg.Runes) <= 100 {
					m.freeName = append(m.freeName, filteredRunes(msg.Runes)...)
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
	switch m.adminPage {
	case adminResourcesPage:
		resources := management.Resources()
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
			m.adminRecords = nil
			m.adminIndex = 0
			m.adminPageNumber = 0
			m.adminTotal = 0
			m.adminPage = adminListPage
			m.adminBusy = true
			return m, loadAdminList(m.management, m.adminResource)
		}
	case adminListPage:
		switch keyName {
		case "esc":
			m.adminPage = adminResourcesPage
			m.adminIndex = 0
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
			return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber)
		case "n", "pgdown":
			if (m.adminPageNumber+1)*m.adminPageSize < m.adminTotal {
				m.adminPageNumber++
				m.adminIndex = 0
				m.adminBusy = true
				return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber)
			}
			return m, nil
		case "p", "pgup":
			if m.adminPageNumber > 0 {
				m.adminPageNumber--
				m.adminIndex = 0
				m.adminBusy = true
				return m, loadAdminPage(m.management, m.adminResource, m.adminPageNumber)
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
	if m.adminMode {
		return m.adminView()
	}
	if m.reportMode {
		return m.reportView()
	}

	header := titleStyle.Render(m.config.Application.Name)
	meta := fmt.Sprintf("%s   %s\n%s   %s", labelStyle.Render("Fecha"), m.now.Format("2006-01-02"), labelStyle.Render("Hora"), m.now.Format("15:04:05"))
	if m.width > 4 {
		metaWidth := m.width - 8
		if metaWidth < 1 {
			metaWidth = 1
		}
		meta = lipgloss.NewStyle().Width(metaWidth).MaxWidth(metaWidth).Align(lipgloss.Right).Render(meta)
	}
	serviceName := "No hay servicio activo"
	if m.active != nil {
		serviceName = mealName(m.active.Meal)
	}
	window := m.config.Institution.Window
	if window == "" {
		window = "No configurada"
	}

	headerRow := lipgloss.JoinHorizontal(lipgloss.Top, header, meta)
	if m.width > 0 && m.width < 72 {
		headerRow = lipgloss.JoinVertical(lipgloss.Left, header, meta)
	}
	content := []string{
		headerRow,
		"",
		fmt.Sprintf("%s  %s", labelStyle.Render("Servicio"), serviceName),
		fmt.Sprintf("%s  %s", labelStyle.Render("Ventanilla"), window),
		"",
	}
	if m.freeMode {
		content = append(content,
			labelStyle.Render("Registro libre"),
			fmt.Sprintf("Nombre: %s", textInput(m.freeName, !m.freeIDFocus)),
			fmt.Sprintf("DNI/Código (opcional): %s", textInput(m.freeID, m.freeIDFocus)),
			"",
		)
	} else {
		content = append(content,
			labelStyle.Render("Buscar y registrar estudiante"),
			textInput(m.search, false),
			"",
		)
	}
	content = append(content, labelStyle.Render("Información del estudiante"))
	content = append(content, m.studentDetails()...)
	content = append(content, "", labelStyle.Render("Estado"), m.statusView(), "")
	content = append(content, labelStyle.Render("Estadísticas del día"))
	if m.reportData != nil {
		content = append(content, mutedStyle.Render(fmt.Sprintf("Atenciones: %d  Beneficiarios: %d  Libres: %d", m.reportData.Daily.Total, m.reportData.Daily.BeneficiaryCount, m.reportData.Daily.FreeCount)))
	} else {
		content = append(content, mutedStyle.Render("Sin datos disponibles"))
	}
	content = append(content, "", mutedStyle.Render("F1 Buscar/Registrar   F2 Libre   F3 Reportes   F4 Administración   F5 Respaldo   ESC Salir"))

	body := lipgloss.JoinVertical(lipgloss.Left, content...)
	width := 66
	if m.width > 0 {
		width = m.width - 6
		if width < 1 {
			width = 1
		}
	}
	body = lipgloss.NewStyle().Width(width).MaxWidth(width).Render(body)
	return boxStyle.Render(body)
}

func (m Model) adminView() string {
	rows := []string{titleStyle.Render("Administración de datos"), ""}
	switch m.adminPage {
	case adminResourcesPage:
		rows = append(rows, labelStyle.Render("Selecciona un modelo"), "")
		for index, resource := range management.Resources() {
			prefix := "  "
			if index == m.adminIndex {
				prefix = "› "
			}
			rows = append(rows, prefix+resource.Title)
		}
		rows = append(rows, "", mutedStyle.Render(m.adminStatus), mutedStyle.Render("↑/↓ seleccionar   ENTER abrir   ESC volver"))
	case adminListPage:
		rows = append(rows, labelStyle.Render(resourceTitle(m.adminResource)), "")
		if m.adminBusy && len(m.adminRecords) == 0 {
			rows = append(rows, mutedStyle.Render("Cargando registros..."))
		} else if len(m.adminRecords) == 0 {
			rows = append(rows, mutedStyle.Render("No hay registros."))
		} else {
			visibleHeight := m.height - 9
			if visibleHeight < 6 {
				visibleHeight = 10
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
				line := fmt.Sprintf("%s[%d] %s — %s", prefix, item.ID, item.Title, item.Description)
				maxWidth := 58
				if m.width > 0 {
					maxWidth = m.width - 8
				}
				if maxWidth < 1 {
					maxWidth = 1
				}
				rows = append(rows, truncateDisplayWidth(line, maxWidth))
			}
		}
		pageCount := 1
		if m.adminPageSize > 0 && m.adminTotal > 0 {
			pageCount = (m.adminTotal + m.adminPageSize - 1) / m.adminPageSize
		}
		rows = append(rows, "", mutedStyle.Render(m.adminStatus), mutedStyle.Render(fmt.Sprintf("Página %d/%d · Total %d", m.adminPageNumber+1, pageCount, m.adminTotal)), mutedStyle.Render("C Crear   E Editar   D Eliminar   N/P Página sig./ant.   R Actualizar   ESC Modelos"))
	case adminFormPage:
		verb := "Nuevo"
		if m.adminID != 0 {
			verb = fmt.Sprintf("Editar #%d", m.adminID)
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
			rows = append(rows, fmt.Sprintf("%s%s: %s", prefix, field.Label, value))
		}
		rows = append(rows, "", statusStyle.Render(m.adminStatus), mutedStyle.Render("TAB/↑/↓ cambiar campo   ENTER avanzar/guardar   Ctrl+S guardar   ESC cancelar"))
	case adminDeletePage:
		var selected management.Record
		for _, record := range m.adminRecords {
			if record.ID == m.adminID {
				selected = record
				break
			}
		}
		rows = append(rows, statusStyle.Render(fmt.Sprintf("¿Eliminar [%d] %s?", selected.ID, selected.Title)), "", mutedStyle.Render(m.adminStatus), mutedStyle.Render("Y confirmar   N/ESC cancelar"))
	}
	body := lipgloss.JoinVertical(lipgloss.Left, rows...)
	if m.width > 0 {
		width := m.width - 6
		if width < 1 {
			width = 1
		}
		body = lipgloss.NewStyle().Width(width).MaxWidth(width).Render(body)
	}
	return boxStyle.Render(body)
}

func resourceTitle(resource management.Resource) string {
	for _, info := range management.Resources() {
		if info.Key == resource {
			return info.Title
		}
	}
	return string(resource)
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
	header := titleStyle.Render("Reporte diario")
	meta := fmt.Sprintf("%s   %s", labelStyle.Render("Fecha"), date)
	rows := []string{header, meta, ""}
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

	visibleHeight := m.height - 8
	if visibleHeight < 6 {
		visibleHeight = 12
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
	body := strings.Join(rows[start:end], "\n")
	footer := mutedStyle.Render("↑/↓ o PgUp/PgDn desplazar   F3 Actualizar   ESC Volver")
	if m.width > 0 {
		width := m.width - 6
		if width < 1 {
			width = 1
		}
		body = lipgloss.NewStyle().Width(width).MaxWidth(width).Render(body)
		footer = lipgloss.NewStyle().Width(width).MaxWidth(width).Render(footer)
	}
	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, body, "", footer))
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
		for _, free := range data.Free {
			identifier := free.Identifier
			if identifier == "" {
				identifier = "sin identificador"
			}
			rows = append(rows, fmt.Sprintf("%s %s · %s · %s · %s", free.RegisteredAt.Local().Format("15:04:05"), mealName(free.Meal), free.Name, identifier, free.WindowName))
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
			fmt.Sprintf("%s  %s %s", labelStyle.Render("Nombre"), student.FirstName, student.LastName),
			fmt.Sprintf("%s  %s   %s  %s", labelStyle.Render("DNI"), student.DNI, labelStyle.Render("Código"), student.Code),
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
			lines = append(lines, fmt.Sprintf("%s  %s · %s", labelStyle.Render("Modalidad de acceso"), modality, style.Render(state)))
		}
		beneficiaryState, beneficiaryStyle := eligibilityState(student.IsBeneficiary)
		lines = append(lines, fmt.Sprintf("%s  %s", labelStyle.Render("Beneficiario"), beneficiaryStyle.Render(beneficiaryState)))
		for _, item := range []struct {
			label string
			meal  entities.MealType
		}{
			{label: "Desayuno", meal: entities.MealBreakfast},
			{label: "Almuerzo", meal: entities.MealLunch},
			{label: "Cena", meal: entities.MealDinner},
		} {
			state, style := eligibilityState(student.IsEligibleFor(item.meal))
			lines = append(lines, fmt.Sprintf("%s  %s", labelStyle.Render(item.label), style.Render(state)))
		}
		if result.Registration != nil {
			lines = append(lines, fmt.Sprintf("Atención registrada: %s · Ventanilla %s", result.Registration.RegisteredAt.Local().Format("2006-01-02 15:04:05"), result.Registration.WindowName))
		}
		if result.Previous != nil {
			lines = append(lines, fmt.Sprintf("Atención previa: %s · Ventanilla %s", result.Previous.RegisteredAt.Local().Format("2006-01-02 15:04:05"), result.Previous.WindowName))
		}
		return lines
	}
	if result.Registration != nil && result.Registration.Type == entities.RegistrationFree {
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
	return fmt.Sprintf("%s  %s", labelStyle.Render(label), value)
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
