package sys

// Lógica pura (sem tocar o sistema) usada pelas implementações de macOS e Linux.
// Fica sem build tag para ser testada em qualquer sistema, inclusive no Windows.

import (
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// DefaultAppName é o nome de remetente padrão (docs/decisoes.md).
const DefaultAppName = "Claude Code"

// ---- texto do aviso ----

// toastMessage junta corpo, trecho e atribuição em linhas (usado onde o sistema só tem um campo de texto).
func toastMessage(t Toast) string {
	var parts []string
	for _, s := range []string{t.Body, t.Snippet, t.Attr} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n")
}

// stripCtl remove caracteres de controle (menos \n e \t) que quebram scripts, XML e o terminal.
func stripCtl(s string) string {
	return strings.Map(func(c rune) rune {
		if (c < 0x20 && c != '\n' && c != '\t') || c == 0x7f {
			return -1
		}
		return c
	}, s)
}

// soundName devolve o nome de som do sistema, ou "" se não houver som, estiver silenciado ou for arquivo.
func soundName(t Toast) string {
	if t.Silent || t.Sound == "" || IsFilePath(t.Sound) {
		return ""
	}
	return t.Sound
}

// ---- macOS ----

// appleScriptString devolve uma expressão AppleScript de texto literal, com escape correto:
// barra e aspas escapadas; quebras de linha viram "& linefeed &" (um literal não pode ter quebra solta).
func appleScriptString(s string) string {
	s = stripCtl(s)
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	if !strings.Contains(s, "\n") {
		return `"` + s + `"`
	}
	return `"` + strings.ReplaceAll(s, "\n", `" & linefeed & "`) + `"`
}

// osascriptNotification monta o script de `display notification` (plano B sem terminal-notifier).
func osascriptNotification(app string, t Toast) string {
	var b strings.Builder
	b.WriteString("display notification " + appleScriptString(toastMessage(t)))
	b.WriteString(" with title " + appleScriptString(app))
	if t.Title != "" {
		b.WriteString(" subtitle " + appleScriptString(t.Title))
	}
	if s := soundName(t); s != "" {
		b.WriteString(" sound name " + appleScriptString(s))
	}
	return b.String()
}

// shQuote protege um argumento para o shell (aspas simples).
func shQuote(s string) string {
	return `'` + strings.ReplaceAll(s, `'`, `'\''`) + `'`
}

// groupID é o identificador do terminal-notifier (-group): o mesmo id substitui o aviso anterior.
func groupID(group, tag string) string {
	if tag == "" {
		return ""
	}
	if group == "" {
		return tag
	}
	return group + "." + tag
}

// notifierArgs monta os argumentos do terminal-notifier.
// exe é o executável do claude-ping (clique no aviso roda `exe uri <Launch>`); bundle é o app a ativar.
func notifierArgs(app string, t Toast, exe, bundle string, iconExists bool) []string {
	a := []string{"-title", stripCtl(app), "-message", toastMessage(t)}
	if a[3] == "" {
		a[3] = t.Title
	}
	if t.Title != "" && toastMessage(t) != "" {
		a = append(a, "-subtitle", stripCtl(t.Title))
	}
	if g := groupID(t.Group, t.Tag); g != "" {
		a = append(a, "-group", g)
	}
	if iconExists && t.Icon != "" {
		a = append(a, "-contentImage", t.Icon)
	}
	launch := t.Launch
	if launch == "" && len(t.Buttons) > 0 {
		launch = t.Buttons[0].URI
	}
	switch {
	case launch != "" && exe != "":
		a = append(a, "-execute", shQuote(exe)+" uri "+shQuote(launch))
	case bundle != "":
		a = append(a, "-activate", bundle)
	}
	if s := soundName(t); s != "" {
		a = append(a, "-sound", s)
	}
	return a
}

// parseNotifierList lê a saída de `terminal-notifier -list ALL` (TSV com cabeçalho "GroupID ...")
// e devolve os group ids que começam com prefix.
func parseNotifierList(out, prefix string) []string {
	var ids []string
	for i, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if i == 0 && strings.HasPrefix(line, "GroupID") {
			continue
		}
		id := line
		if k := strings.IndexByte(line, '\t'); k >= 0 {
			id = line[:k]
		}
		if id != "" && strings.HasPrefix(id, prefix) {
			ids = append(ids, id)
		}
	}
	return ids
}

