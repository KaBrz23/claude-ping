package core

import (
	"strings"
	"testing"
)

func TestSpeakable(t *testing.T) {
	cases := map[string]string{
		"ddce-frontend":                 "ddce frontend",
		"my_cool.project":               "my cool project",
		"myCoolProject":                 "my Cool Project",
		"HTTPServer":                    "HTTP Server",
		`C:\Users\ana\code\claude-ping`: "claude ping",
		"/home/ana/dev/api-v2/":         "api v2",
		"":                              "Claude",
		"@@@":                           "Claude",
		"feature/x#12":                  "x 12",
		strings.Repeat("abc ", 30):      strings.TrimSpace(strings.Repeat("abc ", 30)[:40]),
	}
	for in, want := range cases {
		if got := Speakable(in); got != want {
			t.Errorf("Speakable(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSpeakPhraseAllTypesAndLangs(t *testing.T) {
	want := map[string][3]string{
		TStop:       {"O projeto meu app terminou.", "meu app is done.", "El proyecto meu app terminó."},
		TPermission: {"O meu app está pedindo permissão.", "meu app needs your permission.", "meu app está pidiendo permiso."},
		TError:      {"Deu erro no meu app.", "Something went wrong in meu app.", "Hubo un error en meu app."},
	}
	langs := []string{LangPT, LangEN, LangES}
	for typ, w := range want {
		for i, l := range langs {
			if got := SpeakPhrase(l, "meu-app", typ); got != w[i] {
				t.Errorf("%s/%s = %q, want %q", typ, l, got, w[i])
			}
		}
	}
	for _, typ := range append(append([]string{}, AllTypes...), TReminder) {
		for _, l := range langs {
			g := SpeakPhrase(l, "ddce-frontend", typ)
			if !strings.Contains(g, "ddce frontend") || strings.ContainsAny(g, "-_/\\") {
				t.Errorf("%s/%s = %q", typ, l, g)
			}
			if !strings.HasSuffix(g, ".") {
				t.Errorf("%s/%s sem ponto final: %q", typ, l, g)
			}
		}
	}
	if g := SpeakPhrase(LangPT, "", TStop); g != "O projeto Claude terminou." {
		t.Errorf("sem projeto: %q", g)
	}
	if g := SpeakPhrase(LangEN, "x", "algo-novo"); !strings.HasPrefix(g, "x, ") {
		t.Errorf("tipo desconhecido: %q", g)
	}
}

func TestSpeakText(t *testing.T) {
	if got := SpeakText("ligar *agora* https://x.io/a pro João #1"); got != "ligar agora pro João 1" {
		t.Errorf("got %q", got)
	}
	if got := SpeakText(strings.Repeat("palavra ", 40)); len([]rune(got)) > 140 {
		t.Errorf("longo demais: %d", len(got))
	}
}
