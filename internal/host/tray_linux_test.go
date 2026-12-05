//go:build linux

package host

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/tray"
)

func waitItems(now time.Time) []app.WaitItem {
	return []app.WaitItem{
		{Session: core.Session{SID: "s1", Project: "alfa_1"}, Pending: core.Pending{Type: "permission", Since: now.Unix() - 125}},
		{Session: core.Session{SID: "s2", Project: ""}, Pending: core.Pending{Type: "stop", Since: now.Unix() - 5}},
	}
}

func TestBuildTrayMenu(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	var focused, muted, quit int
	var sid string
	act := trayActions{Focus: func(s string) { focused++; sid = s }, Mute: func() { muted++ }, Quit: func() { quit++ }}
	m := buildTrayMenu("en", waitItems(now), false, now, act)
	if len(m) != 5 { // 2 sessões, separador, silenciar, sair
		t.Fatalf("itens = %d: %+v", len(m), m)
	}
	if !strings.HasPrefix(m[0].Label, "alfa_1 · ") || !strings.HasSuffix(m[0].Label, "2min 05s") || !m[0].Enabled {
		t.Errorf("primeira sessão: %q", m[0].Label)
	}
	if !strings.HasPrefix(m[1].Label, "? · ") {
		t.Errorf("projeto vazio vira ?: %q", m[1].Label)
	}
	if !m[2].Separator || m[3].Label != core.T("en", "tray.mute1h") || m[4].Label != core.T("en", "tray.quit") {
		t.Errorf("rodapé: %+v", m[2:])
	}
	ids := map[int32]bool{}
	for _, it := range m {
		if it.ID <= 0 || ids[it.ID] {
			t.Errorf("ids precisam ser positivos e únicos: %+v", m)
		}
		ids[it.ID] = true
	}
	m[0].OnClick()
	m[1].OnClick()
	m[3].OnClick()
	m[4].OnClick()
	if focused != 2 || sid != "s2" || muted != 1 || quit != 1 {
		t.Errorf("ações: focused=%d sid=%s muted=%d quit=%d", focused, sid, muted, quit)
	}

	// vazio: uma linha desabilitada; silenciado: "voltar a avisar"
	e := buildTrayMenu("en", nil, true, now, act)
	if len(e) != 4 || e[0].Enabled || e[0].Label != core.T("en", "tray.empty") || e[2].Label != core.T("en", "tray.unmute") {
		t.Errorf("menu vazio: %+v", e)
	}
	long := []app.WaitItem{{Session: core.Session{Project: strings.Repeat("x", 200)}, Pending: core.Pending{Type: "stop", Since: now.Unix()}}}
	if n := len([]rune(buildTrayMenu("en", long, false, now, act)[0].Label)); n > 80 {
		t.Errorf("rótulo longo: %d", n)
	}
}

func TestTrayPixmaps(t *testing.T) {
	idle := trayPixmaps(tray.Idle(), "")
	if len(idle) != len(trayIconSizes) {
		t.Fatalf("tamanhos = %d", len(idle))
	}
	for i, p := range idle {
		sz := int32(trayIconSizes[i])
		if p.W != sz || p.H != sz || len(p.Pix) != int(sz*sz*4) {
			t.Errorf("pixmap %d: %dx%d len %d", i, p.W, p.H, len(p.Pix))
		}
	}
	badged := trayPixmaps(tray.Attn(0), "3")
	last := badged[len(badged)-1]
	// canto inferior direito é o selo vermelho opaco (A=255, R=200)
	i := int(last.W*last.H-1) * 4
	if last.Pix[i] != 255 || last.Pix[i+1] != 200 {
		t.Errorf("sem selo no canto: % x", last.Pix[i:i+4])
	}
}

func TestTipText(t *testing.T) {
	if tipText("en", 0) != core.T("en", "tray.none") || tipText("en", 3) != core.T("en", "tray.tip", 3) {
		t.Error("tip text")
	}
}

type watcherStub struct {
	mu   sync.Mutex
	regs []string
}

func (w *watcherStub) RegisterStatusNotifierItem(s string) *dbus.Error {
	w.mu.Lock()
	w.regs = append(w.regs, s)
	w.mu.Unlock()
	return nil
}

func TestTrayDBusStartTray(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("sem barramento de sessão (use dbus-run-session)")
	}
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	srv, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skip(err)
	}
	defer srv.Close()
	w := &watcherStub{}
	_ = srv.Export(w, "/StatusNotifierWatcher", "org.kde.StatusNotifierWatcher")
	_, _ = prop.Export(srv, "/StatusNotifierWatcher", prop.Map{"org.kde.StatusNotifierWatcher": {
		"IsStatusNotifierHostRegistered": {Value: true}}})
	if rep, err := srv.RequestName("org.kde.StatusNotifierWatcher", dbus.NameFlagDoNotQueue); err != nil || rep != dbus.RequestNameReplyPrimaryOwner {
		t.Skip("já existe um watcher real")
	}

	cfg := core.DefaultConfig()
	tr := startTray(&cfg)
	if tr == nil {
		t.Fatal("startTray devolveu nil com watcher presente")
	}
	lt := tr.(*linuxTray)
	defer lt.item.Close()
	if len(w.regs) != 1 || w.regs[0] != lt.item.Name() {
		t.Errorf("registro: %v", w.regs)
	}
	cl, _ := dbus.ConnectSessionBus()
	defer cl.Close()
	status := func() string {
		v, err := cl.Object(lt.item.Name(), "/StatusNotifierItem").GetProperty("org.kde.StatusNotifierItem.Status")
		if err != nil {
			t.Fatal(err)
		}
		return v.Value().(string)
	}
	if status() != "Active" {
		t.Errorf("status inicial = %s", status())
	}
	tr.SetCount(2)
	if status() != "NeedsAttention" {
		t.Errorf("com 2 esperando = %s", status())
	}
	v, _ := cl.Object(lt.item.Name(), "/StatusNotifierItem").GetProperty("org.kde.StatusNotifierItem.ToolTip")
	if !strings.Contains(v.String(), "2") {
		t.Errorf("tooltip sem o número: %s", v.String())
	}
	tr.SetCount(0)
	if status() != "Active" {
		t.Errorf("zerado = %s", status())
	}
	lt.quitNow()
	select {
	case <-tr.Done():
	case <-time.After(time.Second):
		t.Error("Done deveria fechar depois do Quit")
	}
}

func TestTrayNoWatcherKeepsHostWorking(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("sem barramento de sessão (use dbus-run-session)")
	}
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	cfg := core.DefaultConfig()
	if tr := startTray(&cfg); tr != nil {
		t.Skip("já existe um watcher real")
	}
}
