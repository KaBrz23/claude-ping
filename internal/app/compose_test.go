package app

import (
	"strings"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

// Modo privacidade: uma mensagem de Notification fora do padrão pode ter conteúdo seu e não vai para o aviso.
func TestComposePrivacyHidesCustomNotificationMessage(t *testing.T) {
	cfg := core.DefaultConfig()
	ev := core.Event{Name: "Notification", NotifType: "idle_prompt", Type: core.TIdle, Message: "Aprovar o deploy do cliente Acme?"}
	if c := Compose("en", &cfg, &ev, -1); !strings.Contains(c.Body, "Acme") {
		t.Fatalf("sem privacidade a mensagem passa como veio: %q", c.Body)
	}
	cfg.Privacy = true
	if c := Compose("en", &cfg, &ev, -1); strings.Contains(c.Body, "Acme") || c.Body == "" {
		t.Fatalf("com privacidade a mensagem tem de ficar genérica: %q", c.Body)
	}
	// as mensagens padrão (traduzidas) continuam normais com privacidade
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
