package mcpserver

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Tier classifies the risk level of an MCP tool.
type Tier int

const (
	// TierReadOnly is always permitted, even without --allow-write.
	TierReadOnly Tier = 0
	// TierWrite requires --allow-write.
	TierWrite Tier = 1
	// TierCritical requires --allow-write AND explicit confirmation.
	TierCritical Tier = 2

	secretEnvPrefix = "SAMBACONTROL_"
	confirmTokenTTL = 5 * time.Minute
)

var secretEnvPattern = regexp.MustCompile(`^SAMBACONTROL_[A-Z0-9_]+$`)

// ValidateSecretEnvName enforces the strict SAMBACONTROL_* allowlist so
// arbitrary host environment variables (PATH, HOME, etc.) can never be read.
func ValidateSecretEnvName(name string) error {
	cleaned := strings.TrimSpace(name)
	if !secretEnvPattern.MatchString(cleaned) {
		return fmt.Errorf("environment variable %q is not allowed; name must match ^SAMBACONTROL_[A-Z0-9_]+$", name)
	}
	return nil
}

// ReadSecretEnv validates envName against the strict allowlist and reads it via lookup.
func ReadSecretEnv(envName string, lookup func(string) (string, bool)) (string, error) {
	if err := ValidateSecretEnvName(envName); err != nil {
		return "", err
	}
	cleaned := strings.TrimSpace(envName)
	val, ok := lookup(cleaned)
	if !ok || val == "" {
		return "", fmt.Errorf("environment variable %s is not set or empty", cleaned)
	}
	return val, nil
}

// GenerateOneTimePassword creates a cryptographically random password using crypto/rand.
func GenerateOneTimePassword(length int) (string, error) {
	if length < 16 {
		length = 24
	}
	const (
		upper   = "ABCDEFGHJKLMNPQRSTUVWXYZ"
		lower   = "abcdefghijkmnopqrstuvwxyz"
		digits  = "23456789"
		special = "!@#%^&*-_=+"
		all     = upper + lower + digits + special
	)
	chars := make([]byte, length)
	required := []string{upper, lower, digits, special}
	for i, set := range required {
		ch, err := randomCharFrom(set)
		if err != nil {
			return "", err
		}
		chars[i] = ch
	}
	for i := len(required); i < length; i++ {
		ch, err := randomCharFrom(all)
		if err != nil {
			return "", err
		}
		chars[i] = ch
	}
	// Fisher-Yates shuffle using crypto/rand.
	for i := len(chars) - 1; i > 0; i-- {
		jBig, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return "", err
		}
		j := int(jBig.Int64())
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars), nil
}

func randomCharFrom(charset string) (byte, error) {
	idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
	if err != nil {
		return 0, err
	}
	return charset[idx.Int64()], nil
}

// CanonicalArgsHash computes a deterministic SHA-256 hash of tool arguments,
// ignoring the transient `confirmToken` field.
func CanonicalArgsHash(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		sum := sha256.Sum256([]byte("{}"))
		return hex.EncodeToString(sum[:])
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		sum := sha256.Sum256([]byte(trimmed))
		return hex.EncodeToString(sum[:])
	}
	delete(obj, "confirmToken")
	normalized, err := json.Marshal(obj)
	if err != nil {
		sum := sha256.Sum256([]byte(trimmed))
		return hex.EncodeToString(sum[:])
	}
	sum := sha256.Sum256(normalized)
	return hex.EncodeToString(sum[:])
}

type pendingConfirmation struct {
	token     string
	tool      string
	argsHash  string
	expiresAt time.Time
}

// ConfirmationStore issues and verifies single-use, tool-and-args-bound tokens
// for `--confirm=chat` 2-step execution.
type ConfirmationStore struct {
	mu      sync.Mutex
	pending map[string]pendingConfirmation
	nowFn   func() time.Time
}

// NewConfirmationStore creates an empty ConfirmationStore.
func NewConfirmationStore() *ConfirmationStore {
	return &ConfirmationStore{
		pending: make(map[string]pendingConfirmation),
		nowFn:   time.Now,
	}
}

// Issue creates a single-use confirmation token bound to tool and argsHash.
func (c *ConfirmationStore) Issue(tool, argsHash string) (string, time.Time, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", time.Time{}, err
	}
	token := "sc-confirm-" + hex.EncodeToString(raw[:])
	now := c.nowFn()
	expiresAt := now.Add(confirmTokenTTL)

	c.mu.Lock()
	defer c.mu.Unlock()
	for k, item := range c.pending {
		if now.After(item.expiresAt) {
			delete(c.pending, k)
		}
	}
	c.pending[token] = pendingConfirmation{
		token:     token,
		tool:      tool,
		argsHash:  argsHash,
		expiresAt: expiresAt,
	}
	return token, expiresAt, nil
}

// Consume validates and invalidates a confirmation token for tool and argsHash.
func (c *ConfirmationStore) Consume(token, tool, argsHash string) error {
	cleaned := strings.TrimSpace(token)
	if cleaned == "" {
		return fmt.Errorf("confirmation token is required")
	}
	now := c.nowFn()

	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.pending[cleaned]
	if !ok {
		return fmt.Errorf("confirmation token is invalid or already used")
	}
	if subtle.ConstantTimeCompare([]byte(item.token), []byte(cleaned)) != 1 {
		return fmt.Errorf("confirmation token mismatch")
	}
	delete(c.pending, cleaned)
	if now.After(item.expiresAt) {
		return fmt.Errorf("confirmation token expired; request a new preview")
	}
	if item.tool != tool || item.argsHash != argsHash {
		return fmt.Errorf("confirmation token does not match tool or arguments; request a new preview")
	}
	return nil
}
