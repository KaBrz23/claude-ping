package app

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

// run executa um comando numa config isolada (CLAUDE_PING_DIR) e devolve a saída e a config relida.
func runCLI(t *testing.T, lang string, args ...string) (string, *CLI, int) {
	t.Helper()
	var buf bytes.Buffer
	c := NewCLI(&buf)
	c.CWD = t.TempDir()
	c.Lang = lang
	rc := c.Run(args)
	return buf.String(), NewCLI(&bytes.Buffer{}), rc
}

func TestInvalidInputIsRefused(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	def := core.DefaultConfig()

	out, c, _ := runCLI(t, core.LangPT, "mute", "project", "demo", "xyz")
	if !strings.Contains(out, "Duração inválida") || len(c.Cfg.Projects) != 0 {
		t.Fatalf("mute project com tempo inválido: %q %v", out, c.Cfg.Projects)
	}
	out, c, _ = runCLI(t, core.LangPT, "mute", "this", "xyz")
	if !strings.Contains(out, "Duração inválida") || len(c.Cfg.Projects) != 0 {
		t.Fatalf("mute this com tempo inválido: %q", out)
	}
	out, c, _ = runCLI(t, core.LangPT, "mute", "project", "demo", "2h")
	if c.Cfg.Projects["demo"].MuteUntil == "" || !strings.Contains(out, "demo") {
		t.Fatalf("mute project válido não gravou: %q", out)
	}

	for _, a := range []string{"xyz", "0", "30s", "-5"} {
		out, c, rc := runCLI(t, core.LangEN, "snooze", a)
		if rc == 0 || !strings.Contains(out, "Invalid time") || c.Cfg.SnoozeMin != def.SnoozeMin {
			t.Fatalf("snooze %s: %q rc=%d snooze=%d", a, out, rc, c.Cfg.SnoozeMin)
		}
	}
	_, c, _ = runCLI(t, core.LangEN, "snooze", "15m")
	if c.Cfg.SnoozeMin != 15 {
		t.Fatalf("snooze 15m = %d", c.Cfg.SnoozeMin)
	}

	for _, a := range []string{"abc", "0,x,15", "0,,5", "-1,5", ""} {
		out, c, _ := runCLI(t, core.LangEN, "escalation", "steps", a)
		if !strings.Contains(out, "0,5,15") || strings.Join(intsToStr(c.Cfg.Escalation.Steps), ",") != "0,5,15" {
			t.Fatalf("escalation steps %q: %q %v", a, out, c.Cfg.Escalation.Steps)
		}
	}
	out, c, _ = runCLI(t, core.LangPT, "escalation", "banana")
	if !strings.Contains(out, "Use: /ping escalation") || !c.Cfg.Escalation.Enabled {
		t.Fatalf("escalation banana: %q", out)
	}
	_, c, _ = runCLI(t, core.LangPT, "escalation", "steps", "15,0,5")
	if got := intsToStr(c.Cfg.Escalation.Steps); strings.Join(got, ",") != "0,5,15" {
		t.Fatalf("steps ordenados: %v", got)
	}

	for _, a := range []string{"xyz", "-3", "5 foo"} {
		out, c, rc := runCLI(t, core.LangEN, "away", a)
		if rc == 0 || !strings.Contains(out, "Invalid value") || c.Cfg.Filters.AwaySecs != def.Filters.AwaySecs {
			t.Fatalf("away %s: %q", a, out)
		}
	}
	for in, want := range map[string]int{"5m": 300, "90s": 90, "2m": 120, "45": 45} {
		out, c, _ := runCLI(t, core.LangPT, "away", in)
		if c.Cfg.Filters.AwaySecs != want {
			t.Fatalf("away %s = %d (%q)", in, c.Cfg.Filters.AwaySecs, out)
		}
	}
	out, _, _ = runCLI(t, core.LangPT, "away", "3m")
	if !strings.Contains(out, "3 min") {
		t.Fatalf("away 3m: %q", out)
	}

	for _, a := range []string{"F9", "p", "Ctrl+", "Ctrl+Shift", "Ctrl+Alt+PP", "Ctrl+F13", "Ctrl+Ç"} {
		out, c, _ := runCLI(t, core.LangEN, "tray", "hotkey", a)
		if !strings.Contains(out, "Ctrl+Shift+F9") || !strings.Contains(out, "Invalid hotkey") || c.Cfg.Tray.Hotkey != def.Tray.Hotkey {
			t.Fatalf("tray hotkey %q: %q (%s)", a, out, c.Cfg.Tray.Hotkey)
		}
	}
	_, c, _ = runCLI(t, core.LangEN, "tray", "hotkey", "ctrl+shift+f9")
	if c.Cfg.Tray.Hotkey != "Ctrl+Shift+F9" {
		t.Fatalf("hotkey normalizada: %s", c.Cfg.Tray.Hotkey)
	}
	out, _, _ = runCLI(t, core.LangEN, "tray", "banana")
	if !strings.Contains(out, "Use: /ping tray") {
		t.Fatalf("tray banana: %q", out)
	}

	for _, a := range [][]string{{"permission"}, {"permission", "abc"}, {"permission", "99"}, {"stop", "5"}, {"banana", "5"}} {
		out, c, _ := runCLI(t, core.LangEN, append([]string{"delay"}, a...)...)
		if !strings.Contains(out, "Use: /ping delay") || c.Cfg.Delay != def.Delay {
			t.Fatalf("delay %v: %q", a, out)
		}
	}
	_, c, _ = runCLI(t, core.LangEN, "delay", "permission", "7")
	if c.Cfg.Delay.Permission != 7 {
		t.Fatalf("delay valido: %d", c.Cfg.Delay.Permission)
	}
}

