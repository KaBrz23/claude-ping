//go:build darwin || linux

package sys

// Partes comuns do macOS e do Linux: nome do app, processos desacoplados, instância única,
// aviso no terminal. (Os BSDs usam stub_other.go.)

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
)

var (
	appMu    sync.Mutex
	appName  string // definido por Register neste processo
	appIcon  string
	haveName bool
)

func settingsPath() string { return filepath.Join(core.StateDir(), "sys-app.json") }

type savedApp struct {
	Name string `json:"name"`
	Icon string `json:"icon,omitempty"`
}

// Register guarda o nome do app mostrado nos avisos (padrão "Claude Code") e o ícone.
// O nome também vai para o estado em disco, para o host e o processo de cliques usarem o mesmo.
func Register(icon, name string) {
	appMu.Lock()
	defer appMu.Unlock()
	if name == "" {
		name = DefaultAppName
	}
	appName, appIcon, haveName = name, icon, true
	cur, _ := os.ReadFile(settingsPath())
	var s savedApp
	_ = json.Unmarshal(cur, &s)
	if s.Name == name && s.Icon == icon {
		return
	}
	b, _ := json.Marshal(savedApp{Name: name, Icon: icon})
	_ = os.MkdirAll(filepath.Dir(settingsPath()), 0o755)
	_ = atomicWrite(settingsPath(), b)
}

// AppName é o nome mostrado como remetente do aviso.
func AppName() string {
	appMu.Lock()
	defer appMu.Unlock()
	if haveName && appName != "" {
		return appName
	}
	if b, err := os.ReadFile(settingsPath()); err == nil {
		var s savedApp
		if json.Unmarshal(b, &s) == nil && s.Name != "" {
			return s.Name
		}
	}
	return DefaultAppName
}

func atomicWrite(path string, b []byte) error {
	tmp := path + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

var lookPath = exec.LookPath

// have diz se o programa está no PATH.
func have(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// run executa um comando com limite de tempo e devolve a saída padrão.
func run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	out, err := c.Output()
	return string(out), err
}

// startBg inicia um comando desacoplado (sem stdio, sessão própria) e não espera por ele.
func startBg(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

// GuiExe: no macOS e no Linux só há um executável.
func GuiExe() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	return self
}

// StartDetached reinicia o próprio executável sem stdio e em sessão própria (sobrevive ao hook).
func StartDetached(args ...string) error {
	exe := GuiExe()
	if exe == "" {
		return errors.New("executável não encontrado")
	}
	return startBg(exe, args...)
}

// ---- instância única por arquivo de lock (pid + checagem de vida) ----

func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func lockPath(name string) string {
	return filepath.Join(core.StateDir(), strings.Map(func(c rune) rune {
		if c == '/' || c == '\\' || c == 0 {
			return '_'
		}
		return c
	}, name)+".lock")
}

// lockOwner devolve o pid vivo que segura o lock (0 se livre/obsoleto).
func lockOwner(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	if pid == os.Getpid() || !pidAlive(pid) {
		return 0
	}
	return pid
}

// acquireLock cria o lock com O_EXCL. Lock de processo morto é removido e o pedido repete.
func acquireLock(path string) (release func(), ok bool) {
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	for try := 0; try < 3; try++ {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, _ = f.WriteString(strconv.Itoa(os.Getpid()))
			_ = f.Close()
			return func() {
				// só remove se o lock ainda é nosso
				if b, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(b)) == strconv.Itoa(os.Getpid()) {
					_ = os.Remove(path)
				}
			}, true
		}
		if !errors.Is(err, os.ErrExist) {
			// sem como travar (disco/permissão): não impede o host de rodar
			return func() {}, true
		}
		if lockOwner(path) != 0 {
			return nil, false
		}
		_ = os.Remove(path) // dono morto
	}
	return nil, false
}

// AcquireSingleton garante uma única instância (host) com um arquivo de lock em core.Dir()/state.
func AcquireSingleton(name string) (release func(), ok bool) {
	return acquireLock(lockPath(name))
}

// ---- terminal ----

// TerminalBell escreve OSC 9 + BEL no terminal de controle (/dev/tty). Serve também por SSH.
func TerminalBell(msg string) { _ = writeBell(msg) }

func writeBell(msg string) bool {
	f, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	defer f.Close()
	_, err = f.WriteString(oscBell(msg))
	return err == nil
}

// ---- semelhantes nos dois sistemas ----

// Flash não tem equivalente confiável fora do Windows (macOS: o Dock já sinaliza o aviso).
func Flash(w core.Window) {}

// FocusTab: foco na aba exata não existe de forma portátil; Focus já traz a janela.
func FocusTab(w core.Window, project string) {}

// Away: parado há mais de secs segundos ou tela bloqueada.
func Away(secs int) bool {
	if Locked() {
		return true
	}
	return secs > 0 && UserIdleSecs() >= secs
}

func Prewarm() {}

// PlaySoundFile toca o som de arquivo do aviso, se for esse o caso (o Notify cuida dos sons por nome).
func PlaySoundFile(t Toast) {
	if t.Sound != "" && !t.Silent && IsFilePath(t.Sound) {
		PlayFile(t.Sound)
	}
}

// envGet lê variável de ambiente (injetável nos testes).
func envGet(k string) string { return os.Getenv(k) }

// chainFromProc devolve a cadeia de nomes de processo, do atual para cima.
func chainFromProc(procs map[int]procEntry) []string { return walkChain(procs, os.Getpid()) }
