// Package paths resolves and prepares OS-standard directories (config, data,
// cache, logs) for cross-platform desktop applications.
package paths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const dirPerm = 0o700

// Paths holds resolved, per-user OS directories for a desktop application.
type Paths struct {
	appName   string
	configDir string
	dataDir   string
	cacheDir  string
	logsDir   string
}

// New resolves the standard OS directories for appName and ensures they exist
// with 0700 permissions.
func New(appName string) (*Paths, error) {
	appName = strings.TrimSpace(appName)
	if appName == "" {
		return nil, errors.New("paths: app name must not be empty")
	}
	if strings.ContainsAny(appName, `/\`) || appName == "." || appName == ".." {
		return nil, fmt.Errorf("paths: invalid app name %q", appName)
	}

	configBase, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("paths: resolve user config dir: %w", err)
	}
	cacheBase, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("paths: resolve user cache dir: %w", err)
	}

	p := &Paths{
		appName: appName,
	}

	switch runtime.GOOS {
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("paths: resolve user home dir: %w", err)
		}
		p.configDir = filepath.Join(configBase, appName)
		p.dataDir = filepath.Join(configBase, appName)
		p.cacheDir = filepath.Join(cacheBase, appName)
		p.logsDir = filepath.Join(home, "Library", "Logs", appName)

	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			localAppData = configBase
		}
		p.configDir = filepath.Join(configBase, appName)
		p.dataDir = filepath.Join(localAppData, appName)
		p.cacheDir = filepath.Join(cacheBase, appName, "Cache")
		p.logsDir = filepath.Join(p.dataDir, "Logs")

	default:
		// Linux / BSD: follow the XDG Base Directory Specification.
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("paths: resolve user home dir: %w", err)
		}
		dataBase := os.Getenv("XDG_DATA_HOME")
		if dataBase == "" {
			dataBase = filepath.Join(home, ".local", "share")
		}
		stateBase := os.Getenv("XDG_STATE_HOME")
		if stateBase == "" {
			stateBase = filepath.Join(home, ".local", "state")
		}
		p.configDir = filepath.Join(configBase, appName)
		p.dataDir = filepath.Join(dataBase, appName)
		p.cacheDir = filepath.Join(cacheBase, appName)
		p.logsDir = filepath.Join(stateBase, appName, "logs")
	}

	for _, dir := range []string{p.configDir, p.dataDir, p.cacheDir, p.logsDir} {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return nil, fmt.Errorf("paths: create dir %s: %w", dir, err)
		}
	}

	return p, nil
}

// AppName returns the sanitized application name.
func (p *Paths) AppName() string { return p.appName }

// ConfigDir returns the application's configuration directory, ensuring it exists.
func (p *Paths) ConfigDir() string {
	_ = os.MkdirAll(p.configDir, dirPerm)
	return p.configDir
}

// DataDir returns the application's persistent data directory, ensuring it exists.
func (p *Paths) DataDir() string {
	_ = os.MkdirAll(p.dataDir, dirPerm)
	return p.dataDir
}

// CacheDir returns the application's cache directory, ensuring it exists.
func (p *Paths) CacheDir() string {
	_ = os.MkdirAll(p.cacheDir, dirPerm)
	return p.cacheDir
}

// LogsDir returns the application's logs directory, ensuring it exists.
func (p *Paths) LogsDir() string {
	_ = os.MkdirAll(p.logsDir, dirPerm)
	return p.logsDir
}

// ConfigFile returns the full path for a file inside ConfigDir.
func (p *Paths) ConfigFile(name string) string {
	return filepath.Join(p.ConfigDir(), name)
}

// DataFile returns the full path for a file inside DataDir.
func (p *Paths) DataFile(name string) string {
	return filepath.Join(p.DataDir(), name)
}

// CacheFile returns the full path for a file inside CacheDir.
func (p *Paths) CacheFile(name string) string {
	return filepath.Join(p.CacheDir(), name)
}

// LogFile returns the full path for a file inside LogsDir.
func (p *Paths) LogFile(name string) string {
	return filepath.Join(p.LogsDir(), name)
}
