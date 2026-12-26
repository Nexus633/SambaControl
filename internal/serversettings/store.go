package serversettings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// DefaultBackupRetentionDays is used for new servers and for settings files
// written by older versions without a retention value.
const DefaultBackupRetentionDays = 30

// Settings stores per-server preferences. Only non-secret values are persisted.
type Settings struct {
	ProfileID           string    `json:"profileId"`
	LogLines            int       `json:"logLines"`
	BackupRetentionDays int       `json:"backupRetentionDays"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type Store struct {
	path string
	mu   sync.RWMutex
	data map[string]Settings
}

func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	store := &Store{path: path, data: map[string]Settings{}}
	content, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if len(content) > 0 {
		if err := json.Unmarshal(content, &store.data); err != nil {
			return nil, fmt.Errorf("parse server settings: %w", err)
		}
	}
	if store.data == nil {
		store.data = map[string]Settings{}
	}
	return store, nil
}

func Default(profileID string) Settings {
	return Settings{
		ProfileID:           profileID,
		LogLines:            200,
		BackupRetentionDays: DefaultBackupRetentionDays,
		UpdatedAt:           time.Now().UTC(),
	}
}

func (s *Store) Get(profileID string) (Settings, error) {
	if profileID == "" {
		return Settings{}, fmt.Errorf("server profile ID is required")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	settings, ok := s.data[profileID]
	if !ok {
		return Default(profileID), nil
	}
	if settings.BackupRetentionDays <= 0 {
		settings.BackupRetentionDays = DefaultBackupRetentionDays
	}
	return settings, nil
}

func (s *Store) Save(settings Settings) (Settings, error) {
	if settings.ProfileID == "" {
		return Settings{}, fmt.Errorf("server profile ID is required")
	}
	if settings.LogLines < 50 || settings.LogLines > 2000 {
		return Settings{}, fmt.Errorf("log line count must be between 50 and 2000")
	}
	if settings.BackupRetentionDays == 0 {
		if current, ok := s.data[settings.ProfileID]; ok && current.BackupRetentionDays > 0 {
			settings.BackupRetentionDays = current.BackupRetentionDays
		} else {
			settings.BackupRetentionDays = DefaultBackupRetentionDays
		}
	}
	if settings.BackupRetentionDays < 1 || settings.BackupRetentionDays > 3650 {
		return Settings{}, fmt.Errorf("backup retention must be between 1 and 3650 days")
	}
	settings.UpdatedAt = time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[settings.ProfileID] = settings
	if err := s.write(); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func (s *Store) write() error {
	content, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(s.path), ".settings-*.tmp")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if _, err := temp.Write(content); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tempName, 0o600); err != nil {
		return err
	}
	return os.Rename(tempName, s.path)
}
