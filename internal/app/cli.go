package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

// Version é preenchida no build (-ldflags).
var Version = "dev"

// CLI executa os subcomandos do /ping.
type CLI struct {
	Cfg  core.Config
	Lang string
	Out  io.Writer
	CWD  string
}

// L escolhe o texto no idioma.
func L(lang, pt, en, es string) string {
	switch lang {
	case core.LangPT:
		return pt
	case core.LangES:
		return es
	}
	return en
}

func (c *CLI) say(pt, en, es string, args ...any) {
	s := L(c.Lang, pt, en, es)
	if len(args) > 0 {
		s = fmt.Sprintf(s, args...)
	}
	fmt.Fprintln(c.Out, s)
}

func (c *CLI) save() {
	if err := c.Cfg.Save(); err != nil {
		c.say("Não consegui salvar a configuração: %v", "Could not save the configuration: %v", "No pude guardar la configuración: %v", err)
	}
}

// NewCLI carrega a config e resolve o idioma.
func NewCLI(out io.Writer) *CLI {
	cfg := core.LoadConfig()
	cwd, _ := os.Getwd()
	if pd := os.Getenv("CLAUDE_PROJECT_DIR"); pd != "" {
		cwd = pd
	}
	return &CLI{Cfg: cfg, Lang: core.ResolveLang(cfg.Lang), Out: out, CWD: cwd}
}

// ---- argumentos ----

type parsed struct {
	pos   []string
	flags map[string]string
}

var valueFlags = map[string]bool{
	"project": true, "type": true, "contains": true, "min": true, "branch": true, "sound": true, "text": true,
	"types": true, "days": true, "from": true, "to": true, "only": true, "channels": true,
}

func parseArgs(args []string) parsed {
	p := parsed{flags: map[string]string{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "--") {
			k := strings.TrimPrefix(a, "--")
			if eq := strings.Index(k, "="); eq > 0 {
				p.flags[k[:eq]] = k[eq+1:]
				continue
			}
			if valueFlags[k] && i+1 < len(args) {
				p.flags[k] = args[i+1]
				i++
			} else {
				p.flags[k] = "true"
			}
			continue
		}
		p.pos = append(p.pos, a)
	}
	return p
}

func norm(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.NewReplacer("ã", "a", "ç", "c", "ê", "e", "é", "e", "õ", "o", "á", "a", "í", "i", "ó", "o", "ú", "u", "â", "a", "ô", "o").Replace(s)
}

func isOn(s string) (bool, bool) {
	switch norm(s) {
	case "on", "sim", "yes", "si", "ligar", "ligado", "true", "1", "com-som", "ativar":
		return true, true
	case "off", "nao", "no", "desligar", "desligado", "false", "0", "desativar":
		return false, true
	}
	return false, false
}

func stateWord(s string) (string, bool) {
	switch norm(s) {
	case "on", "com-som", "som", "ligado", "ligar", "sound":
		return core.ModeOn, true
	case "silent", "silencioso", "silencio", "mudo", "silencioso.":
		return core.ModeSilent, true
	case "off", "desligado", "desligar", "apagado":
		return core.ModeOff, true
	}
	return "", false
}

