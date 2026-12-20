package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"

	"edu.unap.comedor/internal/app"
	"edu.unap.comedor/internal/config"
	appcontext "edu.unap.comedor/internal/context"
	"edu.unap.comedor/internal/database"
	"edu.unap.comedor/internal/logging"
)

// Build loads local settings and prepares shared application services.
func Build(configPath string) (*app.Application, func(), error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, nil, err
	}
	if err := os.MkdirAll(filepath.Dir(cfg.Storage.DatabasePath), 0o755); err != nil {
		return nil, nil, fmt.Errorf("create database directory: %w", err)
	}
	if err := os.MkdirAll(cfg.Storage.BackupPath, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create backup directory: %w", err)
	}
	if err := os.MkdirAll(cfg.Storage.ExportPath, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create export directory: %w", err)
	}
	db, err := database.Open(cfg.Storage.DatabasePath)
	if err != nil {
		return nil, nil, err
	}

	logger, logFile, err := logging.New(cfg.Storage.LogPath)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	logger.Info("database ready", "path", cfg.Storage.DatabasePath)
	ctx := &appcontext.ApplicationContext{Config: cfg, Logger: logger, DB: db}
	return app.New(ctx), func() {
		_ = db.Close()
		_ = logFile.Close()
	}, nil
}
