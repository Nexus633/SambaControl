package apppaths

import (
	"os"
	"path/filepath"
)

const AppName = "SambaControl"

// DefaultDir returns the writable data directory. An installed binary in a
// protected location falls back to the per-user configuration directory.
func DefaultDir() (string, error) {
	if override := os.Getenv("SAMBA_CONTROL_HOME"); override != "" {
		if err := os.MkdirAll(override, 0o700); err != nil {
			return "", err
		}
		return override, nil
	}

	if executable, err := os.Executable(); err == nil {
		directory := filepath.Dir(executable)
		if writable, err := isWritable(directory); err == nil && writable {
			return filepath.Join(directory, AppName), nil
		}
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, AppName), nil
}

func isWritable(directory string) (bool, error) {
	probe, err := os.CreateTemp(directory, ".write-test-*")
	if err != nil {
		return false, err
	}
	name := probe.Name()
	if err := probe.Close(); err != nil {
		_ = os.Remove(name)
		return false, err
	}
	if err := os.Remove(name); err != nil {
		return false, err
	}
	return true, nil
}
