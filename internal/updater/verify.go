package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ParseChecksumForAsset extracts a 64-char hex SHA-256 hash matching assetName.
func ParseChecksumForAsset(content, assetName string) string {
	target := strings.ToLower(filepath.Base(strings.TrimSpace(assetName)))
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		if len(sum) != 64 {
			continue
		}
		if _, err := hex.DecodeString(sum); err != nil {
			continue
		}
		name := strings.ToLower(filepath.Base(strings.TrimPrefix(fields[len(fields)-1], "*")))
		if name == target {
			return sum
		}
	}
	return ""
}

// ValidateDownloadURL allows only HTTPS URLs on GitHub hosts unless allowLocal is true.
func ValidateDownloadURL(rawURL string, allowLocal bool) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid download URL")
	}
	host := strings.ToLower(parsed.Hostname())
	if allowLocal && (host == "127.0.0.1" || host == "localhost") && (parsed.Scheme == "http" || parsed.Scheme == "https") {
		return nil
	}
	if parsed.Scheme != "https" {
		return fmt.Errorf("update download must use HTTPS")
	}
	if host == "github.com" || strings.HasSuffix(host, ".github.com") ||
		host == "githubusercontent.com" || strings.HasSuffix(host, ".githubusercontent.com") {
		return nil
	}
	return fmt.Errorf("untrusted update download host: %s", host)
}

// NormalizeVersion strips a leading 'v' or 'V' and whitespace.
func NormalizeVersion(v string) string {
	return strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(v), "v"), "V")
}

// IsNewerVersion returns true if latest is strictly newer than current.
func IsNewerVersion(current, latest string) bool {
	return CompareVersions(latest, current) > 0
}

// CompareVersions compares two SemVer strings, returning 1, 0, or -1.
func CompareVersions(a, b string) int {
	aCore, aPre := splitVersion(NormalizeVersion(a))
	bCore, bPre := splitVersion(NormalizeVersion(b))
	aParts := parseNumericParts(aCore)
	bParts := parseNumericParts(bCore)
	maxLen := len(aParts)
	if len(bParts) > maxLen {
		maxLen = len(bParts)
	}
	for i := 0; i < maxLen; i++ {
		av, bv := 0, 0
		if i < len(aParts) {
			av = aParts[i]
		}
		if i < len(bParts) {
			bv = bParts[i]
		}
		if av > bv {
			return 1
		}
		if av < bv {
			return -1
		}
	}
	if aPre == bPre {
		return 0
	}
	if aPre == "" {
		return 1
	}
	if bPre == "" {
		return -1
	}
	if aPre > bPre {
		return 1
	}
	return -1
}

func splitVersion(v string) (core, pre string) {
	if plus := strings.IndexByte(v, '+'); plus != -1 {
		v = v[:plus]
	}
	if dash := strings.IndexByte(v, '-'); dash != -1 {
		return v[:dash], v[dash+1:]
	}
	return v, ""
}

func parseNumericParts(core string) []int {
	if core == "" {
		return nil
	}
	raw := strings.Split(core, ".")
	out := make([]int, len(raw))
	for i, part := range raw {
		n, err := strconv.Atoi(part)
		if err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

func sanitizeInstallerName(name string) (string, error) {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "" || base == "." || base == ".." || !strings.HasSuffix(strings.ToLower(base), ".exe") {
		return "", fmt.Errorf("invalid installer file name")
	}
	return base, nil
}

func isPathWithinDir(dir, target string) bool {
	if dir == "" || target == "" {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(target))
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func writeVerifiedInstaller(target string, reader io.Reader, expectedSHA256 string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".installer-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, hasher), reader)
	if err != nil {
		cleanup()
		return err
	}
	if written > maxInstallerBytes {
		cleanup()
		return fmt.Errorf("installer exceeds maximum allowed size")
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if !hasPEHeader(tmpPath) {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("downloaded file is not a valid Windows executable")
	}
	actual := hex.EncodeToString(hasher.Sum(nil))
	if expectedSHA256 != "" && !strings.EqualFold(actual, expectedSHA256) {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("installer checksum mismatch")
	}
	if err := os.Rename(tmpPath, target); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func isValidDownloadedInstaller(path, expectedSHA256 string) bool {
	if !hasPEHeader(path) {
		return false
	}
	if expectedSHA256 == "" {
		return true
	}
	actual, err := fileSHA256(path)
	return err == nil && strings.EqualFold(actual, expectedSHA256)
}

func hasPEHeader(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	var magic [2]byte
	if _, err := io.ReadFull(file, magic[:]); err != nil {
		return false
	}
	return magic[0] == 'M' && magic[1] == 'Z'
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}
