package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

const latestSchemaVersion = 6

//go:embed schema.sql migration_2.sql migration_3.sql migration_4.sql migration_5.sql migration_6.sql
var schemaFiles embed.FS

// Open opens the SQLite database, enables foreign keys, and applies migrations.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	// One connection keeps SQLite PRAGMA settings consistent for this desktop app.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect to SQLite database: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys = OFF"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("disable SQLite foreign keys for migration: %w", err)
	}
	if err := migrate(context.Background(), db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable SQLite foreign keys: %w", err)
	}
	return db, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin database migration: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_version (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		version INTEGER NOT NULL
	)`); err != nil {
		return fmt.Errorf("create schema version table: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO schema_version (id, version) VALUES (1, 0)`); err != nil {
		return fmt.Errorf("initialize schema version: %w", err)
	}
	var current int
	if err := tx.QueryRowContext(ctx, `SELECT version FROM schema_version WHERE id = 1`).Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if current > latestSchemaVersion {
		return fmt.Errorf("database schema version %d is newer than supported version %d", current, latestSchemaVersion)
	}
	if current == 0 {
		schema, err := schemaFiles.ReadFile("schema.sql")
		if err != nil {
			return fmt.Errorf("read initial database schema: %w", err)
		}
		for _, statement := range strings.Split(string(schema), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("apply initial database schema: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_version SET version = 2 WHERE id = 1`); err != nil {
			return fmt.Errorf("record schema version: %w", err)
		}
		current = 2
	}
	if current < 2 {
		migration, err := schemaFiles.ReadFile("migration_2.sql")
		if err != nil {
			return fmt.Errorf("read database migration 2: %w", err)
		}
		for _, statement := range strings.Split(string(migration), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("apply database migration 2: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_version SET version = 2 WHERE id = 1`); err != nil {
			return fmt.Errorf("record schema version 2: %w", err)
		}
	}
	if current < 3 {
		migration, err := schemaFiles.ReadFile("migration_3.sql")
		if err != nil {
			return fmt.Errorf("read database migration 3: %w", err)
		}
		for _, statement := range strings.Split(string(migration), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("apply database migration 3: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_version SET version = 3 WHERE id = 1`); err != nil {
			return fmt.Errorf("record schema version 3: %w", err)
		}
	}
	if current < 4 {
		migration, err := schemaFiles.ReadFile("migration_4.sql")
		if err != nil {
			return fmt.Errorf("read database migration 4: %w", err)
		}
		for _, statement := range strings.Split(string(migration), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("apply database migration 4: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_version SET version = 4 WHERE id = 1`); err != nil {
			return fmt.Errorf("record schema version 4: %w", err)
		}
	}
	if current < 5 {
		migration, err := schemaFiles.ReadFile("migration_5.sql")
		if err != nil {
			return fmt.Errorf("read database migration 5: %w", err)
		}
		for _, statement := range strings.Split(string(migration), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("apply database migration 5: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_version SET version = 5 WHERE id = 1`); err != nil {
			return fmt.Errorf("record schema version 5: %w", err)
		}
	}
	if current < 6 {
		migration, err := schemaFiles.ReadFile("migration_6.sql")
		if err != nil {
			return fmt.Errorf("read database migration 6: %w", err)
		}
		for _, statement := range strings.Split(string(migration), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("apply database migration 6: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schema_version SET version = 6 WHERE id = 1`); err != nil {
			return fmt.Errorf("record schema version 6: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit database migration: %w", err)
	}
	return nil
}
