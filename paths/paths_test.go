package paths

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNewValidation(t *testing.T) {
	invalid := []string{"", "   ", ".", "..", "foo/bar", `foo\bar`}
	for _, name := range invalid {
		if _, err := New(name); err == nil {
			t.Errorf("New(%q) expected error, got nil", name)
		}
	}
}

func TestNewCreatesDirectories(t *testing.T) {
	tmp := t.TempDir()
	if runtime.GOOS == "linux" {
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
		t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
		t.Setenv("XDG_CACHE_HOME", filepath.Join(tmp, "cache"))
		t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	} else {
		t.Setenv("HOME", tmp)
	}

	p, err := New("TestAuraApp")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if p.AppName() != "TestAuraApp" {
		t.Fatalf("AppName() = %q, want %q", p.AppName(), "TestAuraApp")
	}

	for _, dir := range []string{p.ConfigDir(), p.DataDir(), p.CacheDir(), p.LogsDir()} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Errorf("stat %s: %v", dir, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("%s is not a directory", dir)
		}
		if runtime.GOOS != "windows" {
			if perm := info.Mode().Perm(); perm != 0o700 {
				t.Errorf("%s perm = %o, want 0700", dir, perm)
			}
		}
	}

	if got, want := p.ConfigFile("settings.json"), filepath.Join(p.ConfigDir(), "settings.json"); got != want {
		t.Errorf("ConfigFile = %q, want %q", got, want)
	}
	if got, want := p.DataFile("app.db"), filepath.Join(p.DataDir(), "app.db"); got != want {
		t.Errorf("DataFile = %q, want %q", got, want)
	}
	if got, want := p.CacheFile("thumb.png"), filepath.Join(p.CacheDir(), "thumb.png"); got != want {
		t.Errorf("CacheFile = %q, want %q", got, want)
	}
	if got, want := p.LogFile("app.log"), filepath.Join(p.LogsDir(), "app.log"); got != want {
		t.Errorf("LogFile = %q, want %q", got, want)
	}
}
