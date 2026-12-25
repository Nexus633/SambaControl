//go:build !windows

package credential

import "fmt"

type Store struct{}

func New(string) (*Store, error) {
	return &Store{}, nil
}

func (s *Store) Set(string, string) error {
	return fmt.Errorf("encrypted passwords require Windows")
}

func (s *Store) Get(string) (string, error) {
	return "", fmt.Errorf("encrypted passwords require Windows")
}

func (s *Store) Delete(string) error {
	return fmt.Errorf("encrypted passwords require Windows")
}