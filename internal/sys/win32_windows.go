//go:build windows

package sys

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/KaBrz23/claude-ping/internal/core"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	ntdll    = windows.NewLazySystemDLL("ntdll.dll")
	winmm    = windows.NewLazySystemDLL("winmm.dll")

	pEnumWindows       = user32.NewProc("EnumWindows")
	pGetWindowThreadPI = user32.NewProc("GetWindowThreadProcessId")
	pIsWindowVisible   = user32.NewProc("IsWindowVisible")
	pIsWindow          = user32.NewProc("IsWindow")
	pIsIconic          = user32.NewProc("IsIconic")
	pShowWindow        = user32.NewProc("ShowWindow")
	pGetWindow         = user32.NewProc("GetWindow")
	pGetWindowTextW    = user32.NewProc("GetWindowTextW")
	pGetClassNameW     = user32.NewProc("GetClassNameW")
	pGetForeground     = user32.NewProc("GetForegroundWindow")
	pSetForeground     = user32.NewProc("SetForegroundWindow")
	pAllowSetFG        = user32.NewProc("AllowSetForegroundWindow")
	pKeybdEvent        = user32.NewProc("keybd_event")
	pFlashWindowEx     = user32.NewProc("FlashWindowEx")
	pGetLastInputInfo  = user32.NewProc("GetLastInputInfo")
	pOpenInputDesktop  = user32.NewProc("OpenInputDesktop")
	pCloseDesktop      = user32.NewProc("CloseDesktop")
	pGetWindowLongW    = user32.NewProc("GetWindowLongW")
	pGetTickCount      = kernel32.NewProc("GetTickCount")
	pSHQueryUNS        = shell32.NewProc("SHQueryUserNotificationState")
	pPlaySoundW        = winmm.NewProc("PlaySoundW")
	pGetUserDefLocale  = kernel32.NewProc("GetUserDefaultLocaleName")
)

func init() {
	core.LocaleHook = func() string {
		var buf [85]uint16
		r, _, _ := pGetUserDefLocale.Call(uintptr(unsafe.Pointer(&buf[0])), 85)
		if r == 0 {
			return ""
		}
		return windows.UTF16ToString(buf[:])
	}
}

// ---- processos ----

type procInfo struct {
	PID, PPID uint32
	Exe       string // minúsculo, sem caminho
}

func snapshot() (map[uint32]procInfo, map[uint32][]uint32) {
	procs := map[uint32]procInfo{}
	kids := map[uint32][]uint32{}
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return procs, kids
	}
	defer windows.CloseHandle(h)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if windows.Process32First(h, &pe) != nil {
		return procs, kids
	}
	for {
		name := strings.ToLower(windows.UTF16ToString(pe.ExeFile[:]))
		procs[pe.ProcessID] = procInfo{PID: pe.ProcessID, PPID: pe.ParentProcessID, Exe: name}
		kids[pe.ParentProcessID] = append(kids[pe.ParentProcessID], pe.ProcessID)
		if windows.Process32Next(h, &pe) != nil {
			break
		}
	}
	return procs, kids
}

// ---- janelas ----

type winInfo struct {
	HWND    uintptr
	PID     uint32
	Visible bool
	Owner   uintptr
	Title   string
	Class   string
	Tool    bool
}

func enumWindows() []winInfo {
	var out []winInfo
	cb := syscall.NewCallback(func(h uintptr, _ uintptr) uintptr {
		var pid uint32
		pGetWindowThreadPI.Call(h, uintptr(unsafe.Pointer(&pid)))
		vis, _, _ := pIsWindowVisible.Call(h)
		own, _, _ := pGetWindow.Call(h, 4) // GW_OWNER
		var tb [256]uint16
		n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&tb[0])), 256)
		var cb2 [128]uint16
		pGetClassNameW.Call(h, uintptr(unsafe.Pointer(&cb2[0])), 128)
		ex, _, _ := pGetWindowLongW.Call(h, uintptr(0xFFFFFFEC)) // GWL_EXSTYLE (-20)
		out = append(out, winInfo{HWND: h, PID: pid, Visible: vis != 0, Owner: own,
			Title: windows.UTF16ToString(tb[:n]), Class: windows.UTF16ToString(cb2[:]), Tool: ex&0x80 != 0})
		return 1
	})
	pEnumWindows.Call(cb, 0)
	return out
}

