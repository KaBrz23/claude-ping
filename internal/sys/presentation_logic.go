package sys

import "strings"

// Parte pura da detecção de apresentação no Linux (sem D-Bus nem processos): decide quais serviços
// perguntar e interpreta as respostas e a saída do xprop. Fica sem build tag para testar em qualquer SO.

// inhibitTarget é uma pergunta "alguém está segurando o descanso de tela/ociosidade?" a um serviço.
type inhibitTarget struct {
	Name   string // nome do serviço no barramento de sessão
	Path   string
	Method string // interface.Método
	Args   []any
}

// Inibidor de ociosidade do GNOME/Cinnamon/MATE (flag 8 de org.gnome.SessionManager.Inhibit).
const inhibitIdleFlag = uint32(8)

// inhibitTargets escolhe, entre os nomes que existem no barramento, os serviços que respondem
// "há inibidor ativo?": a sessão do GNOME (IsInhibited(8)) e o PowerManagement.Inhibit do freedesktop
// (HasInhibit; KDE/powerdevil e Xfce). Players, navegadores e apresentações pedem esses inibidores.
func inhibitTargets(names []string) []inhibitTarget {
	has := map[string]bool{}
	for _, n := range names {
		has[n] = true
	}
	var out []inhibitTarget
	if has["org.gnome.SessionManager"] {
		out = append(out, inhibitTarget{"org.gnome.SessionManager", "/org/gnome/SessionManager",
			"org.gnome.SessionManager.IsInhibited", []any{inhibitIdleFlag}})
	}
	for _, n := range []string{"org.freedesktop.PowerManagement", "org.freedesktop.PowerManagement.Inhibit"} {
		if has[n] {
			out = append(out, inhibitTarget{n, "/org/freedesktop/PowerManagement/Inhibit",
				"org.freedesktop.PowerManagement.Inhibit.HasInhibit", nil})
			break
		}
	}
	return out
}

// boolReply lê uma resposta de um único bool (IsInhibited/HasInhibit).
func boolReply(body []any) bool {
	if len(body) != 1 {
		return false
	}
	b, _ := body[0].(bool)
	return b
}

// parseActiveWindow lê `xprop -root _NET_ACTIVE_WINDOW`: "..._NET_ACTIVE_WINDOW(WINDOW): window id # 0x3e00007".
func parseActiveWindow(out string) uint64 {
	i := strings.LastIndex(out, "# ")
	if i < 0 {
		return 0
	}
	f := strings.Fields(out[i+2:])
	if len(f) == 0 {
		return 0
	}
	return parseWindowID(f[0])
}

// parseXpropWindow lê `xprop -id N _NET_WM_STATE WM_CLASS` e diz se a janela está em tela cheia e qual a classe.
func parseXpropWindow(out string) (fullscreen bool, class []string) {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "_NET_WM_STATE"):
			if _, v, ok := strings.Cut(line, "="); ok {
				for _, tok := range strings.Split(v, ",") {
					if strings.TrimSpace(tok) == "_NET_WM_STATE_FULLSCREEN" {
						fullscreen = true
					}
				}
			}
		case strings.HasPrefix(line, "WM_CLASS"):
			if _, v, ok := strings.Cut(line, "="); ok {
				for _, tok := range strings.Split(v, ",") {
					if c := strings.Trim(strings.TrimSpace(tok), `"`); c != "" {
						class = append(class, strings.ToLower(c))
					}
				}
			}
		}
	}
	return
}

var terminalClasses = map[string]bool{
	"xterm": true, "uxterm": true, "urxvt": true, "rxvt": true, "st": true, "st-256color": true, "alacritty": true,
	"kitty": true, "wezterm": true, "org.wezfurlong.wezterm": true, "foot": true, "footclient": true,
	"gnome-terminal": true, "gnome-terminal-server": true, "konsole": true, "xfce4-terminal": true,
	"terminator": true, "tilix": true, "lxterminal": true, "mate-terminal": true, "qterminal": true,
	"terminology": true, "ghostty": true, "com.mitchellh.ghostty": true, "yakuake": true, "guake": true,
	"code": true, "cursor": true, "windsurf": true, "jetbrains-idea": true,
}

// fullscreenIsPresentation: tela cheia conta como apresentação, exceto quando a janela é o próprio
// terminal/editor do Claude Code (WINDOWID igual ou classe de terminal) — quem trabalha com o
// terminal em tela cheia não pode ficar sem avisos de permissão.
func fullscreenIsPresentation(active uint64, windowID uint64, fullscreen bool, class []string) bool {
	if !fullscreen || active == 0 {
		return false
	}
	if windowID != 0 && active == windowID {
		return false
	}
	for _, c := range class {
		if terminalClasses[c] {
			return false
		}
	}
	return true
}
