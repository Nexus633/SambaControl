//go:build windows

package tray

import (
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmDestroy         = 0x0002
	wmClose           = 0x0010
	wmQueryEndSession = 0x0011
	wmEndSession      = 0x0016
	wmApp             = 0x8000
	wmTrayIcon    = wmApp + 1
	wmLButtonUp   = 0x0202
	wmLButtonDbl  = 0x0203
	wmRButtonUp   = 0x0205
	wmContextMenu = 0x007B

	nimAdd    = 0x00000000
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	idiApplication = 32512
	lrDefaultColor = 0x00000000
)

var (
	user32DLL                   = syscall.NewLazyDLL("user32.dll")
	kernel32DLL                 = syscall.NewLazyDLL("kernel32.dll")
	shell32TrayDLL              = syscall.NewLazyDLL("shell32.dll")
	procGetModuleHandleW        = kernel32DLL.NewProc("GetModuleHandleW")
	procRegisterClassExW        = user32DLL.NewProc("RegisterClassExW")
	procCreateWindowExW         = user32DLL.NewProc("CreateWindowExW")
	procDestroyWindow           = user32DLL.NewProc("DestroyWindow")
	procDefWindowProcW          = user32DLL.NewProc("DefWindowProcW")
	procGetMessageW             = user32DLL.NewProc("GetMessageW")
	procTranslateMessage        = user32DLL.NewProc("TranslateMessage")
	procDispatchMessageW        = user32DLL.NewProc("DispatchMessageW")
	procPostQuitMessage         = user32DLL.NewProc("PostQuitMessage")
	procRegisterWindowMessageW  = user32DLL.NewProc("RegisterWindowMessageW")
	procCreateIconFromResource  = user32DLL.NewProc("CreateIconFromResourceEx")
	procLoadIconW               = user32DLL.NewProc("LoadIconW")
	procDestroyIcon             = user32DLL.NewProc("DestroyIcon")
	procShellNotifyIconW        = shell32TrayDLL.NewProc("Shell_NotifyIconW")
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type notifyIconDataW struct {
	cbSize            uint32
	hWnd              uintptr
	uID               uint32
	uFlags            uint32
	uCallbackMessage  uint32
	hIcon             uintptr
	szTip             [128]uint16
	dwState           uint32
	dwStateMask       uint32
	szInfo            [256]uint16
	uTimeoutOrVersion uint32
	szInfoTitle       [64]uint16
	dwInfoFlags       uint32
	guidItem          windows.GUID
	hBalloonIcon      uintptr
}

// Controller owns the hidden Win32 message window and tray notification icon.
type Controller struct {
	mu               sync.Mutex
	hwnd             uintptr
	hIcon            uintptr
	nid              notifyIconDataW
	taskbarMsg       uint32
	shutdownMsg      uint32
	callbacks        Callbacks
	done             chan struct{}
	stopped          bool
	wndProcRef       uintptr
}

// Start creates and runs the Windows system tray icon on a dedicated OS thread.
func Start(iconBytes []byte, callbacks Callbacks) (*Controller, error) {
	c := &Controller{
		callbacks: callbacks,
		done:      make(chan struct{}),
	}
	ready := make(chan error, 1)
	go c.run(iconBytes, ready)
	if err := <-ready; err != nil {
		return nil, err
	}
	return c, nil
}

// Stop removes the tray icon and shuts down the message loop idempotently.
func (c *Controller) Stop() {
	if c == nil {
		return
	}
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return
	}
	c.stopped = true
	hwnd := c.hwnd
	done := c.done
	c.mu.Unlock()

	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
}

