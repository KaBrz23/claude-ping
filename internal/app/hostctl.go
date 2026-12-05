package app

import (
	"os"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

const hostName = "claude-ping-host"

// HostRunning: já existe um host (bandeja + agendador) rodando?
func HostRunning() bool {
	rel, ok := sys.AcquireSingleton(hostName)
	if ok {
		rel()
		return false
	}
	return true
}

// needsHost: algo precisa de um processo vivo (bandeja, lembretes, escada, avisos segurados).
func needsHost(cfg *core.Config) bool {
	if cfg.Tray.Enabled && sys.TrayAvailable() { // Windows: sempre; Linux: só com StatusNotifierWatcher
		return true
	}
	g := core.ReadGlobal()
	if len(g.Reminders) > 0 || g.HeldCount > 0 {
		return true
	}
	if cfg.Escalation.Enabled {
		for _, s := range core.ListSessions() {
			for _, p := range s.Pending {
				if !p.Waiting {
					return true
				}
			}
		}
	}
	return false
}

// EnsureHost inicia o host em segundo plano se for preciso e ainda não existir.
func EnsureHost(cfg *core.Config) {
	if os.Getenv("CLAUDE_PING_NOHOST") == "1" || HostRunning() || !needsHost(cfg) {
		return
	}
	_ = sys.StartDetached("host")
}

var _ = time.Second
