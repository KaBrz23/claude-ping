// Package host é o processo de segundo plano (bandeja + agendador): lembretes, escada de
// insistência, "visto" quando você volta à janela e avisos segurados. Sobe sob demanda pelo
// hook, é instância única e sai sozinho quando não há nada a fazer.
package host

import (
	"time"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

// Tray é a bandeja do sistema (Windows: ícone nativo; Linux: StatusNotifierItem).
type Tray interface {
	SetCount(n int)
	Done() <-chan struct{}
}

// Run roda o host até não haver mais o que fazer.
func Run() {
	rel, ok := sys.AcquireSingleton("claude-ping-host")
	if !ok {
		return
	}
	defer rel()
	cfg := core.LoadConfig()
	hs := app.NewHostState()
	var tray Tray
	if cfg.Tray.Enabled {
		tray = startTray(&cfg)
	}
	var quit <-chan struct{}
	if tray != nil {
		quit = tray.Done()
	}
	idleSince := time.Now()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-quit:
			return
		case <-tick.C:
		}
		cfg = core.LoadConfig()
		n := app.HostTick(hs, &cfg, time.Now())
		if tray != nil {
			tray.SetCount(n)
		}
		g := core.ReadGlobal()
		busy := n > 0 || len(g.Reminders) > 0 || g.HeldCount > 0
		if busy {
			idleSince = time.Now()
		}
		if tray != nil && cfg.Tray.Enabled {
			h := cfg.Tray.IdleExitHours
			if h <= 0 {
				h = 8
			}
			if !busy && time.Since(hs.LastSeen) > time.Duration(h)*time.Hour && time.Since(idleSince) > time.Duration(h)*time.Hour {
				return
			}
			continue
		}
		if !busy && time.Since(idleSince) > 90*time.Second {
			return
		}
	}
}
