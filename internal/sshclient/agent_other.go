//go:build !windows

package sshclient

import (
	"io"
	"net"
	"os"
	"time"
)

// defaultAgentCandidates lists the Unix SSH_AUTH_SOCK endpoint when it is set.
func defaultAgentCandidates() []agentCandidate {
	socket := os.Getenv("SSH_AUTH_SOCK")
	if socket == "" {
		return nil
	}
	return []agentCandidate{{
		source: "unix",
		dial: func() (io.ReadWriteCloser, error) {
			conn, err := net.DialTimeout("unix", socket, 2*time.Second)
			if err != nil {
				return nil, err
			}
			return conn, nil
		},
	}}
}
