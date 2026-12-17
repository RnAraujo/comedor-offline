package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"edu.unap.comedor/internal/config"
)

type tickMsg time.Time

type Model struct {
	config   *config.Config
	search   []rune
	keys     keyMap
	now      time.Time
	width    int
	height   int
	status   string
	quitting bool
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
func New(cfg *config.Config) Model {
	return Model{
		config: cfg,
		now:    time.Now(),
		keys: keyMap{
			exit:     key.NewBinding(key.WithKeys("esc", "ctrl+c")),
			search:   key.NewBinding(key.WithKeys("f1")),
			free:     key.NewBinding(key.WithKeys("f2")),
			reports:  key.NewBinding(key.WithKeys("f3")),
			settings: key.NewBinding(key.WithKeys("f4")),
			backup:   key.NewBinding(key.WithKeys("f5")),
		},
		status: "Sistema listo. La búsqueda y el registro se habilitarán en la siguiente etapa.",
	}
}

func (m Model) Init() tea.Cmd { return tick() }

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		m.now = time.Time(msg)
		return m, tick()
	case tea.KeyMsg:
		switch msg.String() {
		case "backspace", "ctrl+h":
			if len(m.search) > 0 {
				m.search = m.search[:len(m.search)-1]
			}
			return m, nil
		case "enter":
			if len(m.search) == 0 {
				m.status = "Ingresa un DNI o código universitario para buscar."
			} else {
				m.status = "La búsqueda de estudiantes estará disponible en la siguiente etapa."
			}
			return m, nil
		}
		switch {
		case key.Matches(msg, m.keys.exit):
			m.quitting = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.search):
			m.status = "Escribe el DNI o código universitario y presiona ENTER."
			return m, nil
		case key.Matches(msg, m.keys.free):
			m.status = "El registro de estudiantes libres estará disponible en una siguiente etapa."
			return m, nil
		case key.Matches(msg, m.keys.reports):
			m.status = "Los reportes estarán disponibles en una siguiente etapa."
			return m, nil
		case key.Matches(msg, m.keys.settings):
			m.status = "La configuración se administra actualmente en config.json."
			return m, nil
		case key.Matches(msg, m.keys.backup):
			m.status = "El respaldo de la base de datos estará disponible en una siguiente etapa."
			return m, nil
		default:
			if msg.Type == tea.KeyRunes && len(m.search)+len(msg.Runes) <= 20 {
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

	date := m.now.Format("2006-01-02")
	clock := m.now.Format("15:04:05")
	window := m.config.Institution.Window
	if window == "" {
		window = "No configurada"
	}
	service := "Sin servicio seleccionado"

	header := titleStyle.Render(m.config.Application.Name)
	meta := fmt.Sprintf("%s   %s\n%s   %s", labelStyle.Render("Fecha"), date, labelStyle.Render("Hora"), clock)
	if m.width > 4 {
		meta = lipgloss.NewStyle().Width(m.width - 4).Align(lipgloss.Right).Render(meta)
	}

	content := []string{
		lipgloss.JoinHorizontal(lipgloss.Top, header, meta),
		"",
		fmt.Sprintf("%s  %s", labelStyle.Render("Servicio"), service),
		fmt.Sprintf("%s  %s", labelStyle.Render("Ventanilla"), window),
		"",
		labelStyle.Render("Buscar estudiante"),
		searchInput(m.search),
		"",
		labelStyle.Render("Información del estudiante"),
		mutedStyle.Render("Sin búsqueda activa"),
		"",
		labelStyle.Render("Estado"),
		statusStyle.Render(m.status),
		"",
		labelStyle.Render("Estadísticas del día"),
		mutedStyle.Render("Atenciones: disponibles cuando se habilite el registro"),
		"",
		mutedStyle.Render("F1 Buscar   F2 Libre   F3 Reportes   F4 Configuración   F5 Respaldo   ESC Salir"),
	}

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

func searchInput(value []rune) string {
	if len(value) == 0 {
		return mutedStyle.Render("› DNI o código universitario")
	}
	return "› " + string(value) + "▏"
}
