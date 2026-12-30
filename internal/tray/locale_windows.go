//go:build windows

package tray

var procGetUserDefaultUILanguage = kernel32DLL.NewProc("GetUserDefaultUILanguage")

const langGerman = 0x07

// SystemLanguage returns "de" when the Windows UI language is German, else "en".
func SystemLanguage() string {
	langID, _, _ := procGetUserDefaultUILanguage.Call()
	if (langID & 0x3FF) == langGerman {
		return "de"
	}
	return "en"
}
