package host

import (
	"time"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
)

// Lógica da bandeja que não depende do sistema (Windows e Linux usam a mesma).

// truncateRunes limita o texto a max caracteres (com reticências).
func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return s
}

// waitText é o texto do item de menu: projeto · tipo · há quanto tempo espera (até 80 caracteres, sem escape).
func waitText(lang string, it app.WaitItem, now time.Time) string {
	proj := it.Session.Project
	if proj == "" {
		proj = "?"
	}
	secs := int(now.Unix() - it.Pending.Since)
	if secs < 0 {
		secs = 0
	}
	return truncateRunes(proj+" · "+core.T(lang, "t."+it.Pending.Type)+" · "+core.FmtDur(secs), 80)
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

// toggleMute silencia por 1 hora, ou volta a avisar se já estiver silenciado.
func toggleMute() {
	c := core.LoadConfig()
	if c.MutedAt(time.Now()) {
		c.MuteUntil = ""
	} else {
		c.MuteUntil = core.FmtTime(time.Now().Add(time.Hour))
	}
	_ = c.Save()
}
