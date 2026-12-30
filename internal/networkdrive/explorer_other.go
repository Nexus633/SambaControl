//go:build !windows

package networkdrive

import "fmt"

func openDriveInExplorer(string) error {
	return fmt.Errorf("opening drives in Explorer is only supported on Windows")
}
