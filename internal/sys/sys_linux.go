//go:build linux

package sys

// Linux. Avisos pelo D-Bus (org.freedesktop.Notifications) com godbus; foco por xdotool/wmctrl;
// sem sessão gráfica (SSH, console) o aviso vira OSC 9 no terminal.
//
// Limites conhecidos:
//   - Wayland: não há API portátil para focar/descobrir a janela; Origin/IsFocused/Focus fazem o que dá
//     (XWayland com WINDOWID, ou `code -r` para editores) e o resto devolve "desconhecido".
//   - Apresentação: inibidor de ociosidade ativo (GNOME IsInhibited(8), PowerManagement.Inhibit.HasInhibit
//     no KDE/Xfce) ou, no X11, janela ativa em tela cheia (xprop; o terminal do próprio Claude Code não
//     conta). Não Perturbe: GNOME (show-banners) e KDE (propriedade Inhibited); outros devolvem false.
//   - Cliques nas ações do aviso precisam de um processo vivo: Notify inicia `claude-ping linux-wait`
//     (por até 10 min) só quando o servidor anuncia a capacidade "actions".

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/KaBrz23/claude-ping/internal/core"
)

const GOOS = "linux"

const (
	fdoName  = "org.freedesktop.Notifications"
	fdoPath  = "/org/freedesktop/Notifications"
	fdoIface = "org.freedesktop.Notifications"

	dbusTimeout = 3 * time.Second
	waitMax     = 10 * time.Minute
)

var errNoDisplay = errors.New("sem sessão gráfica e sem terminal para o aviso")

// Notify mostra o aviso no D-Bus; sem tela (ou sem servidor de avisos) cai no terminal.
func Notify(t Toast) error {
	if !hasDisplay(envGet) {
		return bellFallback(t, errNoDisplay)
	}
	if err := notifyDBus(t); err != nil {
		return bellFallback(t, err)
	}
	return nil
}

func bellFallback(t Toast, cause error) error {
	if writeBell(t.Title + ": " + t.Body) {
		return nil
	}
	return cause
}

func connect(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSessionBus(dbus.WithContext(ctx))
}

func notifyDBus(t Toast) error {
	ctx, cancel := context.WithTimeout(context.Background(), dbusTimeout)
	defer cancel()
	conn, err := connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	obj := conn.Object(fdoName, fdoPath)

	var caps []string
	_ = obj.CallWithContext(ctx, fdoIface+".GetCapabilities", 0).Store(&caps)
	spec := buildFdo(t, caps, t.Icon != "" && fileExists(t.Icon))
	markup := false
	for _, c := range caps {
		if c == "body-markup" {
			markup = true
		}
	}

	hints := map[string]dbus.Variant{"urgency": dbus.MakeVariant(spec.Urgency)}
	if spec.ImagePath != "" {
		hints["image-path"] = dbus.MakeVariant(spec.ImagePath)
	}
	if spec.SoundName != "" {
		hints["sound-name"] = dbus.MakeVariant(spec.SoundName)
	}
	actions := spec.Actions
	if actions == nil {
		actions = []string{}
	}

	key := idKey(t.Group, t.Tag)
	store := loadIDs()
	var replaces uint32
	if key != "" {
		replaces = store[key].ID
	}
	var id uint32
	call := obj.CallWithContext(ctx, fdoIface+".Notify", 0,
		AppName(), replaces, spec.ImagePath, stripCtl(t.Title), fdoBody(t, markup),
		actions, hints, spec.Timeout)
	if err := call.Store(&id); err != nil {
		return err
	}
	if key != "" {
		store[key] = idEntry{ID: id, At: time.Now().Unix()}
		saveIDs(store)
	}

	// o servidor não toca o som: toca o do tema freedesktop por conta própria
	if n := soundName(t); n != "" && spec.SoundName == "" {
		if cmd := freedeskSoundCmd(n, have, fileExists); cmd != nil {
			_ = startBg(cmd[0], cmd[1:]...)
		}
	}
	// cliques nas ações só chegam a um processo vivo
	if len(spec.URIs) > 0 {
		_ = StartDetached(waitArgs(id, spec.URIs)...)
	}
	return nil
}

