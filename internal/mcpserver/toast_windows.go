//go:build windows

package mcpserver

import toast "git.sr.ht/~jackmordaunt/go-toast/v2"

func sendFallbackToast(title, body string) {
	_ = (&toast.Notification{
		AppID: "Samba Control",
		Title: title,
		Body:  body,
	}).Push()
}
