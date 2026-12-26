package logging

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewDevWritesToFileAndStdout(t *testing.T) {
	dir := t.TempDir()
	var stdout bytes.Buffer

	log, closeLog := New(dir, Options{
		Dev:    true,
		Stdout: &stdout,
	})
	log.Debug("booting", "component", "test")
	log.Info("ready", "port", 8080)

	if err := closeLog(); err != nil {
		t.Fatalf("closeLog() error = %v", err)
	}

	if !strings.Contains(stdout.String(), "booting") || !strings.Contains(stdout.String(), "ready") {
		t.Errorf("stdout missing expected log lines: %q", stdout.String())
	}

	data, err := os.ReadFile(filepath.Join(dir, defaultLogFilename))
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, `"msg":"booting"`) || !strings.Contains(content, `"msg":"ready"`) {
		t.Errorf("log file missing expected JSON entries: %q", content)
	}
}

func TestLogRotation(t *testing.T) {
	dir := t.TempDir()
	log, closeLog := New(dir, Options{
		MaxSizeBytes: 128,
		MaxBackups:   2,
	})
	defer closeLog()

	for i := range 20 {
		log.Info("rotation test message with enough bytes to trigger rollover", "iter", i)
	}
	if err := closeLog(); err != nil {
		t.Fatalf("closeLog() error = %v", err)
	}

	for _, name := range []string{"app.log", "app.log.1", "app.log.2"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("expected rotated file %s to exist: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "app.log.3")); !os.IsNotExist(err) {
		t.Errorf("expected app.log.3 to not exist (MaxBackups=2), err=%v", err)
	}
}

func TestOpenLogsFolderValidation(t *testing.T) {
	if err := OpenLogsFolder(""); err == nil {
		t.Error("expected error for empty dir")
	}
	if err := OpenLogsFolder(filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Error("expected error for missing dir")
	}
}
