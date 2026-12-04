//go:build darwin || linux

package sys

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

func tempDir(t *testing.T) {
	t.Helper()
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
}

func TestAcquireSingleton(t *testing.T) {
	tempDir(t)
	rel, ok := AcquireSingleton("host-test")
	if !ok {
		t.Fatal("primeira aquisição deveria funcionar")
	}
	// o lock é do nosso próprio pid: um segundo pedido no mesmo processo é tratado como dono morto/reaproveitável
	rel()
	if _, err := os.Stat(lockPath("host-test")); !os.IsNotExist(err) {
		t.Error("release deveria remover o lock")
	}
	rel2, ok := AcquireSingleton("host-test")
	if !ok {
		t.Fatal("depois do release deveria funcionar")
	}
	rel2()
}

func TestSingletonOtherLiveOwner(t *testing.T) {
	tempDir(t)
	// pid 1 está vivo (ou, sem permissão, EPERM = vivo): outro dono vivo bloqueia
	p := lockPath("host-live")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := AcquireSingleton("host-live"); ok {
		t.Error("lock de processo vivo deveria bloquear")
	}
}

func TestSingletonStaleLock(t *testing.T) {
	tempDir(t)
	p := lockPath("host-stale")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	// pid improvável de existir
	if err := os.WriteFile(p, []byte("2147483646"), 0o600); err != nil {
		t.Fatal(err)
	}
	rel, ok := AcquireSingleton("host-stale")
	if !ok {
		t.Fatal("lock de processo morto deveria ser retomado")
	}
	b, _ := os.ReadFile(p)
	if string(b) != strconv.Itoa(os.Getpid()) {
		t.Errorf("lock = %q", b)
	}
	rel()
}

func TestRegisterAndAppName(t *testing.T) {
	tempDir(t)
	appMu.Lock()
	haveName, appName = false, ""
	appMu.Unlock()
	if AppName() != DefaultAppName {
		t.Errorf("padrão = %q", AppName())
	}
	Register("/i.png", "Meu Ping")
	if AppName() != "Meu Ping" {
		t.Errorf("AppName = %q", AppName())
	}
	// outro processo (var zerada) lê do disco
	appMu.Lock()
	haveName, appName = false, ""
	appMu.Unlock()
	if AppName() != "Meu Ping" {
		t.Errorf("do disco = %q", AppName())
	}
	Register("", "")
	if AppName() != DefaultAppName {
		t.Errorf("nome vazio volta ao padrão: %q", AppName())
	}
	if _, err := os.Stat(filepath.Join(core.StateDir(), "sys-app.json")); err != nil {
		t.Error(err)
	}
}

func TestGuiExeAndStartDetached(t *testing.T) {
	if GuiExe() == "" {
		t.Error("GuiExe vazio")
	}
}
