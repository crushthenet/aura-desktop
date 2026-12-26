# Aura Desktop — Consumer API Reference

Module: `github.com/crushthenet/aura-desktop` (Go 1.26+, Wails v3.2+)

Use this reference when building downstream Wails v3 desktop applications on top of `aura-desktop` and `aura-core`.

> **Relationship with `aura-core`:** `aura-desktop` already depends on `github.com/crushthenet/aura-core` internally (e.g. `sqlite` delegates connection/migrations to `aura-core/platform/db`). Import `aura-core` directly in your app when you want its shared helpers—such as `platform/config` for `.env` / env-var loading or `platform/db.AppliedMigrations`.

---

## Quickstart (`main.go`)

```go
package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/crushthenet/aura-core/platform/config"
	"github.com/crushthenet/aura-desktop/events"
	"github.com/crushthenet/aura-desktop/keyring"
	"github.com/crushthenet/aura-desktop/logging"
	"github.com/crushthenet/aura-desktop/paths"
	"github.com/crushthenet/aura-desktop/settings"
	"github.com/crushthenet/aura-desktop/sqlite"
	"github.com/crushthenet/aura-desktop/window"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func main() {
	_ = config.LoadDotEnv()
	isDev, _ := config.Bool("DEV", false)

	p, err := paths.New("MyDesktopApp")
	if err != nil {
		log.Fatal(err)
	}

	logger, closeLog := logging.New(p.LogsDir(), logging.Options{Dev: isDev})
	defer closeLog()

	migFS, _ := fs.Sub(migrationsFS, "migrations")
	db, err := sqlite.Open(p.DataFile("app.db"), migFS)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store := settings.New(p.ConfigFile("settings.json"), defaultSettings())
	secrets := keyring.New("MyDesktopApp")

	app := application.New(application.Options{
		Name: "MyDesktopApp",
		Services: []application.Service{
			application.NewService(NewDomainService(db, store, secrets, logger)),
		},
	})
	notifier := events.NewNotifier(app.Event)
	_ = notifier

	statePath := p.ConfigFile("window.json")
	win := app.Window.NewWithOptions(window.RestoreOptions(statePath, application.WebviewWindowOptions{
		Title:  "MyDesktopApp",
		Width:  1100,
		Height: 750,
	}))
	window.TrackState(win, statePath)

	if err := app.Run(); err != nil {
		logger.Error("app exited with error", "err", err)
	}
}
```

---

## Packages

### `paths`
```go
p, err := paths.New("MyApp")
p.ConfigDir() / p.DataDir() / p.CacheDir() / p.LogsDir() string
p.ConfigFile(name) / p.DataFile(name) / p.CacheFile(name) / p.LogFile(name) string
```
Creates per-user OS-standard directories with `0700` permissions (macOS `Library/*`, Windows `%AppData%`/`%LocalAppData%`, Linux XDG dirs).

### `settings`
```go
store := settings.New[AppSettings](path, defaultSettings())
store.Get() AppSettings
store.Update(func(s *AppSettings) { ... }) error // atomic write; returns error immediately
store.Set(v AppSettings) error
store.Save() error
store.Load() error
store.LoadErr() error // non-nil if an existing file failed to read/decode during New
```
Missing files default cleanly without error. Existing JSON files are decoded on top of `defaults` so new fields keep default values.

### `keyring`
```go
secrets := keyring.New("MyApp")
secrets.Set(key, val string) error
secrets.Get(key string) (string, error) // returns keyring.ErrNotFound if missing
secrets.Delete(key string) error        // returns keyring.ErrNotFound if missing
```
Uses macOS Keychain, Windows Credential Manager, or Linux Secret Service.

### `sqlite`
```go
db, err := sqlite.Open(path, migrationsFS) // migrationsFS may be nil
db, err := sqlite.OpenContext(ctx, path, migrationsFS,
    sqlite.WithBusyTimeout(5*time.Second),
    sqlite.WithMaxOpenConns(1),
    sqlite.WithMigrationsTable("schema_migrations"),
)
```
Uses pure-Go `modernc.org/sqlite` with `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`, `synchronous=NORMAL`, and runs root-level `.sql` files in `migrationsFS` via `aura-core/platform/db.Migrate`.

### `logging`
```go
logger, closeLog := logging.New(p.LogsDir(), logging.Options{
    Dev:          true,             // also logs text to stdout; defaults level to Debug
    Filename:     "app.log",        // default "app.log"
    Level:        slog.LevelInfo,   // optional slog.Leveler
    MaxSizeBytes: 5 * 1024 * 1024,  // default 5 MiB
    MaxBackups:   3,                // default 3 rotated files
    AddSource:    false,
})
defer closeLog()

err := logging.OpenLogsFolder(p.LogsDir()) // open / explorer / xdg-open
```

### `window`
```go
opts := window.RestoreOptions(statePath, defaults)
stop := window.TrackState(win, statePath) // debounced saves on move/resize/maximize, immediate flush on close
```
Automatically clamps restored coordinates onto the primary screen if a previously used display was disconnected. Also exports `State`, `LoadState`, `SaveState`, and `ClampToScreens`.

### `events`
Standard event names and JSON payloads for any frontend:
* **`aura:notify`** (`events.EventNotify`): `{ level: "info"|"success"|"warning"|"error", title?, message, timestamp }`
* **`aura:progress`** (`events.EventProgress`): `{ id, label?, current, total, percent, done, error? }`

```go
// Package helpers (emitter may be app.Event or nil to use application.Get().Event):
events.NotifyInfo(app.Event, "Saved", "Workspace updated")
events.NotifySuccess(app.Event, "Done", "Export complete")
events.NotifyWarning(app.Event, "Notice", "Running offline")
events.NotifyError(app.Event, "Error", err.Error())
events.NotifyProgress(app.Event, events.ProgressPayload{ID: "sync", Label: "Syncing", Current: 3, Total: 10})

// Or inject a Notifier into services:
n := events.NewNotifier(app.Event)
n.Info("Saved", "Workspace updated")
n.Progress(events.ProgressPayload{ID: "sync", Current: 10, Total: 10, Done: true})
```
