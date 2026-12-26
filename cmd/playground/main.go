package main

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"time"

	"github.com/crushthenet/aura-desktop/events"
	"github.com/crushthenet/aura-desktop/keyring"
	"github.com/crushthenet/aura-desktop/logging"
	"github.com/crushthenet/aura-desktop/paths"
	"github.com/crushthenet/aura-desktop/settings"
	"github.com/crushthenet/aura-desktop/sqlite"
	"github.com/crushthenet/aura-desktop/window"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed frontend
var frontendFS embed.FS

//go:embed migrations/*.sql
var migrationsFS embed.FS

type PlaygroundSettings struct {
	Theme    string `json:"theme"`
	Greeting string `json:"greeting"`
}

type Note struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}

type PlaygroundService struct {
	paths    *paths.Paths
	db       *sql.DB
	store    *settings.Store[PlaygroundSettings]
	secrets  *keyring.Store
	logger   *slog.Logger
	notifier *events.Notifier
}

func (s *PlaygroundService) GetSettings() PlaygroundSettings {
	return s.store.Get()
}

func (s *PlaygroundService) SaveSettings(theme, greeting string) (PlaygroundSettings, error) {
	err := s.store.Update(func(cfg *PlaygroundSettings) {
		cfg.Theme = theme
		cfg.Greeting = greeting
	})
	if err != nil {
		s.logger.Error("save settings failed", "err", err)
		s.notifier.Error("Settings Error", err.Error())
		return PlaygroundSettings{}, err
	}
	s.logger.Info("settings saved", "theme", theme)
	s.notifier.Success("Settings Saved", fmt.Sprintf("Theme set to %s", theme))
	return s.store.Get(), nil
}

func (s *PlaygroundService) EmitSampleToast() {
	s.notifier.Info("Aura Desktop", "Hello from Go via aura:notify!")
}

func (s *PlaygroundService) RunSampleProgress() {
	go func() {
		const total = 5
		for i := 1; i <= total; i++ {
			s.notifier.Progress(events.ProgressPayload{
				ID:      "demo-job",
				Label:   "Running sample task",
				Current: int64(i),
				Total:   total,
				Done:    i == total,
			})
			time.Sleep(200 * time.Millisecond)
		}
		s.notifier.Success("Task Complete", "Sample progress finished.")
	}()
}

func (s *PlaygroundService) AddNote(text string) ([]Note, error) {
	if _, err := s.db.Exec(
		`INSERT INTO notes (text, created_at) VALUES (?, ?)`,
		text,
		time.Now().UTC().Format(time.RFC3339),
	); err != nil {
		s.logger.Error("insert note failed", "err", err)
		return nil, err
	}
	s.logger.Info("note added", "text", text)
	return s.ListNotes()
}

func (s *PlaygroundService) ListNotes() ([]Note, error) {
	rows, err := s.db.Query(`SELECT id, text, created_at FROM notes ORDER BY id DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Text, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *PlaygroundService) OpenLogsFolder() error {
	s.logger.Info("opening logs folder", "dir", s.paths.LogsDir())
	return logging.OpenLogsFolder(s.paths.LogsDir())
}

func main() {
	p, err := paths.New("AuraDesktopPlayground")
	if err != nil {
		log.Fatal(err)
	}

	logger, closeLog := logging.New(p.LogsDir(), logging.Options{Dev: true})
	defer closeLog()

	migSub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		log.Fatal(err)
	}
	db, err := sqlite.Open(p.DataFile("playground.db"), migSub)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store := settings.New(p.ConfigFile("settings.json"), PlaygroundSettings{
		Theme:    "dark",
		Greeting: "Hello, Aura Desktop!",
	})
	secrets := keyring.New("AuraDesktopPlayground")

	svc := &PlaygroundService{
		paths:   p,
		db:      db,
		store:   store,
		secrets: secrets,
		logger:  logger,
	}

	assetsSub, err := fs.Sub(frontendFS, "frontend")
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name: "AuraDesktopPlayground",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assetsSub),
		},
		Services: []application.Service{
			application.NewService(svc),
		},
	})
	svc.notifier = events.NewNotifier(app.Event)

	statePath := p.ConfigFile("window.json")
	win := app.Window.NewWithOptions(window.RestoreOptions(statePath, application.WebviewWindowOptions{
		Title:  "Aura Desktop Playground",
		Width:  900,
		Height: 640,
	}))
	window.TrackState(win, statePath)

	logger.Info("starting Aura Desktop playground", "dataDir", p.DataDir(), "logsDir", p.LogsDir())
	if err := app.Run(); err != nil {
		logger.Error("app exited with error", "err", err)
	}
}
