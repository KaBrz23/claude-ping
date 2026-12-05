//go:build linux

package sni

import (
	"image"
	"image/color"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

// Os testes de D-Bus usam o barramento de sessão (dbus-run-session -- go test ./internal/sni/) com um
// StatusNotifierWatcher falso; sem barramento são pulados.

type fakeWatcher struct {
	mu   sync.Mutex
	regs []string
}

func (w *fakeWatcher) RegisterStatusNotifierItem(service string) *dbus.Error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.regs = append(w.regs, service)
	return nil
}

func (w *fakeWatcher) registered() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.regs...)
}

func bus(t *testing.T) *dbus.Conn {
	t.Helper()
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("sem barramento de sessão (use dbus-run-session)")
	}
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skipf("sem barramento: %v", err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func startWatcher(t *testing.T, hostRegistered bool) *fakeWatcher {
	t.Helper()
	c := bus(t)
	w := &fakeWatcher{}
	if err := c.Export(w, watcherPath, watcherIface); err != nil {
		t.Fatal(err)
	}
	if _, err := prop.Export(c, watcherPath, prop.Map{watcherIface: {
		"IsStatusNotifierHostRegistered": {Value: hostRegistered},
		"RegisteredStatusNotifierItems":  {Value: []string{}},
	}}); err != nil {
		t.Fatal(err)
	}
	rep, err := c.RequestName(watcherName, dbus.NameFlagDoNotQueue)
	if err != nil || rep != dbus.RequestNameReplyPrimaryOwner {
		t.Skipf("já existe um watcher real: %v %v", rep, err)
	}
	return w
}

func TestSNIDBusAvailable(t *testing.T) {
	bus(t)
	if Available() {
		t.Skip("já existe um watcher real")
	}
	startWatcher(t, true)
	if !Available() {
		t.Error("com watcher e host, Available deveria ser true")
	}
}

func TestSNIDBusNoHostRegistered(t *testing.T) {
	bus(t)
	if Available() {
		t.Skip("já existe um watcher real")
	}
	startWatcher(t, false)
	if Available() {
		t.Error("watcher sem host não serve")
	}
}

func TestSNIDBusStartWithoutWatcher(t *testing.T) {
	c := bus(t)
	if Available() {
		t.Skip("já existe um watcher real")
	}
	if _, err := StartOn(c, Options{ID: "x", Title: "X"}); err == nil {
		t.Error("sem watcher StartOn deveria falhar")
	}
}

func get(t *testing.T, c *dbus.Conn, service, name string) any {
	t.Helper()
	v, err := c.Object(service, itemPath).GetProperty(itemIface + "." + name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v.Value()
}

func TestSNIDBusItemAndMenu(t *testing.T) {
	w := startWatcher(t, true)
	var mu sync.Mutex
	var clicked []string
	activated := make(chan struct{}, 1)
	it, err := StartOn(bus(t), Options{
		ID: "claude-ping", Title: "Ping",
		Menu: func() []MenuItem {
			return []MenuItem{
				{ID: 1000, Label: "proj_a · permissão", Enabled: true, OnClick: func() { mu.Lock(); clicked = append(clicked, "sess"); mu.Unlock() }},
				{ID: 998, Separator: true},
				{ID: 3, Label: "Sair", Enabled: true, OnClick: func() { mu.Lock(); clicked = append(clicked, "quit"); mu.Unlock() }},
			}
		},
		OnActivate: func() { activated <- struct{}{} },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer it.Close()

	if regs := w.registered(); len(regs) != 1 || regs[0] != it.Name() {
		t.Fatalf("registro no watcher = %v, nome = %s", regs, it.Name())
	}

	cl := bus(t)
	svc := it.Name()
	if get(t, cl, svc, "Id") != "claude-ping" || get(t, cl, svc, "Title") != "Ping" || get(t, cl, svc, "Category") != "ApplicationStatus" {
		t.Error("propriedades básicas")
	}
	if get(t, cl, svc, "Status") != "Active" || get(t, cl, svc, "ItemIsMenu") != false {
		t.Error("status inicial / ItemIsMenu")
	}
	if p := get(t, cl, svc, "Menu"); p != dbus.ObjectPath(menuPath) {
		t.Errorf("Menu = %v", p)
	}

	// estado: atenção + ícone + dica
	icon := []Pixmap{{W: 2, H: 1, Pix: []byte{255, 1, 2, 3, 255, 4, 5, 6}}}
	it.SetState(State{Attention: true, Tip: "Ping: 2 esperando", TipTitle: "Ping", Icon: icon, AttnIcon: icon})
	if get(t, cl, svc, "Status") != "NeedsAttention" {
		t.Error("Status deveria ser NeedsAttention")
	}
	var px []Pixmap
	if err := dbus.Store([]any{get(t, cl, svc, "IconPixmap")}, &px); err != nil || len(px) != 1 || px[0].W != 2 || len(px[0].Pix) != 8 {
		t.Errorf("IconPixmap = %+v (%v)", px, err)
	}
	var tt toolTip
	if err := dbus.Store([]any{get(t, cl, svc, "ToolTip")}, &tt); err != nil || tt.Desc != "Ping: 2 esperando" || tt.Title != "Ping" {
		t.Errorf("ToolTip = %+v (%v)", tt, err)
	}
	it.SetState(State{})
	if get(t, cl, svc, "Status") != "Active" {
		t.Error("de volta a Active")
	}

	// menu
	m := cl.Object(svc, menuPath)
	var rev uint32
	var root layoutNode
	if err := m.Call(menuIface+".GetLayout", 0, int32(0), int32(-1), []string{}).Store(&rev, &root); err != nil {
		t.Fatal(err)
	}
	if root.ID != 0 || len(root.Children) != 3 {
		t.Fatalf("raiz: %+v", root)
	}
	var first, sep layoutNode
	if err := dbus.Store([]any{root.Children[0].Value()}, &first); err != nil {
		t.Fatal(err)
	}
	if err := dbus.Store([]any{root.Children[1].Value()}, &sep); err != nil {
		t.Fatal(err)
	}
	if first.ID != 1000 || first.Props["label"].Value() != "proj__a · permissão" || first.Props["enabled"].Value() != true {
		t.Errorf("primeiro item: %+v", first)
	}
	if sep.Props["type"].Value() != "separator" {
		t.Errorf("separador: %+v", sep)
	}
	var need bool
	if err := m.Call(menuIface+".AboutToShow", 0, int32(0)).Store(&need); err != nil || !need {
		t.Errorf("AboutToShow = %v %v", need, err)
	}
	var groups []propGroup
	if err := m.Call(menuIface+".GetGroupProperties", 0, []int32{3}, []string{}).Store(&groups); err != nil || len(groups) != 1 || groups[0].Props["label"].Value() != "Sair" {
		t.Errorf("GetGroupProperties = %+v (%v)", groups, err)
	}

	// clique no item e no separador (este não faz nada)
	_ = m.Call(menuIface+".Event", 0, int32(998), "clicked", dbus.MakeVariant(""), uint32(0)).Err
	_ = m.Call(menuIface+".Event", 0, int32(1000), "clicked", dbus.MakeVariant(""), uint32(0)).Err
	_ = m.Call(menuIface+".Event", 0, int32(3), "hovered", dbus.MakeVariant(""), uint32(0)).Err
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(clicked) == 1 })
	if clicked[0] != "sess" {
		t.Errorf("cliques = %v", clicked)
	}

	// clique esquerdo no ícone
	if err := cl.Object(svc, itemPath).Call(itemIface+".Activate", 0, int32(0), int32(0)).Err; err != nil {
		t.Fatal(err)
	}
	select {
	case <-activated:
	case <-time.After(2 * time.Second):
		t.Error("OnActivate não foi chamado")
	}

	// fechar encerra o Done
	it.Close()
	select {
	case <-it.Done():
	case <-time.After(time.Second):
		t.Error("Done não fechou")
	}
}

func waitFor(t *testing.T, f func() bool) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if f() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("condição não ocorreu a tempo")
}

func TestBuildLayoutAndEscape(t *testing.T) {
	if escapeLabel("a_b") != "a__b" || escapeLabel("a&b") != "a&b" {
		t.Error("escapeLabel")
	}
	l := buildLayout([]MenuItem{{ID: 5, Label: "x", Enabled: false}})
	if l.ID != 0 || len(l.Children) != 1 || l.Props["children-display"].Value() != "submenu" {
		t.Errorf("layout: %+v", l)
	}
	if got := buildLayout(nil); got.Children == nil {
		t.Error("filhos nunca devem ser nil (o D-Bus precisa de array vazio)")
	}
}

func TestFromNRGBA(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 40})
	img.SetNRGBA(1, 0, color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	p := FromNRGBA(img)
	want := []byte{40, 10, 20, 30, 255, 1, 2, 3}
	if p.W != 2 || p.H != 1 || string(p.Pix) != string(want) {
		t.Errorf("pixmap = %+v", p)
	}
}
