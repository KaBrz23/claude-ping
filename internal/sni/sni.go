//go:build linux

// Package sni implementa um ícone de bandeja do Linux em Go puro: StatusNotifierItem
// (org.kde.StatusNotifierItem) com o menu em com.canonical.dbusmenu, registrado no
// StatusNotifierWatcher. Funciona em KDE, Xfce, Cinnamon, MATE, LXQt, i3/sway (waybar, snixembed...)
// e no GNOME com a extensão AppIndicator. Sem watcher (GNOME puro), Available devolve false.
package sni

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	watcherName  = "org.kde.StatusNotifierWatcher"
	watcherPath  = "/StatusNotifierWatcher"
	watcherIface = "org.kde.StatusNotifierWatcher"

	itemPath  = "/StatusNotifierItem"
	itemIface = "org.kde.StatusNotifierItem"
	menuPath  = "/MenuBar"
	menuIface = "com.canonical.dbusmenu"

	callTimeout = 2 * time.Second
)

// Pixmap é um ícone ARGB32 (bytes A,R,G,B por pixel, como o StatusNotifierItem pede).
type Pixmap struct {
	W, H int32
	Pix  []byte
}

type toolTip struct {
	IconName string
	IconData []Pixmap
	Title    string
	Desc     string
}

// MenuItem é uma linha do menu. ID precisa ser > 0 e estável enquanto o item existir.
type MenuItem struct {
	ID        int32
	Label     string // texto puro; o '_' (atalho no dbusmenu) é protegido aqui
	Enabled   bool
	Separator bool
	OnClick   func()
}

// Options liga o ícone ao resto do programa.
type Options struct {
	ID         string            // identificador do app (SNI Id)
	Title      string            // título (nome do app)
	Menu       func() []MenuItem // lista atual do menu; chamada a cada abertura
	OnActivate func()            // clique esquerdo
	OnQuit     func()            // chamada depois de Quit (opcional)
}

// State é o que o ícone mostra agora.
type State struct {
	Attention bool
	Tip       string
	TipTitle  string
	Icon      []Pixmap // ícone normal
	AttnIcon  []Pixmap // ícone de atenção (usado com Attention)
}

// Item é o ícone exportado no barramento.
type Item struct {
	conn  *dbus.Conn
	props *prop.Properties
	opts  Options
	name  string

	mu    sync.Mutex
	rev   uint32
	last  []MenuItem
	state State

	done chan struct{}
	once sync.Once
}

// ---- disponibilidade ----

// Available diz se há um StatusNotifierWatcher com host registrado (ou seja, alguém que desenha a bandeja).
func Available() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	conn, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return false
	}
	defer conn.Close()
	return watcherReady(ctx, conn)
}

func watcherReady(ctx context.Context, conn *dbus.Conn) bool {
	var has bool
	if err := conn.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.NameHasOwner", 0, watcherName).Store(&has); err != nil || !has {
		return false
	}
	v, err := conn.Object(watcherName, watcherPath).GetProperty(watcherIface + ".IsStatusNotifierHostRegistered")
	if err != nil {
		return true // watcher sem a propriedade: assume que há host
	}
	b, _ := v.Value().(bool)
	return b
}

// ---- criação ----

// Start conecta ao barramento de sessão, exporta o ícone e o registra no watcher.
func Start(o Options) (*Item, error) {
	conn, err := dbus.ConnectSessionBus() // sem contexto: cancelar um contexto fecha a conexão
	if err != nil {
		return nil, err
	}
	it, err := StartOn(conn, o)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return it, nil
}

