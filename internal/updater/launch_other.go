//go:build !windows

package updater

import "fmt"

func launchInstallerDetached(string) error {
	return fmt.Errorf("installer launch requires Windows")
}
