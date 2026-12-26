package keyring

import (
	"errors"
	"testing"

	gokeyring "github.com/zalando/go-keyring"
)

func TestStoreCRUD(t *testing.T) {
	gokeyring.MockInit()

	s := New("AuraDesktopTest")
	if s.Service() != "AuraDesktopTest" {
		t.Fatalf("Service() = %q, want %q", s.Service(), "AuraDesktopTest")
	}

	if _, err := s.Get("api_key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get missing key err = %v, want ErrNotFound", err)
	}

	if err := s.Set("api_key", "super-secret"); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	got, err := s.Get("api_key")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != "super-secret" {
		t.Fatalf("Get() = %q, want %q", got, "super-secret")
	}

	if err := s.Delete("api_key"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := s.Get("api_key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after Delete err = %v, want ErrNotFound", err)
	}

	if err := s.Delete("api_key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Delete missing key err = %v, want ErrNotFound", err)
	}
}
