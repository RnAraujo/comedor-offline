package context

import (
	"log/slog"

	"edu.unap.comedor/internal/config"
)

type ApplicationContext struct {
	Config *config.Config
	Logger *slog.Logger
}
