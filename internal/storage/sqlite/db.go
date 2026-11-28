package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Open abre la base de datos SQLite, crea su directorio padre si hace falta y aplica migraciones.
func Open(ctx context.Context, dbPath string) (*sql.DB, error) {
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return nil, fmt.Errorf("no se pudo crear directorio de BD %s: %w", dir, err)
			}
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error abriendo sqlite: %w", err)
	}

	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = ON;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("error habilitando foreign_keys: %w", err)
	}

	if err := applyMigrations(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func applyMigrations(ctx context.Context, db *sql.DB) error {
	raw, err := migrationsFS.ReadFile("migrations/001_init.sql")
	if err != nil {
		return fmt.Errorf("error leyendo migración 001_init.sql: %w", err)
	}
	if _, err := db.ExecContext(ctx, string(raw)); err != nil {
		return fmt.Errorf("error ejecutando migración 001_init.sql: %w", err)
	}
	if err := ensureSessionContentColumn(ctx, db); err != nil {
		return err
	}
	return nil
}

func ensureSessionContentColumn(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `PRAGMA table_info(study_sessions)`)
	if err != nil {
		return fmt.Errorf("error inspeccionando study_sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	hasContent := false
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return fmt.Errorf("error leyendo columnas de study_sessions: %w", err)
		}
		if name == "content" {
			hasContent = true
			break
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterando columnas de study_sessions: %w", err)
	}

	if !hasContent {
		if _, err := db.ExecContext(ctx, `ALTER TABLE study_sessions ADD COLUMN content TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("error agregando columna content a study_sessions: %w", err)
		}
	}
	return nil
}
