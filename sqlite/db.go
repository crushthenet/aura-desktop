// Package sqlite opens local-first SQLite databases using the pure-Go
// modernc.org/sqlite driver with WAL mode, foreign keys, busy timeout,
// and forward-only embedded SQL migrations via aura-core/platform/db.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/crushthenet/aura-core/platform/db"
	_ "modernc.org/sqlite"
)

const (
	defaultBusyTimeout = 5 * time.Second
	defaultPingTimeout = 5 * time.Second
)

// Option customizes how a SQLite database is opened and migrated.
type Option func(*openConfig)

type openConfig struct {
	busyTimeout     time.Duration
	maxOpenConns    int
	migrationsTable string
}

// WithBusyTimeout sets SQLite's PRAGMA busy_timeout duration (default 5s).
func WithBusyTimeout(d time.Duration) Option {
	return func(c *openConfig) {
		if d > 0 {
			c.busyTimeout = d
		}
	}
}

// WithMaxOpenConns overrides the connection pool's MaxOpenConns (default 1).
func WithMaxOpenConns(n int) Option {
	return func(c *openConfig) {
		if n > 0 {
			c.maxOpenConns = n
		}
	}
}

// WithMigrationsTable sets the migration tracking table name (default "schema_migrations").
func WithMigrationsTable(table string) Option {
	return func(c *openConfig) {
		c.migrationsTable = table
	}
}

// Open opens (or creates) a local SQLite database at path with WAL mode,
// foreign keys enabled, and a 5s busy timeout, then applies any pending
// root-level .sql migrations from migrations (if non-nil).
func Open(path string, migrations fs.FS) (*sql.DB, error) {
	return OpenContext(context.Background(), path, migrations)
}

// OpenContext is like Open but accepts a context and optional configuration.
func OpenContext(ctx context.Context, path string, migrations fs.FS, opts ...Option) (*sql.DB, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("sqlite: database path must not be empty")
	}

	cfg := openConfig{
		busyTimeout:  defaultBusyTimeout,
		maxOpenConns: 1,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("sqlite: create parent dir %s: %w", dir, err)
		}
	}

	dsn := buildDSN(path, cfg.busyTimeout)
	conn, err := db.Open(ctx, db.Config{
		Driver:       "sqlite",
		DSN:          dsn,
		MaxOpenConns: cfg.maxOpenConns,
		MaxIdleConns: cfg.maxOpenConns,
		PingTimeout:  defaultPingTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("sqlite: open %s: %w", path, err)
	}

	if migrations != nil {
		if _, err := db.Migrate(ctx, conn, migrations, db.MigrateOptions{
			Table:   cfg.migrationsTable,
			Dialect: db.DialectQuestion,
		}); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("sqlite: migrate %s: %w", path, err)
		}
	}

	return conn, nil
}

func buildDSN(path string, busyTimeout time.Duration) string {
	params := url.Values{}
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_pragma", "foreign_keys(1)")
	params.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeout.Milliseconds()))
	params.Add("_pragma", "synchronous(NORMAL)")

	if strings.Contains(path, "?") {
		return path + "&" + params.Encode()
	}
	return path + "?" + params.Encode()
}
