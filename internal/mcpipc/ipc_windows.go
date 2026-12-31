//go:build windows

package mcpipc

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	pipeRejectRemoteClients = 0x00000008
	maxEventBytes           = 4096
)

var (
	kernel32IPC        = syscall.NewLazyDLL("kernel32.dll")
	procWaitNamedPipeW = kernel32IPC.NewProc("WaitNamedPipeW")
)

type windowsNotifier struct {
	pipePath string
}

func pipeName(dataDir string) string {
	return `\\.\pipe\SambaControl-MCP-` + EndpointID(dataDir)
}

func newPlatformNotifier(dataDir string) Notifier {
	if strings.TrimSpace(dataDir) == "" {
		return noopNotifier{}
	}
	return &windowsNotifier{pipePath: pipeName(dataDir)}
}

type noopNotifier struct{}

func (noopNotifier) Notify(Event) error { return nil }

func (n *windowsNotifier) Notify(event Event) error {
	_, err := n.NotifyDelivered(event)
	return err
}

func (n *windowsNotifier) NotifyDelivered(event Event) (bool, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return false, err
	}
	if len(payload) > maxEventBytes {
		return false, errors.New("mcpipc: event payload too large")
	}
	namePtr, err := windows.UTF16PtrFromString(n.pipePath)
	if err != nil {
		return false, err
	}
	_, _, _ = procWaitNamedPipeW.Call(uintptr(unsafe.Pointer(namePtr)), 200)
	handle, err := windows.CreateFile(
		namePtr,
		windows.GENERIC_WRITE,
		0,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
	if err != nil {
		return false, nil
	}
	defer windows.CloseHandle(handle)

	var written uint32
	if err := windows.WriteFile(handle, payload, &written, nil); err != nil {
		return false, err
	}
	return true, nil
}

type windowsListener struct {
	pipePath  string
	onEvent   func(Event)
	stopEvent windows.Handle
	closed    atomic.Bool
	done      chan struct{}
	closeMu   sync.Mutex
}

func startPlatformListener(dataDir string, onEvent func(Event)) (Listener, error) {
	if strings.TrimSpace(dataDir) == "" || onEvent == nil {
		return noopListener{}, nil
	}
	stopEv, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return nil, err
	}
	l := &windowsListener{
		pipePath:  pipeName(dataDir),
		onEvent:   onEvent,
		stopEvent: stopEv,
		done:      make(chan struct{}),
	}
	go l.serve()
	return l, nil
}

type noopListener struct{}

func (noopListener) Close() error { return nil }

func (l *windowsListener) serve() {
	defer close(l.done)
	namePtr, err := windows.UTF16PtrFromString(l.pipePath)
	if err != nil {
		return
	}
	ioEvent, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return
	}
	defer windows.CloseHandle(ioEvent)

	openMode := uint32(windows.PIPE_ACCESS_INBOUND | windows.FILE_FLAG_OVERLAPPED)
	pipeMode := uint32(windows.PIPE_TYPE_MESSAGE | windows.PIPE_READMODE_MESSAGE | windows.PIPE_WAIT | pipeRejectRemoteClients)
	handles := []windows.Handle{l.stopEvent, ioEvent}

	for !l.closed.Load() {
		handle, err := windows.CreateNamedPipe(namePtr, openMode, pipeMode, 4, maxEventBytes, maxEventBytes, 0, nil)
		if err != nil {
			return
		}
		connected := l.waitConnect(handle, ioEvent, handles)
		if !connected {
			_ = windows.CloseHandle(handle)
			if l.closed.Load() {
				return
			}
			continue
		}
		l.readAndDispatch(handle, ioEvent, handles)
		_ = windows.DisconnectNamedPipe(handle)
		_ = windows.CloseHandle(handle)
	}
}

func (l *windowsListener) waitConnect(handle, ioEvent windows.Handle, handles []windows.Handle) bool {
	_ = windows.ResetEvent(ioEvent)
	ov := windows.Overlapped{HEvent: ioEvent}
	err := windows.ConnectNamedPipe(handle, &ov)
	if errors.Is(err, windows.ERROR_IO_PENDING) {
		waitRes, waitErr := windows.WaitForMultipleObjects(handles, false, windows.INFINITE)
		if waitErr != nil || waitRes == windows.WAIT_OBJECT_0 {
			_ = windows.CancelIoEx(handle, &ov)
			return false
		}
		var dummy uint32
		err = windows.GetOverlappedResult(handle, &ov, &dummy, false)
	}
	return err == nil || errors.Is(err, windows.ERROR_PIPE_CONNECTED)
}

func (l *windowsListener) readAndDispatch(handle, ioEvent windows.Handle, handles []windows.Handle) {
	buf := make([]byte, maxEventBytes)
	var read uint32
	_ = windows.ResetEvent(ioEvent)
	ov := windows.Overlapped{HEvent: ioEvent}
	readErr := windows.ReadFile(handle, buf, &read, &ov)
	if errors.Is(readErr, windows.ERROR_IO_PENDING) {
		waitRes, waitErr := windows.WaitForMultipleObjects(handles, false, 500)
		if waitErr == nil && waitRes == windows.WAIT_OBJECT_0+1 {
			readErr = windows.GetOverlappedResult(handle, &ov, &read, false)
		} else {
			_ = windows.CancelIoEx(handle, &ov)
			return
		}
	}
	if (readErr == nil || errors.Is(readErr, windows.ERROR_MORE_DATA)) && read > 0 {
		var ev Event
		if json.Unmarshal(buf[:read], &ev) == nil && strings.TrimSpace(ev.Scope) != "" {
			go l.onEvent(ev)
		}
	}
}

func (l *windowsListener) Close() error {
	l.closeMu.Lock()
	defer l.closeMu.Unlock()
	if l.closed.Swap(true) {
		return nil
	}
	_ = windows.SetEvent(l.stopEvent)
	<-l.done
	_ = windows.CloseHandle(l.stopEvent)
	return nil
}
