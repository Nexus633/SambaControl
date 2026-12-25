package tests

import (
	"fmt"
	"testing"

	"SambaClient/internal/serverprofile"
)

func TestServerProfileValidateAcceptsCompleteProfile(t *testing.T) {
	profile := serverprofile.Profile{
		Name:     "Production NAS",
		Host:     "nas.example.internal",
		Port:     22,
		Username: "admin",
	}

	if err := profile.Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestServerProfileValidateRejectsMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name    string
		profile serverprofile.Profile
	}{
		{
			name: "name",
			profile: serverprofile.Profile{
				Host: "nas.example.internal", Port: 22, Username: "admin",
			},
		},
		{
			name: "host",
			profile: serverprofile.Profile{
				Name: "NAS", Port: 22, Username: "admin",
			},
		},
		{
			name: "username",
			profile: serverprofile.Profile{
				Name: "NAS", Host: "nas.example.internal", Port: 22,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.profile.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want validation error")
			}
		})
	}
}

func TestServerProfileValidateRejectsInvalidPort(t *testing.T) {
	for _, port := range []int{0, -1, 65536} {
		t.Run(fmt.Sprintf("port_%d", port), func(t *testing.T) {
			profile := serverprofile.Profile{
				Name: "NAS", Host: "nas.example.internal", Port: port, Username: "admin",
			}
			if err := profile.Validate(); err == nil {
				t.Fatalf("Validate() error = nil for port %d, want validation error", port)
			}
		})
	}
}

func TestServerProfileValidateRejectsWhitespaceOnlyValues(t *testing.T) {
	profile := serverprofile.Profile{
		Name: "  ", Host: "nas.example.internal", Port: 22, Username: "admin",
	}
	if err := profile.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want validation error")
	}

	profile.Name = "NAS"
	profile.Host = "nas.example.internal"
	profile.Username = " \t"
	if err := profile.Validate(); err == nil {
		t.Fatal("Validate() error = nil for whitespace-only username, want validation error")
	}
}

func TestServerProfileValidateRejectsHostWithWhitespace(t *testing.T) {
	profile := serverprofile.Profile{
		Name: "NAS", Host: "nas .example.internal", Port: 22, Username: "admin",
	}
	if err := profile.Validate(); err == nil {
		t.Fatal("Validate() error = nil for host containing whitespace, want validation error")
	}
}

func TestServerProfileValidateRejectsHostCommandSeparators(t *testing.T) {
	for _, host := range []string{"nas;touch", "nas|other", "nas&other", "nas$HOME", "nas`id`", "nas<other", "nas>other", "nas/path", `nas\\path`} {
		t.Run(host, func(t *testing.T) {
			profile := serverprofile.Profile{
				Name: "NAS", Host: host, Port: 22, Username: "admin",
			}
			if err := profile.Validate(); err == nil {
				t.Fatalf("Validate() error = nil for host %q, want validation error", host)
			}
		})
	}
}
