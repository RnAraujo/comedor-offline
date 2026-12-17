package context

import (
	"database/sql"
	"log/slog"

	"edu.unap.comedor/internal/config"
)

type ApplicationContext struct {
	Config *config.Config
	Logger *slog.Logger
	DB     *sql.DB
}
