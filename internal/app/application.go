package app

import (
	"fmt"

	"edu.unap.comedor/internal/context"
)

type Application struct{ Ctx *context.ApplicationContext }

func New(c *context.ApplicationContext) *Application { return &Application{Ctx: c} }

// Run starts the current first-version console shell.
func (a *Application) Run() error {
	cfg := a.Ctx.Config
	a.Ctx.Logger.Info("application started", "version", cfg.Application.Version)
	fmt.Printf("%s v%s\n", cfg.Application.Name, cfg.Application.Version)
	fmt.Println("Preparación local completada.")
	if cfg.Institution.University != "" {
		fmt.Printf("Universidad: %s\n", cfg.Institution.University)
	}
	if cfg.Institution.Window != "" {
		fmt.Printf("Ventanilla: %s\n", cfg.Institution.Window)
	}
	fmt.Printf("Base de datos: %s\n", cfg.Storage.DatabasePath)
	fmt.Printf("Respaldos: %s\n", cfg.Storage.BackupPath)
	return nil
}
