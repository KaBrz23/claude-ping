//go:build linux

package sys

import "github.com/KaBrz23/claude-ping/internal/sni"

// TrayAvailable: a sessão tem quem desenhe a bandeja (StatusNotifierWatcher com host)?
// O GNOME puro não tem; precisa da extensão AppIndicator.
func TrayAvailable() bool {
	if !hasDisplay(envGet) {
		return false
	}
	return sni.Available()
}