var hidIdleRe = regexp.MustCompile(`"HIDIdleTime"\s*=\s*(\d+)`)

// parseHIDIdle lê o HIDIdleTime (nanossegundos) do `ioreg -c IOHIDSystem` e devolve segundos.
func parseHIDIdle(out string) int {
	m := hidIdleRe.FindStringSubmatch(out)
	if m == nil {
		return 0
	}
	ns, err := strconv.ParseUint(m[1], 10, 64)
	if err != nil {
		return 0
	}
	return int(ns / 1_000_000_000)
}

// parseLsappinfoBundle lê `"CFBundleIdentifier"="com.apple.Terminal"` (lsappinfo) e devolve o id.
func parseLsappinfoBundle(out string) string {
	out = strings.TrimSpace(out)
	if k := strings.LastIndexByte(out, '='); k >= 0 {
		out = out[k+1:]
	}
	out = strings.Trim(out, `"' `)
	if out == "" || out == "[ NULL ]" {
		return ""
	}
	return out
}

// bundleIDs: app (chave interna) -> bundle id no macOS.
var bundleIDs = map[string]string{
	"vscode":    "com.microsoft.VSCode",
	"cursor":    "com.todesktop.230313mzl4w4u92",
	"windsurf":  "com.exafunction.windsurf",
	"terminal":  "com.apple.Terminal",
	"iterm":     "com.googlecode.iterm2",
	"wezterm":   "com.github.wez.wezterm",
	"ghostty":   "com.mitchellh.ghostty",
	"warp":      "dev.warp.Warp-Stable",
	"kitty":     "net.kovidgoyal.kitty",
	"alacritty": "org.alacritty",
	"hyper":     "co.zeit.hyper",
}

// appByBundle: bundle id -> app (chave interna), a mesma que o Origin do Windows usa ("vscode", "cursor"...).
func appByBundle(id string) string {
	switch id {
	case "com.microsoft.VSCodeInsiders", "com.vscodium", "com.visualstudio.code.oss":
		return "vscode"
	}
	for app, b := range bundleIDs {
		if b == id {
			return app
		}
	}
	return ""
}

// bundleFromEnv descobre o app (chave e bundle id) onde o terminal roda no macOS.
// __CFBundleIdentifier (posto pelo Launch Services) vence; TERM_PROGRAM é o plano B.
func bundleFromEnv(get func(string) string) (app, bundle string) {
	tp := get("TERM_PROGRAM")
	b := get("__CFBundleIdentifier")
	if b != "" {
		if a := appByBundle(b); a != "" {
			return a, b
		}
	}
	a := appFromTermProgram(tp)
	if tp == "vscode" && get("CURSOR_TRACE_ID") != "" {
		a = "cursor"
	}
	if a != "" {
		return a, bundleIDs[a]
	}
	if b != "" {
		// app desconhecido (outro terminal/editor): guarda o id mesmo assim para ativar
		return strings.ToLower(lastDot(b)), b
	}
	return "", ""
}

func lastDot(s string) string {
	if k := strings.LastIndexByte(s, '.'); k >= 0 {
		return s[k+1:]
	}
	return s
}

// appFromTermProgram traduz TERM_PROGRAM para a chave interna do app.
func appFromTermProgram(tp string) string {
	switch tp {
	case "vscode":
		return "vscode"
	case "Apple_Terminal":
		return "terminal"
	case "iTerm.app":
		return "iterm"
	case "WezTerm":
		return "wezterm"
	case "ghostty":
		return "ghostty"
	case "WarpTerminal":
		return "warp"
	case "Hyper":
		return "hyper"
	case "alacritty":
		return "alacritty"
	case "kitty":
		return "kitty"
	}
	return ""
}

// ---- cadeia de processos ----

// procEntry é um processo da foto (nome do executável e pai).
type procEntry struct {
	PPID int
	Name string // executável (base) ou caminho completo no macOS
}

