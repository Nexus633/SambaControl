//go:build windows

package networkdrive

import (
	"fmt"
	"syscall"
	"unsafe"
)

const swShowNormal uintptr = 1

var (
	shell32DLL        = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32DLL.NewProc("ShellExecuteW")
)

func openDriveInExplorer(rootPath string) error {
	verbPtr, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	pathPtr, err := syscall.UTF16PtrFromString(rootPath)
	if err != nil {
		return err
	}
	ret, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		0,
		swShowNormal,
	)
	if ret <= 32 {
		return fmt.Errorf("ShellExecuteW(%s) failed with code %d: %v", rootPath, ret, callErr)
	}
	return nil
}
