//go:build darwin

package sys

import (
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

func TestValidWindowDarwin(t *testing.T) {
	if ValidWindow(core.Window{}) || ValidWindow(core.Window{App: "vscode"}) {
		t.Error("sem bundle id a janela não é ativável")
	}
	if !ValidWindow(core.Window{App: "terminal", Exe: "com.apple.Terminal"}) {
		t.Error("com bundle id é válida")
	}
}

func TestDarwinUserStateBestEffort(t *testing.T) {
	if _, q := UserState(); q {
		t.Error("macOS não lê o Não Perturbe: quiet é sempre false")
	}
	if Focus(core.Window{}) {
		t.Error("Focus sem bundle deve falhar")
	}
	if f, k := IsFocused(core.Window{}, "p"); f || k {
		t.Error("IsFocused sem bundle é desconhecido")
	}
}

func TestDarwinNotifyAppName(t *testing.T) {
	tempDir(t)
	appMu.Lock()
	haveName, appName = false, ""
	appMu.Unlock()
	if AppName() != "Claude Code" {
		t.Errorf("nome padrão = %q", AppName())
	}
}
