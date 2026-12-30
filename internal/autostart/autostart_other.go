//go:build !windows

package autostart

type noopManager struct{}

// NewManager returns a no-op autostart manager on non-Windows platforms.
func NewManager() Manager {
	return noopManager{}
}

func (noopManager) IsEnabled() (bool, error) {
	return false, nil
}

func (noopManager) SetEnabled(bool, string) error {
	return nil
}