// Run executa um comando. args não inclui o nome do programa.
func (c *CLI) Run(args []string) int {
	if len(args) == 0 {
		c.status()
		return 0
	}
	cmd := norm(args[0])
	rest := args[1:]
	pa := parseArgs(rest)

	// tipo de aviso: "<tipo> on|silent|off|sound X"
	if t, ok := core.TypeFromAlias(cmd); ok {
		return c.typeCmd(t, rest)
	}
	switch cmd {
	case "status", "estado":
		c.status()
	case "on", "ligar", "liga":
		c.Cfg.Enabled = true
		c.save()
		c.say("Avisos ligados.", "Notifications on.", "Avisos activados.")
	case "off", "desligar", "desliga":
		c.Cfg.Enabled = false
		c.save()
		c.say("Avisos desligados. (/ping on para voltar)", "Notifications off. (/ping on to turn back on)", "Avisos desactivados. (/ping on para volver)")
	case "mute", "silenciar", "silencia", "mudo":
		c.mute(rest)
	case "unmute", "desmutar", "voltar":
		c.Cfg.MuteUntil = ""
		c.save()
		c.say("Som de volta.", "Sound is back.", "Sonido de vuelta.")
	case "once", "uma-vez", "umavez", "umaVez":
		c.once()
	case "only", "so", "apenas":
		c.only(rest)
	case "all", "todos", "tudo":
		c.Cfg.Only = core.Only{}
		c.save()
		c.say("Todos os avisos valem de novo.", "All notifications count again.", "Todos los avisos valen de nuevo.")
	case "short", "curto":
		c.short(rest)
	case "focus", "foco":
		c.boolSetting(rest, &c.Cfg.Filters.SkipFocused,
			"Não avisa quando a janela da sessão já está na frente.", "Avisa sempre, mesmo com a janela na frente.",
			"No notifies when the session window is already in front.", "Always notifies, even with the window in front.",
			"No avisa cuando la ventana de la sesión ya está al frente.", "Avisa siempre, incluso con la ventana al frente.")
	case "dnd", "naoperturbe":
		c.boolSetting(rest, &c.Cfg.Filters.DND, "Respeita o Não Perturbe do sistema (aviso sem som).", "Ignora o Não Perturbe.",
			"Respects the system Do Not Disturb (silent notice).", "Ignores Do Not Disturb.",
			"Respeta No molestar del sistema (aviso sin sonido).", "Ignora No molestar.")
	case "presentation", "apresentacao":
		c.boolSetting(rest, &c.Cfg.Filters.Presence, "Modo apresentação: guarda os avisos e não mostra.", "Modo apresentação desligado.",
			"Presentation mode: holds notices and does not show them.", "Presentation mode off.",
			"Modo presentación: guarda los avisos y no los muestra.", "Modo presentación desactivado.")
	case "burst", "rajada":
		c.boolSetting(rest, &c.Cfg.Burst, "Rajadas de avisos viram um só.", "Cada aviso aparece separado.",
			"Bursts of notices become one.", "Each notice shows separately.",
			"Las ráfagas de avisos se vuelven uno.", "Cada aviso aparece por separado.")
	case "privacy", "privacidade":
		c.boolSetting(rest, &c.Cfg.Privacy, "Modo privacidade: sem trecho da resposta, sem detalhes.", "Privacidade desligada.",
			"Privacy mode: no response snippet, no details.", "Privacy off.",
			"Modo privacidad: sin fragmento de la respuesta, sin detalles.", "Privacidad desactivada.")
	case "snippet", "trecho":
		c.boolSetting(rest, &c.Cfg.Snippet, "O aviso mostra o começo da resposta.", "O aviso não mostra o trecho da resposta.",
			"The notice shows the start of the response.", "The notice no longer shows a snippet.",
			"El aviso muestra el inicio de la respuesta.", "El aviso no muestra el fragmento.")
	case "voice", "voz":
		c.voice(rest)
	case "project", "projeto":
		c.projectCmd(rest)
	case "away", "ausencia":
		if len(rest) > 0 {
			if n, err := strconv.Atoi(rest[0]); err == nil && n >= 0 {
				c.Cfg.Filters.AwaySecs = n
				c.save()
			}
		}
		c.say("Ausente = parado/bloqueado há %ds.", "Away = idle/locked for %ds.", "Ausente = inactivo/bloqueado hace %ds.", c.Cfg.Filters.AwaySecs)
	case "delay", "atraso":
		c.delay(rest)
	case "escalation", "escada":
		c.escalation(rest)
	case "snooze", "adiar":
		if len(rest) > 0 {
			if d, ok := core.ParseDuration(rest[0]); ok {
				c.Cfg.SnoozeMin = int(d.Minutes())
				c.save()
			}
		}
		c.say("Botão de adiar: %d min.", "Snooze button: %d min.", "Botón de posponer: %d min.", c.Cfg.SnoozeMin)
	case "lang", "idioma", "language":
		c.langCmd(rest)
	case "name", "nome", "nombre":
		if len(rest) == 0 || norm(rest[0]) == "reset" || norm(rest[0]) == "padrao" {
			c.Cfg.Name = ""
		} else {
			c.Cfg.Name = strings.TrimSpace(strings.Join(rest, " "))
		}
		c.save()
		if runtime.GOOS == "windows" {
			sys.Register(IconPath(&c.Cfg, "app"), c.Cfg.AppName())
		}
		c.say("Nome do remetente nos avisos: %s", "Sender name on notices: %s", "Nombre del remitente en los avisos: %s", c.Cfg.AppName())
	case "icon", "icone":
		c.icon(rest)
	case "sounds", "sons":
		c.sounds(rest)
	case "test", "testar", "teste":
		c.test(rest)
	case "doctor", "diagnostico":
		c.doctor()
	case "reset":
		c.Cfg = core.DefaultConfig()
		c.save()
		c.say("Configuração voltou ao padrão (celular e regras também).", "Settings reset to default (phone and rules too).", "La configuración volvió al valor por defecto (celular y reglas también).")
	case "remind", "lembra", "lembrar", "lembrete", "recuerda", "recordar":
		c.remind(rest)
	case "reminders", "lembretes":
		c.reminders(rest)
	case "rules", "regras", "reglas":
		c.rulesList()
	case "rule", "regra", "regla":
		c.rule(pa)
	case "mode", "modo":
		c.mode(pa)
	case "quiet", "horario", "silencio-horario":
		c.quiet(pa)
	case "phone", "celular", "movil":
		c.phone(rest)
	case "webhook":
		c.webhook(rest)
	case "tray", "bandeja":
		c.tray(rest)
	case "help", "ajuda", "ayuda", "-h", "--help":
		c.help()
	default:
		c.say("Não entendi: %s (veja /ping help)", "Did not understand: %s (see /ping help)", "No entendí: %s (ver /ping help)", strings.Join(args, " "))
		return 1
	}
	return 0
}

