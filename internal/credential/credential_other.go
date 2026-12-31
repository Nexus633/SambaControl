//go:build !windows

package credential

import "fmt"

// Store is a stub credential store on non-Windows platforms.
type Store struct{}

// New returns a stub Store because DPAPI encryption is Windows-only.
func New(string) (*Store, error) {
	return &Store{}, nil
}

// Set is unsupported on non-Windows platforms.
func (s *Store) Set(string, string) error {
	return fmt.Errorf("encrypted passwords require Windows")
}

// Get is unsupported on non-Windows platforms.
func (s *Store) Get(string) (string, error) {
	return "", fmt.Errorf("encrypted passwords require Windows")
}

// Reload is a no-op on non-Windows platforms.
func (s *Store) Reload() error {
	return nil
}

// Delete is unsupported on non-Windows platforms.
func (s *Store) Delete(string) error {
	return fmt.Errorf("encrypted passwords require Windows")
}

// Prune is a no-op on non-Windows platforms.
func (s *Store) Prune(map[string]struct{}) error {
	return nil
}