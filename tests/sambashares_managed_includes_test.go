package tests

import (
	"strings"
	"testing"

	"SambaClient/internal/sambashares"
)

func TestRenderManagedIncludesSortedAndSkipsNonShares(t *testing.T) {
	dropIns := map[string]string{
		"/etc/samba/smb.d/test2.conf":            "[test2]\n   path = /srv/test2\n",
		"/etc/samba/smb.d/managed-includes.conf": "# stale\n",
		"/etc/samba/smb.d/test.conf":             "[test]\n   path = /srv/test\n",
		"/etc/samba/smb.d/gdbcommands":           "bt\nquit\n",
		"/etc/samba/smb.d/00-global.conf":        "[global]\n   workgroup = TEST\n",
	}

	got := sambashares.RenderManagedIncludes(dropIns)
	if !strings.Contains(got, "include = /etc/samba/smb.d/test.conf\n") {
		t.Errorf("test.conf missing from manifest:\n%s", got)
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/test2.conf\n") {
		t.Errorf("test2.conf missing from manifest:\n%s", got)
	}
	if strings.Contains(got, "managed-includes.conf") || strings.Contains(got, "gdbcommands") || strings.Contains(got, "00-global.conf") {
		t.Errorf("manifest, global or non-conf file leaked into manifest:\n%s", got)
	}
	testIdx := strings.Index(got, "test.conf")
	test2Idx := strings.Index(got, "test2.conf")
	if testIdx < 0 || test2Idx < 0 || testIdx > test2Idx {
		t.Errorf("manifest is not sorted:\n%s", got)
	}
}

func TestManagedIncludesForKeepsGlobalDropIn(t *testing.T) {
	dropIns := map[string]string{
		"/etc/samba/smb.d/global.conf": "[global]\n   workgroup = TEST\n",
		"/etc/samba/smb.d/public.conf": "[public]\n   path = /srv/public\n",
	}
	got := sambashares.RenderManagedIncludes(dropIns)
	if !strings.Contains(got, "include = /etc/samba/smb.d/global.conf\n") {
		t.Errorf("global drop-in missing from manifest:\n%s", got)
	}
	if !strings.Contains(got, "include = /etc/samba/smb.d/public.conf\n") {
		t.Errorf("public missing from manifest:\n%s", got)
	}
}
