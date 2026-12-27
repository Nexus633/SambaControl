package tests

import (
	"path/filepath"
	"testing"

	"SambaClient/internal/applog"
)

func TestAppLoggerPersistsRotatesAndClears(t *testing.T) {
	dir := t.TempDir()
	logger, err := applog.New(filepath.Join(dir, "logs"), 256, 3)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for i := 0; i < 20; i++ {
		logger.Info("test event", "detail")
	}
	entries, err := logger.Read(100)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("Read() returned no entries after writing")
	}
	if entries[0].Message != "test event" {
		t.Fatalf("newest entry = %#v, want latest test event", entries[0])
	}

	logger.InfoWithParams("log.userCreated", map[string]string{"username": "alice"}, "uid 1000")
	entries, err = logger.Read(100)
	if err != nil {
		t.Fatalf("Read() after InfoWithParams error = %v", err)
	}
	if entries[0].Message != "log.userCreated" || entries[0].Params["username"] != "alice" {
		t.Fatalf("newest entry = %#v, want params round-trip", entries[0])
	}

	rotated, err := filepath.Glob(filepath.Join(dir, "logs", "app-*.log"))
	if err != nil || len(rotated) == 0 {
		t.Fatalf("expected rotated log file, got %v (err=%v)", rotated, err)
	}

	if err := logger.Clear(); err != nil {
		t.Fatalf("Clear() error = %v", err)
	}
	entries, err = logger.Read(100)
	if err != nil {
		t.Fatalf("Read() after Clear() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("Read() after Clear() = %d entries, want 0", len(entries))
	}
}