func mainWindows(ws []winInfo, pid uint32) []winInfo {
	var r []winInfo
	for _, w := range ws {
		if w.PID == pid && w.Visible && w.Owner == 0 && !w.Tool && w.Title != "" {
			r = append(r, w)
		}
	}
	return r
}

func pickByTitle(c []winInfo, project string) winInfo {
	if project != "" {
		for _, w := range c {
			if strings.Contains(strings.ToLower(w.Title), strings.ToLower(project)) {
				return w
			}
		}
	}
	return c[0]
}

var shellNames = map[string]string{
	"cmd.exe": "cmd", "powershell.exe": "powershell", "pwsh.exe": "powershell",
	"bash.exe": "bash", "sh.exe": "bash", "zsh.exe": "bash", "wsl.exe": "wsl", "nu.exe": "nu",
}

var appByExe = map[string]string{
	"code.exe": "vscode", "code - insiders.exe": "vscode", "cursor.exe": "cursor", "windsurf.exe": "windsurf",
	"windowsterminal.exe": "wt", "wt.exe": "wt", "mintty.exe": "mintty", "wezterm-gui.exe": "wezterm",
	"alacritty.exe": "alacritty", "tabby.exe": "tabby", "conemu64.exe": "conemu", "conemu.exe": "conemu",
	"idea64.exe": "IntelliJ", "pycharm64.exe": "PyCharm", "webstorm64.exe": "WebStorm", "rider64.exe": "Rider",
	"goland64.exe": "GoLand", "clion64.exe": "CLion", "phpstorm64.exe": "PhpStorm", "datagrip64.exe": "DataGrip",
	"rubymine64.exe": "RubyMine", "studio64.exe": "Android Studio", "fleet.exe": "Fleet", "zed.exe": "Zed",
	"hyper.exe": "hyper", "devenv.exe": "Visual Studio", "conhost.exe": "conhost", "openconsole.exe": "conhost",
}

// Origin descobre a janela de onde esta execução (via Claude Code) foi iniciada.
// Uma única foto dos processos; sobe pelos pais. Se a cadeia do Windows quebrou
// (processo pai do MSYS já saiu), devolve o que achou (pode ser vazio).
func Origin(project string) (core.Window, []string) { return origin(project, false) }

// OriginPrompt: como Origin, mas chamado quando o usuário acabou de enviar um pedido; nesse instante
// a janela em primeiro plano é, quase certamente, a da sessão (resolve várias janelas do mesmo
// programa e correntes de processos quebradas, como o mintty do Git Bash).
func OriginPrompt(project string) (core.Window, []string) { return origin(project, true) }

var (
	pAttachConsole    = kernel32.NewProc("AttachConsole")
	pFreeConsole      = kernel32.NewProc("FreeConsole")
	pGetConsoleWindow = kernel32.NewProc("GetConsoleWindow")
)

// consoleWindowOf devolve a janela visível do console de um processo (via AttachConsole).
func consoleWindowOf(ws []winInfo, pid uint32) (winInfo, bool) {
	pFreeConsole.Call()
	r, _, _ := pAttachConsole.Call(uintptr(pid))
	if r == 0 {
		return winInfo{}, false
	}
	h, _, _ := pGetConsoleWindow.Call()
	pFreeConsole.Call()
	if h == 0 {
		return winInfo{}, false
	}
	for _, w := range ws {
		if w.HWND == h {
			if w.Owner != 0 { // pseudo-console: a dona é a janela do terminal
				for _, c := range ws {
					if c.HWND == w.Owner && c.Visible {
						return c, true
					}
				}
				return winInfo{}, false
			}
			if w.Visible {
				return w, true
			}
		}
	}
	return winInfo{}, false
}

