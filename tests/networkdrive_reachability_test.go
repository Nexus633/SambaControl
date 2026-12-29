package tests

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"SambaClient/internal/networkdrive"
)

type fakeNetConn struct {
	net.Conn
	closed bool
}

func (c *fakeNetConn) Close() error {
	c.closed = true
	return nil
}

func TestExtractUNCHost(t *testing.T) {
	cases := []struct {
		unc  string
		want string
	}{
		{`\\192.168.178.115\Test`, "192.168.178.115"},
		{`\\fileserver.local\media`, "fileserver.local"},
		{`\\::1\share`, "::1"},
		{`invalid`, ""},
		{`\\onlyhost`, ""},
		{`\\\share`, ""},
	}
	for _, tc := range cases {
		if got := networkdrive.ExtractUNCHost(tc.unc); got != tc.want {
			t.Errorf("ExtractUNCHost(%q) = %q, want %q", tc.unc, got, tc.want)
		}
	}
}

func TestCheckSMBPortReachable(t *testing.T) {
	conn := &fakeNetConn{}
	var dialedNet, dialedAddr string
	var dialedTimeout time.Duration
	err := networkdrive.CheckSMBPortReachable(`\\192.168.178.115\Test`, 4*time.Second, func(network, address string, timeout time.Duration) (net.Conn, error) {
		dialedNet = network
		dialedAddr = address
		dialedTimeout = timeout
		return conn, nil
	})
	if err != nil {
		t.Fatalf("CheckSMBPortReachable() error = %v", err)
	}
	if !conn.closed {
		t.Fatal("expected probe connection to be closed")
	}
	if dialedNet != "tcp" || dialedAddr != "192.168.178.115:445" || dialedTimeout != 4*time.Second {
		t.Fatalf("dialed = (%q, %q, %v)", dialedNet, dialedAddr, dialedTimeout)
	}

	// IPv6 host uses bracketed host:port.
	_ = networkdrive.CheckSMBPortReachable(`\\::1\Test`, 0, func(_, address string, timeout time.Duration) (net.Conn, error) {
		dialedAddr = address
		dialedTimeout = timeout
		return &fakeNetConn{}, nil
	})
	if dialedAddr != "[::1]:445" || dialedTimeout != networkdrive.DefaultSMBDialTimeout {
		t.Fatalf("IPv6/default dial = (%q, %v)", dialedAddr, dialedTimeout)
	}

	// Unreachable port 445 returns stable code and error 53.
	err = networkdrive.CheckSMBPortReachable(`\\192.168.178.115\Test`, 4*time.Second, func(_, _ string, _ time.Duration) (net.Conn, error) {
		return nil, errors.New("i/o timeout")
	})
	var cmdErr *networkdrive.CommandError
	if !errors.As(err, &cmdErr) {
		t.Fatalf("expected CommandError, got %T: %v", err, err)
	}
	if cmdErr.Message != "network-drive-port-unreachable: 192.168.178.115" || cmdErr.Code != 53 {
		t.Fatalf("CommandError = %+v", cmdErr)
	}
	if !strings.Contains(cmdErr.Detail, "i/o timeout") {
		t.Fatalf("CommandError.Detail = %q", cmdErr.Detail)
	}
}