// ---- ids dos avisos (mesma tag substitui; Remove fecha) ----

type idEntry struct {
	ID uint32 `json:"id"`
	At int64  `json:"at"`
}

func idsPath() string { return filepath.Join(core.StateDir(), "notify-ids.json") }

func idKey(group, tag string) string {
	if tag == "" {
		return ""
	}
	return group + "/" + tag
}

func loadIDs() map[string]idEntry {
	m := map[string]idEntry{}
	if b, err := os.ReadFile(idsPath()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	cut := time.Now().Add(-24 * time.Hour).Unix()
	for k, e := range m {
		if e.At < cut {
			delete(m, k)
		}
	}
	return m
}

func saveIDs(m map[string]idEntry) {
	b, err := json.Marshal(m)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(idsPath()), 0o755)
	_ = atomicWrite(idsPath(), b)
}

func closeIDs(ids []uint32) {
	if len(ids) == 0 || !hasDisplay(envGet) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), dbusTimeout)
	defer cancel()
	conn, err := connect(ctx)
	if err != nil {
		return
	}
	defer conn.Close()
	obj := conn.Object(fdoName, fdoPath)
	for _, id := range ids {
		_ = obj.CallWithContext(ctx, fdoIface+".CloseNotification", 0, id).Err
	}
}

// Remove fecha o aviso da tag.
func Remove(tag, group string) {
	key := idKey(group, tag)
	if key == "" {
		return
	}
	store := loadIDs()
	e, ok := store[key]
	if !ok {
		return
	}
	delete(store, key)
	saveIDs(store)
	closeIDs([]uint32{e.ID})
}

// RemoveAllGroup fecha todos os avisos do grupo.
func RemoveAllGroup(group string) {
	store := loadIDs()
	var ids []uint32
	for k, e := range store {
		if strings.HasPrefix(k, group+"/") {
			ids = append(ids, e.ID)
			delete(store, k)
		}
	}
	saveIDs(store)
	closeIDs(ids)
}

// ---- cliques nas ações ----

// signalDone interpreta um sinal do D-Bus: done=true quando o aviso id foi clicado (uri da ação)
// ou fechado (uri vazia). Pura, para testar sem D-Bus.
func signalDone(name string, body []any, id uint32, uris map[string]string) (done bool, uri string) {
	if len(body) < 2 {
		return false, ""
	}
	got, ok := body[0].(uint32)
	if !ok || got != id {
		return false, ""
	}
	switch name {
	case fdoIface + ".ActionInvoked":
		key, _ := body[1].(string)
		return true, uris[key]
	case fdoIface + ".NotificationClosed":
		return true, ""
	}
	return false, ""
}

// waitActions escuta o aviso id até um clique, o fechamento ou 10 minutos.
// Um waiter antigo do mesmo id (aviso substituído pela mesma tag) é encerrado antes.
func waitActions(id uint32, uris map[string]string) {
	if id == 0 || len(uris) == 0 {
		return
	}
	release := takeOver("linux-wait-" + strconv.FormatUint(uint64(id), 10))
	defer release()
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return
	}
	defer conn.Close()
	if err := conn.AddMatchSignal(dbus.WithMatchObjectPath(fdoPath), dbus.WithMatchInterface(fdoIface)); err != nil {
		return
	}
	ch := make(chan *dbus.Signal, 16)
	conn.Signal(ch)
	timer := time.NewTimer(waitMax)
	defer timer.Stop()
	for {
		select {
		case s := <-ch:
			if s == nil {
				return
			}
			if done, uri := signalDone(s.Name, s.Body, id, uris); done {
				if uri != "" {
					runURI(uri)
				}
				return
			}
		case <-timer.C:
			return
		}
	}
}

