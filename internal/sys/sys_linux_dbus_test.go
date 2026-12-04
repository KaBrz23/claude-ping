//go:build linux

package sys

import (
	"os"
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"
)

// Servidor de avisos falso no barramento de sessão. O teste só roda quando há um barramento
// (ex.: `dbus-run-session -- go test ./internal/sys/`); sem ele é pulado.

type fakeNotif struct {
	mu     sync.Mutex
	next   uint32
	calls  []fakeCall
	closed []uint32
	caps   []string
}

type fakeCall struct {
	App      string
	Replaces uint32
	Icon     string
	Summary  string
	Body     string
	Actions  []string
	Hints    map[string]dbus.Variant
	Timeout  int32
	ID       uint32
}

func (f *fakeNotif) GetCapabilities() ([]string, *dbus.Error) { return f.caps, nil }

func (f *fakeNotif) Notify(app string, replaces uint32, icon, summary, body string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := replaces
	if id == 0 {
		f.next++
		id = f.next
	}
	f.calls = append(f.calls, fakeCall{app, replaces, icon, summary, body, actions, hints, timeout, id})
	return id, nil
}

func (f *fakeNotif) CloseNotification(id uint32) *dbus.Error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = append(f.closed, id)
	return nil
}

func startFake(t *testing.T, caps []string) *fakeNotif {
	t.Helper()
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("sem barramento de sessão (use dbus-run-session)")
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skipf("sem barramento de sessão: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	f := &fakeNotif{caps: caps}
	if err := conn.Export(f, fdoPath, fdoIface); err != nil {
		t.Fatal(err)
	}
	rep, err := conn.RequestName(fdoName, dbus.NameFlagDoNotQueue)
	if err != nil || rep != dbus.RequestNameReplyPrimaryOwner {
		t.Skipf("já existe um servidor de avisos real (%v, %v)", rep, err)
	}
	return f
}

func TestNotifyDBusEndToEnd(t *testing.T) {
	tempDir(t)
	t.Setenv("DISPLAY", ":0")
	f := startFake(t, []string{"body-markup", "sound"})
	appMu.Lock()
	haveName, appName = false, ""
	appMu.Unlock()
	Register("", "Meu Ping")

	icon := t.TempDir() + "/i.png"
	if err := os.WriteFile(icon, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	tt := Toast{Tag: "perm", Group: "ping", Title: "Permissão", Body: "usa <Bash> & cia", Attr: "proj", Icon: icon,
		Sound: "dialog-warning", Urgent: true}
	if err := Notify(tt); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 {
		t.Fatalf("chamadas = %d", len(f.calls))
	}
	c := f.calls[0]
	if c.App != "Meu Ping" || c.Summary != "Permissão" || c.Replaces != 0 || c.Timeout != 0 {
		t.Errorf("chamada: %+v", c)
	}
	if c.Body != "usa &lt;Bash&gt; &amp; cia\nproj" {
		t.Errorf("corpo = %q", c.Body)
	}
	if u, _ := c.Hints["urgency"].Value().(byte); u != 2 {
		t.Errorf("urgency = %v", c.Hints["urgency"])
	}
	if s, _ := c.Hints["image-path"].Value().(string); s != icon {
		t.Errorf("image-path = %v", c.Hints["image-path"])
	}
	if s, _ := c.Hints["sound-name"].Value().(string); s != "dialog-warning" {
		t.Errorf("sound-name = %v", c.Hints["sound-name"])
	}

	// mesma tag: substitui (replaces_id = id anterior)
	if err := Notify(tt); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 2 || f.calls[1].Replaces != c.ID {
		t.Fatalf("segunda chamada deveria substituir %d: %+v", c.ID, f.calls)
	}

	// Remove fecha o id da tag
	Remove("perm", "ping")
	if len(f.closed) != 1 || f.closed[0] != c.ID {
		t.Errorf("CloseNotification = %v", f.closed)
	}
	// depois do Remove a tag volta a ser nova
	if err := Notify(tt); err != nil {
		t.Fatal(err)
	}
	if f.calls[2].Replaces != 0 {
		t.Errorf("tag removida não deveria substituir: %+v", f.calls[2])
	}
}

func TestNotifyDBusNoActionsCapability(t *testing.T) {
	tempDir(t)
	t.Setenv("DISPLAY", ":0")
	f := startFake(t, nil) // sem "actions": nenhum processo de espera é iniciado
	err := Notify(Toast{Title: "T", Body: "B", Launch: "claude-ping://focus?sid=1",
		Buttons: []Button{{Label: "Abrir", URI: "claude-ping://focus?sid=1"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || len(f.calls[0].Actions) != 0 {
		t.Errorf("sem a capacidade 'actions' não há ações: %+v", f.calls)
	}
	if f.calls[0].Body != "B" {
		t.Errorf("sem body-markup o corpo não é escapado: %q", f.calls[0].Body)
	}
}
