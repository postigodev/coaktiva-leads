package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/akumagamer123/coaktiva-leads/internal/config"
)

func TestOpenAppliesMigrations(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "nested", "app.db")

	store, err := Open(ctx, config.Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	requiredTables := []string{
		"schema_migrations",
		"leads",
		"lead_contacts",
		"import_batches",
		"conversations",
		"messages",
		"outbound_jobs",
		"review_tasks",
		"audit_events",
	}

	for _, table := range requiredTables {
		t.Run(table, func(t *testing.T) {
			if !tableExists(t, store.DB(), table) {
				t.Fatalf("table %s does not exist", table)
			}
		})
	}
}

func TestApplyMigrationsTwice(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, config.Config{DBPath: filepath.Join(t.TempDir(), "app.db")})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	if err := store.ApplyMigrations(ctx); err != nil {
		t.Fatalf("ApplyMigrations() second run error = %v", err)
	}

	var count int
	if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = 1`).Scan(&count); err != nil {
		t.Fatalf("count schema migrations: %v", err)
	}
	if count != 1 {
		t.Fatalf("migration row count = %d, want 1", count)
	}
}

func TestForeignKeysEnabled(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, config.Config{DBPath: filepath.Join(t.TempDir(), "app.db")})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	var enabled int
	if err := store.DB().QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&enabled); err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}
	if enabled != 1 {
		t.Fatalf("foreign_keys = %d, want 1", enabled)
	}
}

func tableExists(t *testing.T, db *sql.DB, table string) bool {
	t.Helper()

	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
	if err == nil {
		return name == table
	}
	if err == sql.ErrNoRows {
		return false
	}

	t.Fatalf("query table %s: %v", table, err)
	return false
}