// StartOn faz o mesmo numa conexão já aberta (testes usam um barramento privado).
func StartOn(conn *dbus.Conn, o Options) (*Item, error) {
	it := &Item{conn: conn, opts: o, done: make(chan struct{}), rev: 1}
	it.state = State{Tip: o.Title, TipTitle: o.Title}

	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	if !watcherReady(ctx, conn) {
		return nil, fmt.Errorf("sem StatusNotifierWatcher/host na sessão")
	}

	it.name = fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid())
	rep, err := conn.RequestName(it.name, dbus.NameFlagDoNotQueue)
	if err != nil || rep != dbus.RequestNameReplyPrimaryOwner {
		it.name = conn.Names()[0] // cai para o nome único da conexão
	}

	if err := conn.Export(&sniMethods{it}, itemPath, itemIface); err != nil {
		return nil, err
	}
	if err := conn.Export(&menuMethods{it}, menuPath, menuIface); err != nil {
		return nil, err
	}
	empty := []Pixmap{}
	props, err := prop.Export(conn, itemPath, prop.Map{
		itemIface: {
			"Category":            {Value: "ApplicationStatus"},
			"Id":                  {Value: o.ID},
			"Title":               {Value: o.Title, Emit: prop.EmitTrue},
			"Status":              {Value: "Active", Emit: prop.EmitTrue},
			"WindowId":            {Value: uint32(0)},
			"IconName":            {Value: ""},
			"IconPixmap":          {Value: empty, Emit: prop.EmitTrue},
			"OverlayIconName":     {Value: ""},
			"OverlayIconPixmap":   {Value: empty},
			"AttentionIconName":   {Value: ""},
			"AttentionIconPixmap": {Value: empty, Emit: prop.EmitTrue},
			"AttentionMovieName":  {Value: ""},
			"ToolTip":             {Value: toolTip{IconData: empty, Title: o.Title}, Emit: prop.EmitTrue},
			"ItemIsMenu":          {Value: false},
			"Menu":                {Value: dbus.ObjectPath(menuPath)},
		},
	})
	if err != nil {
		return nil, err
	}
	it.props = props
	menuProps, err := prop.Export(conn, menuPath, prop.Map{
		menuIface: {
			"Version":       {Value: uint32(3)},
			"TextDirection": {Value: "ltr"},
			"Status":        {Value: "normal"},
			"IconThemePath": {Value: []string{}},
		},
	})
	if err != nil {
		return nil, err
	}

	itemNode := &introspect.Node{Name: itemPath, Interfaces: []introspect.Interface{
		introspect.IntrospectData, prop.IntrospectData,
		{Name: itemIface, Methods: introspect.Methods(&sniMethods{it}), Properties: props.Introspection(itemIface),
			Signals: []introspect.Signal{{Name: "NewIcon"}, {Name: "NewAttentionIcon"}, {Name: "NewStatus", Args: []introspect.Arg{{Name: "status", Type: "s"}}}, {Name: "NewToolTip"}, {Name: "NewTitle"}}},
	}}
	menuNode := &introspect.Node{Name: menuPath, Interfaces: []introspect.Interface{
		introspect.IntrospectData, prop.IntrospectData,
		{Name: menuIface, Methods: introspect.Methods(&menuMethods{it}), Properties: menuProps.Introspection(menuIface),
			Signals: []introspect.Signal{{Name: "LayoutUpdated", Args: []introspect.Arg{{Name: "revision", Type: "u"}, {Name: "parent", Type: "i"}}},
				{Name: "ItemsPropertiesUpdated"}}},
	}}
	if err := conn.Export(introspect.NewIntrospectable(itemNode), itemPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return nil, err
	}
	if err := conn.Export(introspect.NewIntrospectable(menuNode), menuPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		return nil, err
	}

	if err := it.register(ctx); err != nil {
		return nil, err
	}
	go it.watch()
	return it, nil
}

func (it *Item) register(ctx context.Context) error {
	return it.conn.Object(watcherName, watcherPath).CallWithContext(ctx, watcherIface+".RegisterStatusNotifierItem", 0, it.name).Err
}

