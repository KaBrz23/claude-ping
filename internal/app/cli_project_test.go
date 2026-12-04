package app

import (
	"io"
	"testing"
)

// "/ping off project X" desliga só o projeto X; antes desligava todos os avisos.
func TestOnOffProjectOnlyTouchesThatProject(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	run := func(args ...string) *CLI {
		c := NewCLI(io.Discard)
		c.CWD = t.TempDir()
		c.Run(args)
		return NewCLI(io.Discard)
	}

	c := run("off", "project", "demo")
	if !c.Cfg.Enabled {
		t.Fatal("off project desligou todos os avisos")
	}
	if !c.Cfg.Projects["demo"].Off {
		t.Fatal("off project não desligou o projeto demo")
	}

	c = run("on", "project", "demo")
	if !c.Cfg.Enabled {
		t.Fatal("on project mudou o estado geral")
	}
	if _, ok := c.Cfg.Projects["demo"]; ok {
		t.Fatal("on project não religou o projeto demo")
	}

	c = run("off")
	if c.Cfg.Enabled {
		t.Fatal("off sozinho tem de desligar todos os avisos")
	}
	c = run("on")
	if !c.Cfg.Enabled {
		t.Fatal("on sozinho tem de ligar todos os avisos")
	}
}

// "/ping done sound none" troca o som; antes caía em "done on" e não gravava nada.
func TestTypeSoundIsNotTakenAsOn(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	c := NewCLI(io.Discard)
	c.Run([]string{"done", "sound", "none"})
	c = NewCLI(io.Discard)
	if got := c.Cfg.Types["stop"].Sound; got != "nenhum" {
		t.Fatalf("done sound none gravou som %q, esperado \"nenhum\"", got)
	}
	c.Run([]string{"done", "sound", "default"})
	c = NewCLI(io.Discard)
	if got := c.Cfg.Types["stop"].Sound; got != "" {
		t.Fatalf("done sound default gravou som %q, esperado vazio", got)
	}
}
