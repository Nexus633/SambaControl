package appsettings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Supported storage unit systems and scales for share disk usage display.
const (
	StorageUnitSystemBinary  = "binary"
	StorageUnitSystemDecimal = "decimal"
	StorageUnitSystemWindows = "windows"

	StorageUnitScaleAuto = "auto"

	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// Settings stores global application preferences in app-settings.json.
// An empty Language means automatic detection from the system locale.
type Settings struct {
	Language              string    `json:"language"`
	Theme                 string    `json:"theme,omitempty"`
	ShowSpecialShares     bool      `json:"showSpecialShares"`
	AutoCheckUpdates      bool      `json:"autoCheckUpdates"`
	StorageUnitSystem     string    `json:"storageUnitSystem,omitempty"`
	StorageUnitScale      string    `json:"storageUnitScale,omitempty"`
	StartWithWindows      bool      `json:"startWithWindows"`
	MinimizeToTrayOnClose bool      `json:"minimizeToTrayOnClose"`
	MCPEnabled            bool      `json:"mcpEnabled"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

// Store persists application settings atomically on disk.
type Store struct {
	path string
	mu   sync.RWMutex
	data Settings
}

// Default returns the initial application settings.
func Default() Settings {
	return Settings{
		Language:          "",
		Theme:             ThemeSystem,
		ShowSpecialShares: false,
		AutoCheckUpdates:  false,
		StorageUnitSystem: StorageUnitSystemBinary,
		StorageUnitScale:  StorageUnitScaleAuto,
		UpdatedAt:         time.Now().UTC(),
	}
}

// NewStore loads app-settings.json or initializes defaults if absent.
func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	store := &Store{path: path, data: Default()}
	content, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if len(content) > 0 {
		var loaded Settings
		if err := json.Unmarshal(content, &loaded); err != nil {
			return nil, fmt.Errorf("parse app settings: %w", err)
		}
		loaded.Language = sanitizeLanguage(loaded.Language)
		loaded.Theme = sanitizeTheme(loaded.Theme)
		loaded.StorageUnitSystem = sanitizeStorageUnitSystem(loaded.StorageUnitSystem)
		loaded.StorageUnitScale = sanitizeStorageUnitScale(loaded.StorageUnitScale)
		store.data = loaded
	}
	return store, nil
}

// Reload refreshes the in-memory application settings from disk.
func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			s.data = Default()
			return nil
		}
		return err
	}
	if len(content) == 0 {
		s.data = Default()
		return nil
	}
	var loaded Settings
	if err := json.Unmarshal(content, &loaded); err != nil {
		return fmt.Errorf("parse app settings: %w", err)
	}
	loaded.Language = sanitizeLanguage(loaded.Language)
	loaded.Theme = sanitizeTheme(loaded.Theme)
	loaded.StorageUnitSystem = sanitizeStorageUnitSystem(loaded.StorageUnitSystem)
	loaded.StorageUnitScale = sanitizeStorageUnitScale(loaded.StorageUnitScale)
	s.data = loaded
	return nil
}

// Get returns a copy of the persisted application settings.
func (s *Store) Get() (Settings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data, nil
}

// Save validates and persists the application settings atomically.
func (s *Store) Save(next Settings) (Settings, error) {
	lang := strings.ToLower(strings.TrimSpace(next.Language))
	switch lang {
	case "", "de", "en":
	default:
		return Settings{}, fmt.Errorf("unsupported language: %s", next.Language)
	}
	next.Language = lang
	theme, err := validateTheme(next.Theme)
	if err != nil {
		return Settings{}, err
	}
	next.Theme = theme
	unitSystem, err := validateStorageUnitSystem(next.StorageUnitSystem)
	if err != nil {
		return Settings{}, err
	}
	unitScale, err := validateStorageUnitScale(next.StorageUnitScale)
	if err != nil {
		return Settings{}, err
	}
	next.StorageUnitSystem = unitSystem
	next.StorageUnitScale = unitScale
	next.UpdatedAt = time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = next
	if err := s.write(); err != nil {
		return Settings{}, err
	}
	return next, nil
}

func sanitizeLanguage(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "de", "en":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return ""
	}
}

func validateStorageUnitSystem(value string) (string, error) {
	cleaned := strings.ToLower(strings.TrimSpace(value))
	switch cleaned {
	case "":
		return StorageUnitSystemBinary, nil
	case StorageUnitSystemBinary, StorageUnitSystemDecimal, StorageUnitSystemWindows:
		return cleaned, nil
	default:
		return "", fmt.Errorf("unsupported storage unit system: %s", value)
	}
}

func validateStorageUnitScale(value string) (string, error) {
	cleaned := strings.ToLower(strings.TrimSpace(value))
	switch cleaned {
	case "":
		return StorageUnitScaleAuto, nil
	case StorageUnitScaleAuto, "k", "m", "g", "t":
		return cleaned, nil
	default:
		return "", fmt.Errorf("unsupported storage unit scale: %s", value)
	}
}

func sanitizeStorageUnitSystem(value string) string {
	if valid, err := validateStorageUnitSystem(value); err == nil {
		return valid
	}
	return StorageUnitSystemBinary
}

func sanitizeStorageUnitScale(value string) string {
	if valid, err := validateStorageUnitScale(value); err == nil {
		return valid
	}
	return StorageUnitScaleAuto
}

func validateTheme(value string) (string, error) {
	cleaned := strings.ToLower(strings.TrimSpace(value))
	switch cleaned {
	case "", ThemeSystem:
		return ThemeSystem, nil
	case ThemeLight, ThemeDark:
		return cleaned, nil
	default:
		return "", fmt.Errorf("unsupported theme: %s", value)
	}
}

func sanitizeTheme(value string) string {
	if valid, err := validateTheme(value); err == nil {
		return valid
	}
	return ThemeSystem
}

func (s *Store) write() error {
	content, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(s.path), ".app-settings-*.tmp")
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
