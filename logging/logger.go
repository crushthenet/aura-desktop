// Package logging provides structured log/slog setup for desktop applications
// with zero-dependency rotating log files, optional stdout dev output, and an
// OS-native helper to open the logs directory.
package logging

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
)

const (
	defaultLogFilename = "app.log"
	defaultMaxSize     = 5 * 1024 * 1024 // 5 MiB
	defaultMaxBackups  = 3
)

// Options configures the desktop logger.
type Options struct {
	// Dev enables human-readable text output to stdout in addition to the log file,
	// and defaults the minimum level to Debug when Level is nil.
	Dev bool
	// Filename is the log file name inside logsDir. Defaults to "app.log".
	Filename string
	// Level sets the minimum log level. Defaults to Debug when Dev is true, Info otherwise.
	Level slog.Leveler
	// MaxSizeBytes is the maximum log file size before rotation. Defaults to 5 MiB.
	MaxSizeBytes int64
	// MaxBackups is the number of rotated backup files to keep. Defaults to 3.
	MaxBackups int
	// AddSource includes source file and line numbers in log entries.
	AddSource bool
	// Stdout overrides the dev stdout writer (primarily for testing). Defaults to os.Stdout.
	Stdout io.Writer
}

// New creates a structured *slog.Logger that writes JSON logs to a rotating
// file in logsDir, and also writes text logs to stdout when opts.Dev is true.
// Call the returned cleanup function on shutdown (e.g. defer closeLog()).
func New(logsDir string, opts Options) (*slog.Logger, func() error) {
	level := opts.Level
	if level == nil {
		if opts.Dev {
			level = slog.LevelDebug
		} else {
			level = slog.LevelInfo
		}
	}

	filename := opts.Filename
	if filename == "" {
		filename = defaultLogFilename
	}
	maxSize := opts.MaxSizeBytes
	if maxSize <= 0 {
		maxSize = defaultMaxSize
	}
	maxBackups := opts.MaxBackups
	if maxBackups <= 0 {
		maxBackups = defaultMaxBackups
	}

	handlerOpts := &slog.HandlerOptions{
		Level:     level,
		AddSource: opts.AddSource,
	}

	var handlers []slog.Handler
	var closers []io.Closer

	if logsDir != "" {
		rw, err := newRotatingWriter(filepath.Join(logsDir, filename), maxSize, maxBackups)
		if err == nil {
			handlers = append(handlers, slog.NewJSONHandler(rw, handlerOpts))
			closers = append(closers, rw)
		} else {
			// Fall back to stderr so logging setup never crashes app startup.
			fallback := slog.NewTextHandler(os.Stderr, handlerOpts)
			slog.New(fallback).Warn("failed to initialize file logger; falling back to stderr", "dir", logsDir, "err", err)
			handlers = append(handlers, fallback)
		}
	}

	if opts.Dev || len(handlers) == 0 {
		out := opts.Stdout
		if out == nil {
			out = os.Stdout
		}
		handlers = append(handlers, slog.NewTextHandler(out, handlerOpts))
	}

	var root slog.Handler
	if len(handlers) == 1 {
		root = handlers[0]
	} else {
		root = &multiHandler{handlers: handlers}
	}

	closeFn := func() error {
		var errs []error
		for _, c := range closers {
			if err := c.Close(); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}

	return slog.New(root), closeFn
}

// OpenLogsFolder opens dir in the operating system's native file manager.
func OpenLogsFolder(dir string) error {
	if dir == "" {
		return errors.New("logging: logs directory path must not be empty")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("logging: stat logs dir %s: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("logging: %s is not a directory", dir)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("logging: open logs folder %s: %w", dir, err)
	}
	return nil
}

// rotatingWriter is a minimal, concurrency-safe, size-based rotating log file writer.
type rotatingWriter struct {
	mu         sync.Mutex
	path       string
	maxSize    int64
	maxBackups int
	file       *os.File
	size       int64
}

func newRotatingWriter(path string, maxSize int64, maxBackups int) (*rotatingWriter, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	rw := &rotatingWriter{
		path:       path,
		maxSize:    maxSize,
		maxBackups: maxBackups,
	}
	if err := rw.openFile(); err != nil {
		return nil, err
	}
	return rw, nil
}

func (rw *rotatingWriter) openFile() error {
	f, err := os.OpenFile(rw.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	rw.file = f
	rw.size = info.Size()
	return nil
}

func (rw *rotatingWriter) Write(p []byte) (int, error) {
	rw.mu.Lock()
	defer rw.mu.Unlock()

	if rw.file == nil {
		if err := rw.openFile(); err != nil {
			return 0, err
		}
	}

	if rw.size > 0 && rw.size+int64(len(p)) > rw.maxSize {
		if err := rw.rotate(); err != nil {
			return 0, err
		}
	}

	n, err := rw.file.Write(p)
	rw.size += int64(n)
	return n, err
}

func (rw *rotatingWriter) rotate() error {
	if rw.file != nil {
		if err := rw.file.Close(); err != nil {
			return err
		}
		rw.file = nil
	}

	// Shift existing backups: .(N-1) -> .N, ..., .1 -> .2
	for i := rw.maxBackups - 1; i >= 1; i-- {
		src := fmt.Sprintf("%s.%d", rw.path, i)
		dst := fmt.Sprintf("%s.%d", rw.path, i+1)
		if _, err := os.Stat(src); err == nil {
			_ = os.Rename(src, dst)
		}
	}

	// Move current log file to .1 (or remove if maxBackups == 0).
	if rw.maxBackups > 0 {
		_ = os.Rename(rw.path, fmt.Sprintf("%s.1", rw.path))
	} else {
		_ = os.Remove(rw.path)
	}

	return rw.openFile()
}

func (rw *rotatingWriter) Close() error {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	if rw.file == nil {
		return nil
	}
	err := rw.file.Close()
	rw.file = nil
	return err
}

// multiHandler fans out slog records to multiple handlers.
type multiHandler struct {
	handlers []slog.Handler
}

func (m *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	var errs []error
	for _, h := range m.handlers {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{handlers: next}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithGroup(name)
	}
	return &multiHandler{handlers: next}
}
