package app

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

// Tipo "com som" mas com som "nenhum": o status e o painel mostram silencioso (é o que se ouve).
func TestStatusShowsSilentWhenSoundIsNone(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	var buf bytes.Buffer
	c := NewCLI(&buf)
	c.Cfg.Types = map[string]core.TypeCfg{
		core.TStop: {Mode: core.ModeOn, Sound: "nenhum"},
		core.TIdle: {Mode: core.ModeOn, Sound: "none"},
		core.TTask: {Mode: core.ModeOn},
	}
	c.statusJSON()
	var out struct {
		Types []struct{ Type, Mode string } `json:"types"`
	}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range out.Types {
		got[r.Type] = r.Mode
	}
	if got[core.TStop] != core.ModeSilent || got[core.TIdle] != core.ModeSilent {
		t.Fatalf("som nenhum deveria mostrar silent: %v", got)
	}
	if got[core.TTask] != core.ModeOn {
		t.Fatalf("com som real deveria continuar on: %v", got)
	}

	buf.Reset()
	c.status()
	if !strings.Contains(buf.String(), c.modeLabel(core.ModeSilent)) {
		t.Fatalf("status em texto sem o rótulo silencioso:\n%s", buf.String())
	}
}

// O painel do mod traduz pelo "lang" do status --json; o doctor traduz os motivos do log.
func TestStatusJSONLangAndReasonLabel(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	for _, lang := range []string{core.LangPT, core.LangEN, core.LangES} {
		var buf bytes.Buffer
		c := NewCLI(&buf)
		c.Lang = lang
		c.statusJSON()
		var out struct{ Lang string }
		if err := json.Unmarshal(buf.Bytes(), &out); err != nil || out.Lang != lang {
			t.Fatalf("lang %q: json %q (%v)", lang, buf.String(), err)
		}
	}
	if got := reasonLabel(core.LangEN, "resposta curta"); got != "short response" {
		t.Fatalf("en: %q", got)
	}
	if got := reasonLabel(core.LangES, "só error avisam"); got != "solo error avisan" {
		t.Fatalf("es: %q", got)
	}
	if got := reasonLabel(core.LangPT, "resposta curta"); got != "resposta curta" {
		t.Fatalf("pt: %q", got)
	}
}
