//go:build windows

package tray

import (
	"syscall"
	"unsafe"
)

const (
	mfString    uintptr = 0x00000000
	mfGrayed    uintptr = 0x00000001
	mfDisabled  uintptr = 0x00000002
	mfPopup     uintptr = 0x00000010
	mfSeparator uintptr = 0x00000800
)

type point struct {
	X int32
	Y int32
}

var (
	procCreatePopupMenu     = user32DLL.NewProc("CreatePopupMenu")
	procAppendMenuW         = user32DLL.NewProc("AppendMenuW")
	procDestroyMenu         = user32DLL.NewProc("DestroyMenu")
	procGetCursorPos        = user32DLL.NewProc("GetCursorPos")
	procSetForegroundWindow = user32DLL.NewProc("SetForegroundWindow")
	procTrackPopupMenuEx    = user32DLL.NewProc("TrackPopupMenuEx")
	procPostMessageW        = user32DLL.NewProc("PostMessageW")
)

func buildWinMenu(items []MenuItem) (uintptr, error) {
	menu, _, err := procCreatePopupMenu.Call()
	if menu == 0 {
		return 0, err
	}
	for _, item := range items {
		if item.Separator {
			_, _, _ = procAppendMenuW.Call(menu, mfSeparator, 0, 0)
			continue
		}
		textPtr, convErr := syscall.UTF16PtrFromString(item.Text)
		if convErr != nil {
			continue
		}
		if len(item.Submenu) > 0 {
			sub, subErr := buildWinMenu(item.Submenu)
			if subErr != nil {
				continue
			}
			flags := mfPopup | mfString
			if item.Disabled {
				flags |= mfGrayed | mfDisabled
			}
			_, _, _ = procAppendMenuW.Call(menu, flags, sub, uintptr(unsafe.Pointer(textPtr)))
			continue
		}
		flags := mfString
		if item.Disabled {
			flags |= mfGrayed | mfDisabled
		}
		_, _, _ = procAppendMenuW.Call(menu, flags, uintptr(item.ID), uintptr(unsafe.Pointer(textPtr)))
	}
	return menu, nil
}

func showContextMenu(hwnd uintptr, items []MenuItem) (uint32, error) {
	menu, err := buildWinMenu(items)
	if err != nil {
		return 0, err
	}
	defer procDestroyMenu.Call(menu)

	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenuEx.Call(
		menu,
		uintptr(PopupMenuFlags()),
		uintptr(pt.X),
		uintptr(pt.Y),
		hwnd,
		0,
	)
	// Required by Win32 TrackPopupMenuEx so subsequent clicks outside dismiss cleanly.
	_, _, _ = procPostMessageW.Call(hwnd, 0, 0, 0)
	return uint32(cmd), nil
}