// watch registra de novo se o watcher reiniciar (painel recarregado) e encerra se a conexão cair.
func (it *Item) watch() {
	if err := it.conn.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.DBus"), dbus.WithMatchObjectPath("/org/freedesktop/DBus"),
		dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged"), dbus.WithMatchArg(0, watcherName)); err != nil {
		return
	}
	ch := make(chan *dbus.Signal, 8)
	it.conn.Signal(ch)
	for {
		select {
		case <-it.done:
			it.conn.RemoveSignal(ch)
			return
		case s, ok := <-ch:
			if !ok {
				it.Close()
				return
			}
			if len(s.Body) == 3 {
				if newOwner, _ := s.Body[2].(string); newOwner != "" {
					ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
					_ = it.register(ctx)
					cancel()
				}
			}
		}
	}
}

// Done fecha quando o ícone sai (Quit no menu ou Close).
func (it *Item) Done() <-chan struct{} { return it.done }

// Name é o nome do serviço registrado no watcher.
func (it *Item) Name() string { return it.name }

// Close tira o ícone da bandeja e fecha a conexão.
func (it *Item) Close() {
	it.once.Do(func() {
		close(it.done)
		if it.conn != nil {
			it.conn.Close()
		}
	})
}

// ---- estado ----

// SetState atualiza ícone, dica e status; emite os sinais que os hosts esperam.
func (it *Item) SetState(s State) {
	it.mu.Lock()
	old := it.state
	it.state = s
	it.mu.Unlock()
	status := "Active"
	if s.Attention {
		status = "NeedsAttention"
	}
	set := func(name string, v any) { it.props.SetMust(itemIface, name, v) }
	if s.Icon == nil {
		s.Icon = []Pixmap{}
	}
	if s.AttnIcon == nil {
		s.AttnIcon = []Pixmap{}
	}
	set("IconPixmap", s.Icon)
	set("AttentionIconPixmap", s.AttnIcon)
	set("ToolTip", toolTip{IconData: []Pixmap{}, Title: s.TipTitle, Desc: s.Tip})
	set("Status", status)
	_ = it.conn.Emit(itemPath, itemIface+".NewIcon")
	_ = it.conn.Emit(itemPath, itemIface+".NewAttentionIcon")
	_ = it.conn.Emit(itemPath, itemIface+".NewToolTip")
	if old.Attention != s.Attention {
		_ = it.conn.Emit(itemPath, itemIface+".NewStatus", status)
	}
}

// MenuChanged avisa os hosts que o menu mudou (eles chamam GetLayout de novo).
func (it *Item) MenuChanged() {
	it.mu.Lock()
	it.rev++
	rev := it.rev
	it.mu.Unlock()
	_ = it.conn.Emit(menuPath, menuIface+".LayoutUpdated", rev, int32(0))
}

// ---- StatusNotifierItem ----

type sniMethods struct{ it *Item }

func (m *sniMethods) Activate(x, y int32) *dbus.Error {
	if f := m.it.opts.OnActivate; f != nil {
		go f()
	}
	return nil
}
func (m *sniMethods) SecondaryActivate(x, y int32) *dbus.Error           { return nil }
func (m *sniMethods) ContextMenu(x, y int32) *dbus.Error                 { return nil }
func (m *sniMethods) Scroll(delta int32, orientation string) *dbus.Error { return nil }

// ---- dbusmenu ----

type layoutNode struct {
	ID       int32
	Props    map[string]dbus.Variant
	Children []dbus.Variant
}

type propGroup struct {
	ID    int32
	Props map[string]dbus.Variant
}

type menuEvent struct {
	ID      int32
	EventID string
	Data    dbus.Variant
	Ts      uint32
}

// escapeLabel protege o '_' (no dbusmenu, "_x" marca o atalho; "__" é o '_' literal).
func escapeLabel(s string) string { return strings.ReplaceAll(s, "_", "__") }

