package app

import (
	"strings"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

// O /ping (status) mostra frases legíveis: nada de valores crus do Go ([0 5 15], true/false).
func TestStatusTextIsReadable(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	for _, lang := range []string{core.LangPT, core.LangEN, core.LangES} {
		out, _, _ := runCLI(t, lang)
		for _, bad := range []string{"[0 5 15]", "true", "false", "permissao"} {
			if strings.Contains(out, bad) {
				t.Errorf("status %s mostra %q:\n%s", lang, bad, out)
			}
		}
		if !strings.Contains(out, escalationText(lang, core.DefaultConfig().Escalation)) {
			t.Errorf("status %s sem a frase da insistência:\n%s", lang, out)
		}
	}
}

// detail aceita os nomes do painel em pt/es; mode rm de um modo que não existe não diz "apagado".
func TestDetailSynonymsAndModeRm(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	for in, want := range map[string]string{"privado": core.DetailPrivate, "curto": core.DetailShort, "corto": core.DetailShort, "Full": core.DetailFull} {
		_, c, _ := runCLI(t, core.LangPT, "detalhe", in)
		if c.Cfg.Detail != want {
			t.Errorf("detalhe %s: %q, queria %q", in, c.Cfg.Detail, want)
		}
	}
	out, _, _ := runCLI(t, core.LangEN, "mode", "rm", "nope")
	if !strings.Contains(out, "There is no mode nope") {
		t.Errorf("mode rm de modo inexistente: %q", out)
	}
	out, _, _ = runCLI(t, core.LangEN, "only", "bogus")
	if !strings.Contains(out, "Unknown notice type: bogus") || !strings.Contains(out, "permission") {
		t.Errorf("only bogus: %q", out)
	}
}
