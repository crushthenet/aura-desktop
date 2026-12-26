package settings

import (
	"os"
	"path/filepath"
	"testing"
)

type sampleSettings struct {
	Theme    string `json:"theme"`
	FontSize int    `json:"fontSize"`
	AutoSave bool   `json:"autoSave"`
}

func TestStoreDefaultsAndUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	defaults := sampleSettings{Theme: "dark", FontSize: 14, AutoSave: true}

	store := New(path, defaults)
	if err := store.LoadErr(); err != nil {
		t.Fatalf("unexpected LoadErr on missing file: %v", err)
	}
	if got := store.Get(); got != defaults {
		t.Fatalf("Get() = %+v, want %+v", got, defaults)
	}

	if err := store.Update(func(s *sampleSettings) {
		s.Theme = "light"
		s.FontSize = 16
	}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	// Reload in a fresh Store to verify persistence.
	reloaded := New(path, defaults)
	if err := reloaded.LoadErr(); err != nil {
		t.Fatalf("reloaded.LoadErr() = %v", err)
	}
	want := sampleSettings{Theme: "light", FontSize: 16, AutoSave: true}
	if got := reloaded.Get(); got != want {
		t.Fatalf("reloaded.Get() = %+v, want %+v", got, want)
	}
}

func TestStoreMergesMissingFieldsWithDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"theme":"nord"}`), 0o600); err != nil {
		t.Fatalf("write seed file: %v", err)
	}

	defaults := sampleSettings{Theme: "dark", FontSize: 14, AutoSave: true}
	store := New(path, defaults)
	if err := store.LoadErr(); err != nil {
		t.Fatalf("LoadErr() = %v", err)
	}

	want := sampleSettings{Theme: "nord", FontSize: 14, AutoSave: true}
	if got := store.Get(); got != want {
		t.Fatalf("Get() = %+v, want %+v", got, want)
	}
}

func TestStoreCorruptJSONReportsLoadErr(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{not valid json`), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}

	defaults := sampleSettings{Theme: "dark", FontSize: 14, AutoSave: true}
	store := New(path, defaults)
	if store.LoadErr() == nil {
		t.Fatal("expected non-nil LoadErr for corrupt JSON")
	}
	if got := store.Get(); got != defaults {
		t.Fatalf("Get() = %+v, want defaults %+v", got, defaults)
	}
}