func (c *Controller) run(iconBytes []byte, ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(c.done)

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("SambaControlTrayWindow")
	taskbarName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	tbMsg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(taskbarName)))
	c.taskbarMsg = uint32(tbMsg)
	shutdownName, _ := syscall.UTF16PtrFromString(ShutdownMessageName)
	sdMsg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(shutdownName)))
	c.shutdownMsg = uint32(sdMsg)

	c.wndProcRef = syscall.NewCallback(c.wndProc)
	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   c.wndProcRef,
		hInstance:     hInstance,
		lpszClassName: className,
	}
	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		// ERROR_CLASS_ALREADY_EXISTS (1410) is benign across restarts in tests.
		if errno, ok := regErr.(syscall.Errno); !ok || errno != 1410 {
			ready <- regErr
			return
		}
	}

	windowTitle, _ := syscall.UTF16PtrFromString("SambaControlTray")
	hwnd, _, createErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowTitle)),
		0,
		0, 0, 0, 0,
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		ready <- createErr
		return
	}

	hIcon := loadTrayIcon(iconBytes)
	c.mu.Lock()
	c.hwnd = hwnd
	c.hIcon = hIcon
	c.nid = buildNotifyIconData(hwnd, hIcon, c.callbacks.Tooltip)
	c.mu.Unlock()

	_, _, _ = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&c.nid)))
	ready <- nil

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&c.nid)))
	if hIcon != 0 {
		_, _, _ = procDestroyIcon.Call(hIcon)
	}
}

func (c *Controller) wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if c.taskbarMsg != 0 && uint32(msg) == c.taskbarMsg {
		_, _, _ = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&c.nid)))
		return 0
	}
	if c.shutdownMsg != 0 && uint32(msg) == c.shutdownMsg {
		if c.callbacks.OnForceQuit != nil {
			go c.callbacks.OnForceQuit()
		}
		return 0
	}

	switch msg {
	case wmQueryEndSession:
		return 1
	case wmEndSession:
		if wParam != 0 && c.callbacks.OnForceQuit != nil {
			go c.callbacks.OnForceQuit()
		}
		return 0
	case wmTrayIcon:
		event := uint32(lParam)
		switch event {
		case wmLButtonUp, wmLButtonDbl:
			if c.callbacks.OnPrimaryClick != nil {
				go c.callbacks.OnPrimaryClick()
			}
		case wmRButtonUp, wmContextMenu:
			c.openContextMenu(hwnd)
		}
		return 0
	case wmClose:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return ret
}

func (c *Controller) openContextMenu(hwnd uintptr) {
	if c.callbacks.BuildSnapshot == nil {
		return
	}
	snapshot := c.callbacks.BuildSnapshot()
	items, actions := BuildMenuSpec(snapshot)
	cmd, err := showContextMenu(hwnd, items)
	if err != nil {
		if c.callbacks.OnError != nil {
			go c.callbacks.OnError(err)
		}
		return
	}
	if cmd == 0 {
		return
	}
	if action, ok := actions[cmd]; ok && c.callbacks.OnAction != nil {
		go c.callbacks.OnAction(action)
	}
}

func loadTrayIcon(iconBytes []byte) uintptr {
	if len(iconBytes) > 0 {
		if img, err := SelectBestICOImage(iconBytes, 32); err == nil && len(img) > 0 {
			hIcon, _, _ := procCreateIconFromResource.Call(
				uintptr(unsafe.Pointer(&img[0])),
				uintptr(len(img)),
				1,
				0x00030000,
				32,
				32,
				lrDefaultColor,
			)
			if hIcon != 0 {
				return hIcon
			}
		}
	}
	fallback, _, _ := procLoadIconW.Call(0, idiApplication)
	return fallback
}

func buildNotifyIconData(hwnd, hIcon uintptr, tooltip string) notifyIconDataW {
	if tooltip == "" {
		tooltip = "Samba Control"
	}
	nid := notifyIconDataW{
		cbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:             hwnd,
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayIcon,
		hIcon:            hIcon,
	}
	utf16Tip, _ := syscall.UTF16FromString(tooltip)
	copy(nid.szTip[:len(nid.szTip)-1], utf16Tip)
	return nid
}
