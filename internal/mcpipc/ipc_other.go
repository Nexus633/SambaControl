//go:build !windows

package mcpipc

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const maxEventBytes = 4096

type unixNotifier struct {
	sockPath string
}

func socketPath(dataDir string) string {
	return filepath.Join(strings.TrimSpace(dataDir), "mcp-refresh.sock")
}

func newPlatformNotifier(dataDir string) Notifier {
	if strings.TrimSpace(dataDir) == "" {
		return noopNotifier{}
	}
	return &unixNotifier{sockPath: socketPath(dataDir)}
}

type noopNotifier struct{}

func (noopNotifier) Notify(Event) error { return nil }

func (n *unixNotifier) Notify(event Event) error {
	_, err := n.NotifyDelivered(event)
	return err
}

func (n *unixNotifier) NotifyDelivered(event Event) (bool, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return false, err
	}
	conn, err := net.DialTimeout("unix", n.sockPath, 200*time.Millisecond)
	if err != nil {
		return false, nil
	}
	defer conn.Close()
	_ = conn.SetWriteDeadline(time.Now().Add(200 * time.Millisecond))
	if _, err := conn.Write(payload); err != nil {
		return false, err
	}
	return true, nil
}

type unixListener struct {
	sockPath string
	ln       net.Listener
	onEvent  func(Event)
	closed   atomic.Bool
	done     chan struct{}
	closeMu  sync.Mutex
}

func startPlatformListener(dataDir string, onEvent func(Event)) (Listener, error) {
	if strings.TrimSpace(dataDir) == "" || onEvent == nil {
		return noopListener{}, nil
	}
	sockPath := socketPath(dataDir)
	_ = os.Remove(sockPath)
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(sockPath, 0o600)
	l := &unixListener{
		sockPath: sockPath,
		ln:       ln,
		onEvent:  onEvent,
		done:     make(chan struct{}),
	}
	go l.serve()
	return l, nil
}

type noopListener struct{}

func (noopListener) Close() error { return nil }

func (l *unixListener) serve() {
	defer close(l.done)
	for !l.closed.Load() {
		conn, err := l.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			_ = c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
			buf := make([]byte, maxEventBytes)
			n, _ := c.Read(buf)
			if n > 0 {
				var ev Event
				if json.Unmarshal(buf[:n], &ev) == nil && strings.TrimSpace(ev.Scope) != "" {
					l.onEvent(ev)
				}
			}
		}(conn)
	}
}

func (l *unixListener) Close() error {
	l.closeMu.Lock()
	defer l.closeMu.Unlock()
	if l.closed.Swap(true) {
		return nil
	}
	err := l.ln.Close()
	_ = os.Remove(l.sockPath)
	<-l.done
	return err
}
