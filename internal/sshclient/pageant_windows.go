//go:build windows

package sshclient

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	pageantCopyDataID = 0x804e50ba
	wmCopyData        = 0x004A
)

// copyDataStruct mirrors the Win32 COPYDATASTRUCT used to hand requests to Pageant.
type copyDataStruct struct {
	dwData uintptr
	cbData uint32
	lpData uintptr
}

var (
	user32DLL        = windows.NewLazySystemDLL("user32.dll")
	procFindWindowW  = user32DLL.NewProc("FindWindowW")
	procSendMessageW = user32DLL.NewProc("SendMessageW")
	pageantQueryMu   sync.Mutex
)

// findPageantWindow returns the Pageant main window handle, or zero when Pageant is not running.
func findPageantWindow() uintptr {
	class, _ := windows.UTF16PtrFromString("Pageant")
	name, _ := windows.UTF16PtrFromString("Pageant")
	handle, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(name)))
	return handle
}

// dialPageant connects to Pageant through its clipboard-style inter-process messaging.
func dialPageant() (io.ReadWriteCloser, error) {
	if findPageantWindow() == 0 {
		return nil, errors.New("Pageant is not running")
	}
	return NewPageantConn(queryPageant), nil
}

// queryPageant sends one framed agent request to Pageant and returns the raw reply.
func queryPageant(request []byte) ([]byte, error) {
	if len(request) < 4 || len(request) > pageantMaxMessageLen {
		return nil, fmt.Errorf("agent request is %d bytes, want 4..%d", len(request), pageantMaxMessageLen)
	}
	hwnd := findPageantWindow()
	if hwnd == 0 {
		return nil, errors.New("Pageant is not running")
	}

	pageantQueryMu.Lock()
	defer pageantQueryMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	mapName := fmt.Sprintf("PageantRequest%08x", windows.GetCurrentThreadId())
	mapNameUTF16, err := windows.UTF16PtrFromString(mapName)
	if err != nil {
		return nil, fmt.Errorf("encode Pageant mapping name: %w", err)
	}
	fileMap, err := windows.CreateFileMapping(windows.InvalidHandle, nil, windows.PAGE_READWRITE, 0, pageantMaxMessageLen, mapNameUTF16)
	if err != nil {
		return nil, fmt.Errorf("create Pageant request mapping: %w", err)
	}
	defer windows.CloseHandle(fileMap)

	view, err := windows.MapViewOfFile(fileMap, windows.FILE_MAP_WRITE|windows.FILE_MAP_READ, 0, 0, pageantMaxMessageLen)
	if err != nil {
		return nil, fmt.Errorf("map Pageant request memory: %w", err)
	}
	defer windows.UnmapViewOfFile(view)

	viewPtr := *(*unsafe.Pointer)(unsafe.Pointer(&view))
	buffer := unsafe.Slice((*byte)(viewPtr), pageantMaxMessageLen)
	copy(buffer, request)

	nameBytes := []byte(mapName + "\x00")
	cds := copyDataStruct{
		dwData: pageantCopyDataID,
		cbData: uint32(len(nameBytes)),
		lpData: uintptr(unsafe.Pointer(&nameBytes[0])),
	}

	ret, _, lastErr := procSendMessageW.Call(hwnd, wmCopyData, 0, uintptr(unsafe.Pointer(&cds)))
	// Keep the mapping name and the COPYDATASTRUCT alive until the call returned:
	// Pageant reads lpData synchronously inside SendMessageW, so the GC must not
	// collect either while the window procedure is running.
	runtime.KeepAlive(nameBytes)
	runtime.KeepAlive(&cds)
	if ret == 0 {
		if lastErr != nil {
			return nil, fmt.Errorf("send agent request to Pageant: %w", lastErr)
		}
		return nil, errors.New("Pageant rejected the agent request")
	}

	replyLen := binary.BigEndian.Uint32(buffer[:4])
	if 4+replyLen > pageantMaxMessageLen {
		return nil, fmt.Errorf("Pageant reply is too large: %d bytes", 4+replyLen)
	}
	reply := make([]byte, 4+replyLen)
	copy(reply, buffer[:4+replyLen])
	return reply, nil
}
