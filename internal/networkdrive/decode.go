package networkdrive

import (
	"bytes"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
)

// decodeCommandOutput handles native command output in the Windows console
// OEM code pages when the bytes are not valid UTF-8.
func decodeCommandOutput(output []byte) string {
	return DecodeCommandOutputWithCodePage(output, activeOEMCodePage())
}

// DecodeCommandOutputWithCodePage decodes raw command output using codePage when not valid UTF-8.
func DecodeCommandOutputWithCodePage(output []byte, codePage uint32) string {
	trimmed := bytes.TrimSpace(output)
	if len(trimmed) == 0 {
		return ""
	}
	if utf8.Valid(trimmed) || codePage == 65001 {
		return string(trimmed)
	}
	decoded, err := decoderForCodePage(codePage).Bytes(trimmed)
	if err != nil {
		return string(trimmed)
	}
	return string(decoded)
}

func decoderForCodePage(codePage uint32) *encoding.Decoder {
	switch codePage {
	case 437:
		return charmap.CodePage437.NewDecoder()
	case 850:
		return charmap.CodePage850.NewDecoder()
	case 852:
		return charmap.CodePage852.NewDecoder()
	case 855:
		return charmap.CodePage855.NewDecoder()
	case 858:
		return charmap.CodePage858.NewDecoder()
	case 866:
		return charmap.CodePage866.NewDecoder()
	case 1252:
		return charmap.Windows1252.NewDecoder()
	default:
		return charmap.CodePage850.NewDecoder()
	}
}
