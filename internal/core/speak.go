package core

import (
	"strings"
	"unicode"
)

// Texto da voz: frases curtas e naturais por tipo e idioma, com o nome do projeto
// pronunciável. Tudo é função pura (sem relógio, sem sorteio): o mesmo aviso sempre
// vira a mesma frase, o que mantém os testes simples.

// speakMaxName limita o nome falado, para um projeto de nome enorme não virar discurso.
const speakMaxName = 40

// speakFmt: %s é o nome do projeto. Índices: pt-br, en, es.
var speakFmt = map[string][3]string{
	TStop:        {"O projeto %s terminou.", "%s is done.", "El proyecto %s terminó."},
	TPermission:  {"O %s está pedindo permissão.", "%s needs your permission.", "%s está pidiendo permiso."},
	TIdle:        {"O %s está esperando você.", "%s is waiting for you.", "%s te está esperando."},
	TError:       {"Deu erro no %s.", "Something went wrong in %s.", "Hubo un error en %s."},
	TSubagent:    {"Um subagente do %s terminou.", "A subagent in %s finished.", "Un subagente de %s terminó."},
	TTask:        {"Tarefa concluída no %s.", "Task completed in %s.", "Tarea completada en %s."},
	TDenied:      {"Permissão negada no %s.", "Permission denied in %s.", "Permiso denegado en %s."},
	TElicitation: {"O %s tem uma pergunta.", "%s has a question.", "%s tiene una pregunta."},
	TCompact:     {"O %s está compactando a conversa.", "%s is compacting the conversation.", "%s está compactando la conversación."},
	TReminder:    {"Lembrete do %s.", "Reminder for %s.", "Recordatorio de %s."},
}

func speakIdx(lang string) int {
	switch NormLang(lang) {
	case LangPT:
		return 0
	case LangES:
		return 2
	}
	return 1
}

// SpeakPhrase monta a frase falada de um aviso.
func SpeakPhrase(lang, project, typ string) string {
	name := Speakable(project)
	if f, ok := speakFmt[typ]; ok {
		return strings.Replace(f[speakIdx(lang)], "%s", name, 1)
	}
	return name + ", " + strings.ToLower(T(lang, "t."+typ))
}

// Speakable deixa um nome de projeto (ou um texto livre) fácil de ouvir: fica só o último
// pedaço de um caminho, kebab/snake/camel/pontos viram palavras, símbolos somem.
func Speakable(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndexAny(strings.TrimRight(s, `/\`), `/\`); i >= 0 {
		s = strings.TrimRight(s, `/\`)[i+1:]
	}
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if i > 0 && unicode.IsUpper(r) {
				p := rs[i-1]
				nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
				// fooBar -> foo Bar; HTTPServer -> HTTP Server
				if unicode.IsLower(p) || unicode.IsDigit(p) || (unicode.IsUpper(p) && nextLower) {
					b.WriteByte(' ')
				}
			}
			b.WriteRune(r)
		default:
			b.WriteByte(' ')
		}
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if r := []rune(out); len(r) > speakMaxName {
		out = strings.TrimSpace(string(r[:speakMaxName]))
	}
	if out == "" {
		return "Claude"
	}
	return out
}

// SpeakText limpa um texto livre (lembrete) para ser lido: sem símbolos de marcação,
// sem URL, no máximo ~140 caracteres.
func SpeakText(s string) string {
	var out []string
	for _, w := range strings.Fields(s) {
		if strings.Contains(w, "://") || strings.HasPrefix(w, "www.") {
			continue
		}
		w = strings.Map(func(r rune) rune {
			if strings.ContainsRune("*_#`~|<>[]{}^\\/=+", r) || unicode.IsControl(r) {
				return ' '
			}
			return r
		}, w)
		out = append(out, strings.Fields(w)...)
	}
	t := strings.Join(out, " ")
	if r := []rune(t); len(r) > 140 {
		t = strings.TrimSpace(string(r[:140]))
	}
	return t
}
