package app

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
)

// Todo comando de primeiro nível do CLI tem de aparecer no /ping help, nos três idiomas.
var helpCommands = []string{
	"help", "on", "off", "mute", "unmute", "once", "only", "all", "short", "focus", "dnd",
	"presentation", "burst", "privacy", "snippet", "voice", "project", "away", "delay",
	"escalation", "snooze", "lang", "sounds", "test", "doctor", "reset", "remind", "reminders",
	"rules", "rule", "mode", "quiet", "phone", "webhook", "tray",
}

func TestHelpListsEveryCommand(t *testing.T) {
	for name, text := range map[string]string{"en": helpEN, "pt": helpPT, "es": helpES} {
		for _, cmd := range helpCommands {
			if !strings.Contains(text, "/ping "+cmd) && !strings.Contains(text, " "+cmd+" ") && !strings.Contains(text, "| "+cmd) {
				t.Errorf("help %s: comando %q não aparece", name, cmd)
			}
		}
	}
}

func TestHelpListsEveryType(t *testing.T) {
	for _, lang := range []string{"pt-br", "en", "es"} {
		text := map[string]string{"pt-br": helpPT, "en": helpEN, "es": helpES}[lang]
		for _, typ := range core.AllTypes {
			alias := core.TypeAlias(lang, typ)
			if !strings.Contains(text, "  "+alias+" ") {
				t.Errorf("help %s: tipo %q (%s) não aparece na lista de tipos", lang, typ, alias)
			}
		}
	}
}

// Toda palavra que o mod (register.tsx) manda direto para o binário tem de ser um comando que o binário entende;
// se não for, "/ping <palavra>" responde "Não entendi" em vez de ir para o modelo traduzir.
func TestModShortWordsAreCLICommands(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "plugins", "claude-ping", "hooks", "register.tsx"))
	if err != nil {
		t.Skip("register.tsx não encontrado")
	}
	src := string(b)
	i := strings.Index(src, "const SHORT = new Set([")
	j := strings.Index(src[i:], "])")
	if i < 0 || j < 0 {
		t.Fatal("não achei o SHORT no register.tsx")
	}
	words := regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(src[i:i+j], -1)
	if len(words) < 50 {
		t.Fatalf("poucas palavras no SHORT: %d", len(words))
	}
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	t.Setenv("CLAUDE_PING_DRYRUN", "1")
	t.Setenv("CLAUDE_PING_NOHOST", "1")
	skip := map[string]bool{"phone": true, "celular": true, "movil": true, "webhook": true, "testar": true, "teste": true} // rede; e os sinônimos de test (cada um demora ~4 s)
	for _, w := range words {
		word := w[1]
		if skip[word] {
			continue
		}
		c := NewCLI(io.Discard)
		c.CWD = t.TempDir()
		if code := c.Run([]string{word}); code != 0 {
			t.Errorf("o mod trata %q como forma curta, mas o binário não entende (código %d)", word, code)
		}
	}
}
