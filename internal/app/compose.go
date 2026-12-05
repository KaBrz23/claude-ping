// Package app junta o núcleo (core) com o sistema (sys): hooks, comandos, ações dos avisos.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

// PluginRoot: pasta do plugin (pai de bin/), de onde vêm os ícones.
func PluginRoot() string {
	if r := os.Getenv("CLAUDE_PLUGIN_ROOT"); r != "" {
		return r
	}
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(filepath.Dir(self))
}

func IconPath(cfg *core.Config, t string) string {
	root := PluginRoot()
	if cfg != nil && cfg.Icon != "" {
		if _, err := os.Stat(cfg.Icon); err == nil {
			return cfg.Icon
		}
	}
	p := filepath.Join(root, "icons", t+".png")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	p = filepath.Join(root, "icons", "app.png")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

var errKinds = map[string]string{
	"rate_limit": "err.rate_limit", "authentication_failed": "err.auth", "billing_error": "err.billing",
	"server_error": "err.server", "invalid_request": "err.invalid", "max_output_tokens": "err.maxtokens",
}

func init() {
	core.AddStrings(map[string][3]string{
		"err.rate_limit": {"limite de uso atingido", "usage limit reached", "límite de uso alcanzado"},
		"err.auth":       {"falha de autenticação", "authentication failed", "falló la autenticación"},
		"err.billing":    {"problema de cobrança", "billing problem", "problema de facturación"},
		"err.server":     {"erro no servidor", "server error", "error del servidor"},
		"err.invalid":    {"pedido inválido", "invalid request", "solicitud inválida"},
		"err.maxtokens":  {"resposta grande demais", "response too long", "respuesta demasiado larga"},
	})
}

// Composed é o texto final de um aviso.
type Composed struct {
	Title, Body, Snippet string
}

// Compose monta título, corpo e trecho conforme o tipo, o idioma e o nível de detalhe.
func Compose(lang string, cfg *core.Config, ev *core.Event, dur int) Composed {
	t := ev.Type
	c := Composed{Title: core.T(lang, "t."+t)}
	priv := cfg.Detail == core.DetailPrivate
	showSnip := cfg.Detail == core.DetailFull
	switch t {
	case core.TStop:
		if dur >= 0 {
			c.Body = core.T(lang, "b.stop_dur", core.FmtDur(dur))
		} else {
			c.Body = core.T(lang, "b.stop")
		}
		if showSnip {
			c.Snippet = core.Snippet(ev.Snippet, 140)
		}
	case core.TError:
		c.Body = core.T(lang, "b.error")
		if k, ok := errKinds[ev.ErrorKind]; ok && !priv {
			c.Body = core.T(lang, "b.error_kind", core.T(lang, k))
		}
	case core.TPermission, core.TIdle, core.TElicitation:
		c.Body = notificationBody(lang, ev.Message, priv)
	case core.TSubagent:
		if ev.AgentType != "" && !priv {
			c.Body = core.T(lang, "b.subagent_n", ev.AgentType)
		} else {
			c.Body = core.T(lang, "b.subagent")
		}
		if showSnip {
			c.Snippet = core.Snippet(ev.Snippet, 120)
		}
	case core.TTask:
		if ev.TaskSubject != "" && !priv {
			c.Body = core.T(lang, "b.task_n", ev.TaskSubject)
		} else {
			c.Body = core.T(lang, "b.task")
		}
	case core.TDenied:
		if ev.ToolName != "" {
			c.Body = core.T(lang, "b.denied_n", ev.ToolName)
		} else {
			c.Body = core.T(lang, "b.denied")
		}
	case core.TCompact:
		if ev.Trigger == "manual" {
			c.Body = core.T(lang, "b.compact_manual")
		} else {
			c.Body = core.T(lang, "b.compact_auto")
		}
	}
	if ev.Name == "Elicitation" {
		if ev.Server != "" {
			c.Body = core.T(lang, "b.elic_n", ev.Server)
		} else {
			c.Body = core.T(lang, "b.elic")
		}
	}
	return c
}

// notificationBody traduz as mensagens padrão do Claude Code; o resto passa como veio
// (no modo privacidade, uma mensagem que não é a padrão pode ter conteúdo seu: vira o texto genérico).
func notificationBody(lang, msg string, priv bool) string {
	switch {
	case strings.HasPrefix(msg, "Claude needs your permission to use "):
		return core.T(lang, "b.perm_tool", strings.TrimPrefix(msg, "Claude needs your permission to use "))
	case msg == "Claude is waiting for your input":
		return core.T(lang, "b.waiting")
	case msg == "Claude Code needs your attention":
		return core.T(lang, "b.attention")
	case msg == "Claude Code needs your approval for the plan":
		return core.T(lang, "b.plan")
	case msg == "Claude has a question for you":
		return core.T(lang, "b.question")
	case msg == "", priv:
		return core.T(lang, "b.need")
	}
	return core.Cut(msg, 160)
}

// AppLabel: nome do app para o botão "Abrir no <app>".
func AppLabel(lang string, w core.Window) string {
	switch w.App {
	case "vscode":
		return "VS Code"
	case "cursor":
		return "Cursor"
	case "windsurf":
		return "Windsurf"
	case "wt":
		return "Windows Terminal"
	case "mintty":
		return "Git Bash"
	case "wezterm":
		return "WezTerm"
	case "alacritty":
		return "Alacritty"
	case "terminal":
		return "Terminal"
	case "iterm":
		return "iTerm"
	case "ghostty":
		return "Ghostty"
	case "warp":
		return "Warp"
	case "gnome-terminal":
		return "GNOME Terminal"
	case "konsole":
		return "Konsole"
	case "kitty":
		return "kitty"
	case "conhost", "":
		switch w.Shell {
		case "powershell":
			return "PowerShell"
		case "cmd":
			if lang == core.LangPT {
				return "Prompt de Comando"
			}
			if lang == core.LangES {
				return "Símbolo del sistema"
			}
			return "Command Prompt"
		case "bash":
			return "Git Bash"
		case "wsl":
			return "WSL"
		}
		return w.App
	}
	return w.App
}

func attribution(sess *core.Session, now time.Time) string {
	parts := []string{}
	if sess.Project != "" {
		parts = append(parts, sess.Project)
	} else {
		parts = append(parts, "Claude Code")
	}
	if sess.Branch != "" {
		parts = append(parts, sess.Branch)
	}
	parts = append(parts, now.Format("15:04"))
	return strings.Join(parts, " · ")
}

func toastTag(sid, t string) string {
	s := sid
	if len(s) > 36 {
		s = s[:36]
	}
	return fmt.Sprintf("%s-%s", s, t)
}

const ToastGroup = "claude-ping"

func focusURI(sid string) string { return "claude-ping://focus?sid=" + sid }

func snoozeURI(sid, id string, min int) string {
	return fmt.Sprintf("claude-ping://snooze?sid=%s&id=%s&min=%d", sid, id, min)
}

// BuildToast monta o aviso nativo.
func BuildToast(lang string, cfg *core.Config, sess *core.Session, c Composed, t string, d core.Decision, pendingID string, now time.Time) sys.Toast {
	tt := sys.Toast{
		Tag: toastTag(sess.SID, t), Group: ToastGroup,
		Title: c.Title, Body: c.Body, Snippet: c.Snippet,
		Attr: attribution(sess, now), Icon: IconPath(cfg, t),
		Sound: d.Sound, Urgent: d.Urgent, Silent: d.Result == core.RSilent,
	}
	if sess.Win.HWND != 0 || sess.Win.App != "" || sess.CWD != "" {
		label := core.T(lang, "btn.open")
		if l := AppLabel(lang, sess.Win); l != "" {
			label = core.T(lang, "btn.open_in", l)
		}
		tt.Launch = focusURI(sess.SID)
		tt.Buttons = append(tt.Buttons, sys.Button{Label: label, URI: tt.Launch})
	}
	if pendingID != "" && cfg.SnoozeMin > 0 && (t == core.TPermission || t == core.TIdle || t == core.TError || t == core.TStop) {
		tt.Buttons = append(tt.Buttons, sys.Button{Label: core.T(lang, "btn.snooze", cfg.SnoozeMin), URI: snoozeURI(sess.SID, pendingID, cfg.SnoozeMin)})
	}
	return tt
}
