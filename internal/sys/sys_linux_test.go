//go:build linux

package sys

import (
	"testing"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
)

func TestNotifyFallsBackToTerminalWithoutDisplay(t *testing.T) {
	tempDir(t)
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	err := Notify(Toast{Title: "Terminou", Body: "corpo"})
	// sem tela e (nos testes) sem /dev/tty: erro claro; com tty: nil. Nunca pânico nem D-Bus.
	if err != nil && err != errNoDisplay {
		t.Errorf("erro inesperado: %v", err)
	}
}

func TestNotifyBusFailureIsReported(t *testing.T) {
	tempDir(t)
	t.Setenv("DISPLAY", ":99")
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nonexistent/bus")
	start := time.Now()
	err := Notify(Toast{Title: "x"})
	// sem barramento: cai no OSC 9 (com tty, err == nil) ou devolve o erro do D-Bus; nunca trava
	if time.Since(start) > 5*time.Second {
		t.Errorf("Notify demorou %v sem barramento (err=%v)", time.Since(start), err)
	}
}

func TestIDStore(t *testing.T) {
	tempDir(t)
	if idKey("g", "") != "" || idKey("g", "t") != "g/t" {
		t.Error("idKey")
	}
	m := loadIDs()
	if len(m) != 0 {
		t.Fatalf("store novo: %v", m)
	}
	m["ping/perm"] = idEntry{ID: 7, At: time.Now().Unix()}
	m["ping/velho"] = idEntry{ID: 8, At: 1}
	saveIDs(m)
	m2 := loadIDs()
	if m2["ping/perm"].ID != 7 {
		t.Errorf("perdeu o id: %v", m2)
	}
	if _, ok := m2["ping/velho"]; ok {
		t.Error("entrada de mais de 24 h deveria ser podada")
	}
	// Remove/RemoveAllGroup sem tela: só limpam o arquivo
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	Remove("perm", "ping")
	if _, ok := loadIDs()["ping/perm"]; ok {
		t.Error("Remove deveria apagar a entrada")
	}
	saveIDs(map[string]idEntry{"ping/a": {ID: 1, At: time.Now().Unix()}, "outro/b": {ID: 2, At: time.Now().Unix()}})
	RemoveAllGroup("ping")
	got := loadIDs()
	if _, ok := got["ping/a"]; ok || got["outro/b"].ID != 2 {
		t.Errorf("RemoveAllGroup: %v", got)
	}
}

func TestSignalDone(t *testing.T) {
	uris := map[string]string{"default": "u1", "b1": "u2"}
	cases := []struct {
		name     string
		body     []any
		wantDone bool
		wantURI  string
	}{
		{fdoIface + ".ActionInvoked", []any{uint32(5), "b1"}, true, "u2"},
		{fdoIface + ".ActionInvoked", []any{uint32(5), "default"}, true, "u1"},
		{fdoIface + ".ActionInvoked", []any{uint32(6), "default"}, false, ""},
		{fdoIface + ".NotificationClosed", []any{uint32(5), uint32(2)}, true, ""},
		{fdoIface + ".NotificationClosed", []any{uint32(9), uint32(2)}, false, ""},
		{fdoIface + ".Outro", []any{uint32(5), "x"}, false, ""},
		{fdoIface + ".ActionInvoked", []any{"x"}, false, ""},
	}
	for _, c := range cases {
		d, u := signalDone(c.name, c.body, 5, uris)
		if d != c.wantDone || u != c.wantURI {
			t.Errorf("%s %v -> (%v,%q)", c.name, c.body, d, u)
		}
	}
}

func TestValidWindowLinux(t *testing.T) {
	if ValidWindow(core.Window{}) {
		t.Error("janela vazia não é válida")
	}
	w := core.Window{}
	w.App = "konsole"
	if !ValidWindow(w) {
		t.Error("app conhecido basta")
	}
}
