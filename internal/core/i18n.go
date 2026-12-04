package core

import (
	"fmt"
	"os"
	"strings"
)

// Idiomas: pt-br, en, es.
const (
	LangPT = "pt-br"
	LangEN = "en"
	LangES = "es"
)

// LocaleHook permite à camada de sistema informar o idioma do usuário (Windows: locale da conta).
var LocaleHook func() string

func NormLang(l string) string {
	l = strings.ToLower(strings.TrimSpace(l))
	switch {
	case strings.HasPrefix(l, "pt"):
		return LangPT
	case strings.HasPrefix(l, "es"):
		return LangES
	case strings.HasPrefix(l, "en"):
		return LangEN
	}
	return ""
}

// ResolveLang: config > variáveis de ambiente > locale do sistema > inglês.
func ResolveLang(cfgLang string) string {
	if l := NormLang(cfgLang); l != "" {
		return l
	}
	for _, k := range []string{"CLAUDE_PING_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if l := NormLang(os.Getenv(k)); l != "" {
			return l
		}
	}
	if LocaleHook != nil {
		if l := NormLang(LocaleHook()); l != "" {
			return l
		}
	}
	return LangEN
}

var langIdx = map[string]int{LangPT: 0, LangEN: 1, LangES: 2}

// tr: chave -> {pt-br, en, es} (formato fmt).
var tr = map[string][3]string{}

// AddStrings registra textos de outros pacotes.
func AddStrings(m map[string][3]string) { add(m) }

func add(m map[string][3]string) {
	for k, v := range m {
		tr[k] = v
	}
}

// T devolve o texto da chave no idioma, formatado com args.
func T(lang, key string, args ...any) string {
	v, ok := tr[key]
	if !ok {
		return key
	}
	s := v[langIdx[lang]]
	if s == "" {
		s = v[1]
	}
	if len(args) == 0 {
		return strings.ReplaceAll(s, "%%", "%")
	}
	return fmt.Sprintf(s, args...)
}

// TypeAlias: apelido do tipo no idioma (para o /ping).
func TypeAlias(lang, t string) string { return T(lang, "alias."+t) }

// TypeFromAlias entende apelidos em pt/en/es.
func TypeFromAlias(a string) (string, bool) {
	a = strings.ToLower(strings.TrimSpace(a))
	r := strings.NewReplacer("ã", "a", "ç", "c", "ê", "e", "é", "e", "õ", "o", "á", "a", "í", "i", "ó", "o", "ú", "u", "â", "a")
	a = r.Replace(a)
	switch a {
	case "terminou", "stop", "fim", "done", "termino", "finished":
		return TStop, true
	case "permissao", "permission", "perm", "permiso":
		return TPermission, true
	case "esperando", "idle", "espera", "waiting", "esperandote":
		return TIdle, true
	case "erro", "error", "falha", "fail":
		return TError, true
	case "subagente", "subagent", "agente", "agent", "agent-done":
		return TSubagent, true
	case "tarefa", "task", "tarea":
		return TTask, true
	case "negada", "denied", "bloqueada", "negado", "denegado":
		return TDenied, true
	case "conector", "elicitation", "pergunta", "connector", "conectores":
		return TElicitation, true
	case "compactando", "compact", "resumo", "compactar", "compacting":
		return TCompact, true
	}
	return "", false
}