// parsePS lê `ps -axo pid=,ppid=,comm=` (macOS).
func parsePS(out string) map[int]procEntry {
	m := map[int]procEntry{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		pid, e1 := strconv.Atoi(f[0])
		ppid, e2 := strconv.Atoi(f[1])
		if e1 != nil || e2 != nil {
			continue
		}
		// comm pode ter espaços ("Visual Studio Code Helper"): o resto da linha
		rest := strings.TrimSpace(line)
		rest = strings.TrimSpace(strings.TrimPrefix(rest, f[0]))
		rest = strings.TrimSpace(strings.TrimPrefix(rest, f[1]))
		m[pid] = procEntry{PPID: ppid, Name: rest}
	}
	return m
}

// parseProcStat lê /proc/<pid>/stat: "pid (comm) S ppid ...". comm pode ter espaços e parênteses.
func parseProcStat(s string) (comm string, ppid int, ok bool) {
	l := strings.IndexByte(s, '(')
	r := strings.LastIndexByte(s, ')')
	if l < 0 || r < l {
		return "", 0, false
	}
	comm = s[l+1 : r]
	f := strings.Fields(s[r+1:])
	if len(f) < 2 {
		return "", 0, false
	}
	p, err := strconv.Atoi(f[1])
	if err != nil {
		return "", 0, false
	}
	return comm, p, true
}

// walkChain sobe a cadeia de pais a partir de start (no máximo 20 níveis) e devolve os nomes
// (base do executável, sem a extensão .app) do mais novo para o mais velho.
func walkChain(procs map[int]procEntry, start int) []string {
	var chain []string
	seen := map[int]bool{}
	pid := start
	for i := 0; i < 20; i++ {
		e, ok := procs[pid]
		if !ok || seen[pid] {
			break
		}
		seen[pid] = true
		chain = append(chain, procBase(e.Name))
		if e.PPID <= 1 {
			break
		}
		pid = e.PPID
	}
	return chain
}

// procBase: "/Applications/Visual Studio Code.app/Contents/MacOS/Electron" -> "Electron";
// "-zsh" (shell de login) -> "zsh".
func procBase(name string) string {
	name = strings.TrimSpace(name)
	b := filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	b = strings.TrimPrefix(b, "-")
	if b == "." || b == "/" {
		return name
	}
	return b
}

// shellFromChain acha o primeiro shell conhecido na cadeia (pula o próprio processo).
func shellFromChain(chain []string) string {
	for i, n := range chain {
		if i == 0 {
			continue
		}
		switch strings.ToLower(n) {
		case "bash", "zsh", "fish", "sh", "dash", "ksh", "nu", "elvish", "xonsh":
			return strings.ToLower(n)
		case "pwsh", "powershell":
			return "powershell"
		}
	}
	return ""
}

// appByProcess: nome do processo -> app (chave interna) para terminais e editores comuns.
var appByProcess = map[string]string{
	"code": "vscode", "code-insiders": "vscode", "codium": "vscode", "electron": "",
	"cursor": "cursor", "windsurf": "windsurf",
	"gnome-terminal-server": "gnome-terminal", "gnome-terminal-": "gnome-terminal", // comm do Linux é cortado em 15 letras
	"konsole": "konsole", "kitty": "kitty", "alacritty": "alacritty", "wezterm-gui": "wezterm",
	"xterm": "xterm", "tilix": "tilix", "terminator": "terminator", "ghostty": "ghostty",
	"foot": "foot", "xfce4-terminal": "xfce4-terminal", "lxterminal": "lxterminal",
	"mate-terminal": "mate-terminal", "ptyxis": "ptyxis", "kgx": "console", "st": "st",
	"urxvt": "urxvt", "terminology": "terminology", "sakura": "sakura", "guake": "guake",
}

// appFromChain acha o primeiro terminal/editor conhecido na cadeia.
func appFromChain(chain []string) string {
	for _, n := range chain {
		l := strings.ToLower(n)
		if a, ok := appByProcess[l]; ok && a != "" {
			return a
		}
	}
	return ""
}

