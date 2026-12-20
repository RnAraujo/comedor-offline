package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const DefaultFileName = "config.json"

// Load reads and validates the JSON configuration file.
func Load(path string) (*Config, error) {
	if path == "" {
		path = DefaultFileName
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(contents, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	baseDir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("resolve config directory: %w", err)
	}
	cfg.Storage.DatabasePath = resolvePath(baseDir, cfg.Storage.DatabasePath)
	cfg.Storage.LogPath = resolvePath(baseDir, cfg.Storage.LogPath)
	cfg.Storage.BackupPath = resolvePath(baseDir, cfg.Storage.BackupPath)
	cfg.Storage.ExportPath = resolvePath(baseDir, cfg.Storage.ExportPath)
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Application.Name == "" {
		c.Application.Name = "Comedor Offline"
	}
	if c.Application.Version == "" {
		c.Application.Version = "0.1.0"
	}
	if c.Storage.DatabasePath == "" {
		c.Storage.DatabasePath = "database/comedor.db"
	}
	if c.Storage.LogPath == "" {
		c.Storage.LogPath = "logs/comedor.log"
	}
	if c.Storage.BackupPath == "" {
		c.Storage.BackupPath = "backups"
	}
	if c.Storage.ExportPath == "" {
		c.Storage.ExportPath = "exports"
	}
	if c.Interface.Language == "" {
		c.Interface.Language = "es"
	}
	if c.Interface.Theme == "" {
		c.Interface.Theme = "default"
	}
	if c.Interface.RecordsPerPage == 0 {
		c.Interface.RecordsPerPage = 100
	}
}

// Validate checks required configuration values before startup.
func (c Config) Validate() error {
	var missing []string
	if strings.TrimSpace(c.Application.Name) == "" {
		missing = append(missing, "application.name")
	}
	if strings.TrimSpace(c.Application.Version) == "" {
		missing = append(missing, "application.version")
	}
	if strings.TrimSpace(c.Storage.DatabasePath) == "" {
		missing = append(missing, "storage.database_path")
	}
	if strings.TrimSpace(c.Storage.LogPath) == "" {
		missing = append(missing, "storage.log_path")
	}
	if strings.TrimSpace(c.Storage.BackupPath) == "" {
		missing = append(missing, "storage.backup_path")
	}
	if strings.TrimSpace(c.Storage.ExportPath) == "" {
		missing = append(missing, "storage.export_path")
	}
	if len(missing) > 0 {
		return fmt.Errorf("invalid config: missing %s", strings.Join(missing, ", "))
	}
	if c.Interface.RecordsPerPage < 1 || c.Interface.RecordsPerPage > 200 {
		return fmt.Errorf("invalid config: interface.records_per_page must be between 1 and 200")
	}
	return nil
}

func resolvePath(baseDir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(baseDir, path)
}
