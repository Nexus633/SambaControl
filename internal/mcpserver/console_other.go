//go:build !windows

package mcpserver

// AttachParentConsole is a no-op on Unix platforms where stdio is already attached.
func AttachParentConsole() bool {
	return false
}
