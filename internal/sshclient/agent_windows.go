//go:build windows

package sshclient

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// opensshAgentPipe is the named pipe used by the Windows OpenSSH agent.
const opensshAgentPipe = `\\.\pipe\openssh-ssh-agent`

var (
	kernel32DLL        = windows.NewLazySystemDLL("kernel32.dll")
	procWaitNamedPipeW = kernel32DLL.NewProc("WaitNamedPipeW")
)

// winPipeConn is a synchronous pipe connection backed by a Windows handle.
type winPipeConn struct {
	handle windows.Handle
	mu     sync.Mutex
}

// waitNamedPipe blocks until the pipe is free or the timeout expires.
func waitNamedPipe(path *uint16, timeoutMs uint32) error {
	ret, _, lastErr := procWaitNamedPipeW.Call(uintptr(unsafe.Pointer(path)), uintptr(timeoutMs))
	if ret == 0 && lastErr != nil {
		return lastErr
	}
	if ret == 0 {
		return windows.ERROR_SEM_TIMEOUT
	}
	return nil
}

// dialOpenSSHAgent connects to the OpenSSH agent pipe, waiting for a busy pipe.
func dialOpenSSHAgent() (io.ReadWriteCloser, error) {
	path, err := windows.UTF16PtrFromString(opensshAgentPipe)
	if err != nil {
		return nil, fmt.Errorf("encode OpenSSH agent pipe path: %w", err)
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		handle, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
		if err == nil {
			return &winPipeConn{handle: handle}, nil
		}
		lastErr = err
		if !errors.Is(err, windows.ERROR_PIPE_BUSY) {
			return nil, fmt.Errorf("open OpenSSH agent pipe: %w", err)
		}
		if waitErr := waitNamedPipe(path, 2000); waitErr != nil {
			return nil, fmt.Errorf("wait for OpenSSH agent pipe: %w", waitErr)
		}
	}
	return nil, fmt.Errorf("open OpenSSH agent pipe: %w", lastErr)
}

// Read reads from the pipe.
func (c *winPipeConn) Read(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handle == 0 {
		return 0, windows.ERROR_INVALID_HANDLE
	}
	var done uint32
	if err := windows.ReadFile(c.handle, p, &done, nil); err != nil {
		return 0, err
	}
	if done == 0 {
		return 0, io.EOF
	}
	return int(done), nil
}

// Write writes all bytes of p to the pipe.
func (c *winPipeConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handle == 0 {
		return 0, windows.ERROR_INVALID_HANDLE
	}
	total := 0
	for total < len(p) {
		var done uint32
		if err := windows.WriteFile(c.handle, p[total:], &done, nil); err != nil {
			return total, err
		}
		if done == 0 {
			return total, io.ErrShortWrite
		}
		total += int(done)
	}
	return total, nil
}

// Close releases the pipe handle exactly once.
func (c *winPipeConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handle == 0 {
		return nil
	}
	err := windows.CloseHandle(c.handle)
	c.handle = 0
	return err
}

// defaultAgentCandidates lists the Windows agent endpoints in priority order.
func defaultAgentCandidates() []agentCandidate {
	return []agentCandidate{
		{source: "openssh", dial: dialOpenSSHAgent},
		{source: "pageant", dial: dialPageant},
	}
}