func runURI(uri string) {
	if OnURI != nil {
		OnURI(uri)
		return
	}
	if exe := GuiExe(); exe != "" {
		_, _ = run(15*time.Second, exe, "uri", uri)
	}
}

// takeOver pega o lock do nome, encerrando antes o dono atual (SIGTERM).
func takeOver(name string) func() {
	path := lockPath(name)
	if owner := lockOwner(path); owner != 0 {
		_ = syscall.Kill(owner, syscall.SIGTERM)
		for i := 0; i < 10 && pidAlive(owner); i++ {
			time.Sleep(50 * time.Millisecond)
		}
		_ = os.Remove(path)
	}
	if rel, ok := acquireLock(path); ok {
		return rel
	}
	return func() {}
}

// ---- som e voz ----

// PlayFile toca um arquivo de som, desacoplado (paplay/pw-play/aplay/ffplay).
func PlayFile(path string) {
	if cmd := fileSoundCmd(path, have); cmd != nil && path != "" {
		_ = startBg(cmd[0], cmd[1:]...)
	}
}

// OpenURI abre uma URI com xdg-open.
func OpenURI(uri string) {
	if uri != "" && have("xdg-open") {
		_ = startBg("xdg-open", uri)
	}
}

// ---- janela de origem ----

// Origin descobre o terminal/editor de onde o Claude Code roda: ambiente (TERM_PROGRAM, WINDOWID,
// WT_SESSION...) e cadeia de processos em /proc. HWND guarda o WINDOWID do X11 (se houver);
// para VS Code/Cursor/Windsurf, Title guarda a pasta do projeto (usada por `code -r`).
func OriginPrompt(project string) (core.Window, []string) { return Origin(project) }

func Origin(project string) (core.Window, []string) {
	procs := map[int]procEntry{}
	pid := os.Getpid()
	for i := 0; i < 20; i++ {
		b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			break
		}
		comm, ppid, ok := parseProcStat(string(b))
		if !ok {
			break
		}
		procs[pid] = procEntry{PPID: ppid, Name: comm}
		if ppid <= 1 {
			break
		}
		pid = ppid
	}
	chain := chainFromProc(procs)
	app := detectApp(envGet, chain)
	w := core.Window{App: app, Exe: app, Shell: shellFromChain(chain), HWND: parseWindowID(os.Getenv("WINDOWID"))}
	switch app {
	case "vscode", "cursor", "windsurf":
		if wd, err := os.Getwd(); err == nil {
			w.Title = wd
		}
	}
	return w, chain
}

// ValidWindow é barata de propósito (sem processo externo): basta ter app ou WINDOWID.
func ValidWindow(w core.Window) bool { return w.HWND != 0 || w.App != "" }

func activeWindow() uint64 {
	if !have("xdotool") {
		return 0
	}
	out, err := run(500*time.Millisecond, "xdotool", "getactivewindow")
	if err != nil {
		return 0
	}
	return parseWindowID(out)
}

// IsFocused compara a janela ativa do X11 com o WINDOWID guardado. Sem X11/xdotool: desconhecido.
func IsFocused(w core.Window, project string) (focused, known bool) {
	if w.HWND == 0 || os.Getenv("DISPLAY") == "" {
		return false, false
	}
	a := activeWindow()
	if a == 0 {
		return false, false
	}
	return a == w.HWND, true
}

var editorCLI = map[string]string{"vscode": "code", "cursor": "cursor", "windsurf": "windsurf"}

// Focus traz a janela para a frente: xdotool, wmctrl; editores reabrem a pasta com `code -r`.
func Focus(w core.Window) bool {
	ok := false
	if cli, isEditor := editorCLI[w.App]; isEditor && strings.HasPrefix(w.Title, "/") && have(cli) {
		if _, err := run(5*time.Second, cli, "-r", w.Title); err == nil {
			ok = true
		}
	}
	if w.HWND != 0 && os.Getenv("DISPLAY") != "" {
		id := strconv.FormatUint(w.HWND, 10)
		switch {
		case have("xdotool"):
			if _, err := run(2*time.Second, "xdotool", "windowactivate", id); err == nil {
				ok = true
			}
		case have("wmctrl"):
			if _, err := run(2*time.Second, "wmctrl", "-ia", fmt.Sprintf("0x%x", w.HWND)); err == nil {
				ok = true
			}
		}
	}
	return ok
}

