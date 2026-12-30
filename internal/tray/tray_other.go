//go:build !windows

package tray

// Controller is a no-op tray controller on non-Windows platforms.
type Controller struct{}

// Start returns a no-op tray controller on non-Windows platforms.
func Start(_ []byte, _ Callbacks) (*Controller, error) {
	return &Controller{}, nil
}

// Stop is a no-op on non-Windows platforms.
func (*Controller) Stop() {}