// detectApp junta TERM_PROGRAM, variáveis do editor e a cadeia de processos numa chave de app.
// Cursor e Windsurf também anunciam TERM_PROGRAM=vscode, por isso a cadeia/variável corrigem.
func detectApp(get func(string) string, chain []string) string {
	app := appFromTermProgram(get("TERM_PROGRAM"))
	if app == "vscode" || app == "" {
		if get("CURSOR_TRACE_ID") != "" {
			return "cursor"
		}
		if a := appFromChain(chain); a == "cursor" || a == "windsurf" {
			return a
		}
	}
	if app != "" {
		return app
	}
	if a := appFromChain(chain); a != "" {
		return a
	}
	if get("KITTY_WINDOW_ID") != "" {
		return "kitty"
	}
	if get("WT_SESSION") != "" {
		return "wt" // WSL dentro do Windows Terminal
	}
	return ""
}

// parseWindowID lê WINDOWID/saída do xdotool: decimal ou 0x hexadecimal.
func parseWindowID(s string) uint64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	base := 10
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		s, base = s[2:], 16
	}
	v, err := strconv.ParseUint(s, base, 64)
	if err != nil {
		return 0
	}
	return v
}

// ---- terminal ----

// oscBell monta o OSC 9 (aviso do terminal) + BEL, sem caracteres de controle no texto.
func oscBell(msg string) string {
	msg = strings.Map(func(c rune) rune {
		if c < 0x20 || c == 0x7f {
			return ' '
		}
		return c
	}, msg)
	return "\x1b]9;" + msg + "\x07"
}

// ---- Linux (freedesktop) ----

// hasDisplay diz se há sessão gráfica (X11 ou Wayland); sem ela (SSH, console) o aviso cai no terminal.
func hasDisplay(get func(string) string) bool {
	return get("DISPLAY") != "" || get("WAYLAND_DISPLAY") != ""
}

// fdoSpec é o que vai nos parâmetros de Notify (tipos simples; o sys_linux.go converte para dbus).
type fdoSpec struct {
	Urgency   byte
	ImagePath string
	SoundName string
	Timeout   int32
	Actions   []string          // pares id, rótulo
	URIs      map[string]string // id da ação -> URI
}

// buildFdo calcula urgência, imagem, som e ações do aviso conforme as capacidades do servidor.
func buildFdo(t Toast, caps []string, iconExists bool) fdoSpec {
	has := func(c string) bool {
		for _, x := range caps {
			if x == c {
				return true
			}
		}
		return false
	}
	s := fdoSpec{Urgency: 1, Timeout: -1, URIs: map[string]string{}}
	if t.Urgent {
		s.Urgency, s.Timeout = 2, 0
	}
	if iconExists && t.Icon != "" {
		s.ImagePath = t.Icon
	}
	if n := soundName(t); n != "" && has("sound") {
		s.SoundName = n
	}
	if has("actions") {
		if t.Launch != "" {
			s.Actions = append(s.Actions, "default", "")
			s.URIs["default"] = t.Launch
		}
		for i, b := range t.Buttons {
			if b.URI == "" || b.Label == "" {
				continue
			}
			id := "b" + strconv.Itoa(i)
			s.Actions = append(s.Actions, id, b.Label)
			s.URIs[id] = b.URI
		}
	}
	return s
}

// fdoEscape escapa o corpo quando o servidor interpreta marcação (&, <, >).
func fdoEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(stripCtl(s))
}

// fdoBody monta o corpo; com "body-markup" o texto é escapado.
func fdoBody(t Toast, markup bool) string {
	b := toastMessage(t)
	if markup {
		return fdoEscape(b)
	}
	return stripCtl(b)
}

// waitArgs codifica as ações para o processo `linux-wait`: <id> <acao>=<uri>...
func waitArgs(id uint32, uris map[string]string) []string {
	a := []string{"linux-wait", strconv.FormatUint(uint64(id), 10)}
	keys := make([]string, 0, len(uris))
	for k := range uris {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		a = append(a, k+"="+uris[k])
	}
	return a
}

