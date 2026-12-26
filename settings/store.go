// Package settings provides a thread-safe, generic JSON settings store with
// atomic file writes so crashes never corrupt user configuration.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store manages a typed JSON configuration file on disk.
type Store[T any] struct {
	mu       sync.RWMutex
	path     string
	defaults T
	value    T
	loadErr  error
}

// New creates a Store backed by path, initialized with defaults.
// If path exists on disk, its JSON fields are loaded on top of defaults.
// If the file does not exist yet, defaults are used with no error.
// Any read or parse error during initial load is available via LoadErr().
func New[T any](path string, defaults T) *Store[T] {
	s := &Store[T]{
		path:     path,
		defaults: defaults,
		value:    defaults,
	}
	if err := s.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		s.loadErr = err
	}
	return s
}

// Path returns the backing file path.
func (s *Store[T]) Path() string {
	return s.path
}

// LoadErr returns any error encountered while reading an existing file during New.
func (s *Store[T]) LoadErr() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.loadErr
}

// Load reads the JSON file from disk on top of defaults.
// Returns os.ErrNotExist if the file has not been created yet.
func (s *Store[T]) Load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}

	next := s.defaults
	if err := json.Unmarshal(data, &next); err != nil {
		return fmt.Errorf("settings: decode %s: %w", s.path, err)
	}

	s.mu.Lock()
	s.value = next
	s.loadErr = nil
	s.mu.Unlock()
	return nil
}

// Get returns a copy of the current settings value.
func (s *Store[T]) Get() T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value
}

// Update applies fn to a copy of the current settings and atomically saves the
// result to disk. If saving fails, the in-memory settings remain unchanged and
// the error is returned immediately.
func (s *Store[T]) Update(fn func(*T)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.value
	fn(&next)

	if err := writeAtomicJSON(s.path, next); err != nil {
		return err
	}
	s.value = next
	return nil
}

// Set replaces the current settings and atomically saves them to disk.
func (s *Store[T]) Set(v T) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := writeAtomicJSON(s.path, v); err != nil {
		return err
	}
	s.value = v
	return nil
}

// Save atomically writes the current in-memory settings to disk.
func (s *Store[T]) Save() error {
	s.mu.RLock()
	v := s.value
	s.mu.RUnlock()

	return writeAtomicJSON(s.path, v)
}

func writeAtomicJSON(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("settings: create dir %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("settings: encode json: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("settings: create temp file: %w", err)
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
		return fmt.Errorf("settings: chmod temp file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("settings: write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("settings: sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("settings: close temp file: %w", err)
	}

	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("settings: rename temp file: %w", err)
	}
	cleanup = false
	return nil
}
