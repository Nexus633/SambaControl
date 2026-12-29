package networkdrive

import (
	"fmt"
	"net"
	"strings"
	"time"
)

const (
	// DefaultSMBPort is the TCP port used for SMB over TCP.
	DefaultSMBPort = "445"
	// DefaultSMBDialTimeout limits how long Windows waits before aborting a
	// blocked or unreachable SMB server instead of hanging inside WNetAddConnection2W.
	DefaultSMBDialTimeout = 4 * time.Second
)

// DialFunc abstracts net.DialTimeout for deterministic reachability tests.
type DialFunc func(network, address string, timeout time.Duration) (net.Conn, error)

// ExtractUNCHost returns the server host portion of a UNC path (`\\host\share`).
func ExtractUNCHost(unc string) string {
	trimmed := strings.TrimSpace(unc)
	if !strings.HasPrefix(trimmed, `\\`) {
		return ""
	}
	rest := strings.TrimPrefix(trimmed, `\\`)
	host, _, ok := strings.Cut(rest, `\`)
	if !ok {
		return ""
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	return host
}

// CheckSMBPortReachable performs a short TCP handshake to port 445 so blocked
// firewalls or offline hosts fail fast with a clear error instead of blocking
// WNetAddConnection2W for 45+ seconds.
func CheckSMBPortReachable(unc string, timeout time.Duration, dial DialFunc) error {
	host := ExtractUNCHost(unc)
	if host == "" {
		return fmt.Errorf("Ungültiger Freigabepfad")
	}
	if timeout <= 0 {
		timeout = DefaultSMBDialTimeout
	}
	if dial == nil {
		dial = net.DialTimeout
	}
	addr := net.JoinHostPort(host, DefaultSMBPort)
	conn, err := dial("tcp", addr, timeout)
	if err != nil {
		return &CommandError{
			Message: fmt.Sprintf("network-drive-port-unreachable: %s", host),
			Detail:  fmt.Sprintf("TCP %s unreachable within %s: %s", addr, timeout, err.Error()),
			Code:    53,
		}
	}
	_ = conn.Close()
	return nil
}
