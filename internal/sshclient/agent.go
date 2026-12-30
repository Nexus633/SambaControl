package sshclient

import (
	"errors"
	"io"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// AgentKey describes one public key held by an SSH agent. Only public material and
// a fingerprint are exposed; private key material never leaves the agent.
type AgentKey struct {
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"`
	Comment     string `json:"comment,omitempty"`
}

// AgentStatus reports whether a usable SSH agent is reachable and which keys it holds.
type AgentStatus struct {
	Available bool       `json:"available"`
	Source    string     `json:"source,omitempty"`
	KeyCount  int        `json:"keyCount"`
	Keys      []AgentKey `json:"keys"`
}

// agentCandidate is one SSH agent endpoint that can be probed in priority order.
type agentCandidate struct {
	source string
	dial   func() (io.ReadWriteCloser, error)
}

var (
	// ErrAgentUnavailable reports that no configured agent source could be reached.
	ErrAgentUnavailable = errors.New("ssh-agent-unavailable")
	// ErrAgentNoKeys reports that an agent is reachable but holds no keys.
	ErrAgentNoKeys = errors.New("ssh-agent-no-keys")
)

// CheckAgentStatus reports the SSH agent of this machine using the default sources.
func CheckAgentStatus() AgentStatus {
	return (&Connector{}).AgentStatus()
}

// agentConnWithSource carries the source reported by an injected test dialer so the
// status can name the endpoint that actually answered.
type agentConnWithSource struct {
	io.ReadWriteCloser
	source string
}

// agentSourceCandidates returns the ordered agent sources to probe. An injected test
// dialer replaces the platform defaults so tests never touch the host agent.
func (c *Connector) agentSourceCandidates() []agentCandidate {
	if c.agentCandidates != nil {
		return c.agentCandidates
	}
	if c.agentDialer != nil {
		dialer := c.agentDialer
		return []agentCandidate{{
			source: "test",
			dial: func() (io.ReadWriteCloser, error) {
				conn, source, err := dialer()
				if err != nil {
					return nil, err
				}
				if source == "" {
					source = "test"
				}
				return &agentConnWithSource{ReadWriteCloser: conn, source: source}, nil
			},
		}}
	}
	return defaultAgentCandidates()
}

// dialCandidate opens one agent endpoint and reports whether it is reachable.
func (c *Connector) dialCandidate(candidate agentCandidate) (io.ReadWriteCloser, string, bool) {
	conn, err := candidate.dial()
	if err != nil || conn == nil {
		return nil, "", false
	}
	source := candidate.source
	if wrapped, ok := conn.(*agentConnWithSource); ok {
		source = wrapped.source
	}
	return conn, source, true
}

// agentReadWriter hides io.Closer so golang.org/x/crypto/ssh/agent.NewClient
// uses its serialized request/response path instead of spawning a background
// readLoop goroutine that deadlocks synchronous Windows named pipes.
type agentReadWriter struct {
	r io.Reader
	w io.Writer
}

func (rw agentReadWriter) Read(p []byte) (int, error)  { return rw.r.Read(p) }
func (rw agentReadWriter) Write(p []byte) (int, error) { return rw.w.Write(p) }

// listAgentKeys reads the identities of conn and returns the reusable agent client.
func listAgentKeys(conn io.ReadWriteCloser) (agent.ExtendedAgent, []*agent.Key, error) {
	client := agent.NewClient(agentReadWriter{r: conn, w: conn})
	keys, err := client.List()
	if keys == nil {
		keys = make([]*agent.Key, 0)
	}
	if err != nil {
		return nil, nil, err
	}
	return client, keys, nil
}

// selectAgent probes the candidates in priority order. It returns the first agent
// that holds a key, or the last reachable agent (possibly keyless) when none does.
// With closeAfterList the connection is closed as soon as its key list was read, so
// the read-only status probe does not leak descriptors; signing keeps it open.
func (c *Connector) selectAgent(closeAfterList bool) (agent.ExtendedAgent, io.ReadWriteCloser, string, []*agent.Key, bool) {
	var fallbackClient agent.ExtendedAgent
	fallback := io.ReadWriteCloser(nil)
	fallbackSource := ""
	fallbackKeys := make([]*agent.Key, 0)

	for _, candidate := range c.agentSourceCandidates() {
		conn, source, ok := c.dialCandidate(candidate)
		if !ok {
			continue
		}
		client, keys, err := listAgentKeys(conn)
		if err != nil {
			_ = conn.Close()
			continue
		}
		if len(keys) > 0 {
			if closeAfterList {
				_ = conn.Close()
				return nil, nil, source, keys, true
			}
			return client, conn, source, keys, true
		}
		if fallback != nil {
			_ = fallback.Close()
		}
		fallbackClient, fallback, fallbackSource, fallbackKeys = client, conn, source, keys
	}

	if fallback != nil {
		if closeAfterList {
			_ = fallback.Close()
			return nil, nil, fallbackSource, fallbackKeys, true
		}
		return fallbackClient, fallback, fallbackSource, fallbackKeys, true
	}
	return nil, nil, "", nil, false
}

// AgentStatus reports the best reachable agent and its public keys.
func (c *Connector) AgentStatus() AgentStatus {
	_, _, source, keys, found := c.selectAgent(true)
	if !found {
		return AgentStatus{Available: false, KeyCount: 0, Keys: []AgentKey{}}
	}
	entries := make([]AgentKey, 0, len(keys))
	for _, key := range keys {
		entries = append(entries, AgentKey{
			Type:        key.Format,
			Fingerprint: ssh.FingerprintSHA256(key),
			Comment:     key.Comment,
		})
	}
	return AgentStatus{Available: true, Source: source, KeyCount: len(entries), Keys: entries}
}

// openAgentForAuth returns an agent client plus a closer for its connection. The
// caller owns the connection and closes it after the SSH handshake completed.
func (c *Connector) openAgentForAuth() (agent.ExtendedAgent, io.Closer, error) {
	client, conn, _, keys, found := c.selectAgent(false)
	if !found {
		return nil, nil, ErrAgentUnavailable
	}
	if len(keys) == 0 {
		_ = conn.Close()
		return nil, nil, ErrAgentNoKeys
	}
	return client, conn, nil
}
