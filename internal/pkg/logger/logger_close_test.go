package logger

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestLogger_CloseClosesFileHandleIdempotently(t *testing.T) {
	tmpFilePath := filepath.Join(t.TempDir(), "app.log")
	f, err := os.OpenFile(tmpFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		t.Fatalf("failed to create temp log file: %v", err)
	}

	l := NewWithOptions(f, "json", slog.LevelInfo, "test-app")
	l.file = f

	l.Info("hello file log")

	if err := l.Close(); err != nil {
		t.Fatalf("first Close() failed: %v", err)
	}

	if _, writeErr := f.Write([]byte("after close")); !errors.Is(writeErr, os.ErrClosed) {
		t.Fatalf("expected os.ErrClosed after Close(), got: %v", writeErr)
	}

	if err := l.Close(); err != nil {
		t.Fatalf("second Close() should be idempotent, got: %v", err)
	}

	var nilLogger *Logger
	if err := nilLogger.Close(); err != nil {
		t.Fatalf("nil logger Close() should return nil, got: %v", err)
	}
}