func intsToStr(v []int) []string {
	var o []string
	for _, n := range v {
		o = append(o, strconv.Itoa(n))
	}
	return o
}

func TestEscalationText(t *testing.T) {
	e := core.Escalation{Enabled: true, Steps: []int{0, 5, 15}, Types: []string{core.TPermission, core.TIdle, core.TError}}
	want := map[string]string{
		core.LangPT: "Insistência ligada: aviso agora, de novo aos 5 min, celular aos 15 min · tipos: permissão, esperando, erro",
		core.LangEN: "Insistence on: notice now, again at 5 min, phone at 15 min · types: permission, waiting, error",
		core.LangES: "Insistencia activada: aviso ahora, otra vez a los 5 min, celular a los 15 min · tipos: permiso, esperando, error",
	}
	for lang, w := range want {
		if got := escalationText(lang, e); got != w {
			t.Errorf("%s: %q != %q", lang, got, w)
		}
	}
	e.Enabled = false
	if got := escalationText(core.LangPT, e); got != "Insistência desligada." {
		t.Errorf("desligada: %q", got)
	}
}

func TestNormalizeHotkey(t *testing.T) {
	for in, want := range map[string]string{"ctrl+alt+p": "Ctrl+Alt+P", "Shift + Win + 5": "Shift+Win+5", "alt+f12": "Alt+F12", "win+ctrl+f1": "Ctrl+Win+F1"} {
		if got, ok := core.NormalizeHotkey(in); !ok || got != want {
			t.Errorf("%q -> %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "p", "F9", "ctrl", "ctrl+f0", "ctrl+f01", "ctrl+a+b", "ctrl++p", "ctrl+enter"} {
		if _, ok := core.NormalizeHotkey(in); ok {
			t.Errorf("%q devia ser recusado", in)
		}
	}
}

func TestModeAddRefusesBadTypes(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	for _, a := range []string{"permission:banana", "permission:", ":on", "bogus:on"} {
		out, c, _ := runCLI(t, core.LangEN, "mode", "add", "deploy", "--types", a)
		if len(c.Cfg.Modes) != 0 {
			t.Fatalf("--types %s gravou o modo", a)
		}
		if a != "bogus:on" && !strings.Contains(out, "permission:silent,idle:off") {
			t.Fatalf("--types %s sem formato: %q", a, out)
		}
	}
	_, c, _ := runCLI(t, core.LangEN, "mode", "add", "deploy", "--types", "permission:silent,idle:off,error")
	m := c.Cfg.Modes["deploy"]
	if m.Types[core.TPermission] != core.ModeSilent || m.Types[core.TIdle] != core.ModeOff || m.Types[core.TError] != core.ModeOn {
		t.Fatalf("modo válido: %v", m.Types)
	}
	out, _, _ := runCLI(t, core.LangPT, "mode", "list")
	if !strings.Contains(out, "permissão=sem som") || !strings.Contains(out, "esperando=desligado") || strings.Contains(out, "permissao") {
		t.Fatalf("mode list: %q", out)
	}
}

func TestRuleTextsAndMin(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	out, c, _ := runCLI(t, core.LangPT, "rule", "add", "--type", "permission", "--min", "xyz", "--phone")
	if !strings.Contains(out, "Duração inválida") || len(c.Cfg.Rules) != 0 {
		t.Fatalf("--min inválido: %q", out)
	}
	out, _, _ = runCLI(t, core.LangPT, "rule", "add", "--type", "permission", "--min", "5m", "--phone")
	if !strings.Contains(out, "tipo permissão") || !strings.Contains(out, "duração ≥ 5 min ") {
		t.Fatalf("regra criada: %q", out)
	}
	out, _, _ = runCLI(t, core.LangPT, "rules")
	if strings.Contains(out, "\n    \n") || strings.HasSuffix(strings.TrimRight(out, "\n"), "    ") || strings.Count(out, "\n") != 1 {
		t.Fatalf("rules com linha vazia: %q", out)
	}
	runCLI(t, core.LangPT, "rule", "add", "--type", "idle", "--phone", "--text", "meu texto")
	out, _, _ = runCLI(t, core.LangPT, "rules")
	if !strings.Contains(out, "    meu texto\n") {
		t.Fatalf("rules sem texto: %q", out)
	}
}

func TestLogEntryCarriesRule(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	core.AppendLog(core.LogEntry{At: "2026-01-01T00:00:00Z", Event: "Stop", Result: "show", Rule: "r1"})
	got := core.ReadLog(5)
	if len(got) != 1 || got[0].Rule != "r1" {
		t.Fatalf("log: %+v", got)
	}
}