func (c *CLI) boolSetting(args []string, field *bool, onPT, offPT, onEN, offEN, onES, offES string) {
	if len(args) == 0 {
		*field = !*field
	} else if v, ok := isOn(args[0]); ok {
		*field = v
	} else {
		c.say("Use: on ou off", "Use: on or off", "Usa: on u off")
		return
	}
	c.save()
	if *field {
		c.say(onPT, onEN, onES)
	} else {
		c.say(offPT, offEN, offES)
	}
}

func (c *CLI) typeCmd(t string, args []string) int {
	if len(args) == 0 {
		mode := c.Cfg.TypeMode(t)
		c.say("%s: %s, som %s.", "%s: %s, sound %s.", "%s: %s, sonido %s.", core.TypeAlias(c.Lang, t), c.modeLabel(mode), c.soundOf(t))
		return 0
	}
	if m, ok := stateWord(args[0]); ok {
		if c.Cfg.Types == nil {
			c.Cfg.Types = map[string]core.TypeCfg{}
		}
		tc := c.Cfg.Types[t]
		tc.Mode = m
		c.Cfg.Types[t] = tc
		c.save()
		switch m {
		case core.ModeOn:
			c.say("%s: com som.", "%s: with sound.", "%s: con sonido.", core.TypeAlias(c.Lang, t))
		case core.ModeSilent:
			c.say("%s: aparece, sem som.", "%s: shows, without sound.", "%s: aparece, sin sonido.", core.TypeAlias(c.Lang, t))
		default:
			c.say("%s: não aparece mais.", "%s: no longer shows.", "%s: ya no aparece.", core.TypeAlias(c.Lang, t))
		}
		return 0
	}
	if norm(args[0]) == "sound" || norm(args[0]) == "som" || norm(args[0]) == "sonido" {
		if len(args) < 2 {
			c.say("Use: /ping %s som <nome|arquivo|padrao|nenhum>", "Use: /ping %s sound <name|file|default|none>", "Usa: /ping %s sound <nombre|archivo|default|ninguno>", core.TypeAlias(c.Lang, t))
			return 1
		}
		return c.setSound(t, strings.Join(args[1:], " "))
	}
	c.say("Use: /ping %s on | silent | off | sound <nome>", "Use: /ping %s on | silent | off | sound <name>", "Usa: /ping %s on | silent | off | sound <nombre>", core.TypeAlias(c.Lang, t))
	return 1
}