func init() {
	add(map[string][3]string{
		// títulos dos avisos
		"t.stop":        {"Terminou", "Done", "Terminó"},
		"t.permission":  {"Precisa da sua permissão", "Needs your permission", "Necesita tu permiso"},
		"t.idle":        {"Esperando você", "Waiting for you", "Esperándote"},
		"t.error":       {"Deu erro", "Something went wrong", "Hubo un error"},
		"t.subagent":    {"Subagente terminou", "Subagent finished", "Subagente terminó"},
		"t.task":        {"Tarefa concluída", "Task completed", "Tarea completada"},
		"t.denied":      {"Permissão negada", "Permission denied", "Permiso denegado"},
		"t.elicitation": {"Pergunta de conector", "Connector question", "Pregunta de conector"},
		"t.compact":     {"Compactando a conversa", "Compacting the conversation", "Compactando la conversación"},
		"t.reminder":    {"Lembrete", "Reminder", "Recordatorio"},
		// apelidos (formas curtas do /ping)
		"alias.stop":        {"terminou", "done", "terminó"},
		"alias.permission":  {"permissao", "permission", "permiso"},
		"alias.idle":        {"esperando", "waiting", "esperando"},
		"alias.error":       {"erro", "error", "error"},
		"alias.subagent":    {"subagente", "subagent", "subagente"},
		"alias.task":        {"tarefa", "task", "tarea"},
		"alias.denied":      {"negada", "denied", "denegado"},
		"alias.elicitation": {"conector", "connector", "conector"},
		"alias.compact":     {"compactando", "compact", "compactando"},
		// textos dos avisos
		"b.stop":           {"Terminou. Sua vez.", "Done. Your turn.", "Terminó. Tu turno."},
		"b.stop_dur":       {"Terminou em %s. Sua vez.", "Done in %s. Your turn.", "Terminó en %s. Tu turno."},
		"b.error":          {"A resposta parou por erro.", "The response stopped with an error.", "La respuesta se detuvo por un error."},
		"b.error_kind":     {"A resposta parou: %s.", "The response stopped: %s.", "La respuesta se detuvo: %s."},
		"b.need":           {"Claude precisa de você", "Claude needs you", "Claude te necesita"},
		"b.perm_tool":      {"Claude precisa da sua permissão para usar %s", "Claude needs your permission to use %s", "Claude necesita tu permiso para usar %s"},
		"b.waiting":        {"Claude está esperando sua resposta", "Claude is waiting for your input", "Claude está esperando tu respuesta"},
		"b.attention":      {"Claude Code precisa da sua atenção", "Claude Code needs your attention", "Claude Code necesita tu atención"},
		"b.plan":           {"Claude Code precisa que você aprove o plano", "Claude Code needs your approval for the plan", "Claude Code necesita que apruebes el plan"},
		"b.question":       {"Claude tem uma pergunta para você", "Claude has a question for you", "Claude tiene una pregunta para ti"},
		"b.subagent_n":     {"O subagente %s terminou.", "The %s subagent finished.", "El subagente %s terminó."},
		"b.subagent":       {"Um subagente terminou.", "A subagent finished.", "Un subagente terminó."},
		"b.task_n":         {"Concluída: %s", "Completed: %s", "Completada: %s"},
		"b.task":           {"Uma tarefa foi concluída.", "A task was completed.", "Se completó una tarea."},
		"b.denied_n":       {"O uso de %s foi bloqueado.", "Using %s was blocked.", "Se bloqueó el uso de %s."},
		"b.denied":         {"Uma ação foi bloqueada.", "An action was blocked.", "Se bloqueó una acción."},
		"b.elic_n":         {"O conector %s está pedindo uma informação.", "The %s connector is asking for input.", "El conector %s está pidiendo información."},
		"b.elic":           {"Um conector está pedindo uma informação.", "A connector is asking for input.", "Un conector está pidiendo información."},
		"b.compact_manual": {"Resumindo a conversa, como você pediu.", "Summarizing the conversation, as you asked.", "Resumiendo la conversación, como pediste."},
		"b.compact_auto":   {"A conversa ficou longa e está sendo resumida.", "The conversation got long and is being summarized.", "La conversación se hizo larga y se está resumiendo."},
		"b.privacy":        {"Veja na sessão.", "See the session.", "Mira la sesión."},
		// botões e cabeçalhos
		"btn.open_in":      {"Abrir no %s", "Open in %s", "Abrir en %s"},
		"btn.open":         {"Abrir", "Open", "Abrir"},
		"btn.snooze":       {"Lembrar em %d min", "Remind me in %d min", "Recordar en %d min"},
		"btn.dismiss":      {"Dispensar", "Dismiss", "Descartar"},
		"burst.title":      {"Várias sessões", "Several sessions", "Varias sesiones"},
		"burst.body":       {"%d avisos recentes: %s", "%d recent notices: %s", "%d avisos recientes: %s"},
		"held.title":       {"Avisos guardados", "Held notifications", "Avisos guardados"},
		"held.body":        {"%d aviso(s) chegaram enquanto você apresentava.", "%d notice(s) arrived while you were presenting.", "%d aviso(s) llegaron mientras presentabas."},
		"esc.title":        {"Ainda esperando: %s", "Still waiting: %s", "Todavía esperando: %s"},
		"esc.body":         {"Há %s sem resposta.", "No answer for %s.", "Sin respuesta desde hace %s."},
		"rem.snoozed":      {"Lembrete: %s", "Reminder: %s", "Recordatorio: %s"},
		"phone.privacy":    {"uma sessão", "a session", "una sesión"},
		"tray.tip":         {"Ping: %d esperando", "Ping: %d waiting", "Ping: %d esperando"},
		"tray.none":        {"Ping: nada esperando", "Ping: nothing waiting", "Ping: nada esperando"},
		"tray.quit":        {"Sair do Ping", "Quit Ping", "Salir de Ping"},
		"tray.empty":       {"Nenhuma sessão esperando", "No session waiting", "Ninguna sesión esperando"},
		"tray.mute1h":      {"Silenciar por 1 hora", "Mute for 1 hour", "Silenciar por 1 hora"},
		"tray.unmute":      {"Voltar a avisar", "Unmute", "Volver a avisar"},
		"tray.lang_header": {"Esperando", "Waiting", "Esperando"},
	})
}
