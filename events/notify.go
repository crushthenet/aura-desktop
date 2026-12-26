// Package events standardizes typed Go-to-frontend Wails v3 event payloads
// for user notifications ("aura:notify") and background task progress ("aura:progress").
package events

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	// EventNotify is emitted for toast / banner notifications.
	EventNotify = "aura:notify"
	// EventProgress is emitted for background task progress updates.
	EventProgress = "aura:progress"
)

// NotifyLevel classifies the severity of a notification.
type NotifyLevel string

const (
	LevelInfo    NotifyLevel = "info"
	LevelSuccess NotifyLevel = "success"
	LevelWarning NotifyLevel = "warning"
	LevelError   NotifyLevel = "error"
)

// NotifyPayload is the JSON payload emitted on EventNotify.
type NotifyPayload struct {
	Level     NotifyLevel `json:"level"`
	Title     string      `json:"title,omitempty"`
	Message   string      `json:"message"`
	Timestamp time.Time   `json:"timestamp"`
}

// ProgressPayload is the JSON payload emitted on EventProgress.
type ProgressPayload struct {
	ID      string  `json:"id"`
	Label   string  `json:"label,omitempty"`
	Current int64   `json:"current"`
	Total   int64   `json:"total"`
	Percent float64 `json:"percent"`
	Done    bool    `json:"done"`
	Error   string  `json:"error,omitempty"`
}

// Emitter is satisfied by Wails v3's *application.EventManager (app.Event).
type Emitter interface {
	Emit(name string, data ...any) bool
}

// Notifier wraps an Emitter to provide ergonomic typed notification methods.
type Notifier struct {
	emitter Emitter
}

// NewNotifier creates a Notifier backed by emitter. If emitter is nil,
// emissions fall back to the active Wails application's EventManager.
func NewNotifier(emitter Emitter) *Notifier {
	return &Notifier{emitter: emitter}
}

// Info emits an informational toast notification.
func (n *Notifier) Info(title, message string) bool {
	return NotifyInfo(n.emitter, title, message)
}

// Success emits a success toast notification.
func (n *Notifier) Success(title, message string) bool {
	return NotifySuccess(n.emitter, title, message)
}

// Warning emits a warning toast notification.
func (n *Notifier) Warning(title, message string) bool {
	return NotifyWarning(n.emitter, title, message)
}

// Error emits an error toast notification.
func (n *Notifier) Error(title, message string) bool {
	return NotifyError(n.emitter, title, message)
}

// Progress emits a background task progress update.
func (n *Notifier) Progress(p ProgressPayload) bool {
	return NotifyProgress(n.emitter, p)
}

// Notify emits a typed notification payload on EventNotify.
// If emitter is nil, the active Wails application's EventManager is used.
func Notify(emitter Emitter, payload NotifyPayload) bool {
	e := resolveEmitter(emitter)
	if e == nil {
		return false
	}
	if payload.Level == "" {
		payload.Level = LevelInfo
	}
	if payload.Timestamp.IsZero() {
		payload.Timestamp = time.Now().UTC()
	}
	return e.Emit(EventNotify, payload)
}

// NotifyInfo emits an info-level notification on EventNotify.
func NotifyInfo(emitter Emitter, title, message string) bool {
	return Notify(emitter, NotifyPayload{
		Level:   LevelInfo,
		Title:   title,
		Message: message,
	})
}

// NotifySuccess emits a success-level notification on EventNotify.
func NotifySuccess(emitter Emitter, title, message string) bool {
	return Notify(emitter, NotifyPayload{
		Level:   LevelSuccess,
		Title:   title,
		Message: message,
	})
}

// NotifyWarning emits a warning-level notification on EventNotify.
func NotifyWarning(emitter Emitter, title, message string) bool {
	return Notify(emitter, NotifyPayload{
		Level:   LevelWarning,
		Title:   title,
		Message: message,
	})
}

// NotifyError emits an error-level notification on EventNotify.
func NotifyError(emitter Emitter, title, message string) bool {
	return Notify(emitter, NotifyPayload{
		Level:   LevelError,
		Title:   title,
		Message: message,
	})
}

// NotifyProgress emits a progress update on EventProgress.
// When Total > 0 and Percent == 0, Percent is computed automatically and clamped to [0, 100].
func NotifyProgress(emitter Emitter, payload ProgressPayload) bool {
	e := resolveEmitter(emitter)
	if e == nil {
		return false
	}
	if payload.Total > 0 && payload.Percent == 0 {
		pct := (float64(payload.Current) / float64(payload.Total)) * 100
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		payload.Percent = pct
	}
	return e.Emit(EventProgress, payload)
}

func resolveEmitter(e Emitter) Emitter {
	if e != nil {
		return e
	}
	if app := application.Get(); app != nil && app.Event != nil {
		return app.Event
	}
	return nil
}