func origin(project string, atPrompt bool) (core.Window, []string) {
	procs, kids := snapshot()
	ws := enumWindows()
	var chain []string
	var shell string
	pid := uint32(os.Getpid())
	seen := map[uint32]bool{}
	var found winInfo
	var foundExe string
	for i := 0; i < 20; i++ {
		pi, ok := procs[pid]
		if !ok || seen[pid] {
			chain = append(chain, "?")
			break
		}
		seen[pid] = true
		chain = append(chain, strings.TrimSuffix(pi.Exe, ".exe"))
		if s, ok := shellNames[pi.Exe]; ok && shell == "" && i > 0 {
			shell = s
		}
		if i > 0 {
			// 1) pseudo-console do ConPTY: a janela fantasma tem como dona a janela do terminal
			if pi.Exe == "openconsole.exe" || pi.Exe == "conhost.exe" {
				for _, w := range ws {
					if w.PID == pi.PID && w.Owner != 0 {
						for _, c := range ws {
							if c.HWND == w.Owner && c.Visible {
								found, foundExe = c, procs[c.PID].Exe
							}
						}
					}
				}
				if found.HWND == 0 {
					if c := mainWindows(ws, pi.PID); len(c) > 0 {
						found, foundExe = c[0], pi.Exe
					}
				}
			}
			// 2) janela principal do próprio processo
			if found.HWND == 0 {
				if c := mainWindows(ws, pi.PID); len(c) > 0 {
					found, foundExe = pickByTitle(c, project), pi.Exe
				}
			}
			// 3) shell de console clássico: a janela é do conhost filho
			if found.HWND == 0 {
				if _, isShell := shellNames[pi.Exe]; isShell {
					for _, k := range kids[pi.PID] {
						if procs[k].Exe == "conhost.exe" {
							if c := mainWindows(ws, k); len(c) > 0 {
								found, foundExe = c[0], "conhost.exe"
							}
						}
					}
				}
			}
			if found.HWND == 0 {
				if _, isShell := shellNames[pi.Exe]; isShell {
					if c, ok := consoleWindowOf(ws, pi.PID); ok {
						found, foundExe = c, procs[c.PID].Exe
						if foundExe == "" {
							foundExe = "conhost.exe"
						}
					}
				}
			}
			if found.HWND != 0 {
				break
			}
		}
		if pi.PPID == 0 {
			break
		}
		pid = pi.PPID
	}
	if found.HWND == 0 && os.Getenv("TERM_PROGRAM") == "mintty" {
		// mintty se desacopla do processo que o abriu: a corrente do Windows quebra. Acha pela classe.
		fh, _ := foreground()
		var cands []winInfo
		for _, c := range ws {
			if c.Class == "mintty" && c.Visible {
				cands = append(cands, c)
				if c.HWND == fh {
					cands = []winInfo{c}
					break
				}
			}
		}
		if len(cands) >= 1 && (len(cands) == 1 || !atPrompt) {
			found, foundExe = cands[0], "mintty.exe"
		}
	}
	if atPrompt {
		fh, fpid := foreground()
		for _, c := range ws {
			if c.HWND != fh || !c.Visible {
				continue
			}
			fexe := procs[fpid].Exe
			if found.HWND == 0 && appByExe[fexe] != "" && fexe != "conhost.exe" && fexe != "openconsole.exe" {
				found, foundExe = c, fexe // corrente quebrada: adota a janela da frente
			} else if found.HWND != 0 && found.PID == fpid {
				found = c // mesma aplicação com várias janelas: a da frente é a certa
			}
		}
	}
	w := core.Window{Shell: shell}
	if found.HWND != 0 {
		w.HWND = uint64(found.HWND)
		w.PID = found.PID
		w.Title = found.Title
		w.Exe = strings.TrimSuffix(foundExe, ".exe")
		if a, ok := appByExe[foundExe]; ok {
			w.App = a
		} else if sh, isShell := shellNames[foundExe]; isShell {
			w.App = "conhost" // console clássico: o rótulo vem do shell
			if w.Shell == "" {
				w.Shell = sh
			}
		} else {
			w.App = strings.TrimSuffix(foundExe, ".exe")
		}
		if w.App == "conhost" {
			w.App = "conhost"
		}
	}
	return w, chain
}

