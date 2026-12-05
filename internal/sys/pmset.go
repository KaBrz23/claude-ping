package sys

// Detecção de apresentação no macOS a partir de `pmset -g assertions` (rápido, sem permissão).
// Fica sem build tag para os testes rodarem em qualquer sistema.
//
// Regra: apresentando = algum processo CONHECIDO segura uma assertion que impede a tela de
// apagar (PreventUserIdleDisplaySleep, nome antigo NoDisplaySleepAssertion, ou o raro
// PreventDisplaySleep). Conhecidos: apps de apresentação/reunião/vídeo (Keynote, PowerPoint,
// Zoom, Teams, Webex, FaceTime, QuickTime, VLC, IINA...), `caffeinate` (para testar com
// `caffeinate -d`) e navegadores, estes só quando o motivo da assertion fala de vídeo,
// apresentação ou wake lock (o pmset não diz se a tela cheia está ativa: vídeo tocando num
// navegador conta). Qualquer outro app que segure a tela acesa (Xcode, Amphetamine, jogos,
// builds) é ignorado de propósito: reter os avisos nesses casos seria pior que avisar.
// Só vale a seção "Listed by owning process"; o resumo "Assertion status system-wide" não conta.

import (
	"regexp"
	"strings"
)

var pmsetLine = regexp.MustCompile(`^\s*pid\s+\d+\((.*)\):\s+\[0x[0-9a-fA-F]+\]\s+\S+\s+(\w+)\s+named:\s*"(.*)"`)

var displayAssertions = map[string]bool{
	"preventuseridledisplaysleep": true,
	"nodisplaysleepassertion":     true,
	"preventdisplaysleep":         true,
}

var presentingApps = []string{
	"keynote", "microsoft powerpoint", "powerpoint", "zoom.us", "microsoft teams", "msteams",
	"teams", "webex", "cisco webex", "facetime", "quicktime player", "vlc", "iina", "caffeinate",
	"slack", "skype", "discord", "google meet",
}

var browserApps = []string{
	"safari", "google chrome", "chrome", "firefox", "microsoft edge", "arc", "brave browser",
	"opera", "vivaldi", "webkit",
}

var browserReasons = []string{"video", "playing", "wake lock", "presentation", "meet", "call", "fullscreen", "full screen"}

// presentationFromPmset diz se a saída de `pmset -g assertions` indica apresentação (regra acima).
func presentationFromPmset(out string) bool {
	for _, line := range strings.Split(out, "\n") {
		m := pmsetLine.FindStringSubmatch(strings.TrimRight(line, "\r"))
		if m == nil || !displayAssertions[strings.ToLower(m[2])] {
			continue
		}
		proc, reason := strings.ToLower(m[1]), strings.ToLower(m[3])
		if matchApp(proc, presentingApps) {
			return true
		}
		if matchApp(proc, browserApps) && containsAny(reason, browserReasons) {
			return true
		}
	}
	return false
}

func matchApp(proc string, names []string) bool {
	for _, n := range names {
		if proc == n || strings.HasPrefix(proc, n+" ") || strings.HasPrefix(proc, n+" (") {
			return true
		}
	}
	return false
}

func containsAny(s string, subs []string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}
