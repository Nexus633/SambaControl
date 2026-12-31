//go:build windows

package credential

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"unsafe"
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	crypt32              = syscall.NewLazyDLL("crypt32.dll")
	procCryptProtectData = crypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = crypt32.NewProc("CryptUnprotectData")
	procLocalFree        = kernel32.NewProc("LocalFree")
)

// Store persists profile passwords protected with Windows DPAPI.
type Store struct {
	mu     sync.Mutex
	path   string
	values map[string]string
}

// New loads or initializes a DPAPI-backed credential store at path.
func New(path string) (*Store, error) {
	store := &Store{path: path, values: map[string]string{}}
	if err := store.load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) load() error {
	if s.path == "" {
		return nil
	}
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		s.values = map[string]string{}
		return nil
	}
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		s.values = map[string]string{}
		return nil
	}
	var values map[string]string
	if err := json.Unmarshal(data, &values); err != nil {
		return fmt.Errorf("credentials: %w", err)
	}
	if values == nil {
		values = map[string]string{}
	}
	s.values = values
	return nil
}

func (s *Store) persist() error {
	if s.path == "" {
		return nil
	}
	data, err := json.Marshal(s.values)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), "credentials-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.path)
}

// Set encrypts and stores the password for profileID.
func (s *Store) Set(profileID, password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cipher, err := protect([]byte(password))
	if err != nil {
		return err
	}
	if s.values == nil {
		s.values = map[string]string{}
	}
	s.values[profileID] = base64.StdEncoding.EncodeToString(cipher)
	return s.persist()
}

// Get decrypts and returns the saved password for profileID, or "" if none exists.
func (s *Store) Get(profileID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cipherText, ok := s.values[profileID]
	if !ok || cipherText == "" {
		return "", nil
	}
	cipher, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", fmt.Errorf("credentials: %w", err)
	}
	plain, err := unprotect(cipher)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// Reload refreshes the encrypted credential map from disk.
func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

// Delete removes any saved password for profileID.
func (s *Store) Delete(profileID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.values[profileID]; !ok {
		return nil
	}
	delete(s.values, profileID)
	return s.persist()
}

// Prune removes stored credentials for profile IDs not present in validProfileIDs.
func (s *Store) Prune(validProfileIDs map[string]struct{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := false
	for profileID := range s.values {
		if _, ok := validProfileIDs[profileID]; !ok {
			delete(s.values, profileID)
			removed = true
		}
	}
	if !removed {
		return nil
	}
	return s.persist()
}

func protect(plain []byte) ([]byte, error) {
	if len(plain) == 0 {
		return nil, fmt.Errorf("empty password")
	}
	in := dataBlob{cbData: uint32(len(plain)), pbData: &plain[0]}
	var out dataBlob
	r, _, _ := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		uintptr(unsafe.Pointer(nil)),
		0,
		0,
		0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, syscall.GetLastError()
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	if out.cbData == 0 || out.pbData == nil {
		return nil, fmt.Errorf("credentials: empty protected data")
	}
	return append([]byte(nil), unsafe.Slice(out.pbData, out.cbData)...), nil
}

func unprotect(cipher []byte) ([]byte, error) {
	if len(cipher) == 0 {
		return nil, fmt.Errorf("empty protected data")
	}
	in := dataBlob{cbData: uint32(len(cipher)), pbData: &cipher[0]}
	var out dataBlob
	r, _, _ := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		uintptr(unsafe.Pointer(nil)),
		0,
		0,
		0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, syscall.GetLastError()
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	if out.cbData == 0 || out.pbData == nil {
		return nil, fmt.Errorf("credentials: empty unprotected data")
	}
	return append([]byte(nil), unsafe.Slice(out.pbData, out.cbData)...), nil
}