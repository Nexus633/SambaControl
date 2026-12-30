package tests

import (
	"reflect"
	"testing"

	"SambaClient/internal/networkdrive"
)

func TestMappingsFromConnectedResourcesAndExplorerValidation(t *testing.T) {
	resources := []networkdrive.ConnectedResource{
		{LocalName: "", RemoteName: `\\192.168.1.20\IPC$`},
		{LocalName: "z", RemoteName: `\\192.168.1.20\media`},
		{LocalName: "Y:", RemoteName: `\\192.168.1.20\backup`},
		{LocalName: "Z:", RemoteName: `\\192.168.1.20\duplicate`},
		{LocalName: "X:", RemoteName: `not-a-unc`},
	}

	got := networkdrive.MappingsFromConnectedResources(resources)
	want := []networkdrive.Mapping{
		{Drive: "Y:", RemotePath: `\\192.168.1.20\backup`, Status: "OK"},
		{Drive: "Z:", RemotePath: `\\192.168.1.20\media`, Status: "OK"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MappingsFromConnectedResources() = %+v, want %+v", got, want)
	}

	root, err := networkdrive.ValidateDriveForExplorer("z")
	if err != nil {
		t.Fatalf("ValidateDriveForExplorer('z') error = %v", err)
	}
	if root != `Z:\` {
		t.Fatalf("ValidateDriveForExplorer('z') = %q, want %q", root, `Z:\`)
	}

	for _, invalid := range []string{"", `C:\Windows`, `Z: && calc`, "1:"} {
		if _, err := networkdrive.ValidateDriveForExplorer(invalid); err == nil {
			t.Fatalf("ValidateDriveForExplorer(%q) error = nil, want error", invalid)
		}
	}
}
