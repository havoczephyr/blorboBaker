package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"

	_ "modernc.org/sqlite"
)

// DB wraps *sql.DB with helpers.
type DB struct{ *sql.DB }

// Open resolves the cross-platform data path, ensures the directory exists,
// opens the SQLite connection, and runs migrations.
func Open() (*DB, error) {
	path, err := dataPath()
	if err != nil {
		return nil, fmt.Errorf("db: resolve path: %w", err)
	}
	conn, err := sql.Open("sqlite", path+"?_foreign_keys=on&_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("db: open: %w", err)
	}
	// Keep a single writer connection to avoid WAL lock contention.
	conn.SetMaxOpenConns(1)
	if err := migrate(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("db: migrate: %w", err)
	}
	return &DB{conn}, nil
}

// dataPath returns the OS-appropriate application-data path for the DB file.
func dataPath() (string, error) {
	var base string
	switch goruntime.GOOS {
	case "windows":
		base = os.Getenv("APPDATA")
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, "Library", "Application Support")
	default: // Linux / BSD
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			base = xdg
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".local", "share")
		}
	}
	dir := filepath.Join(base, "BlorboBaker")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "recipes.db"), nil
}

// migrate runs idempotent schema migrations tracked via PRAGMA user_version.
func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}

	migrations := []string{
		// v1 — initial schema
		`CREATE TABLE IF NOT EXISTS recipes (
			id               INTEGER PRIMARY KEY AUTOINCREMENT,
			title            TEXT    NOT NULL,
			description      TEXT    NOT NULL DEFAULT '',
			instructions     TEXT    NOT NULL DEFAULT '',
			doughball_warm_pct REAL  NOT NULL DEFAULT 0.0,
			doughball_cold_pct REAL  NOT NULL DEFAULT 0.0,
			created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			archived_at      DATETIME DEFAULT NULL
		);
		CREATE TABLE IF NOT EXISTS ingredients (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			recipe_id  INTEGER NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
			name       TEXT    NOT NULL,
			value      REAL    NOT NULL DEFAULT 0,
			unit       TEXT    NOT NULL DEFAULT '',
			input_type TEXT    NOT NULL DEFAULT 'weight'
				CHECK(input_type IN ('percentage','weight','perpart')),
			is_flour   INTEGER NOT NULL DEFAULT 0,
			sort_order INTEGER NOT NULL DEFAULT 0
		);`,
		// v2 — rename doughball_hot_pct to doughball_warm_pct
		`ALTER TABLE recipes RENAME COLUMN doughball_hot_pct TO doughball_warm_pct;`,
		// v3 — add author field
		`ALTER TABLE recipes ADD COLUMN author TEXT NOT NULL DEFAULT '';`,
		// v4 — add image data (stored as full data URL)
		`ALTER TABLE recipes ADD COLUMN image_data TEXT NOT NULL DEFAULT '';`,
	}

	for i := version; i < len(migrations); i++ {
		if _, err := db.Exec(migrations[i]); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			return err
		}
	}
	return nil
}