// ---- ausência e estado do usuário ----

// UserIdleSecs: xprintidle (X11) em segundos; sem ele devolve 0.
func UserIdleSecs() int {
	if !have("xprintidle") || os.Getenv("DISPLAY") == "" {
		return 0
	}
	out, err := run(500*time.Millisecond, "xprintidle")
	if err != nil {
		return 0
	}
	ms, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	if err != nil || ms < 0 {
		return 0
	}
	return int(ms / 1000)
}

// Locked: LockedHint da sessão no logind (melhor esforço).
func Locked() bool {
	if !have("loginctl") {
		return false
	}
	sid := os.Getenv("XDG_SESSION_ID")
	if sid == "" {
		sid = "auto"
	}
	out, err := run(time.Second, "loginctl", "show-session", sid, "-p", "LockedHint")
	if err != nil {
		return false
	}
	return strings.Contains(out, "LockedHint=yes")
}

func desktopIs(name string) bool {
	return strings.Contains(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), name)
}

// UserState: apresentação (inibidor de ociosidade ou tela cheia, ver presentation_linux.go); Não Perturbe
// no GNOME (banners desligados) e no KDE (Inhibited).
func UserState() (presentation, quiet bool) {
	switch {
	case desktopIs("gnome") && have("gsettings"):
		out, err := run(500*time.Millisecond, "gsettings", "get", "org.gnome.desktop.notifications", "show-banners")
		quiet = err == nil && strings.TrimSpace(out) == "false"
	case desktopIs("kde") && hasDisplay(envGet):
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if conn, err := connect(ctx); err == nil {
			defer conn.Close()
			if v, err := conn.Object(fdoName, fdoPath).GetProperty(fdoIface + ".Inhibited"); err == nil {
				b, _ := v.Value().(bool)
				quiet = b
			}
		}
	}
	return detectPresentation(), quiet
}

// Voices lista as vozes do espeak-ng (as de spd-say e piper são escolhidas pelo idioma/ambiente).
func Voices() []Voice {
	bin := "espeak-ng"
	if !have(bin) {
		bin = "espeak"
		if !have(bin) {
			return nil
		}
	}
	out, err := run(3*time.Second, bin, "--voices")
	if err != nil {
		return nil
	}
	return parseEspeakVoices(out)
}

// Speak fala o texto sem bloquear o hook. Ordem: piper (se CLAUDE_PING_PIPER_MODEL apontar
// para um modelo .onnx e houver piper e aplay), spd-say, espeak-ng, espeak. Tudo local.
func Speak(text string, o SpeakOpts) {
	text = stripCtl(text)
	if text == "" {
		return
	}
	if m := os.Getenv("CLAUDE_PING_PIPER_MODEL"); m != "" && fileExists(m) && have("piper") && have("aplay") {
		_ = startBg("sh", "-c", `printf '%s' "$1" | piper --model "$2" --output_raw | aplay -q -r 22050 -f S16_LE -t raw -`, "sh", text, m)
		return
	}
	tag := LangTag(o.Lang)
	switch {
	case have("spd-say"):
		args := []string{"-l", tag, "-r", "5"}
		if o.Voice != "" {
			args = append(args, "-y", o.Voice)
		}
		_ = startBg("spd-say", append(args, "--", text)...)
	case have("espeak-ng"), have("espeak"):
		bin := "espeak-ng"
		if !have(bin) {
			bin = "espeak"
		}
		id := strings.ToLower(tag)
		if v, ok := PickVoice(Voices(), o.Lang, o.Voice); ok {
			id = v.ID
		}
		_ = startBg(bin, "-v", id, "-s", "160", "--", text)
	}
}
