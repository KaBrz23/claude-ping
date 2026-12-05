package app

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

// Detalhe private: uma mensagem de Notification fora do padrão pode ter conteúdo seu e não vai para o aviso.
func TestComposePrivateHidesCustomNotificationMessage(t *testing.T) {
	cfg := core.DefaultConfig()
	ev := core.Event{Name: "Notification", NotifType: "idle_prompt", Type: core.TIdle, Message: "Aprovar o deploy do cliente Acme?"}
	if c := Compose("en", &cfg, &ev, -1); !strings.Contains(c.Body, "Acme") {
		t.Fatalf("com detail full a mensagem passa como veio: %q", c.Body)
	}
	cfg.Detail = core.DetailPrivate
	if c := Compose("en", &cfg, &ev, -1); strings.Contains(c.Body, "Acme") || c.Body == "" {
		t.Fatalf("com detail private a mensagem tem de ficar genérica: %q", c.Body)
	}
	// as mensagens padrão (traduzidas) continuam normais com detail private
	ev.Message = "Claude is waiting for your input"
	if c := Compose("pt-br", &cfg, &ev, -1); !strings.Contains(c.Body, "esperando") {
		t.Fatalf("mensagem padrão traduzida: %q", c.Body)
	}
}

// Os apelidos que o painel e o status mostram (TypeAlias) têm de voltar ao mesmo tipo em qualquer idioma.
func TestTypeAliasRoundTrip(t *testing.T) {
	for _, lang := range []string{core.LangPT, core.LangEN, core.LangES} {
		for _, typ := range core.AllTypes {
			a := core.TypeAlias(lang, typ)
			if got, ok := core.TypeFromAlias(a); !ok || got != typ {
				t.Errorf("%s: apelido %q de %s não volta ao tipo (veio %q, %v)", lang, a, typ, got, ok)
			}
		}
	}
}

// Os 3 níveis de detalhe: full traz trecho/motivo/agent; short só tira o trecho; private tira tudo.
func TestComposeDetailLevels(t *testing.T) {
	cfg := core.DefaultConfig()
	if cfg.Detail != core.DetailFull {
		t.Fatalf("padrão deve ser full: %q", cfg.Detail)
	}
	stop := sampleEvent(core.TStop, "s", "")
	errEv := sampleEvent(core.TError, "s", "")
	sub := sampleEvent(core.TSubagent, "s", "")
	task := sampleEvent(core.TTask, "s", "")
	perm := sampleEvent(core.TPermission, "s", "")
	perm.Message = "Aprovar o deploy do cliente Acme?"
	perm.NotifType = "idle_prompt"

	cfg.Detail = core.DetailFull
	if c := Compose("en", &cfg, &stop, -1); c.Snippet == "" {
		t.Fatal("full: faltou o trecho")
	}
	if c := Compose("en", &cfg, &errEv, -1); !strings.Contains(c.Body, "rate") && c.Body == core.T("en", "b.error") {
		t.Fatalf("full: faltou o motivo do erro: %q", c.Body)
	}
	if c := Compose("en", &cfg, &sub, -1); !strings.Contains(c.Body, "code-reviewer") || c.Snippet == "" {
		t.Fatalf("full: agent/trecho: %+v", c)
	}
	if c := Compose("en", &cfg, &perm, -1); !strings.Contains(c.Body, "Acme") {
		t.Fatalf("full: mensagem: %q", c.Body)
	}

	cfg.Detail = core.DetailShort
	if c := Compose("en", &cfg, &stop, -1); c.Snippet != "" {
		t.Fatalf("short: não deve ter trecho: %q", c.Snippet)
	}
	if c := Compose("en", &cfg, &sub, -1); !strings.Contains(c.Body, "code-reviewer") || c.Snippet != "" {
		t.Fatalf("short mantém o agent e tira o trecho: %+v", c)
	}
	if c := Compose("en", &cfg, &errEv, -1); c.Body == core.T("en", "b.error") {
		t.Fatalf("short mantém o motivo do erro: %q", c.Body)
	}

	cfg.Detail = core.DetailPrivate
	if c := Compose("en", &cfg, &stop, -1); c.Snippet != "" {
		t.Fatal("private: trecho vazou")
	}
	if c := Compose("en", &cfg, &errEv, -1); c.Body != core.T("en", "b.error") {
		t.Fatalf("private: motivo do erro vazou: %q", c.Body)
	}
	if c := Compose("en", &cfg, &sub, -1); strings.Contains(c.Body, "code-reviewer") || c.Snippet != "" {
		t.Fatalf("private: agent/trecho vazou: %+v", c)
	}
	if c := Compose("en", &cfg, &task, -1); strings.Contains(c.Body, "changelog") {
		t.Fatalf("private: assunto da tarefa vazou: %q", c.Body)
	}
	if c := Compose("en", &cfg, &perm, -1); strings.Contains(c.Body, "Acme") {
		t.Fatalf("private: mensagem vazou: %q", c.Body)
	}
}

// Comando detail: grava o nível, recusa valor inválido, e os comandos antigos não existem mais.
func TestDetailCommand(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	run := func(args ...string) {
		c := NewCLI(io.Discard)
		c.Run(args)
	}
	for _, lv := range []string{"short", "private", "full"} {
		run("detail", lv)
		if got := core.LoadConfig().Detail; got != lv {
			t.Fatalf("detail %s gravou %q", lv, got)
		}
	}
	run("detail", "short")
	run("detail", "bogus")
	if got := core.LoadConfig().Detail; got != "short" {
		t.Fatalf("valor inválido mudou o nível: %q", got)
	}
	var out bytes.Buffer
	c := NewCLI(&out)
	c.Run([]string{"status", "--json"})
	if !strings.Contains(out.String(), `"detail": "short"`) && !strings.Contains(out.String(), `"detail":"short"`) {
		t.Fatalf("status json sem detail: %s", out.String())
	}
}