func (c *CLI) setSound(t, v string) int {
	if c.Cfg.Types == nil {
		c.Cfg.Types = map[string]core.TypeCfg{}
	}
	tc := c.Cfg.Types[t]
	n := norm(v)
	switch n {
	case "padrao", "default", "reset", "predeterminado":
		tc.Sound = ""
		c.Cfg.Types[t] = tc
		c.save()
		c.say("%s: som padrão (%s).", "%s: default sound (%s).", "%s: sonido por defecto (%s).", core.TypeAlias(c.Lang, t), core.DefaultSound(sys.GOOS, t))
		return 0
	case "nenhum", "none", "ninguno", "mudo":
		tc.Sound = "nenhum"
		c.Cfg.Types[t] = tc
		c.save()
		c.say("%s: aparece sem barulho.", "%s: shows without sound.", "%s: aparece sin sonido.", core.TypeAlias(c.Lang, t))
		return 0
	}
	if strings.ContainsAny(v, `/\`) {
		abs, _ := filepath.Abs(v)
		if _, err := os.Stat(abs); err != nil {
			c.say("Arquivo não encontrado: %s", "File not found: %s", "Archivo no encontrado: %s", v)
			return 1
		}
		tc.Sound = abs
		c.Cfg.Types[t] = tc
		c.save()
		c.say("%s: toca o arquivo %s.", "%s: plays the file %s.", "%s: reproduce el archivo %s.", core.TypeAlias(c.Lang, t), abs)
		return 0
	}
	for _, s := range core.SoundList(sys.GOOS) {
		if strings.EqualFold(s, v) {
			tc.Sound = s
			c.Cfg.Types[t] = tc
			c.save()
			c.say("%s: som %s.", "%s: sound %s.", "%s: sonido %s.", core.TypeAlias(c.Lang, t), s)
			return 0
		}
	}
	c.say("O som %s não existe aqui. Veja /ping sounds.", "Sound %s does not exist here. See /ping sounds.", "El sonido %s no existe aquí. Ver /ping sounds.", v)
	return 1
}

func (c *CLI) modeLabel(m string) string {
	switch m {
	case core.ModeOn:
		return L(c.Lang, "com som", "sound", "con sonido")
	case core.ModeSilent:
		return L(c.Lang, "silencioso", "silent", "silencioso")
	}
	return L(c.Lang, "desligado", "off", "apagado")
}

func (c *CLI) soundOf(t string) string {
	if tc, ok := c.Cfg.Types[t]; ok && tc.Sound != "" {
		if tc.Sound == "nenhum" {
			return L(c.Lang, "nenhum", "none", "ninguno")
		}
		return filepath.Base(tc.Sound)
	}
	return core.DefaultSound(sys.GOOS, t)
}

func (c *CLI) mute(args []string) {
	// "mute project X [tempo]" / "mute this"
	if len(args) > 0 {
		switch norm(args[0]) {
		case "project", "projeto":
			c.projectCmd(append([]string{"mute"}, args[1:]...))
			return
		case "this", "este", "esta", "aqui", "here":
			c.projectCmd(append([]string{"mute", "this"}, args[1:]...))
			return
		}
	}
	if len(args) == 0 {
		args = []string{"1h"}
	}
	if norm(args[0]) == "off" {
		c.Cfg.MuteUntil = ""
		c.save()
		c.say("Som de volta.", "Sound is back.", "Sonido de vuelta.")
		return
	}
	d, ok := core.ParseDuration(strings.Join(args, " "))
	if !ok {
		c.say("Duração inválida: use 30m, 1h, 2h...", "Invalid duration: use 30m, 1h, 2h...", "Duración inválida: usa 30m, 1h, 2h...")
		return
	}
	until := time.Now().Add(d)
	c.Cfg.MuteUntil = core.FmtTime(until)
	c.save()
	c.say("Tudo em silêncio até %s. Os avisos continuam aparecendo, sem som.", "Everything muted until %s. Notices still show, without sound.", "Todo en silencio hasta %s. Los avisos siguen apareciendo, sin sonido.", until.Format("15:04"))
}

func (c *CLI) projectCmd(args []string) {
	if len(args) == 0 {
		c.say("Use: /ping mute project <nome> [tempo] | off project <nome> | on project <nome> | mute this", "Use: /ping mute project <name> [time] | off project <name> | on project <name> | mute this", "Usa: /ping mute project <nombre> [tiempo] | off project <nombre> | on project <nombre> | mute this")
		return
	}
	action := norm(args[0])
	rest := args[1:]
	var name string
	var dur time.Duration = 0
	if len(rest) > 0 && (norm(rest[0]) == "this" || norm(rest[0]) == "este" || norm(rest[0]) == "aqui") {
		name = strings.ToLower(core.ProjectName(c.CWD))
		rest = rest[1:]
	} else if len(rest) > 0 {
		name = strings.ToLower(rest[0])
		rest = rest[1:]
	}
	if name == "" {
		name = strings.ToLower(core.ProjectName(c.CWD))
	}
	if len(rest) > 0 {
		if d, ok := core.ParseDuration(strings.Join(rest, " ")); ok {
			dur = d
		}
	}
	if c.Cfg.Projects == nil {
		c.Cfg.Projects = map[string]core.ProjectCfg{}
	}
	pc := c.Cfg.Projects[name]
	switch action {
	case "mute", "silenciar":
		if dur == 0 {
			dur = 8 * time.Hour
		}
		pc.MuteUntil = core.FmtTime(time.Now().Add(dur))
		c.say("Projeto %s em silêncio até %s.", "Project %s muted until %s.", "Proyecto %s en silencio hasta %s.", name, time.Now().Add(dur).Format("15:04"))
	case "off", "desligar":
		pc.Off = true
		c.say("Projeto %s: sem avisos.", "Project %s: no notices.", "Proyecto %s: sin avisos.", name)
	case "on", "ligar", "unmute":
		delete(c.Cfg.Projects, name)
		c.save()
		c.say("Projeto %s: avisos normais.", "Project %s: normal notices.", "Proyecto %s: avisos normales.", name)
		return
	default:
		c.say("Não entendi: %s", "Did not understand: %s", "No entendí: %s", action)
		return
	}
	c.Cfg.Projects[name] = pc
	c.save()
}

func (c *CLI) once() {
	key := core.ProjectKey(c.CWD)
	n := 0
	for _, s := range core.ListSessions() {
		if s.Key == key {
			core.WithSession(s.SID, func(x *core.Session) { x.Once = true })
			n++
		}
	}
	if n == 0 {
		c.say("Nenhuma sessão deste projeto foi vista ainda; tente de novo depois do próximo pedido.", "No session of this project seen yet; try again after the next prompt.", "Aún no se vio ninguna sesión de este proyecto; prueba otra vez tras el próximo pedido.")
		return
	}
	c.say("Vou avisar só quando esta sessão terminar (uma vez), mesmo em silêncio.", "I will notify only when this session finishes (once), even when muted.", "Avisaré solo cuando esta sesión termine (una vez), incluso en silencio.")
}

func (c *CLI) only(args []string) {
	if len(args) == 0 {
		c.say("Use: /ping only here | only <tipo>", "Use: /ping only here | only <type>", "Usa: /ping only here | only <tipo>")
		return
	}
	a := norm(args[0])
	if a == "here" || a == "aqui" || a == "este" {
		c.Cfg.Only = core.Only{Project: core.ProjectKey(c.CWD)}
		c.save()
		c.say("Só este projeto (%s) avisa. /ping all volta ao normal.", "Only this project (%s) notifies. /ping all goes back to normal.", "Solo este proyecto (%s) avisa. /ping all vuelve a lo normal.", core.ProjectName(c.CWD))
		return
	}
	var types []string
	for _, w := range args {
		if t, ok := core.TypeFromAlias(w); ok {
			types = append(types, t)
		}
	}
	if len(types) == 0 {
		c.say("Aviso desconhecido: %s", "Unknown notification: %s", "Aviso desconocido: %s", args[0])
		return
	}
	c.Cfg.Only = core.Only{Types: types}
	c.save()
	c.say("Só avisa: %s. /ping all volta ao normal.", "Only notifies: %s. /ping all goes back to normal.", "Solo avisa: %s. /ping all vuelve a lo normal.", strings.Join(types, ", "))
}

func (c *CLI) short(args []string) {
	if len(args) == 0 {
		c.say("Ignorar respostas curtas: %ds.", "Skip short responses: %ds.", "Ignorar respuestas cortas: %ds.", c.Cfg.Filters.ShortSecs)
		return
	}
	if norm(args[0]) == "off" || args[0] == "0" {
		c.Cfg.Filters.ShortSecs = 0
		c.save()
		c.say("Aviso de Terminou em toda resposta, mesmo curta.", "Done notice on every response, even short ones.", "Aviso de Terminó en toda respuesta, incluso corta.")
		return
	}
	d, ok := core.ParseDuration(args[0])
	if !ok {
		n, err := strconv.Atoi(args[0])
		if err != nil {
			c.say("Use: /ping short <segundos|off>", "Use: /ping short <seconds|off>", "Usa: /ping short <segundos|off>")
			return
		}
		d = time.Duration(n) * time.Second
	} else if _, err := strconv.Atoi(args[0]); err == nil { // número solto = segundos aqui
		n, _ := strconv.Atoi(args[0])
		d = time.Duration(n) * time.Second
	}
	c.Cfg.Filters.ShortSecs = int(d.Seconds())
	c.save()
	c.say("Respostas com menos de %ds não avisam.", "Responses shorter than %ds do not notify.", "Respuestas de menos de %ds no avisan.", c.Cfg.Filters.ShortSecs)
}

func (c *CLI) delay(args []string) {
	if len(args) >= 2 {
		n, err := strconv.Atoi(args[1])
		if err == nil && n >= 0 && n <= 60 {
			if t, ok := core.TypeFromAlias(args[0]); ok && t == core.TPermission {
				c.Cfg.Delay.Permission = n
			} else if ok && t == core.TIdle {
				c.Cfg.Delay.Idle = n
			}
			c.save()
		}
	}
	c.say("Espera antes de avisar: permissão %ds, esperando %ds (cancela se você responder).", "Wait before notifying: permission %ds, waiting %ds (cancelled if you answer).", "Espera antes de avisar: permiso %ds, esperando %ds (se cancela si respondes).", c.Cfg.Delay.Permission, c.Cfg.Delay.Idle)
}

func (c *CLI) escalation(args []string) {
	if len(args) > 0 {
		switch norm(args[0]) {
		case "steps", "degraus":
			if len(args) > 1 {
				var st []int
				for _, p := range strings.Split(args[1], ",") {
					if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && n >= 0 {
						st = append(st, n)
					}
				}
				if len(st) > 0 {
					sort.Ints(st)
					c.Cfg.Escalation.Steps = st
				}
			}
		default:
			if v, ok := isOn(args[0]); ok {
				c.Cfg.Escalation.Enabled = v
			}
		}
		c.save()
	}
	c.say("Escada: %v (min) · ativa: %v · tipos: %s", "Ladder: %v (min) · on: %v · types: %s", "Escalera: %v (min) · activa: %v · tipos: %s", c.Cfg.Escalation.Steps, c.Cfg.Escalation.Enabled, strings.Join(c.Cfg.Escalation.Types, ","))
}

func (c *CLI) langCmd(args []string) {
	if len(args) == 0 {
		c.say("Idioma: %s. Use: /ping lang pt-br | en | es", "Language: %s. Use: /ping lang pt-br | en | es", "Idioma: %s. Usa: /ping lang pt-br | en | es", c.Lang)
		return
	}
	l := core.NormLang(args[0])
	if norm(args[0]) == "auto" {
		c.Cfg.Lang = ""
		c.save()
		c.Lang = core.ResolveLang("")
		c.say("Idioma automático (%s).", "Automatic language (%s).", "Idioma automático (%s).", c.Lang)
		return
	}
	if l == "" {
		c.say("Use: /ping lang pt-br | en | es", "Use: /ping lang pt-br | en | es", "Usa: /ping lang pt-br | en | es")
		return
	}
	c.Cfg.Lang = l
	c.Lang = l
	c.save()
	c.say("Idioma: português (Brasil).", "Language: English.", "Idioma: español.")
}

func (c *CLI) icon(args []string) {
	if len(args) == 0 || norm(args[0]) == "reset" || norm(args[0]) == "padrao" {
		c.Cfg.Icon = ""
		c.save()
		c.say("Ícone padrão do Ping.", "Default Ping icon.", "Icono por defecto de Ping.")
		return
	}
	p, _ := filepath.Abs(strings.Join(args, " "))
	st, err := os.Stat(p)
	if err != nil || st.IsDir() || !strings.EqualFold(filepath.Ext(p), ".png") {
		c.say("Use um arquivo .png que exista: %s", "Use an existing .png file: %s", "Usa un archivo .png que exista: %s", p)
		return
	}
	c.Cfg.Icon = p
	c.save()
	c.say("Ícone próprio: %s (só nesta máquina).", "Custom icon: %s (this machine only).", "Icono propio: %s (solo en esta máquina).", p)
}

func (c *CLI) tray(args []string) {
	if len(args) > 0 {
		if norm(args[0]) == "hotkey" || norm(args[0]) == "atalho" {
			if len(args) > 1 {
				c.Cfg.Tray.Hotkey = strings.Join(args[1:], "")
				c.save()
			}
		} else if v, ok := isOn(args[0]); ok {
			c.Cfg.Tray.Enabled = v
			c.save()
		}
	}
	c.say("Bandeja: %v · atalho: %s", "Tray: %v · hotkey: %s", "Bandeja: %v · atajo: %s", c.Cfg.Tray.Enabled, c.Cfg.Tray.Hotkey)
}

func (c *CLI) voice(args []string) {
	if len(args) > 0 {
		if v, ok := isOn(args[0]); ok {
			c.Cfg.Voice = v
			c.save()
		}
	}
	if c.Cfg.Voice {
		c.say("Voz curta ligada (diz só o projeto e o tipo, nunca o trecho).", "Short voice on (says only the project and type, never the snippet).", "Voz corta activada (dice solo el proyecto y el tipo, nunca el fragmento).")
	} else {
		c.say("Voz desligada (padrão). /ping voice on para ligar.", "Voice off (default). /ping voice on to enable.", "Voz desactivada (por defecto). /ping voice on para activar.")
	}
}

func (c *CLI) remind(args []string) {
	if len(args) < 1 {
		c.say("Use: /ping remind <tempo> <texto>   ex.: /ping remind 30m revisar o PR", "Use: /ping remind <time> <text>   e.g. /ping remind 30m review the PR", "Usa: /ping remind <tiempo> <texto>   ej.: /ping remind 30m revisar el PR")
		return
	}
	// aceita "30 min texto" juntando as primeiras palavras que formam a duração
	var d time.Duration
	var ok bool
	n := 0
	for i := 1; i <= len(args) && i <= 2; i++ {
		if dd, o := core.ParseDuration(strings.Join(args[:i], " ")); o {
			d, ok, n = dd, true, i
		}
	}
	if !ok {
		c.say("Não entendi o tempo: %s", "Did not understand the time: %s", "No entendí el tiempo: %s", args[0])
		return
	}
	text := strings.TrimSpace(strings.Join(args[n:], " "))
	if text == "" {
		text = L(c.Lang, "Hora do lembrete", "Reminder time", "Hora del recordatorio")
	}
	due := time.Now().Add(d)
	id := fmt.Sprintf("r%d", due.UnixMilli())
	core.WithGlobal(func(g *core.Global) {
		g.Reminders = append(g.Reminders, core.Reminder{ID: id, Due: due.Unix(), Text: text, Key: core.ProjectKey(c.CWD)})
	})
	EnsureHost(&c.Cfg)
	c.say("Lembrete às %s: %s", "Reminder at %s: %s", "Recordatorio a las %s: %s", due.Format("15:04"), text)
}

func (c *CLI) reminders(args []string) {
	if len(args) > 0 && (norm(args[0]) == "clear" || norm(args[0]) == "limpar") {
		core.WithGlobal(func(g *core.Global) { g.Reminders = nil })
		c.say("Lembretes apagados.", "Reminders cleared.", "Recordatorios borrados.")
		return
	}
	g := core.ReadGlobal()
	if len(g.Reminders) == 0 {
		c.say("Nenhum lembrete.", "No reminders.", "Ningún recordatorio.")
		return
	}
	for _, r := range g.Reminders {
		fmt.Fprintf(c.Out, "%s  %s\n", time.Unix(r.Due, 0).Format("15:04"), r.Text)
	}
}

func (c *CLI) help() {
	fmt.Fprintln(c.Out, L(c.Lang, helpPT, helpEN, helpES))
}

func (c *CLI) status() {
	cfg := &c.Cfg
	fmt.Fprintf(c.Out, "Ping %s · %s\n", Version, L(c.Lang, "avisos do Claude Code", "Claude Code notifications", "avisos de Claude Code"))
	st := L(c.Lang, "ligado", "on", "activado")
	if !cfg.Enabled {
		st = L(c.Lang, "DESLIGADO", "OFF", "DESACTIVADO")
	}
	line := L(c.Lang, "Estado: ", "State: ", "Estado: ") + st
	if cfg.MutedAt(time.Now()) {
		t, _ := core.ParseTime(cfg.MuteUntil)
		line += " · " + L(c.Lang, "silenciado até ", "muted until ", "silenciado hasta ") + t.Local().Format("15:04")
	}
	if cfg.Mode != "" {
		line += " · " + L(c.Lang, "modo ", "mode ", "modo ") + cfg.Mode
	}
	if cfg.Only.Project != "" {
		line += " · " + L(c.Lang, "só ", "only ", "solo ") + filepath.Base(cfg.Only.Project)
	}
	if len(cfg.Only.Types) > 0 {
		line += " · " + L(c.Lang, "só ", "only ", "solo ") + strings.Join(cfg.Only.Types, ",")
	}
	fmt.Fprintln(c.Out, line)
	fmt.Fprintf(c.Out, "\n%-14s %-12s %s\n", L(c.Lang, "AVISO", "NOTICE", "AVISO"), L(c.Lang, "ESTADO", "STATE", "ESTADO"), L(c.Lang, "SOM", "SOUND", "SONIDO"))
	for _, t := range core.AllTypes {
		m, _, _ := cfg.EffectiveMode(t)
		fmt.Fprintf(c.Out, "%-14s %-12s %s\n", core.TypeAlias(c.Lang, t), c.modeLabel(m), c.soundOf(t))
	}
	fmt.Fprintln(c.Out)
	fmt.Fprintf(c.Out, L(c.Lang, "Resposta curta: <%ds · janela em foco: %s · espera: permissão %ds, esperando %ds\n", "Short response: <%ds · focused window: %s · wait: permission %ds, waiting %ds\n", "Respuesta corta: <%ds · ventana en foco: %s · espera: permiso %ds, esperando %ds\n"),
		cfg.Filters.ShortSecs, c.skipLabel(cfg.Filters.SkipFocused), cfg.Delay.Permission, cfg.Delay.Idle)
	fmt.Fprintf(c.Out, L(c.Lang, "Escada: %v min (%v) · lembrar: %d min · privacidade: %v · voz: %v\n", "Ladder: %v min (%v) · snooze: %d min · privacy: %v · voice: %v\n", "Escalera: %v min (%v) · posponer: %d min · privacidad: %v · voz: %v\n"),
		cfg.Escalation.Steps, cfg.Escalation.Enabled, cfg.SnoozeMin, cfg.Privacy, cfg.Voice)
	phone := L(c.Lang, "desligado", "off", "apagado")
	if cfg.Phone.Enabled {
		phone = "ntfy " + core.MaskSecret(cfg.Phone.Topic)
	}
	hook := L(c.Lang, "desligado", "off", "apagado")
	if cfg.Webhook.Enabled {
		hook = cfg.Webhook.Kind + " " + core.MaskURL(cfg.Webhook.URL)
	}
	fmt.Fprintf(c.Out, L(c.Lang, "Celular: %s · webhook: %s · bandeja: %v\n", "Phone: %s · webhook: %s · tray: %v\n", "Celular: %s · webhook: %s · bandeja: %v\n"), phone, hook, cfg.Tray.Enabled)
	fmt.Fprintf(c.Out, L(c.Lang, "Regras: %d · modos: %d · horários silenciosos: %d · projetos ajustados: %d\n", "Rules: %d · modes: %d · quiet hours: %d · projects tuned: %d\n", "Reglas: %d · modos: %d · horarios silenciosos: %d · proyectos ajustados: %d\n"),
		len(cfg.Rules), len(cfg.Modes), len(cfg.Quiet), len(cfg.Projects))
	fmt.Fprintln(c.Out, L(c.Lang, "Ajuda: /ping help", "Help: /ping help", "Ayuda: /ping help"))
}

func (c *CLI) skipLabel(b bool) string {
	if b {
		return L(c.Lang, "não avisa", "skips", "no avisa")
	}
	return L(c.Lang, "avisa", "notifies", "avisa")
}

const helpEN = `/ping                      status
/ping on | off             turn all notices on/off
/ping mute 30m | unmute    mute sound for a while
/ping once                 notify only the next "done" of this session (even if muted)
/ping only here | only <type> | all
/ping mute project <name> [time] | off project <name> | mute this
/ping <type> on | silent | off | sound <name|file|default|none>
     types: done permission waiting error subagent task denied connector compact
/ping short <secs|off> | focus on|off | dnd on|off | presentation on|off
/ping quiet add --days weekdays --from 12:00 --to 13:00 [--only error,permission] [--off] | quiet list | quiet rm <n>
/ping rule add --type error --contains deploy --phone [--project x] [--sound X] [--urgent] [--mute] --text "..." | rules | rule rm <id>
/ping mode add deploy --types error,permission --sound Looping.Alarm4 --phone | mode deploy | mode off | mode list
/ping remind 30m review the PR | reminders [clear]
/ping phone [test|off|private on|details on|reset|server <url>|show] | webhook <url>|test|off
/ping sounds | voice on|off | name <text> | icon <file.png> | lang pt-br|en|es | privacy on|off
/ping test [type] | doctor | reset`

const helpPT = `/ping                      estado
/ping on | off             liga/desliga todos os avisos
/ping mute 30m | unmute    silencia o som por um tempo
/ping once                 avisa só o próximo "terminou" desta sessão (mesmo em silêncio)
/ping only here | only <tipo> | all
/ping mute project <nome> [tempo] | off project <nome> | mute this
/ping <tipo> on | silent | off | sound <nome|arquivo|padrao|nenhum>
     tipos: terminou permissao esperando erro subagente tarefa negada conector compactando
/ping short <seg|off> | focus on|off | dnd on|off | presentation on|off
/ping quiet add --days weekdays --from 12:00 --to 13:00 [--only error,permission] [--off] | quiet list | quiet rm <n>
/ping rule add --type error --contains deploy --phone [--project x] [--sound X] [--urgent] [--mute] --text "..." | rules | rule rm <id>
/ping mode add deploy --types error,permission --sound Looping.Alarm4 --phone | mode deploy | mode off | mode list
/ping remind 30m revisar o PR | reminders [clear]
/ping phone [test|off|private on|details on|reset|server <url>|show] | webhook <url>|test|off
/ping sounds | voice on|off | name <texto> | icon <arquivo.png> | lang pt-br|en|es | privacy on|off
/ping test [tipo] | doctor | reset`

const helpES = `/ping                      estado
/ping on | off             activa/desactiva todos los avisos
/ping mute 30m | unmute    silencia el sonido un tiempo
/ping once                 avisa solo el próximo "terminó" de esta sesión (incluso en silencio)
/ping only here | only <tipo> | all
/ping mute project <nombre> [tiempo] | off project <nombre> | mute this
/ping <tipo> on | silent | off | sound <nombre|archivo|default|none>
     tipos: terminó permiso esperando error subagente tarea denegado conector compactando
/ping short <seg|off> | focus on|off | dnd on|off | presentation on|off
/ping quiet add --days weekdays --from 12:00 --to 13:00 [--only error,permission] [--off] | quiet list | quiet rm <n>
/ping rule add --type error --contains deploy --phone [--project x] [--sound X] [--urgent] [--mute] --text "..." | rules | rule rm <id>
/ping mode add deploy --types error,permission --sound Looping.Alarm4 --phone | mode deploy | mode off | mode list
/ping remind 30m revisar el PR | reminders [clear]
/ping phone [test|off|private on|details on|reset|server <url>|show] | webhook <url>|test|off
/ping sounds | voice on|off | name <texto> | icon <archivo.png> | lang pt-br|en|es | privacy on|off
/ping test [tipo] | doctor | reset`
