package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"

	"edu.unap.comedor/internal/app"
	"edu.unap.comedor/internal/config"
	appcontext "edu.unap.comedor/internal/context"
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

	logger, logFile, err := logging.New(cfg.Storage.LogPath)
	if err != nil {
		return nil, nil, err
	}
	ctx := &appcontext.ApplicationContext{Config: cfg, Logger: logger}
	return app.New(ctx), func() { _ = logFile.Close() }, nil
}
