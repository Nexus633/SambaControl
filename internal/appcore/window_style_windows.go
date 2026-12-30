//go:build windows

package appcore

import (
	"syscall"
	"unsafe"
)

const (
	wsMaximizeBox  uintptr = 0x00010000
	wsThickFrame   uintptr = 0x00040000
	swpNoSize      uintptr = 0x0001
	swpNoMove      uintptr = 0x0002
	swpNoZOrder    uintptr = 0x0004
	swpNoActivate  uintptr = 0x0010
	swpFrameChange uintptr = 0x0020
)

var (
	user32StyleDLL             = syscall.NewLazyDLL("user32.dll")
	kernel32StyleDLL           = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentProcessId    = kernel32StyleDLL.NewProc("GetCurrentProcessId")
	procEnumWindows            = user32StyleDLL.NewProc("EnumWindows")
	procGetWindowThreadProcId  = user32StyleDLL.NewProc("GetWindowThreadProcessId")
	procGetClassNameW          = user32StyleDLL.NewProc("GetClassNameW")
	procGetWindowTextW         = user32StyleDLL.NewProc("GetWindowTextW")
	procGetWindowLongPtrW      = user32StyleDLL.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW      = user32StyleDLL.NewProc("SetWindowLongPtrW")
	procSetWindowPos           = user32StyleDLL.NewProc("SetWindowPos")
)

func setMainWindowResizable(resizable bool) {
	hwnd := findMainAppWindow()
	if hwnd == 0 {
		return
	}
	gwlStyle := int32(-16)
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle))
	if style == 0 {
		return
	}
	if resizable {
		style |= wsThickFrame | wsMaximizeBox
	} else {
		style &^= wsThickFrame | wsMaximizeBox
	}
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle), style)
	_, _, _ = procSetWindowPos.Call(
		hwnd, 0, 0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChange,
	)
}

func findMainAppWindow() uintptr {
	pid, _, _ := procGetCurrentProcessId.Call()
	var found uintptr
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var winPID uint32
		_, _, _ = procGetWindowThreadProcId.Call(hwnd, uintptr(unsafe.Pointer(&winPID)))
		if uintptr(winPID) != pid {
			return 1
		}
		var classBuf [64]uint16
		_, _, _ = procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&classBuf[0])), uintptr(len(classBuf)))
		if syscall.UTF16ToString(classBuf[:]) == "SambaControlTrayWindow" {
			return 1
		}
		var titleBuf [64]uint16
		_, _, _ = procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&titleBuf[0])), uintptr(len(titleBuf)))
		if syscall.UTF16ToString(titleBuf[:]) == "Samba Control" {
			found = hwnd
			return 0
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return found
}
