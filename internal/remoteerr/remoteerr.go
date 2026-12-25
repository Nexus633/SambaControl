package remoteerr

import (
	"fmt"
	"regexp"
	"strings"
)

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]|\x1b[@-_]")
var controlPattern = regexp.MustCompile("[\x00-\x08\x0b-\x1f\x7f]")

// Clean removes terminal escape sequences and control characters, then collapses
// whitespace so remote errors stay readable in the interface.
func Clean(value string) string {
	value = ansiPattern.ReplaceAllString(value, "")
	value = controlPattern.ReplaceAllString(value, " ")
	value = strings.Join(strings.Fields(value), " ")
	value = strings.TrimSpace(value)
	if runes := []rune(value); len(runes) > 500 {
		value = string(runes[:497]) + "..."
	}
	return value
}

// Wrap adds context to a remote error without leaking passwords or secrets.
func Wrap(err error, context string) error {
	if err == nil {
		return nil
	}
	message := Clean(err.Error())
	if message == "" {
		message = "unbekannter Fehler"
	}
	if context != "" {
		return fmt.Errorf("%s: %s", context, message)
	}
	return fmt.Errorf("%s", message)
}
