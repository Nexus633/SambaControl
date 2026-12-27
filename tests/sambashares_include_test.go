package tests

import (
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestEnsureIncludeContentNormalizesBroadDropInInclude(t *testing.T) {
	content := "[global]\n   workgroup = TEST\ninclude /etc/samba/smb.d/\n[printers]\n   path = /var/spool/samba\n"
	got, needs := sambashares.EnsureIncludeContent(content)
	if !needs {
		t.Fatal("expected the broad include to require a rewrite")
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/managed-includes.conf") {
		t.Errorf("normalized include missing:\n%s", got)
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/00-global.conf") {
		t.Errorf("global include missing:\n%s", got)
	}
	if strings.Contains(got, "\ninclude /etc/samba/smb.d/\n") {
		t.Errorf("broad include was not replaced:\n%s", got)
	}
	if !strings.Contains(got, "[printers]") {
		t.Errorf("existing section was lost:\n%s", got)
	}
}

func TestEnsureIncludeContentKeepsManagedIncludes(t *testing.T) {
	content := "[global]\ninclude = /etc/samba/smb.d/managed-includes.conf\ninclude = /etc/samba/smb.d/00-global.conf\n"
	got, needs := sambashares.EnsureIncludeContent(content)
	if needs {
		t.Fatal("did not expect a rewrite for both managed includes")
	}
	if got != content {
		t.Errorf("content changed unexpectedly:\n%s", got)
	}
}

func TestEnsureIncludeContentAddsGlobalInclude(t *testing.T) {
	content := "[global]\ninclude = /etc/samba/smb.d/managed-includes.conf\n"
	got, needs := sambashares.EnsureIncludeContent(content)
	if !needs {
		t.Fatal("expected the global include to be added")
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/managed-includes.conf") {
		t.Errorf("manifest include lost:\n%s", got)
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/00-global.conf") {
		t.Errorf("global include missing:\n%s", got)
	}
}

func TestEnsureIncludeContentNormalizesWildcardDropInInclude(t *testing.T) {
	content := "[global]\ninclude = /etc/samba/smb.d/*.conf\n"
	got, needs := sambashares.EnsureIncludeContent(content)
	if !needs {
		t.Fatal("expected the wildcard include to require a rewrite")
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/managed-includes.conf") {
		t.Errorf("managed include missing:\n%s", got)
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/00-global.conf") {
		t.Errorf("global include missing:\n%s", got)
	}
	if strings.Contains(got, "*.conf") {
		t.Errorf("wildcard include still present:\n%s", got)
	}
}