func hwndValid(w core.Window) bool {
	if w.HWND == 0 {
		return false
	}
	r, _, _ := pIsWindow.Call(uintptr(w.HWND))
	if r == 0 {
		return false
	}
	var pid uint32
	pGetWindowThreadPI.Call(uintptr(w.HWND), uintptr(unsafe.Pointer(&pid)))
	return w.PID == 0 || pid == w.PID
}

// ValidWindow: a janela guardada ainda existe e é do mesmo processo?
func ValidWindow(w core.Window) bool { return hwndValid(w) }

func foreground() (uintptr, uint32) {
	h, _, _ := pGetForeground.Call()
	var pid uint32
	pGetWindowThreadPI.Call(h, uintptr(unsafe.Pointer(&pid)))
	return h, pid
}

// IsFocused diz se a janela da sessão está na frente (para VS Code/Cursor, também confere o título do projeto).
func IsFocused(w core.Window, project string) (focused, known bool) {
	if !hwndValid(w) {
		return false, false
	}
	h, _ := foreground()
	return h == uintptr(w.HWND), true
}

// Focus traz a janela para a frente (truque da tecla Alt libera a troca de foco).
func Focus(w core.Window) bool {
	if !hwndValid(w) {
		return false
	}
	h := uintptr(w.HWND)
	pAllowSetFG.Call(^uintptr(0)) // ASFW_ANY
	if r, _, _ := pIsIconic.Call(h); r != 0 {
		pShowWindow.Call(h, 9) // SW_RESTORE
	}
	pKeybdEvent.Call(0x12, 0, 0, 0)
	pKeybdEvent.Call(0x12, 0, 2, 0)
	r, _, _ := pSetForeground.Call(h)
	return r != 0
}

// Flash pisca o botão da janela na barra de tarefas até ela ir para a frente.
func Flash(w core.Window) {
	if !hwndValid(w) {
		return
	}
	type flashInfo struct {
		Size    uint32
		HWND    uintptr
		Flags   uint32
		Count   uint32
		Timeout uint32
	}
	fi := flashInfo{HWND: uintptr(w.HWND), Flags: 3 | 0xC, Count: 0} // ALL | TIMERNOFG
	fi.Size = uint32(unsafe.Sizeof(fi))
	pFlashWindowEx.Call(uintptr(unsafe.Pointer(&fi)))
}

// UserIdleSecs: segundos sem teclado/mouse.
func UserIdleSecs() int {
	type lii struct{ Size, Time uint32 }
	l := lii{Size: 8}
	r, _, _ := pGetLastInputInfo.Call(uintptr(unsafe.Pointer(&l)))
	if r == 0 {
		return 0
	}
	now, _, _ := pGetTickCount.Call()
	return int((uint32(now) - l.Time) / 1000)
}

// Locked: a mesa de entrada não é acessível (tela bloqueada).
func Locked() bool {
	h, _, _ := pOpenInputDesktop.Call(0, 0, 0x100)
	if h == 0 {
		return true
	}
	pCloseDesktop.Call(h)
	return false
}

// UserState: presentation = tela cheia/modo apresentação (SHQueryUserNotificationState);
// quiet = Não Perturbe/Assistente de foco ligado (WNF, ver DNDLevel). O valor 6 do SHQueryUserNotificationState
// (QUNS_QUIET_TIME) é só a "primeira hora após a instalação" do Windows, não o Não Perturbe: não conta.
func UserState() (presentation, quiet bool) {
	var s uint32
	r, _, _ := pSHQueryUNS.Call(uintptr(unsafe.Pointer(&s)))
	if r == 0 {
		presentation = presentationFromUNS(s)
	}
	return presentation, DNDLevel() > DNDOff
}

// wnfQuietHours é o WNF_SHEL_QUIETHOURS_ACTIVE_PROFILE_CHANGED: o perfil ativo do Não Perturbe do Windows 11.
const wnfQuietHours uint64 = 0x0D83063EA3BF1C75

var pNtQueryWnfStateData = ntdll.NewProc("NtQueryWnfStateData")

