package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"edu.unap.comedor/internal/application/attendance"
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

type Model struct {
	config       *config.Config
	attendance   *attendance.Service
	reports      *reports.Service
	search       []rune
	freeName     []rune
	freeID       []rune
	freeMode     bool
	freeIDFocus  bool
	keys         keyMap
	now          time.Time
	width        int
	height       int
	status       string
	active       *entities.ServiceSchedule
	lastResult   *attendance.Result
	reportMode   bool
	reportData   *reports.Summary
	reportError  string
	reportBusy   bool
	reportOffset int
	busy         bool
	quitting     bool
}

type keyMap struct {
	exit, search, free, reports, settings, backup key.Binding
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F4F4F5")).Background(lipgloss.Color("#166534")).Padding(0, 2)
	labelStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#166534"))
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#71717A"))
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#A1A1AA")).Padding(1, 2)
	statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#854D0E")).Background(lipgloss.Color("#FEF9C3")).Padding(0, 1)
)

// New creates the main screen model.
func New(cfg *config.Config, service *attendance.Service, reportService *reports.Service) Model {
	now := time.Now()
	return Model{
		config:     cfg,
		attendance: service,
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
	case tea.KeyMsg:
		return m.updateKey(msg)
	}
	return m, nil
}

func (m Model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.exit) {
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
		m.status = "La configuración se administra actualmente en config.json."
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
					m.freeID = append(m.freeID, msg.Runes...)
				} else if !m.freeIDFocus && len(m.freeName)+len(msg.Runes) <= 100 {
					m.freeName = append(m.freeName, msg.Runes...)
				}
			} else if len(m.search)+len(msg.Runes) <= 30 {
				m.search = append(m.search, msg.Runes...)
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}
	if m.reportMode {
		return m.reportView()
	}

	header := titleStyle.Render(m.config.Application.Name)
	meta := fmt.Sprintf("%s   %s\n%s   %s", labelStyle.Render("Fecha"), m.now.Format("2006-01-02"), labelStyle.Render("Hora"), m.now.Format("15:04:05"))
	if m.width > 4 {
		meta = lipgloss.NewStyle().Width(m.width - 4).Align(lipgloss.Right).Render(meta)
	}
	serviceName := "No hay servicio activo"
	if m.active != nil {
		serviceName = mealName(m.active.Meal)
	}
	window := m.config.Institution.Window
	if window == "" {
		window = "No configurada"
	}

	content := []string{
		lipgloss.JoinHorizontal(lipgloss.Top, header, meta),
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
	content = append(content, "", labelStyle.Render("Estado"), statusStyle.Render(m.status), "")
	content = append(content, labelStyle.Render("Estadísticas del día"))
	if m.reportData != nil {
		content = append(content, mutedStyle.Render(fmt.Sprintf("Atenciones: %d  Beneficiarios: %d  Libres: %d", m.reportData.Daily.Total, m.reportData.Daily.BeneficiaryCount, m.reportData.Daily.FreeCount)))
	} else {
		content = append(content, mutedStyle.Render("Sin datos disponibles"))
	}
	content = append(content, "", mutedStyle.Render("F1 Buscar/Registrar   F2 Libre   F3 Reportes   F4 Configuración   F5 Respaldo   ESC Salir"))

	body := lipgloss.JoinVertical(lipgloss.Left, content...)
	width := m.width - 4
	if width < 36 {
		width = 72
	}
	if width > 0 {
		body = boxStyle.Width(width).Render(body)
	}
	return body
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
	if m.width > 4 {
		width := m.width - 4
		body = lipgloss.NewStyle().Width(width).Render(body)
		footer = lipgloss.NewStyle().Width(width).Render(footer)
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
		if result.Previous != nil {
			lines = append(lines, fmt.Sprintf("Atendido: %s en ventanilla %s", result.Previous.RegisteredAt.Format("15:04:05"), result.Previous.WindowName))
		}
		return lines
	}
	if result.Registration != nil && result.Registration.Type == entities.RegistrationFree {
		return []string{fmt.Sprintf("Registro libre: %s", result.Registration.FreeName)}
	}
	return []string{mutedStyle.Render("No se encontró información del estudiante")}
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
