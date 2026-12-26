package window

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestSaveAndLoadState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	want := State{X: 120, Y: 80, Width: 1280, Height: 720, Maximized: true}

	if err := SaveState(path, want); err != nil {
		t.Fatalf("SaveState() error = %v", err)
	}
	got, err := LoadState(path)
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if got != want {
		t.Fatalf("LoadState() = %+v, want %+v", got, want)
	}
}

func TestRestoreOptionsFallbackWhenMissing(t *testing.T) {
	defaults := application.WebviewWindowOptions{
		Title:  "MyApp",
		Width:  1100,
		Height: 750,
	}
	got := RestoreOptions(filepath.Join(t.TempDir(), "missing.json"), defaults)
	if got.Width != 1100 || got.Height != 750 || got.InitialPosition != application.WindowCentered {
		t.Fatalf("expected defaults unchanged, got %+v", got)
	}
}

func TestClampToScreens(t *testing.T) {
	primary := application.Rect{X: 0, Y: 0, Width: 1920, Height: 1080}
	secondary := application.Rect{X: 1920, Y: 0, Width: 1920, Height: 1080}

	t.Run("on primary stays put", func(t *testing.T) {
		in := State{X: 100, Y: 100, Width: 800, Height: 600}
		got := ClampToScreens(in, []application.Rect{primary}, 0, 0)
		if got != in {
			t.Fatalf("got %+v, want %+v", got, in)
		}
	})

	t.Run("on secondary stays put", func(t *testing.T) {
		in := State{X: 2100, Y: 150, Width: 1000, Height: 700}
		got := ClampToScreens(in, []application.Rect{primary, secondary}, 0, 0)
		if got != in {
			t.Fatalf("got %+v, want %+v", got, in)
		}
	})

	t.Run("disconnected monitor clamps back to primary", func(t *testing.T) {
		in := State{X: 2500, Y: 200, Width: 1000, Height: 700}
		got := ClampToScreens(in, []application.Rect{primary}, 0, 0)
		if got.X < 0 || got.X+got.Width > primary.Width || got.Y < 0 || got.Y+got.Height > primary.Height {
			t.Fatalf("clamped state still outside primary: %+v", got)
		}
	})

	t.Run("oversized window shrinks to screen", func(t *testing.T) {
		in := State{X: 5000, Y: 5000, Width: 3000, Height: 2000}
		got := ClampToScreens(in, []application.Rect{primary}, 400, 300)
		if got.Width != 1920 || got.Height != 1080 || got.X != 0 || got.Y != 0 {
			t.Fatalf("got %+v, want 1920x1080 at (0,0)", got)
		}
	})
}

func TestApplyStateSetsMaximised(t *testing.T) {
	defaults := application.WebviewWindowOptions{Title: "Test", Width: 800, Height: 600}
	saved := State{X: 50, Y: 60, Width: 1024, Height: 768, Maximized: true}
	primary := application.Rect{X: 0, Y: 0, Width: 1920, Height: 1080}

	got := applyState(defaults, saved, []application.Rect{primary})
	if got.Width != 1024 || got.Height != 768 || got.X != 50 || got.Y != 60 {
		t.Fatalf("unexpected geometry: %+v", got)
	}
	if got.InitialPosition != application.WindowXY {
		t.Errorf("InitialPosition = %v, want WindowXY", got.InitialPosition)
	}
	if got.StartState != application.WindowStateMaximised {
		t.Errorf("StartState = %v, want WindowStateMaximised", got.StartState)
	}
}
