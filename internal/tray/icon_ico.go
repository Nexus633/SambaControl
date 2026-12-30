package tray

import (
	"encoding/binary"
	"fmt"
)

// SelectBestICOImage extracts the icon image entry from a standard .ico byte
// slice whose dimensions are closest to targetSize (preferring higher color
// depth on ties).
func SelectBestICOImage(ico []byte, targetSize int) ([]byte, error) {
	if len(ico) < 6 {
		return nil, fmt.Errorf("invalid ICO header: too short")
	}
	reserved := binary.LittleEndian.Uint16(ico[0:2])
	iconType := binary.LittleEndian.Uint16(ico[2:4])
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	if reserved != 0 || iconType != 1 || count < 1 {
		return nil, fmt.Errorf("invalid ICO header")
	}
	dirEnd := 6 + count*16
	if len(ico) < dirEnd {
		return nil, fmt.Errorf("invalid ICO directory: truncated")
	}
	if targetSize <= 0 {
		targetSize = 32
	}

	bestIndex := -1
	bestDiff := int(^uint(0) >> 1)
	bestBPP := -1

	for i := 0; i < count; i++ {
		entry := ico[6+i*16 : 6+(i+1)*16]
		width := int(entry[0])
		if width == 0 {
			width = 256
		}
		bpp := int(binary.LittleEndian.Uint16(entry[6:8]))
		size := int(binary.LittleEndian.Uint32(entry[8:12]))
		offset := int(binary.LittleEndian.Uint32(entry[12:16]))
		if size <= 0 || offset < dirEnd || offset+size > len(ico) {
			continue
		}
		diff := width - targetSize
		if diff < 0 {
			diff = -diff
		}
		if bestIndex == -1 || diff < bestDiff || (diff == bestDiff && bpp > bestBPP) {
			bestIndex = i
			bestDiff = diff
			bestBPP = bpp
		}
	}
	if bestIndex == -1 {
		return nil, fmt.Errorf("no valid image entry found in ICO")
	}
	entry := ico[6+bestIndex*16 : 6+(bestIndex+1)*16]
	size := int(binary.LittleEndian.Uint32(entry[8:12]))
	offset := int(binary.LittleEndian.Uint32(entry[12:16]))
	return ico[offset : offset+size], nil
}
