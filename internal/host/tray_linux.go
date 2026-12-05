//go:build linux

package host

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/sni"
	"github.com/KaBrz23/claude-ping/internal/tray"
)

// Bandeja do Linux: StatusNotifierItem (internal/sni). Sem StatusNotifierWatcher (GNOME sem a extensão
// AppIndicator, sessão sem painel) o host segue sem bandeja: lembretes e escada continuam.
// Não há atalho global no Linux (o Wayland não permite); o clique esquerdo abre a sessão que espera há mais tempo.

var trayIconSizes = []int{16, 22, 24, 32, 48}

const (
	idMuteLinux = 2
	idQuitLinux = 3
	idItemLinux = 1000
)

type linuxTray struct {
	item *sni.Item
	lang string

	mu    sync.Mutex
	count int
	set   bool
	cache map[string][]sni.Pixmap
	quit  atomic.Bool
}

func trayDebug(format string, a ...any) {
	if os.Getenv("CLAUDE_PING_DEBUG") != "1" {
		return
	}
	f, err := os.OpenFile(filepath.Join(core.Dir(), "tray-debug.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(time.Now().Format("15:04:05.000") + " " + fmt.Sprintf(format, a...) + "\n")
}

// startTray sobe o ícone; devolve nil (sem bandeja) se a sessão não tem watcher/host.
func startTray(cfg *core.Config) Tray {
	defer func() { _ = recover() }()
	t := &linuxTray{lang: core.ResolveLang(cfg.Lang), cache: map[string][]sni.Pixmap{}}
	it, err := sni.Start(sni.Options{
		ID:    "claude-ping",
		Title: "Ping",
		Menu: func() []sni.MenuItem {
			c := core.LoadConfig()
			return buildTrayMenu(core.ResolveLang(c.Lang), app.WaitingItems(), c.MutedAt(time.Now()), time.Now(), trayActions{
				Focus: func(sid string) { app.FocusSession(sid) },
				Mute:  toggleMute,
				Quit:  t.quitNow,
			})
		},
		OnActivate: func() { app.FocusLongest() },
	})
	if err != nil {
		trayDebug("sem bandeja: %v", err)
		return nil
	}
	t.item = it
	t.apply(0)
	trayDebug("bandeja registrada como %s", it.Name())
	return t
}

func (t *linuxTray) quitNow() {
	t.quit.Store(true)
	if t.item != nil {
		t.item.Close()
	}
}

func (t *linuxTray) Done() <-chan struct{} { return t.item.Done() }

// SetCount muda o selo/dica só quando o número muda.
func (t *linuxTray) SetCount(n int) {
	t.mu.Lock()
	same := t.set && n == t.count
	t.mu.Unlock()
	if same || t.quit.Load() {
		return
	}
	t.apply(n)
	t.item.MenuChanged()
}

func (t *linuxTray) apply(n int) {
	t.mu.Lock()
	t.count, t.set = n, true
	t.mu.Unlock()
	st := sni.State{Attention: n > 0, Tip: tipText(t.lang, n), TipTitle: "Ping"}
	if n > 0 {
		st.AttnIcon = t.icons("attn", tray.Attn(0), tray.BadgeText(n))
		st.Icon = st.AttnIcon
	} else {
		st.Icon = t.icons("idle", tray.Idle(), "")
	}
	t.item.SetState(st)
}

func (t *linuxTray) icons(kind string, ico []byte, badge string) []sni.Pixmap {
	key := kind + "/" + badge
	if p, ok := t.cache[key]; ok {
		return p
	}
	p := trayPixmaps(ico, badge)
	t.cache[key] = p
	return p
}

// trayPixmaps decodifica o .ico em vários tamanhos, com o selo do número por cima.
func trayPixmaps(ico []byte, badge string) []sni.Pixmap {
	var out []sni.Pixmap
	for _, sz := range trayIconSizes {
		img, err := tray.Decode(ico, sz)
		if err != nil {
			continue
		}
		tray.DrawBadge(img, badge)
		out = append(out, sni.FromNRGBA(img))
	}
	return out
}

type trayActions struct {
	Focus func(sid string)
	Mute  func()
	Quit  func()
}

// buildTrayMenu monta o menu: sessões esperando (ou "nenhuma"), separador, silenciar/voltar e sair.
func buildTrayMenu(lang string, items []app.WaitItem, muted bool, now time.Time, act trayActions) []sni.MenuItem {
	var m []sni.MenuItem
	if len(items) == 0 {
		m = append(m, sni.MenuItem{ID: idItemLinux - 1, Label: truncateRunes(core.T(lang, "tray.empty"), 80)})
	}
	for i, it := range items {
		sid := it.Session.SID
		m = append(m, sni.MenuItem{ID: int32(idItemLinux + i), Label: waitText(lang, it, now), Enabled: true,
			OnClick: func() { act.Focus(sid) }})
	}
	m = append(m, sni.MenuItem{ID: idItemLinux - 2, Separator: true})
	key := "tray.mute1h"
	if muted {
		key = "tray.unmute"
	}
	m = append(m,
		sni.MenuItem{ID: idMuteLinux, Label: truncateRunes(core.T(lang, key), 80), Enabled: true, OnClick: act.Mute},
		sni.MenuItem{ID: idQuitLinux, Label: truncateRunes(core.T(lang, "tray.quit"), 80), Enabled: true, OnClick: act.Quit})
	return m
}
