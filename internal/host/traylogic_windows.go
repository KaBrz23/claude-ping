//go:build windows

package host

import (
	"strings"
	"time"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
)

// modificadores do RegisterHotKey
const (
	modAlt      = 0x1
	modControl  = 0x2
	modShift    = 0x4
	modWin      = 0x8
	modNoRepeat = 0x4000
)

// parseHotkey lê "Ctrl+Alt+P" (Ctrl/Alt/Shift/Win + uma tecla: letra, dígito ou F1-F12).
// Exige pelo menos um modificador, para não sequestrar uma tecla solta.
func parseHotkey(s string) (mods, vk uint32, ok bool) {
	for _, part := range strings.Split(s, "+") {
		p := strings.ToLower(strings.TrimSpace(part))
		switch p {
		case "":
			return 0, 0, false
		case "ctrl", "control":
			mods |= modControl
		case "alt":
			mods |= modAlt
		case "shift":
			mods |= modShift
		case "win", "super", "meta", "cmd":
			mods |= modWin
		default:
			if vk != 0 {
				return 0, 0, false
			}
			switch {
			case len(p) == 1 && p[0] >= 'a' && p[0] <= 'z':
				vk = uint32(p[0] - 'a' + 'A')
			case len(p) == 1 && p[0] >= '0' && p[0] <= '9':
				vk = uint32(p[0])
			case p[0] == 'f' && len(p) >= 2 && len(p) <= 3:
				n := 0
				for _, c := range p[1:] {
					if c < '0' || c > '9' {
						return 0, 0, false
					}
					n = n*10 + int(c-'0')
				}
				if n < 1 || n > 12 {
					return 0, 0, false
				}
				vk = uint32(0x70 + n - 1)
			default:
				return 0, 0, false
			}
		}
	}
	if vk == 0 || mods == 0 {
		return 0, 0, false
	}
	return mods | modNoRepeat, vk, true
}

// waitLabel é o texto do item de menu: projeto · tipo · há quanto tempo espera.
func waitLabel(lang string, it app.WaitItem, now time.Time) string {
	proj := it.Session.Project
	if proj == "" {
		proj = "?"
	}
	secs := int(now.Unix() - it.Pending.Since)
	if secs < 0 {
		secs = 0
	}
	l := proj + " · " + core.T(lang, "t."+it.Pending.Type) + " · " + core.FmtDur(secs)
	return menuText(l, 80)
}

// menuText limita o tamanho e protege o '&' (que no menu do Windows vira atalho).
func menuText(s string, max int) string {
	r := []rune(s)
	if len(r) > max {
		s = string(r[:max-1]) + "…"
	}
	return strings.ReplaceAll(s, "&", "&&")
}

// tipText é a dica do ícone (o Windows corta em 127 caracteres).
func tipText(lang string, n int) string {
	var t string
	if n > 0 {
		t = core.T(lang, "tray.tip", n)
	} else {
		t = core.T(lang, "tray.none")
	}
	r := []rune(t)
	if len(r) > 120 {
		t = string(r[:120])
	}
	return t
}
