package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"edu.unap.comedor/internal/application/attendance"
	"edu.unap.comedor/internal/application/management"
	"edu.unap.comedor/internal/application/reports"
	"edu.unap.comedor/internal/context"
	sqliterepo "edu.unap.comedor/internal/database/repository"
	"edu.unap.comedor/internal/presentation/tui"
)

type Application struct {
	Ctx               *context.ApplicationContext
	ManagementService *management.Service
}

func New(c *context.ApplicationContext) *Application {
	return &Application{
		Ctx: c,
		ManagementService: management.NewService(
			sqliterepo.NewStudentRepository(c.DB),
			sqliterepo.NewAccessModalityRepository(c.DB),
			sqliterepo.NewServiceScheduleRepository(c.DB),
			sqliterepo.NewOperatorRepository(c.DB),
			sqliterepo.NewProvisionalCategoryRepository(c.DB),
			sqliterepo.NewProvisionalStudentRepository(c.DB),
			sqliterepo.NewMealRegistrationRepository(c.DB),
			sqliterepo.NewMealAttemptLogRepository(c.DB),
		),
	}
}

// Run starts the current first-version console shell.
func (a *Application) Run() error {
	cfg := a.Ctx.Config
	a.Ctx.Logger.Info("application started", "version", cfg.Application.Version)
	studentRepo := sqliterepo.NewStudentRepository(a.Ctx.DB)
	modalityRepo := sqliterepo.NewAccessModalityRepository(a.Ctx.DB)
	scheduleRepo := sqliterepo.NewServiceScheduleRepository(a.Ctx.DB)
	registrationRepo := sqliterepo.NewMealRegistrationRepository(a.Ctx.DB)
	attemptRepo := sqliterepo.NewMealAttemptLogRepository(a.Ctx.DB)
	reportsRepo := sqliterepo.NewReportsRepository(a.Ctx.DB)
	attendanceService := attendance.NewService(studentRepo, modalityRepo, scheduleRepo, registrationRepo, attemptRepo,
		sqliterepo.NewProvisionalCategoryRepository(a.Ctx.DB), sqliterepo.NewProvisionalStudentRepository(a.Ctx.DB))
	reportsService := reports.NewService(reportsRepo)
	program := tea.NewProgram(tui.New(cfg, attendanceService, reportsService, a.ManagementService), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		return err
	}
	a.Ctx.Logger.Info("application stopped")
	return nil
}
