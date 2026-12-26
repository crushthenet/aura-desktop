# AGENTS.md — `github.com/crushthenet/aura-desktop`

This repository is a **public, reusable Go module** layered on top of `github.com/crushthenet/aura-core` for building local-first, cross-platform desktop applications with **Wails v3** (`v3.2+`) and **Go 1.26+**.

---

## Core Rules

1. **Public Repo Hygiene (Strict Desktop Plumbing Only):**
   * **Never** commit secrets, API keys, `.env` files, local databases (`*.db`), personal paths/domains, or app-specific domain logic.
   * Keep `.env`, `.env.*` (except `.env.example`), binaries, `*.db`, `build/`, and `frontend/dist/` ignored in `.gitignore`.
2. **Target Wails v3.2+ & Go 1.26+:**
   * Build directly against `github.com/wailsapp/wails/v3/pkg/application` and `github.com/wailsapp/wails/v3/pkg/events`.
   * Don't reinvent Wails v3 features—rely on Wails v3's native service binding, system tray/menu APIs, and built-in auto-updater rather than wrapping them.
3. **Pure-Go & Frontend-Agnostic:**
   * Keep SQLite on pure-Go `modernc.org/sqlite` (delegating connection/migrations to `aura-core/platform/db`) so cross-compiling Wails apps avoids CGO SQLite headaches.
   * Do not couple any package to React, Svelte, Vue, or any JS build toolchain. Expose clean Go APIs and typed JSON events usable from any frontend.
4. **Local-First & Dependency-Light:**
   * Prefer the Go standard library (atomic temp-file + `os.Rename` writes, minimal stdlib size-based log rotation).
   * Store secrets exclusively in the OS keyring (`keyring/`), never in plain-text JSON.
   * Open SQLite with `WAL`, `foreign_keys=ON`, `busy_timeout`, and `synchronous=NORMAL`.
5. **Verification Gate:**
   * After any code change, verify that `go vet`, `go build`, and `go test -race -count=1 ./...` pass across all packages.
   * On Linux systems without `gtk4` / `webkitgtk-6.0` dev headers installed, pass `-tags gtk3` (for GTK3 + WebKit2GTK 4.1) or `-tags purego` when building/testing packages that import Wails v3.

---

## Package Reference

* **`paths`** — Cross-platform OS directories (`ConfigDir`, `DataDir`, `CacheDir`, `LogsDir`) auto-created with `0700` permissions, plus `ConfigFile`, `DataFile`, `CacheFile`, and `LogFile` helpers.
* **`settings`** — Concurrency-safe generic `Store[T]` backed by atomic JSON writes (`0600`), merging existing files on top of defaults.
* **`keyring`** — Thin wrapper over `github.com/zalando/go-keyring` scoped by service name, exposing `Set`, `Get`, `Delete`, and sentinel `ErrNotFound`.
* **`sqlite`** — Pure-Go `modernc.org/sqlite` opener with WAL, foreign keys, busy timeout, and embedded `fs.FS` migrations via `aura-core/platform/db`.
* **`logging`** — Structured `log/slog` setup writing JSON to a zero-dependency rotating log file in `LogsDir` (plus text to stdout when `Dev: true`) and `OpenLogsFolder(dir)` for native file managers.
* **`window`** — Persists and restores Wails v3 window geometry/maximized state (`RestoreOptions`, `TrackState`) with off-screen clamping (`ClampToScreens`) and debounced atomic saves.
* **`events`** — Standardized typed Wails v3 Go-to-frontend event helpers (`aura:notify` and `aura:progress`) via package helpers and `Notifier`.
* **`cmd/playground`** — Minimal zero-build Wails v3 sandbox app exercising all packages together. Downstream apps never import this directory.
