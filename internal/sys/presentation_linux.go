//go:build linux

package sys

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// Detecção de apresentação no Linux, barata e sem erro (o orçamento do hook é ~100 ms):
//   - inibidor de ociosidade ativo (GNOME IsInhibited(8); PowerManagement.Inhibit.HasInhibit no KDE/Xfce);
//   - X11: a janela ativa está em _NET_WM_STATE_FULLSCREEN (lido com xprop, só se existir).
//
// Wayland puro não expõe a janela ativa de forma portátil: só vale o inibidor.

const presentationBudget = 400 * time.Millisecond

// detectPresentation roda as duas fontes em paralelo, com limite de tempo total.
func detectPresentation() bool {
	if !hasDisplay(envGet) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), presentationBudget)
	defer cancel()
	var wg sync.WaitGroup
	res := make(chan bool, 2)
	wg.Add(2)
	go func() { defer wg.Done(); res <- dbusInhibited(ctx) }()
	go func() { defer wg.Done(); res <- x11Fullscreen(ctx) }()
	go func() { wg.Wait(); close(res) }()
	for {
		select {
		case v, ok := <-res:
			if !ok {
				return false
			}
			if v {
				return true
			}
		case <-ctx.Done():
			return false
		}
	}
}

// dbusInhibited pergunta aos serviços de sessão presentes se há inibidor de ociosidade.
func dbusInhibited(ctx context.Context) bool {
	conn, err := connect(ctx)
	if err != nil {
		return false
	}
	defer conn.Close()
	return inhibitedOn(ctx, conn)
}

func inhibitedOn(ctx context.Context, conn *dbus.Conn) bool {
	var names []string
	if err := conn.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.ListNames", 0).Store(&names); err != nil {
		return false
	}
	for _, t := range inhibitTargets(names) {
		call := conn.Object(t.Name, dbus.ObjectPath(t.Path)).CallWithContext(ctx, t.Method, 0, t.Args...)
		if call.Err == nil && boolReply(call.Body) {
			return true
		}
	}
	return false
}

// x11Fullscreen: janela ativa em tela cheia (X11, via xprop), exceto o terminal do próprio Claude Code.
func x11Fullscreen(ctx context.Context) bool {
	if os.Getenv("DISPLAY") == "" || !have("xprop") {
		return false
	}
	out, err := runCtx(ctx, "xprop", "-root", "_NET_ACTIVE_WINDOW")
	if err != nil {
		return false
	}
	active := parseActiveWindow(out)
	if active == 0 {
		return false
	}
	out, err = runCtx(ctx, "xprop", "-id", "0x"+hex(active), "_NET_WM_STATE", "WM_CLASS")
	if err != nil {
		return false
	}
	fs, class := parseXpropWindow(out)
	return fullscreenIsPresentation(active, parseWindowID(os.Getenv("WINDOWID")), fs, class)
}

func hex(v uint64) string { return strconv.FormatUint(v, 16) }

// runCtx é o run com o contexto do orçamento (xprop pendurado não passa do limite).
func runCtx(ctx context.Context, name string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return string(out), err
}