// ParseWaitArgs decodifica os argumentos de `claude-ping linux-wait` (depois do nome do comando):
// <id> <acao>=<uri>... Um argumento sem "=" é tratado como a URI de todas as ações.
func ParseWaitArgs(args []string) (id uint32, uris map[string]string, ok bool) {
	if len(args) < 2 {
		return 0, nil, false
	}
	n, err := strconv.ParseUint(args[0], 10, 32)
	if err != nil || n == 0 {
		return 0, nil, false
	}
	uris = map[string]string{}
	for _, a := range args[1:] {
		if k := strings.IndexByte(a, '='); k > 0 && !strings.Contains(a[:k], ":") {
			uris[a[:k]] = a[k+1:]
		} else {
			uris["default"], uris["open"] = a, a
		}
	}
	return uint32(n), uris, true
}

// freedeskSoundCmd escolhe o comando para tocar um som do tema freedesktop (nome) sem ajuda do servidor.
func freedeskSoundCmd(name string, have func(string) bool, exists func(string) bool) []string {
	if name == "" {
		return nil
	}
	if have("canberra-gtk-play") {
		return []string{"canberra-gtk-play", "-i", name}
	}
	f := "/usr/share/sounds/freedesktop/stereo/" + name + ".oga"
	if exists(f) {
		for _, p := range []string{"paplay", "pw-play"} {
			if have(p) {
				return []string{p, f}
			}
		}
	}
	return nil
}

// fileSoundCmd escolhe o player de arquivo de som.
func fileSoundCmd(path string, have func(string) bool) []string {
	for _, p := range []string{"paplay", "pw-play", "aplay", "ffplay"} {
		if have(p) {
			switch p {
			case "aplay":
				return []string{p, "-q", path}
			case "ffplay":
				return []string{p, "-nodisp", "-autoexit", "-loglevel", "quiet", path}
			}
			return []string{p, path}
		}
	}
	return nil
}

// ---- espera por cliques (só faz algo no Linux; nos outros sistemas é no-op) ----

// OnURI é chamada quando o usuário clica numa ação do aviso (Linux). O app liga isto a app.HandleURI;
// se ficar nil, o processo roda `<claude-ping> uri <uri>`.
var OnURI func(string)

// WaitActions fica escutando ActionInvoked/NotificationClosed do aviso id por até 10 minutos e
// chama OnURI com a URI da ação clicada. Bloqueia; roda no processo `linux-wait`.
func WaitActions(id uint32, uris map[string]string) { waitActions(id, uris) }

// WaitAndRun é WaitActions com uma única URI para qualquer ação (corpo ou botão).
func WaitAndRun(id uint32, uri string) {
	WaitActions(id, map[string]string{"default": uri, "open": uri})
}

// RunWaiter executa o comando `claude-ping linux-wait <id> <acao>=<uri>...` (args depois do nome do comando).
func RunWaiter(args []string) {
	if id, uris, ok := ParseWaitArgs(args); ok {
		WaitActions(id, uris)
	}
}

// ---- Não Perturbe e apresentação (parte pura; a leitura do Windows fica em win32_windows.go) ----

// Níveis do Não Perturbe: o Windows 11 guarda 0 (desligado), 1 (só prioridade) ou 2 (só alarmes).
const (
	DNDUnknown  = -1
	DNDOff      = 0
	DNDPriority = 1
	DNDAlarms   = 2
)

// dndLevelFromWnf traduz o resultado de NtQueryWnfStateData. status != 0 (NTSTATUS de erro) = desconhecido;
// estado nunca publicado (tamanho 0) = ninguém ligou o Não Perturbe nesta sessão = desligado.
func dndLevelFromWnf(status, size, val uint32) int {
	if status != 0 {
		return DNDUnknown
	}
	if size < 4 {
		return DNDOff
	}
	switch {
	case val == 0:
		return DNDOff
	case val == 1:
		return DNDPriority
	}
	return DNDAlarms
}

// presentationFromUNS: valores do SHQueryUserNotificationState que significam "não interrompa":
// 2 QUNS_BUSY (tela cheia), 3 QUNS_RUNNING_D3D_FULL_SCREEN, 4 QUNS_PRESENTATION_MODE.
// O 6 (QUNS_QUIET_TIME) NÃO é o Não Perturbe: é a primeira hora depois de instalar o Windows.
func presentationFromUNS(s uint32) bool { return s == 2 || s == 3 || s == 4 }
