package serverprofile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
)

// Store persists server profiles as JSON outside the process memory. It is the
// only source of saved profiles and never stores authentication material.
type Store struct {
	path     string
	mu       sync.RWMutex
	profiles []Profile
}

// NewStore loads the profile file or starts with an empty list.
func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	store := &Store{path: path}
	profiles, err := store.read()
	if err != nil {
		return nil, err
	}
	store.profiles = profiles
	return store, nil
}

func (s *Store) read() ([]Profile, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Profile{}, nil
		}
		return nil, err
	}
	if len(content) == 0 {
		return []Profile{}, nil
	}
	var profiles []Profile
	if err := json.Unmarshal(content, &profiles); err != nil {
		return nil, fmt.Errorf("parse profiles: %w", err)
	}
	if profiles == nil {
		profiles = []Profile{}
	}
	return profiles, nil
}

func (s *Store) write(profiles []Profile) error {
	content, err := json.MarshalIndent(profiles, "", "  ")
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(s.path), ".profiles-*.tmp")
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

// Reload refreshes the in-memory profile list from disk.
func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	profiles, err := s.read()
	if err != nil {
		return err
	}
	s.profiles = profiles
	return nil
}

// List returns a copy of all saved profiles.
func (s *Store) List() ([]Profile, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	profiles := append([]Profile(nil), s.profiles...)
	if profiles == nil {
		profiles = []Profile{}
	}
	return profiles, nil
}

// Upsert creates a new profile or replaces the profile with the same ID.
func (s *Store) Upsert(profile Profile) (Profile, error) {
	if profile.ID == "" {
		profile.ID = uuid.NewString()
	}
	if err := profile.Validate(); err != nil {
		return Profile{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	found := false
	for i := range s.profiles {
		if s.profiles[i].ID == profile.ID {
			s.profiles[i] = profile
			found = true
			break
		}
	}
	if !found {
		s.profiles = append(s.profiles, profile)
	}
	if err := s.write(s.profiles); err != nil {
		return Profile{}, err
	}
	return profile, nil
}

// Delete removes a profile by ID.
func (s *Store) Delete(profileID string) error {
	if profileID == "" {
		return fmt.Errorf("server profile ID is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	next := make([]Profile, 0, len(s.profiles))
	found := false
	for _, profile := range s.profiles {
		if profile.ID == profileID {
			found = true
			continue
		}
		next = append(next, profile)
	}
	if !found {
		return fmt.Errorf("server profile not found")
	}
	if err := s.write(next); err != nil {
		return err
	}
	s.profiles = next
	return nil
}
