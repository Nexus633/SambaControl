package applog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Entry represents one structured local application log record.
type Entry struct {
	Timestamp time.Time         `json:"timestamp"`
	Level     string            `json:"level"`
	Message   string            `json:"message"`
	Params    map[string]string `json:"params,omitempty"`
	Detail    string            `json:"detail,omitempty"`
}

// Logger appends JSON-lines log entries with size-based file rotation.
type Logger struct {
	mu        sync.Mutex
	dir       string
	maxBytes  int64
	retention int
	current   string
}

// New opens or creates a rotating log store in dir.
func New(dir string, maxBytes int64, retention int) (*Logger, error) {
	if maxBytes <= 0 {
		maxBytes = 1024 * 1024
	}
	if retention <= 0 {
		retention = 10
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Logger{dir: dir, maxBytes: maxBytes, retention: retention, current: filepath.Join(dir, "app.log")}, nil
}

// Info writes an informational log entry.
func (l *Logger) Info(message, detail string) {
	_ = l.write("info", message, nil, detail)
}

// Error writes an error log entry.
func (l *Logger) Error(message, detail string) {
	_ = l.write("error", message, nil, detail)
}

// InfoWithParams writes an informational log entry with template parameters.
func (l *Logger) InfoWithParams(message string, params map[string]string, detail string) {
	_ = l.write("info", message, params, detail)
}

// ErrorWithParams writes an error log entry with template parameters.
func (l *Logger) ErrorWithParams(message string, params map[string]string, detail string) {
	_ = l.write("error", message, params, detail)
}

func (l *Logger) write(level, message string, params map[string]string, detail string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.rotateIfNeeded(); err != nil {
		return err
	}
	line, err := json.Marshal(Entry{
		Timestamp: time.Now().UTC(),
		Level:     level,
		Message:   message,
		Params:    params,
		Detail:    detail,
	})
	if err != nil {
		return err
	}
	file, err := os.OpenFile(l.current, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(append(line, '\n'))
	return err
}

func (l *Logger) rotateIfNeeded() error {
	info, err := os.Stat(l.current)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.Size() < l.maxBytes {
		return nil
	}

	timestamp := time.Now().UTC().Format("20060102-150405")
	rotated := filepath.Join(l.dir, fmt.Sprintf("app-%s.log", timestamp))
	if err := os.Rename(l.current, rotated); err != nil {
		return err
	}
	entries, _ := os.ReadDir(l.dir)
	rotatedFiles := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "app-") && strings.HasSuffix(entry.Name(), ".log") {
			rotatedFiles = append(rotatedFiles, filepath.Join(l.dir, entry.Name()))
		}
	}
	sort.Slice(rotatedFiles, func(i, j int) bool { return rotatedFiles[i] > rotatedFiles[j] })
	for i, path := range rotatedFiles {
		if i < l.retention {
			continue
		}
		_ = os.Remove(path)
	}
	return nil
}

// Read returns up to limit recent log entries ordered newest first.
func (l *Logger) Read(limit int) ([]Entry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	paths := []string{l.current}
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "app-") && strings.HasSuffix(entry.Name(), ".log") {
			paths = append(paths, filepath.Join(l.dir, entry.Name()))
		}
	}
	sort.Slice(paths, func(i, j int) bool { return paths[i] > paths[j] })

	all := make([]Entry, 0, 64)
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		for _, line := range strings.Split(string(content), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var entry Entry
			if err := json.Unmarshal([]byte(line), &entry); err == nil {
				all = append(all, entry)
			}
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Timestamp.After(all[j].Timestamp) })
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	return all, nil
}

// Clear removes all active and rotated log files in the log directory.
func (l *Logger) Clear() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "app") && strings.HasSuffix(entry.Name(), ".log") {
			if err := os.Remove(filepath.Join(l.dir, entry.Name())); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}
