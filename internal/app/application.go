package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"edu.unap.comedor/internal/context"
	"edu.unap.comedor/internal/presentation/tui"
)

type Application struct{ Ctx *context.ApplicationContext }

func New(c *context.ApplicationContext) *Application { return &Application{Ctx: c} }

// Run starts the current first-version console shell.
func (a *Application) Run() error {
	cfg := a.Ctx.Config
	a.Ctx.Logger.Info("application started", "version", cfg.Application.Version)
	program := tea.NewProgram(tui.New(cfg), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		return err
	}
	a.Ctx.Logger.Info("application stopped")
	return nil
}