func itemProps(mi MenuItem) map[string]dbus.Variant {
	if mi.Separator {
		return map[string]dbus.Variant{"type": dbus.MakeVariant("separator"), "visible": dbus.MakeVariant(true)}
	}
	return map[string]dbus.Variant{
		"label":   dbus.MakeVariant(escapeLabel(mi.Label)),
		"enabled": dbus.MakeVariant(mi.Enabled),
		"visible": dbus.MakeVariant(true),
	}
}

// buildLayout monta a árvore (raiz id 0 com os itens como filhos).
func buildLayout(items []MenuItem) layoutNode {
	root := layoutNode{ID: 0, Props: map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")}, Children: []dbus.Variant{}}
	for _, mi := range items {
		root.Children = append(root.Children, dbus.MakeVariant(layoutNode{ID: mi.ID, Props: itemProps(mi), Children: []dbus.Variant{}}))
	}
	return root
}

func (it *Item) snapshot() []MenuItem {
	var items []MenuItem
	if it.opts.Menu != nil {
		func() {
			defer func() { _ = recover() }()
			items = it.opts.Menu()
		}()
	}
	it.mu.Lock()
	it.last = items
	it.mu.Unlock()
	return items
}

type menuMethods struct{ it *Item }

func (m *menuMethods) GetLayout(parent, depth int32, names []string) (uint32, layoutNode, *dbus.Error) {
	items := m.it.snapshot()
	m.it.mu.Lock()
	rev := m.it.rev
	m.it.mu.Unlock()
	if parent == 0 {
		return rev, buildLayout(items), nil
	}
	for _, mi := range items {
		if mi.ID == parent {
			return rev, layoutNode{ID: mi.ID, Props: itemProps(mi), Children: []dbus.Variant{}}, nil
		}
	}
	return rev, layoutNode{}, dbus.MakeFailedError(fmt.Errorf("item %d não existe", parent))
}

func (m *menuMethods) GetGroupProperties(ids []int32, names []string) ([]propGroup, *dbus.Error) {
	m.it.mu.Lock()
	items := m.it.last
	m.it.mu.Unlock()
	if items == nil {
		items = m.it.snapshot()
	}
	var out []propGroup
	for _, id := range ids {
		if id == 0 {
			out = append(out, propGroup{0, map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")}})
			continue
		}
		for _, mi := range items {
			if mi.ID == id {
				out = append(out, propGroup{id, itemProps(mi)})
			}
		}
	}
	if out == nil {
		out = []propGroup{}
	}
	return out, nil
}

func (m *menuMethods) GetProperty(id int32, name string) (dbus.Variant, *dbus.Error) {
	m.it.mu.Lock()
	items := m.it.last
	m.it.mu.Unlock()
	for _, mi := range items {
		if mi.ID == id {
			if v, ok := itemProps(mi)[name]; ok {
				return v, nil
			}
		}
	}
	return dbus.MakeVariant(""), dbus.MakeFailedError(fmt.Errorf("propriedade %q não existe", name))
}

func (m *menuMethods) click(id int32) {
	m.it.mu.Lock()
	items := m.it.last
	m.it.mu.Unlock()
	for _, mi := range items {
		if mi.ID == id && mi.Enabled && !mi.Separator && mi.OnClick != nil {
			go mi.OnClick()
			return
		}
	}
}

func (m *menuMethods) Event(id int32, eventID string, data dbus.Variant, ts uint32) *dbus.Error {
	if eventID == "clicked" {
		m.click(id)
	}
	return nil
}

func (m *menuMethods) EventGroup(events []menuEvent) ([]int32, *dbus.Error) {
	for _, e := range events {
		if e.EventID == "clicked" {
			m.click(e.ID)
		}
	}
	return []int32{}, nil
}

// AboutToShow: sempre pede para reler o menu (a lista de sessões esperando muda a toda hora).
func (m *menuMethods) AboutToShow(id int32) (bool, *dbus.Error) {
	m.it.snapshot()
	return true, nil
}

func (m *menuMethods) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	m.it.snapshot()
	return []int32{0}, []int32{}, nil
}
