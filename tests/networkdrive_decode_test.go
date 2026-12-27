package tests

import (
	"errors"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"SambaClient/internal/networkdrive"
)

func TestDecodeCommandOutputDecodesCP850(t *testing.T) {
	raw := []byte("Entweder sind Dateien ge\x94ffnet, oder die Suche in den Verzeichnissen auf J: ist noch nicht abgeschlossen. Soll die Verbindung getrennt werden? (J/N) [N]: Es wurde keine g\x81ltige Antwort gegeben.")
	got := networkdrive.DecodeCommandOutputWithCodePage(raw, 850)
	if !strings.Contains(got, "geöffnet") {
		t.Errorf("got %q, want it to contain %q", got, "geöffnet")
	}
	if !strings.Contains(got, "gültige") {
		t.Errorf("got %q, want it to contain %q", got, "gültige")
	}
	if strings.ContainsRune(got, '\ufffd') {
		t.Errorf("got %q, contains replacement character", got)
	}
}

func TestDecodeCommandOutputWithCodePages(t *testing.T) {
	tests := []struct {
		name     string
		codePage uint32
		input    []byte
		want     string
	}{
		{name: "CP850", codePage: 850, input: []byte("Gr\x94\xe1e"), want: "Größe"},
		{name: "Windows-1252", codePage: 1252, input: []byte("Gr\xf6\xdfe"), want: "Größe"},
		{name: "CP437", codePage: 437, input: []byte("Gr\x94\xe1e"), want: "Größe"},
		{name: "UTF-8 passthrough", codePage: 850, input: []byte("Größe"), want: "Größe"},
		{name: "Empty", codePage: 850, input: []byte("   \r\n "), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := networkdrive.DecodeCommandOutputWithCodePage(tt.input, tt.codePage)
			if got != tt.want {
				t.Errorf("DecodeCommandOutputWithCodePage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildNetUseDetachArgs(t *testing.T) {
	if got := networkdrive.BuildNetUseDetachArgs("H:", false); !reflect.DeepEqual(got, []string{"use", "H:", "/delete"}) {
		t.Errorf("force=false args = %v, want [use H: /delete]", got)
	}
	if got := networkdrive.BuildNetUseDetachArgs("H:", true); !reflect.DeepEqual(got, []string{"use", "H:", "/delete", "/y"}) {
		t.Errorf("force=true args = %v, want [use H: /delete /y]", got)
	}
}

func TestIsDetachInUse(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		output string
		want   bool
	}{
		{
			name:   "German open files prompt with generic error",
			err:    errors.New("exit status 2"),
			output: "Entweder sind Dateien geöffnet, oder die Suche in den Verzeichnissen auf J: ist noch nicht abgeschlossen. Soll die Verbindung getrennt werden? (J/N) [N]:",
			want:   true,
		},
		{
			name:   "English open files prompt with generic error",
			err:    errors.New("exit status 2"),
			output: "There are open files and/or incomplete directory searches pending on the connection to J:. Is it OK to continue disconnecting and force them closed? (Y/N) [N]:",
			want:   true,
		},
		{
			name:   "Exit code 32",
			err:    &exec.ExitError{},
			output: "",
			want:   false,
		},
		{
			name:   "Not connected error 2250",
			err:    errors.New("exit status 2"),
			output: "Die Netzwerkverbindung konnte nicht gefunden werden. Sie erhalten weitere Hilfe, wenn Sie NET HELPMSG 2250 eingeben.",
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := networkdrive.IsDetachInUse(tt.err, tt.output); got != tt.want {
				t.Errorf("IsDetachInUse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConnectFlags(t *testing.T) {
	if got := networkdrive.ConnectFlags(false); got != 0 {
		t.Errorf("ConnectFlags(false) = %d, want 0", got)
	}
	if got := networkdrive.ConnectFlags(true); got != 0x00000001 {
		t.Errorf("ConnectFlags(true) = %d, want 1", got)
	}
}

func TestDescribeNetConnectCode(t *testing.T) {
	if got := networkdrive.DescribeNetConnectCode("Z:", 85); !strings.Contains(got, "bereits belegt") {
		t.Errorf("code 85 = %q, want bereits belegt", got)
	}
	if got := networkdrive.DescribeNetConnectCode("Z:", 1326); !strings.Contains(got, "1326") {
		t.Errorf("code 1326 = %q, want 1326", got)
	}
}

func TestRedact(t *testing.T) {
	if got := networkdrive.Redact("auth failed for secret123", "secret123"); strings.Contains(got, "secret123") || !strings.Contains(got, "***") {
		t.Errorf("Redact() = %q, want password replaced", got)
	}
}
