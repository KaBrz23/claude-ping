//go:build darwin

package sys

// macOS. Aviso por terminal-notifier (se estiver no PATH) ou osascript; foco por bundle id.
//
// Limites conhecidos:
//   - Botões do aviso não existem (terminal-notifier só faz um clique no corpo, que roda
//     `claude-ping uri <Launch>`; o osascript não clica em nada).
//   - "Fica na tela até ser visto" (Urgent) depende do estilo "Alertas" nos Ajustes do sistema.
//   - Foco / Não Perturbe: o som por nome vai DENTRO do aviso (terminal-notifier -sound,
//     osascript "sound name"), então o macOS o silencia sozinho no Foco. Som de arquivo próprio
//     (afplay) e voz (`say`) tocam por fora e ignoram o Foco; não há leitura confiável e sem
//     permissão do Foco (Assertions.json exige Acesso Total ao Disco), por isso quiet fica false.
//   - Modo apresentação: `pmset -g assertions` (ver pmset.go).
//   - Foco na aba exata não existe; Focus ativa o app (open -b).

import (
	"os"
	"strings"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
)

const GOOS = "darwin"

const cmdTimeout = 3 * time.Second

// Notify mostra o aviso. Som por nome vai junto; som de arquivo é tocado por PlaySoundFile.
func Notify(t Toast) error {
	app := AppName()
	_, bundle := bundleFromEnv(envGet)
	if tn, err := lookPath("terminal-notifier"); err == nil {
		exe, _ := os.Executable()
		args := notifierArgs(app, t, exe, bundle, t.Icon != "" && fileExists(t.Icon))
		if _, err := run(cmdTimeout, tn, args...); err == nil {
			return nil
		}
		// terminal-notifier falhou (primeira execução sem permissão, etc.): tenta o osascript
	}
	_, err := run(cmdTimeout, "osascript", "-e", osascriptNotification(app, t))
	return err
}

// Remove tira da central o aviso com a tag (terminal-notifier -remove).
func Remove(tag, group string) {
	id := groupID(group, tag)
	if id == "" {
		return
	}
	if tn, err := lookPath("terminal-notifier"); err == nil {
		_, _ = run(cmdTimeout, tn, "-remove", id)
	}
}

// RemoveAllGroup remove todos os avisos cujo id começa com "<group>.".
func RemoveAllGroup(group string) {
	tn, err := lookPath("terminal-notifier")
	if err != nil || group == "" {
		return
	}
	out, err := run(cmdTimeout, tn, "-list", "ALL")
	if err != nil {
		return
	}
	for _, id := range parseNotifierList(out, group+".") {
		_, _ = run(cmdTimeout, tn, "-remove", id)
	}
}

// PlayFile toca um arquivo de som, desacoplado (afplay).
func PlayFile(path string) {
	if path == "" {
		return
	}
	_ = startBg("afplay", path)
}

// OpenURI abre uma URI (vscode://, https://...) com `open`.
func OpenURI(uri string) {
	if uri == "" {
		return
	}
	_ = startBg("open", uri)
}

// Origin descobre o app (terminal/editor) de onde o Claude Code roda: bundle id do ambiente
// e cadeia de processos (ps). Window.Exe guarda o bundle id.
func OriginPrompt(project string) (core.Window, []string) { return Origin(project) }

func Origin(project string) (core.Window, []string) {
	var chain []string
	if out, err := run(cmdTimeout, "ps", "-axo", "pid=,ppid=,comm="); err == nil {
		chain = chainFromProc(parsePS(out))
	}
	app, bundle := bundleFromEnv(envGet)
	if bundle == "" {
		// sem variáveis: usa o primeiro "<Nome>.app" da cadeia
		for _, n := range chain {
			if a := appFromChain([]string{n}); a != "" {
				app = a
				bundle = bundleIDs[a]
				break
			}
		}
	}
	w := core.Window{App: app, Exe: bundle, Shell: shellFromChain(chain)}
	return w, chain
}

// ValidWindow: no macOS o "janela" é o app (bundle id); basta tê-lo.
func ValidWindow(w core.Window) bool { return w.Exe != "" }

// frontBundle devolve o bundle id do app em primeiro plano. lsappinfo é rápido (~10 ms);
// o osascript (~80 ms) é só o plano B.
func frontBundle() string {
	if have("lsappinfo") {
		if asn, err := run(time.Second, "lsappinfo", "front"); err == nil {
			asn = strings.TrimSpace(asn)
			if asn != "" {
				if out, err := run(time.Second, "lsappinfo", "info", "-only", "bundleid", asn); err == nil {
					if b := parseLsappinfoBundle(out); b != "" {
						return b
					}
				}
			}
		}
	}
	out, err := run(1500*time.Millisecond, "osascript", "-e",
		`id of application (path to frontmost application as text)`)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// IsFocused: o app da sessão é o que está na frente? (não sabe qual aba/janela do app.)
func IsFocused(w core.Window, project string) (focused, known bool) {
	if w.Exe == "" {
		return false, false
	}
	front := frontBundle()
	if front == "" {
		return false, false
	}
	return strings.EqualFold(front, w.Exe), true
}

// Focus ativa o app da sessão (open -b <bundle>).
func Focus(w core.Window) bool {
	if w.Exe == "" {
		return false
	}
	if _, err := run(cmdTimeout, "open", "-b", w.Exe); err == nil {
		return true
	}
	_, err := run(cmdTimeout, "osascript", "-e", `tell application id `+appleScriptString(w.Exe)+` to activate`)
	return err == nil
}

// UserIdleSecs: segundos sem teclado/mouse (HIDIdleTime do IOKit).
func UserIdleSecs() int {
	out, err := run(2*time.Second, "ioreg", "-c", "IOHIDSystem")
	if err != nil {
		return 0
	}
	return parseHIDIdle(out)
}

// Locked: tela bloqueada, pela propriedade IOConsoleLocked do ioreg (melhor esforço, não validada em máquina real).
func Locked() bool {
	out, err := run(2*time.Second, "ioreg", "-n", "Root", "-d1")
	if err != nil {
		return false
	}
	return strings.Contains(out, `"IOConsoleLocked" = Yes`)
}

// UserState: apresentação por `pmset -g assertions` (300 ms no máximo; erro = false).
// Não Perturbe não é lido (o macOS já esconde o aviso e o som que vai nele): quiet = false.
func UserState() (presentation, quiet bool) {
	out, err := run(300*time.Millisecond, "pmset", "-g", "assertions")
	if err != nil {
		return false, false
	}
	return presentationFromPmset(out), false
}

// Voices lista as vozes instaladas (`say -v ?`).
func Voices() []Voice {
	if !have("say") {
		return nil
	}
	out, err := run(cmdTimeout, "say", "-v", "?")
	if err != nil {
		return nil
	}
	return parseSayVoices(out)
}

// Speak fala o texto com `say`, sem bloquear o hook: voz do idioma (Premium/Enhanced se
// estiver instalada) e um ritmo um pouco mais vivo que o padrão.
func Speak(text string, o SpeakOpts) {
	text = stripCtl(text)
	if text == "" || !have("say") {
		return
	}
	args := []string{"-r", "185"}
	if v, ok := PickVoice(Voices(), o.Lang, o.Voice); ok {
		args = append(args, "-v", v.ID)
	}
	// "--" impede que um texto começando com "-" vire opção
	_ = startBg("say", append(args, "--", text)...)
}
