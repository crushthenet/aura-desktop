// Package keyring provides a thin, cross-platform wrapper around the native OS
// credential store (macOS Keychain, Windows Credential Manager, Linux Secret Service).
package keyring

import (
	"errors"
	"fmt"

	gokeyring "github.com/zalando/go-keyring"
)

// ErrNotFound is returned when a requested key does not exist in the keyring.
var ErrNotFound = errors.New("keyring: secret not found")

// Store scopes keyring operations to a single application service name.
type Store struct {
	service string
}

// New creates a keyring Store scoped to the given service name (typically your app name).
func New(service string) *Store {
	return &Store{service: service}
}

// Service returns the keyring service name.
func (s *Store) Service() string {
	return s.service
}

// Set stores or overwrites a secret value under key.
func (s *Store) Set(key, val string) error {
	if err := gokeyring.Set(s.service, key, val); err != nil {
		return fmt.Errorf("keyring: set %q: %w", key, err)
	}
	return nil
}

// Get retrieves the secret value stored under key.
// Returns ErrNotFound if no secret exists for key.
func (s *Store) Get(key string) (string, error) {
	val, err := gokeyring.Get(s.service, key)
	if err != nil {
		if errors.Is(err, gokeyring.ErrNotFound) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("keyring: get %q: %w", key, err)
	}
	return val, nil
}

// Delete removes the secret stored under key.
// Returns ErrNotFound if no secret exists for key.
func (s *Store) Delete(key string) error {
	if err := gokeyring.Delete(s.service, key); err != nil {
		if errors.Is(err, gokeyring.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("keyring: delete %q: %w", key, err)
	}
	return nil
}
