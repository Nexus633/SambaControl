//go:build windows

package networkdrive

import "syscall"

var (
	kernel32DLL   = syscall.NewLazyDLL("kernel32.dll")
	procGetOEMCP  = kernel32DLL.NewProc("GetOEMCP")
)

func activeOEMCodePage() uint32 {
	cp, _, _ := procGetOEMCP.Call()
	if cp == 0 {
		return 850
	}
	return uint32(cp)
}
