package serverprofile

import (
	"fmt"
	"strings"
)

// Profile contains the non-secret connection details for a Samba host.
// Passwords and private keys are never stored; only a private key path may be
// kept so quick connect can use a key that already exists on the client.
type Profile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	UseSSHAgent bool   `json:"useSshAgent,omitempty"`
	KeyPath     string `json:"keyPath,omitempty"`
}

// Validate checks the fields required to establish an SSH connection.
func (p Profile) Validate() error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("server name is required")
	}
	if strings.TrimSpace(p.Host) == "" {
		return fmt.Errorf("server host is required")
	}
	if strings.ContainsAny(p.Host, " \t\r\n/\\;|&$`<>") {
		return fmt.Errorf("server host must not contain whitespace, path separators, or shell metacharacters")
	}
	if p.Port < 1 || p.Port > 65535 {
		return fmt.Errorf("SSH port must be between 1 and 65535")
	}
	if strings.TrimSpace(p.Username) == "" {
		return fmt.Errorf("SSH username is required")
	}
	if strings.ContainsAny(p.Username, " \t\r\n") {
		return fmt.Errorf("SSH username must not contain whitespace")
	}
	return nil
}
