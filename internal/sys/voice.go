package sys

import (
	"sort"
	"strconv"
	"strings"
)

// Escolha da voz (lógica pura, igual em todos os sistemas). Só entram vozes locais:
// qualquer voz "Online" (nuvem) é descartada, o Ping nunca manda texto para fora.

// Voice é uma voz instalada no sistema.
type Voice struct {
	Name   string // nome mostrado ao usuário
	ID     string // o que o motor recebe (igual ao Name quando não há outro)
	Lang   string // pt-BR, en-US, es-ES... (ou só pt, en)
	Engine string // onecore, sapi, say, espeak, spd
}

// SpeakOpts: idioma do Ping (pt-br, en, es) e voz escolhida pelo usuário ("" = automática).
type SpeakOpts struct {
	Lang  string
	Voice string
}

// LangTag converte o idioma do Ping para um código de região.
func LangTag(lang string) string {
	switch {
	case strings.HasPrefix(lang, "pt"):
		return "pt-BR"
	case strings.HasPrefix(lang, "es"):
		return "es-ES"
	}
	return "en-US"
}

// regionPrefs: ordem de preferência das regiões de cada idioma.
func regionPrefs(lang string) []string {
	switch {
	case strings.HasPrefix(lang, "pt"):
		return []string{"pt-br", "pt-pt", "pt"}
	case strings.HasPrefix(lang, "es"):
		return []string{"es-es", "es-mx", "es-us", "es"}
	}
	return []string{"en-us", "en-gb", "en"}
}

func normTag(t string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(t), "_", "-"))
}

// voiceQuality: vozes "Natural/Neural/Premium/Enhanced" soam melhor que as básicas.
func voiceQuality(name string) int {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "natural"), strings.Contains(n, "neural"):
		return 4
	case strings.Contains(n, "premium"):
		return 3
	case strings.Contains(n, "enhanced"):
		return 2
	}
	return 1
}

func engineRank(e string) int {
	switch e {
	case "onecore":
		return 3
	case "sapi", "say":
		return 2
	}
	return 1
}

// novelty: vozes de brincadeira do macOS, que não servem para avisos.
var novelty = map[string]bool{"albert": true, "bad news": true, "bahh": true, "bells": true, "boing": true,
	"bubbles": true, "cellos": true, "good news": true, "jester": true, "organ": true, "superstar": true,
	"trinoids": true, "whisper": true, "wobble": true, "zarvox": true, "fred": true, "junior": true,
	"kathy": true, "ralph": true}

func usable(v Voice) bool {
	n := strings.ToLower(v.Name)
	if strings.Contains(n, "online") || novelty[n] {
		return false
	}
	return true
}

// PickVoice escolhe a melhor voz para o idioma. `want` (se achar) tem prioridade: nome
// exato ou trecho do nome, sem diferenciar maiúsculas. Sem voz do idioma devolve false
// (o motor usa a voz padrão do sistema).
func PickVoice(vs []Voice, lang, want string) (Voice, bool) {
	want = strings.ToLower(strings.TrimSpace(want))
	if want != "" {
		var sub *Voice
		for i := range vs {
			n := strings.ToLower(vs[i].Name)
			if n == want || strings.ToLower(vs[i].ID) == want {
				return vs[i], true
			}
			if sub == nil && strings.Contains(n, want) {
				sub = &vs[i]
			}
		}
		if sub != nil {
			return *sub, true
		}
	}
	prefs := regionPrefs(lang)
	type cand struct {
		v     Voice
		score int
	}
	var cs []cand
	for _, v := range vs {
		if !usable(v) {
			continue
		}
		t := normTag(v.Lang)
		ri := -1
		for i, p := range prefs {
			if t == p || (p == prefs[len(prefs)-1] && strings.HasPrefix(t, p+"-")) {
				ri = i
				break
			}
		}
		if ri < 0 {
			continue
		}
		cs = append(cs, cand{v, voiceQuality(v.Name)*100 + engineRank(v.Engine)*10 - ri})
	}
	if len(cs) == 0 {
		return Voice{}, false
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].score != cs[j].score {
			return cs[i].score > cs[j].score
		}
		return cs[i].v.Name < cs[j].v.Name
	})
	return cs[0].v, true
}

// lcidTag converte um LCID do Windows (hex, ex. "416") em código de região.
func lcidTag(hex string) string {
	n, err := strconv.ParseUint(strings.TrimSpace(hex), 16, 32)
	if err != nil {
		return ""
	}
	switch n {
	case 0x416:
		return "pt-BR"
	case 0x816:
		return "pt-PT"
	case 0x409:
		return "en-US"
	case 0x809:
		return "en-GB"
	case 0xC09:
		return "en-AU"
	case 0x1009:
		return "en-CA"
	case 0x4009:
		return "en-IN"
	case 0x40A, 0xC0A:
		return "es-ES"
	case 0x80A:
		return "es-MX"
	case 0x540A:
		return "es-US"
	case 0x2C0A:
		return "es-AR"
	}
	switch n & 0x3ff {
	case 0x16:
		return "pt"
	case 0x09:
		return "en"
	case 0x0A:
		return "es"
	}
	return ""
}

// parseSayVoices lê a saída de `say -v ?`:
//
//	Luciana             pt_BR    # Olá! Meu nome é Luciana.
//	Eddy (Portuguese (Brazil)) pt_BR    # ...
func parseSayVoices(out string) []Voice {
	var vs []Voice
	for _, ln := range strings.Split(out, "\n") {
		if i := strings.Index(ln, "#"); i >= 0 {
			ln = ln[:i]
		}
		f := strings.Fields(ln)
		if len(f) < 2 {
			continue
		}
		lang := f[len(f)-1]
		if !strings.Contains(lang, "_") && len(lang) != 2 {
			continue
		}
		name := strings.Join(f[:len(f)-1], " ")
		vs = append(vs, Voice{Name: name, ID: name, Lang: strings.ReplaceAll(lang, "_", "-"), Engine: "say"})
	}
	return vs
}

// parseEspeakVoices lê `espeak-ng --voices`:
//
//	Pty Language       Age/Gender VoiceName          File                 Other Languages
//	 5  pt-br           --/M      Portuguese_(Brazil) roa/pt-BR
func parseEspeakVoices(out string) []Voice {
	var vs []Voice
	for i, ln := range strings.Split(out, "\n") {
		f := strings.Fields(ln)
		if i == 0 || len(f) < 5 {
			continue
		}
		vs = append(vs, Voice{Name: f[3], ID: f[1], Lang: f[1], Engine: "espeak"})
	}
	return vs
}
