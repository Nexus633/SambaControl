//go:build !windows

package tray

import (
	"os"
	"strings"
)

// SystemLanguage returns "de" when POSIX locale variables use German, else "en".
func SystemLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(os.Getenv(key))), "de") {
			return "de"
		}
	}
	return "en"
}
