package app

import (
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
