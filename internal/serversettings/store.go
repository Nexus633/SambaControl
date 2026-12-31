package serversettings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// DefaultBackupRetentionDays is used for new servers and for settings files
// written by older versions without a retention value.
const DefaultBackupRetentionDays = 30

// DefaultRecycleDir is the default subfolder name for vfs_recycle.
const DefaultRecycleDir = ".recycle"

// ShareDefaults stores per-server default convenience options preselected
// when creating a new share.
type ShareDefaults struct {
	Hidden             bool   `json:"hidden"`
	RecycleBin         bool   `json:"recycleBin"`
	RecycleDir         string `json:"recycleDir,omitempty"`
	RecycleExcludeTemp bool   `json:"recycleExcludeTemp"`
	HideRecycleDir     bool   `json:"hideRecycleDir"`
	MacOS              bool   `json:"macOS"`
	TimeMachine        bool   `json:"timeMachine"`
	ShowDotFiles       bool   `json:"showDotFiles"`
	BlockJunkFiles     bool   `json:"blockJunkFiles"`
}

// Settings stores per-server preferences. Only non-secret values are persisted.
type Settings struct {
	ProfileID           string            `json:"profileId"`
	LogLines            int               `json:"logLines"`
	BackupRetentionDays int               `json:"backupRetentionDays"`
	GroupDescriptions   map[string]string `json:"groupDescriptions,omitempty"`
	ShareDefaults       ShareDefaults     `json:"shareDefaults,omitempty"`
	UpdatedAt           time.Time         `json:"updatedAt"`
}

// Store persists per-server non-secret preferences in JSON.
type Store struct {
	path string
	mu   sync.RWMutex
	data map[string]Settings
}

// NewStore opens or creates a server settings store at path.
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

// Reload refreshes the in-memory server settings map from disk.
func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			s.data = map[string]Settings{}
			return nil
		}
		return err
	}
	loaded := map[string]Settings{}
	if len(content) > 0 {
		if err := json.Unmarshal(content, &loaded); err != nil {
			return fmt.Errorf("parse server settings: %w", err)
		}
		if loaded == nil {
			loaded = map[string]Settings{}
		}
	}
	s.data = loaded
	return nil
}

// Default returns the default server settings for profileID.
func Default(profileID string) Settings {
	return Settings{
		ProfileID:           profileID,
		LogLines:            200,
		BackupRetentionDays: DefaultBackupRetentionDays,
		ShareDefaults:       ShareDefaults{RecycleDir: DefaultRecycleDir},
		UpdatedAt:           time.Now().UTC(),
	}
}

// Get returns the saved settings for profileID, or Default if none exist.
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
	if strings.TrimSpace(settings.ShareDefaults.RecycleDir) == "" {
		settings.ShareDefaults.RecycleDir = DefaultRecycleDir
	}
	return settings, nil
}

// ValidateRecycleDir checks and normalizes a single folder name for vfs_recycle.
func ValidateRecycleDir(raw string) (string, error) {
	dir := strings.TrimSpace(raw)
	if dir == "" {
		return DefaultRecycleDir, nil
	}
	if len(dir) > 64 || dir == "." || dir == ".." || strings.HasSuffix(dir, ".") {
		return "", fmt.Errorf("Papierkorb-Ordnername ist ungültig")
	}
	if strings.ContainsAny(dir, "\r\n\x00/\\%;\"'*?<>|:") {
		return "", fmt.Errorf("Papierkorb-Ordnername ist ungültig")
	}
	return dir, nil
}

// Save validates and persists settings for a server profile.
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
	cleanRecycleDir, err := ValidateRecycleDir(settings.ShareDefaults.RecycleDir)
	if err != nil {
		return Settings{}, err
	}
	settings.ShareDefaults.RecycleDir = cleanRecycleDir
	if !settings.ShareDefaults.MacOS {
		settings.ShareDefaults.TimeMachine = false
	}
	if !settings.ShareDefaults.RecycleBin {
		settings.ShareDefaults.RecycleExcludeTemp = false
		settings.ShareDefaults.HideRecycleDir = false
	}
	settings.UpdatedAt = time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	if settings.GroupDescriptions == nil {
		if current, ok := s.data[settings.ProfileID]; ok && len(current.GroupDescriptions) > 0 {
			settings.GroupDescriptions = copyStringMap(current.GroupDescriptions)
		}
	}
	s.data[settings.ProfileID] = settings
	if err := s.write(); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

// SetGroupDescription stores or clears an optional local note for a group on profileID.
func (s *Store) SetGroupDescription(profileID, group, description string) error {
	if profileID == "" {
		return fmt.Errorf("server profile ID is required")
	}
	group = strings.TrimSpace(group)
	if group == "" {
		return fmt.Errorf("Gruppenname ist ungültig")
	}
	description, err := ValidateDescription(description)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.data[profileID]
	if !ok {
		current = Default(profileID)
	}
	if current.GroupDescriptions == nil {
		current.GroupDescriptions = map[string]string{}
	}
	if description == "" {
		delete(current.GroupDescriptions, group)
	} else {
		current.GroupDescriptions[group] = description
	}
	current.UpdatedAt = time.Now().UTC()
	s.data[profileID] = current
	return s.write()
}

// DeleteGroupDescription removes any stored description for group on profileID.
func (s *Store) DeleteGroupDescription(profileID, group string) error {
	return s.SetGroupDescription(profileID, group, "")
}

// ValidateDescription checks an optional user or group description.
func ValidateDescription(value string) (string, error) {
	description := strings.TrimSpace(value)
	if description == "" {
		return "", nil
	}
	if len(description) > 120 {
		return "", fmt.Errorf("Beschreibung darf maximal 120 Zeichen lang sein")
	}
	if strings.ContainsAny(description, "\r\n\x00") {
		return "", fmt.Errorf("Beschreibung darf keinen Zeilenumbruch oder Nullbyte enthalten")
	}
	return description, nil
}

func copyStringMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// Delete removes the stored settings for a deleted server profile.
func (s *Store) Delete(profileID string) error {
	if profileID == "" {
		return fmt.Errorf("server profile ID is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[profileID]; !ok {
		return nil
	}
	delete(s.data, profileID)
	return s.write()
}

// Prune removes settings for profile IDs that are no longer present in validProfileIDs.
func (s *Store) Prune(validProfileIDs map[string]struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := false
	for profileID := range s.data {
		if _, ok := validProfileIDs[profileID]; !ok {
			delete(s.data, profileID)
			removed = true
		}
	}
	if !removed {
		return nil
	}
	return s.write()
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
