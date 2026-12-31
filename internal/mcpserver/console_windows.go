//go:build windows

package mcpserver

import (
	"os"
	"syscall"
)

const attachParentProcess = ^uintptr(0) // (DWORD)-1

var (
	kernel32Console       = syscall.NewLazyDLL("kernel32.dll")
	procAttachConsole     = kernel32Console.NewProc("AttachConsole")
	procGetStdHandle      = kernel32Console.NewProc("GetStdHandle")
	stdOutputHandle       = ^uintptr(11 - 1) // STD_OUTPUT_HANDLE ((DWORD)-11)
	stdErrorHandle        = ^uintptr(12 - 1) // STD_ERROR_HANDLE  ((DWORD)-12)
)

// AttachParentConsole attaches the Windows GUI subsystem process to the parent
// terminal console ONLY for human-facing CLI output (--help / --version / errors).
// Never call this during JSON-RPC stdio operation where pipes are already attached.
func AttachParentConsole() bool {
	r, _, _ := procAttachConsole.Call(attachParentProcess)
	if r == 0 {
		return false
	}
	if h, _, _ := procGetStdHandle.Call(stdOutputHandle); h != 0 && h != ^uintptr(0) {
		os.Stdout = os.NewFile(h, "stdout")
	}
	if h, _, _ := procGetStdHandle.Call(stdErrorHandle); h != 0 && h != ^uintptr(0) {
		os.Stderr = os.NewFile(h, "stderr")
	}
	return true
}
