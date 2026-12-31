//go:build windows

package mcpserver

import (
	"context"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	mbYesNo         = 0x00000004
	mbIconWarning   = 0x00000030
	mbDefButton2    = 0x00000100
	mbSystemModal   = 0x00001000
	mbSetForeground = 0x00010000
	mbTopMost       = 0x00040000
	idYes           = 6
)

var (
	user32Confirm   = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW = user32Confirm.NewProc("MessageBoxW")
)

type windowsConfirmer struct{}

func newPlatformConfirmer() Confirmer {
	return windowsConfirmer{}
}

func (windowsConfirmer) Confirm(_ context.Context, req ConfirmRequest) (bool, error) {
	title, body := FormatConfirmDialog(req)
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return false, err
	}
	bodyPtr, err := windows.UTF16PtrFromString(body)
	if err != nil {
		return false, err
	}
	flags := uintptr(mbYesNo | mbIconWarning | mbDefButton2 | mbSystemModal | mbSetForeground | mbTopMost)
	ret, _, callErr := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(bodyPtr)), uintptr(unsafe.Pointer(titlePtr)), flags)
	if ret == 0 {
		return false, callErr
	}
	return ret == idYes, nil
}
