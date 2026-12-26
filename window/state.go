// Package window persists and restores Wails v3 window geometry and maximized
// state, with automatic off-screen clamping when displays change.
package window

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	defaultSaveDebounce = 300 * time.Millisecond
	minVisibleOverlap   = 50
)

// State represents persisted window bounds and maximized state.
type State struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximized bool `json:"maximized"`
}

// LoadState reads a saved State from path.
func LoadState(path string) (State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return State{}, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, fmt.Errorf("window: decode state %s: %w", path, err)
	}
	return s, nil
}

// SaveState atomically writes s as JSON to path.
func SaveState(path string, s State) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("window: create dir %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("window: encode state: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".window-state-*.tmp")
	if err != nil {
		return fmt.Errorf("window: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("window: chmod temp file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("window: write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("window: sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("window: close temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("window: rename temp file: %w", err)
	}
	cleanup = false
	return nil
}

// RestoreOptions loads persisted window state from statePath and applies it
// onto defaults, clamping off-screen coordinates onto an available display.
// If statePath is missing, unreadable, or invalid, defaults is returned unchanged.
func RestoreOptions(statePath string, defaults application.WebviewWindowOptions) application.WebviewWindowOptions {
	saved, err := LoadState(statePath)
	if err != nil || saved.Width <= 0 || saved.Height <= 0 {
		return defaults
	}

	return applyState(defaults, saved, activeScreenRects())
}

// applyState merges saved state onto defaults and clamps against screens.
func applyState(defaults application.WebviewWindowOptions, saved State, screens []application.Rect) application.WebviewWindowOptions {
	if saved.Width <= 0 || saved.Height <= 0 {
		return defaults
	}

	clamped := ClampToScreens(saved, screens, defaults.MinWidth, defaults.MinHeight)

	opts := defaults
	opts.Width = clamped.Width
	opts.Height = clamped.Height
	opts.X = clamped.X
	opts.Y = clamped.Y
	opts.InitialPosition = application.WindowXY
	if clamped.Maximized {
		opts.StartState = application.WindowStateMaximised
	}
	return opts
}

// ClampToScreens ensures s has valid dimensions and is visible on at least one
// screen rectangle. If s is off-screen (for example after disconnecting a
// monitor), it is moved and sized to fit within screens[0].
func ClampToScreens(s State, screens []application.Rect, minW, minH int) State {
	if minW > 0 && s.Width < minW {
		s.Width = minW
	}
	if minH > 0 && s.Height < minH {
		s.Height = minH
	}

	if len(screens) == 0 {
		return s
	}

	// If at least minVisibleOverlap pixels of the window intersect any screen,
	// keep the user's saved position as-is.
	for _, scr := range screens {
		if scr.Width <= 0 || scr.Height <= 0 {
			continue
		}
		if intersectsEnough(s, scr, minVisibleOverlap) {
			return s
		}
	}

	// Otherwise, clamp onto the primary (first) valid screen.
	target := screens[0]
	for _, scr := range screens {
		if scr.Width > 0 && scr.Height > 0 {
			target = scr
			break
		}
	}
	if target.Width <= 0 || target.Height <= 0 {
		return s
	}

	if s.Width > target.Width {
		s.Width = target.Width
	}
	if s.Height > target.Height {
		s.Height = target.Height
	}
	if s.X < target.X {
		s.X = target.X
	}
	if s.X+s.Width > target.X+target.Width {
		s.X = target.X + target.Width - s.Width
	}
	if s.Y < target.Y {
		s.Y = target.Y
	}
	if s.Y+s.Height > target.Y+target.Height {
		s.Y = target.Y + target.Height - s.Height
	}

	return s
}

func intersectsEnough(s State, r application.Rect, minOverlap int) bool {
	overlapX := min(s.X+s.Width, r.X+r.Width) - max(s.X, r.X)
	overlapY := min(s.Y+s.Height, r.Y+r.Height) - max(s.Y, r.Y)
	needX := min(minOverlap, s.Width)
	needY := min(minOverlap, s.Height)
	return overlapX >= needX && overlapY >= needY
}

func activeScreenRects() []application.Rect {
	app := application.Get()
	if app == nil || app.Screen == nil {
		return nil
	}
	screens := app.Screen.GetAll()
	if len(screens) == 0 {
		return nil
	}

	rects := make([]application.Rect, 0, len(screens))
	// Place the primary screen first so fallback clamping targets it.
	for _, scr := range screens {
		if scr != nil && scr.IsPrimary {
			rects = append(rects, screenRect(scr))
		}
	}
	for _, scr := range screens {
		if scr != nil && !scr.IsPrimary {
			rects = append(rects, screenRect(scr))
		}
	}
	return rects
}

func screenRect(scr *application.Screen) application.Rect {
	if scr.WorkArea.Width > 0 && scr.WorkArea.Height > 0 {
		return scr.WorkArea
	}
	return scr.Bounds
}

// TrackState subscribes to win's move, resize, maximize, and close events and
// persists its geometry to statePath using debounced atomic saves (flushing
// immediately on close). The returned function unsubscribes all listeners.
func TrackState(win *application.WebviewWindow, statePath string) func() {
	if win == nil || statePath == "" {
		return func() {}
	}

	var (
		mu         sync.Mutex
		timer      *time.Timer
		lastNormal State
		hasNormal  bool
	)

	// Seed lastNormal from any existing file so maximizing right after launch
	// still preserves the previous non-maximized geometry.
	if existing, err := LoadState(statePath); err == nil && existing.Width > 0 && existing.Height > 0 {
		lastNormal = existing
		hasNormal = true
	}

	capture := func() (State, bool) {
		if win.IsMinimised() {
			return State{}, false
		}
		maximized := win.IsMaximised()
		if maximized {
			if hasNormal {
				s := lastNormal
				s.Maximized = true
				return s, true
			}
		}

		x, y := win.Position()
		w, h := win.Size()
		if w <= 0 || h <= 0 {
			return State{}, false
		}

		s := State{
			X:         x,
			Y:         y,
			Width:     w,
			Height:    h,
			Maximized: maximized,
		}
		if !maximized {
			lastNormal = s
			hasNormal = true
		}
		return s, true
	}

	scheduleSave := func() {
		mu.Lock()
		defer mu.Unlock()
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(defaultSaveDebounce, func() {
			mu.Lock()
			s, ok := capture()
			mu.Unlock()
			if ok {
				_ = SaveState(statePath, s)
			}
		})
	}

	flushSave := func() {
		mu.Lock()
		if timer != nil {
			timer.Stop()
			timer = nil
		}
		s, ok := capture()
		mu.Unlock()
		if ok {
			_ = SaveState(statePath, s)
		}
	}

	unsubs := []func(){
		win.OnWindowEvent(events.Common.WindowDidMove, func(_ *application.WindowEvent) { scheduleSave() }),
		win.OnWindowEvent(events.Common.WindowDidResize, func(_ *application.WindowEvent) { scheduleSave() }),
		win.OnWindowEvent(events.Common.WindowMaximise, func(_ *application.WindowEvent) { scheduleSave() }),
		win.OnWindowEvent(events.Common.WindowUnMaximise, func(_ *application.WindowEvent) { scheduleSave() }),
		win.OnWindowEvent(events.Common.WindowRestore, func(_ *application.WindowEvent) { scheduleSave() }),
		win.OnWindowEvent(events.Common.WindowClosing, func(_ *application.WindowEvent) { flushSave() }),
	}

	return func() {
		mu.Lock()
		if timer != nil {
			timer.Stop()
			timer = nil
		}
		mu.Unlock()
		for _, unsub := range unsubs {
			if unsub != nil {
				unsub()
			}
		}
	}
}
