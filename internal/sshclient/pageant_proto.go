package sshclient

import (
	"encoding/binary"
	"fmt"
	"io"
	"sync"
)

// pageantMaxMessageLen is the largest agent message Pageant accepts.
const pageantMaxMessageLen = 8192

// NewPageantConn adapts a Pageant request/response callback to the agent wire
// protocol. It exists so the framing can be tested with a pure-Go query instead of
// a running Pageant instance.
func NewPageantConn(query func(request []byte) ([]byte, error)) io.ReadWriteCloser {
	conn := &pageantConn{query: query}
	conn.ready.L = &conn.mu
	return conn
}

type pageantConn struct {
	query func(request []byte) ([]byte, error)

	mu       sync.Mutex
	writeBuf []byte
	readBuf  []byte
	ready    sync.Cond
	closed   bool
}

// Write buffers partial requests, sends complete frames and queues the replies.
func (c *pageantConn) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return 0, io.ErrClosedPipe
	}
	c.writeBuf = append(c.writeBuf, p...)
	for {
		if len(c.writeBuf) < 4 {
			return len(p), nil
		}
		frameLen := binary.BigEndian.Uint32(c.writeBuf[:4])
		if frameLen == 0 || 4+frameLen > pageantMaxMessageLen {
			c.writeBuf = nil
			return 0, fmt.Errorf("agent message of %d bytes exceeds the limit of %d", frameLen, pageantMaxMessageLen)
		}
		if uint32(len(c.writeBuf)) < 4+frameLen {
			return len(p), nil
		}
		frame := append([]byte(nil), c.writeBuf[:4+frameLen]...)
		c.writeBuf = append(c.writeBuf[:0], c.writeBuf[4+frameLen:]...)
		reply, err := c.query(frame)
		if err != nil {
			return 0, fmt.Errorf("agent query failed: %w", err)
		}
		if err := validatePageantReply(reply); err != nil {
			return 0, err
		}
		c.readBuf = append(c.readBuf, reply...)
		c.ready.Signal()
	}
}

// Read returns queued reply bytes, blocking until the agent answers.
func (c *pageantConn) Read(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return 0, io.ErrClosedPipe
	}
	for len(c.readBuf) == 0 && !c.closed {
		c.ready.Wait()
	}
	if c.closed {
		return 0, io.ErrClosedPipe
	}
	n := copy(p, c.readBuf)
	c.readBuf = c.readBuf[n:]
	if len(c.readBuf) == 0 {
		c.readBuf = nil
	}
	return n, nil
}

// Close marks the pipe closed and drops buffered data.
func (c *pageantConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	c.writeBuf = nil
	c.readBuf = nil
	c.ready.Broadcast()
	return nil
}

// validatePageantReply checks the length prefix of a complete agent reply.
func validatePageantReply(reply []byte) error {
	if len(reply) < 4 {
		return fmt.Errorf("agent reply is too short: %d bytes", len(reply))
	}
	replyLen := binary.BigEndian.Uint32(reply[:4])
	if 4+replyLen > pageantMaxMessageLen {
		return fmt.Errorf("agent reply of %d bytes exceeds the limit of %d", 4+replyLen, pageantMaxMessageLen)
	}
	if 4+replyLen != uint32(len(reply)) {
		return fmt.Errorf("agent reply length mismatch: header announces %d, got %d", replyLen, len(reply))
	}
	return nil
}
