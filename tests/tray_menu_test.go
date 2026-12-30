package tests

import (
	"encoding/binary"
	"testing"

	"SambaClient/internal/networkdrive"
	"SambaClient/internal/quickmount"
	"SambaClient/internal/tray"
)

func buildTestICO(sizes []byte, bpps []uint16) []byte {
	count := len(sizes)
	header := make([]byte, 6+count*16)
	binary.LittleEndian.PutUint16(header[0:2], 0)
	binary.LittleEndian.PutUint16(header[2:4], 1)
	binary.LittleEndian.PutUint16(header[4:6], uint16(count))

	offset := len(header)
	payloads := make([][]byte, count)
	for i := 0; i < count; i++ {
		img := []byte{byte(i + 1), byte(sizes[i]), 0xAA, 0xBB}
		payloads[i] = img
		entry := header[6+i*16 : 6+(i+1)*16]
		entry[0] = sizes[i]
		entry[1] = sizes[i]
		binary.LittleEndian.PutUint16(entry[6:8], bpps[i])
		binary.LittleEndian.PutUint32(entry[8:12], uint32(len(img)))
		binary.LittleEndian.PutUint32(entry[12:16], uint32(offset))
		offset += len(img)
	}
	out := append([]byte{}, header...)
	for _, p := range payloads {
		out = append(out, p...)
	}
	return out
}

func TestSelectBestICOImageAndLabels(t *testing.T) {
	ico := buildTestICO([]byte{16, 32, 0}, []uint16{32, 32, 32})
	img, err := tray.SelectBestICOImage(ico, 32)
	if err != nil {
		t.Fatalf("SelectBestICOImage() error = %v", err)
	}
	if len(img) != 4 || img[1] != 32 {
		t.Fatalf("selected image = %v, want 32px entry", img)
	}

	if _, err := tray.SelectBestICOImage([]byte{1, 2, 3}, 32); err == nil {
		t.Fatal("SelectBestICOImage(short) error = nil, want error")
	}

	de := tray.LabelsForLanguage("de")
	en := tray.LabelsForLanguage("en")
	if de.Quit != "Beenden" || en.Quit != "Quit" {
		t.Fatalf("labels mismatch: de=%+v en=%+v", de, en)
	}
}

func TestBuildMenuSpecGeneratesUniqueIDsAndSubmenus(t *testing.T) {
	items, actions := tray.BuildMenuSpec(tray.MenuSnapshot{
		Labels: tray.LabelsForLanguage("de"),
		Mappings: []networkdrive.Mapping{
			{Drive: "Z:", RemotePath: `\\192.168.1.20\media`, Status: "OK"},
		},
		QuickItems: []quickmount.TrayQuickMountItem{
			{ProfileID: "srv-1", Host: "192.168.1.20", ShareName: "docs", Label: "NAS — docs"},
		},
	})

	if len(items) < 6 {
		t.Fatalf("len(items) = %d, want >= 6", len(items))
	}
	if len(actions) != 6 {
		t.Fatalf("len(actions) = %d, want 6 (explorer, disconnect, quickmount, connect, open, quit)", len(actions))
	}

	seenKinds := map[tray.ActionKind]int{}
	for _, action := range actions {
		seenKinds[action.Kind]++
	}
	for _, kind := range []tray.ActionKind{
		tray.ActionOpenExplorer,
		tray.ActionDisconnectDrive,
		tray.ActionQuickMount,
		tray.ActionOpenConnectDialog,
		tray.ActionOpenApp,
		tray.ActionQuit,
	} {
		if seenKinds[kind] != 1 {
			t.Fatalf("kind %q count = %d, want 1", kind, seenKinds[kind])
		}
	}

	flags := tray.PopupMenuFlags()
	for _, wantFlag := range []uint32{0x0002, 0x0020, 0x0080, 0x0100} {
		if flags&wantFlag == 0 {
			t.Fatalf("PopupMenuFlags() = 0x%x, missing flag 0x%x", flags, wantFlag)
		}
	}
}