// DNDLevel lê o Não Perturbe do Windows: DNDOff, DNDPriority (só prioridade), DNDAlarms (só alarmes)
// ou DNDUnknown se o Windows não responder.
func DNDLevel() int {
	if pNtQueryWnfStateData.Find() != nil {
		return DNDUnknown
	}
	name := wnfQuietHours
	var stamp uint32
	var val uint32
	size := uint32(4)
	r, _, _ := pNtQueryWnfStateData.Call(uintptr(unsafe.Pointer(&name)), 0, 0,
		uintptr(unsafe.Pointer(&stamp)), uintptr(unsafe.Pointer(&val)), uintptr(unsafe.Pointer(&size)))
	return dndLevelFromWnf(uint32(r), size, val)
}

// Away: parado há mais de awaySecs ou tela bloqueada.
func Away(awaySecs int) bool {
	if Locked() {
		return true
	}
	return awaySecs > 0 && UserIdleSecs() >= awaySecs
}

// PlayFile toca um arquivo .wav (bloqueia até terminar, máx. alguns segundos).
func PlayFile(path string) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	pPlaySoundW.Call(uintptr(unsafe.Pointer(p)), 0, 0x20000|0x2) // SND_FILENAME|SND_NODEFAULT
}

// ---- registro do app (AUMID + protocolo) ----

func GuiExe() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	if strings.Contains(filepath.Base(self), "-gui") {
		return self
	}
	g := strings.TrimSuffix(self, ".exe") + "-gui.exe"
	if _, err := os.Stat(g); err == nil {
		return g
	}
	return self
}

func regGet(k registry.Key, name string) string {
	v, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return v
}

// Register garante o AUMID (nome/ícone do aviso) e o protocolo claude-ping:.
// Só escreve se mudou (caminho do plugin muda a cada versão).
func Register(iconPath, name string) {
	AppID = appIDFor(name)
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+AppID, registry.SET_VALUE|registry.QUERY_VALUE)
	if err == nil {
		if regGet(k, "IconUri") != iconPath || regGet(k, "DisplayName") != name {
			_ = k.SetStringValue("DisplayName", name)
			_ = k.SetStringValue("IconUri", iconPath)
			_ = k.SetStringValue("IconBackgroundColor", "00FFFFFF")
		}
		k.Close()
	}
	cmd := `"` + GuiExe() + `" uri "%1"`
	ck, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\claude-ping\shell\open\command`, registry.QUERY_VALUE)
	if err == nil {
		cur := regGet(ck, "")
		ck.Close()
		if cur == cmd {
			return
		}
	}
	if pk, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\claude-ping`, registry.SET_VALUE); err == nil {
		_ = pk.SetStringValue("", "URL:Claude Ping")
		_ = pk.SetStringValue("URL Protocol", "")
		pk.Close()
	}
	if c, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\claude-ping\shell\open\command`, registry.SET_VALUE); err == nil {
		_ = c.SetStringValue("", cmd)
		c.Close()
	}
}

// StartDetached inicia o próprio executável (GUI) sem janela e desacoplado.
func StartDetached(args ...string) error {
	c := exec.Command(GuiExe(), args...)
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008 | 0x00000200 | 0x08000000, HideWindow: true} // DETACHED | NEW_PROCESS_GROUP | NO_WINDOW
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

// OpenURI abre uma URI (vscode://, https://...) pelo shell.
func OpenURI(uri string) {
	p, _ := windows.UTF16PtrFromString(uri)
	v, _ := windows.UTF16PtrFromString("open")
	_ = windows.ShellExecute(0, v, p, nil, nil, 1)
}

// Mutex nomeado para instância única (host/bandeja).
func AcquireSingleton(name string) (release func(), ok bool) {
	n, _ := windows.UTF16PtrFromString("Local\\" + name)
	h, err := windows.CreateMutex(nil, false, n)
	if err != nil { // ERROR_ALREADY_EXISTS devolve handle + erro
		if h != 0 {
			windows.CloseHandle(h)
		}
		return nil, false
	}
	return func() { windows.CloseHandle(h) }, true
}

// FocusTab: foco na aba exata (melhor esforço; implementado na fase da bandeja).
func FocusTab(w core.Window, project string) { focusTabImpl(w, project) }
