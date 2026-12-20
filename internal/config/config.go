package config

// Config contains all local settings required by the application.
type Config struct {
	Application ApplicationConfig `json:"application"`
	Storage     StorageConfig     `json:"storage"`
	Institution InstitutionConfig `json:"institution"`
	Interface   InterfaceConfig   `json:"interface"`
}

type ApplicationConfig struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type StorageConfig struct {
	DatabasePath string `json:"database_path"`
	LogPath      string `json:"log_path"`
	BackupPath   string `json:"backup_path"`
	ExportPath   string `json:"export_path"`
}

type InstitutionConfig struct {
	University string `json:"university"`
	Window     string `json:"window"`
}

type InterfaceConfig struct {
	Language       string `json:"language"`
	Theme          string `json:"theme"`
	RecordsPerPage int    `json:"records_per_page"`
}
