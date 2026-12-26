package sqlite

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestOpenPragmasAndMigrations(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "nested", "app.db")
	migrations := fstest.MapFS{
		"001_init.sql": &fstest.MapFile{
			Data: []byte(`
				CREATE TABLE users (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					name TEXT NOT NULL
				);
				CREATE TABLE notes (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					user_id INTEGER NOT NULL REFERENCES users(id),
					body TEXT NOT NULL
				);
			`),
		},
		"002_add_created_at.sql": &fstest.MapFile{
			Data: []byte(`ALTER TABLE notes ADD COLUMN created_at TEXT NOT NULL DEFAULT '';`),
		},
	}

	conn, err := Open(dbPath, migrations)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer conn.Close()

	// Verify WAL mode.
	var journalMode string
	if err := conn.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		t.Errorf("journal_mode = %q, want wal", journalMode)
	}

	// Verify foreign keys enabled.
	var fk int
	if err := conn.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil {
		t.Fatalf("query foreign_keys: %v", err)
	}
	if fk != 1 {
		t.Errorf("foreign_keys = %d, want 1", fk)
	}

	// Verify busy_timeout.
	var busyTimeout int
	if err := conn.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
		t.Fatalf("query busy_timeout: %v", err)
	}
	if busyTimeout != 5000 {
		t.Errorf("busy_timeout = %d, want 5000", busyTimeout)
	}

	// Verify foreign key constraint is enforced.
	if _, err := conn.Exec(`INSERT INTO notes (user_id, body) VALUES (999, 'orphan')`); err == nil {
		t.Error("expected foreign key violation error, got nil")
	}

	// Verify valid insert works and re-opening with same migrations is idempotent.
	if _, err := conn.Exec(`INSERT INTO users (name) VALUES ('alice')`); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	conn2, err := Open(dbPath, migrations)
	if err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	defer conn2.Close()

	var count int
	if err := conn2.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 1 {
		t.Errorf("users count = %d, want 1", count)
	}
}
