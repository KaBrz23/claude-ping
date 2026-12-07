package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
		if len(rest) > 0 && rest[0] == "--json" {
			c.statusJSON()
		} else {
			c.status()
		}
	case "on", "ligar", "liga":
		if c.projectScoped("on", rest) {
			return 0
		}
		c.Cfg.Enabled = true
		c.save()
		c.say("Avisos ligados.", "Notifications on.", "Avisos activados.")
	case "off", "desligar", "desliga":
		if c.projectScoped("off", rest) {
			return 0
		}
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
		c.say("Todos os tipos e projetos voltam a avisar.", "Every type and project notifies again.", "Todos los tipos y proyectos vuelven a avisar.")
	case "short", "curto":
		c.short(rest)
	case "focus", "foco":
		c.boolSetting(rest, &c.Cfg.Filters.SkipFocused,
			"Não avisa quando a janela da sessão já está na frente (permissão e erro avisam sempre).", "Avisa sempre, mesmo com a janela na frente.",
			"Does not notify when the session window is already in front (permission and error always notify).", "Always notifies, even with the window in front.",
			"No avisa cuando la ventana de la sesión ya está al frente (permiso y error avisan siempre).", "Avisa siempre, incluso con la ventana al frente.")
	case "dnd", "naoperturbe":
		c.boolSetting(rest, &c.Cfg.Filters.DND, "Com o Não Perturbe do sistema ligado, os avisos aparecem sem som.", "Toca som mesmo com o Não Perturbe ligado.",
			"While the system Do Not Disturb is on, notices show without sound.", "Plays sound even while Do Not Disturb is on.",
			"Con el No molestar del sistema activado, los avisos aparecen sin sonido.", "Suena incluso con No molestar activado.")
	case "presentation", "apresentacao":
		c.boolSetting(rest, &c.Cfg.Filters.Presence, "Ao apresentar ou com um app em tela cheia, os avisos esperam e aparecem depois.", "Os avisos aparecem mesmo ao apresentar ou em tela cheia.",
			"While you present or an app is in full screen, notices wait and show afterwards.", "Notices show even while you present or in full screen.",
			"Al presentar o con una app en pantalla completa, los avisos esperan y aparecen después.", "Los avisos aparecen incluso al presentar o en pantalla completa.")
	case "burst", "rajada":
		c.boolSetting(rest, &c.Cfg.Burst, "Vários avisos ao mesmo tempo viram um só.", "Cada aviso aparece separado.",
			"Several notices at the same time become one.", "Each notice shows separately.",
			"Varios avisos al mismo tiempo se vuelven uno.", "Cada aviso aparece por separado.")
	case "detail", "detalhe", "detalle":
		c.detailCmd(rest)
	case "voice", "voz":
		c.voice(rest)
	case "project", "projeto":
		c.projectCmd(rest)
	case "away", "ausencia":
		if len(rest) > 0 {
			n, ok := parseAwaySecs(strings.Join(rest, " "))
			if !ok {
				c.say("Valor inválido: %s. Use segundos ou um tempo: /ping away 180, 90s, 3m", "Invalid value: %s. Use seconds or a time: /ping away 180, 90s, 3m", "Valor inválido: %s. Usa segundos o un tiempo: /ping away 180, 90s, 3m", strings.Join(rest, " "))
				return 1
			}
			c.Cfg.Filters.AwaySecs = n
			c.save()
		}
		h := humanSecs(c.Cfg.Filters.AwaySecs)
		c.say("Você conta como ausente depois de %s sem mexer no PC ou com a tela bloqueada (aí o celular/webhook recebem os avisos).", "You count as away after %s without using the PC or with the screen locked (then the phone/webhook get the notices).", "Cuentas como ausente tras %s sin usar el PC o con la pantalla bloqueada (entonces el celular/webhook reciben los avisos).", h)
	case "delay", "atraso":
		c.delay(rest)
	case "escalation", "escada":
		c.escalation(rest)
	case "snooze", "adiar":
		if len(rest) > 0 {
			now := time.Now()
			u, ok := core.ParseUntil(strings.Join(rest, " "), now)
			d := u.Sub(now)
			if !ok || d < time.Minute {
				c.say("Tempo inválido: %s. Use 10m, 15m, 1h, até 18h... (no mínimo 1m)", "Invalid time: %s. Use 10m, 15m, 1h, until 6pm... (at least 1m)", "Tiempo inválido: %s. Usa 10m, 15m, 1h, hasta las 18... (mínimo 1m)", strings.Join(rest, " "))
				return 1
			}
			c.Cfg.SnoozeMin = int(d.Minutes())
			c.save()
		}
		c.say("Botão \"Lembrar em %d min\" no aviso.", "\"Remind me in %d min\" button on the notice.", "Botón \"Recordar en %d min\" en el aviso.", c.Cfg.SnoozeMin)
	case "lang", "idioma", "language":
		c.langCmd(rest)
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

// detailCmd: nível de detalhe do aviso (full|short|private).
func (c *CLI) detailCmd(args []string) {
	if len(args) == 0 {
		c.say("Detalhe: %s. Use: /ping detail full|short|private", "Detail: %s. Use: /ping detail full|short|private", "Detalle: %s. Usa: /ping detail full|short|private", c.detailLabel(c.Cfg.Detail))
		return
	}
	switch norm(args[0]) {
	case core.DetailFull, "completo":
		c.Cfg.Detail = core.DetailFull
		c.say("Detalhe completo: o aviso mostra o começo da resposta.", "Full detail: the notice shows the start of the answer.", "Detalle completo: el aviso muestra el inicio de la respuesta.")
	case core.DetailShort, "curto", "corto":
		c.Cfg.Detail = core.DetailShort
		c.say("Detalhe curto: o aviso não mostra o trecho da resposta.", "Short detail: the notice does not show the start of the answer.", "Detalle corto: el aviso no muestra el inicio de la respuesta.")
	case core.DetailPrivate, "privado":
		c.Cfg.Detail = core.DetailPrivate
		c.say("Detalhe privado: o aviso não mostra conteúdo (trecho, motivo do erro, nome do subagente), e o celular/webhook não recebem o trecho nem o nome do projeto.", "Private detail: the notice shows no content (answer, error reason, subagent name), and the phone/webhook get neither the answer nor the project name.", "Detalle privado: el aviso no muestra contenido (fragmento, motivo del error, nombre del subagente), y el celular/webhook no reciben el fragmento ni el nombre del proyecto.")
	default:
		c.say("Use: /ping detail full|short|private", "Use: /ping detail full|short|private", "Usa: /ping detail full|short|private")
		return
	}
	c.save()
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
	// "<tipo> sound <nome>" troca o som; "sound" sozinho segue como sinônimo de "on".
	if w := norm(args[0]); len(args) >= 2 && (w == "sound" || w == "som" || w == "sonido") {
		return c.setSound(t, strings.Join(args[1:], " "))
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
		c.say("%s: aparece sem som.", "%s: shows without sound.", "%s: aparece sin sonido.", core.TypeAlias(c.Lang, t))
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
		return L(c.Lang, "com som", "with sound", "con sonido")
	case core.ModeSilent:
		return L(c.Lang, "sem som", "no sound", "sin sonido")
	}
	return L(c.Lang, "desligado", "off", "apagado")
}

// detailLabel: nome do nível de detalhe no idioma (o mesmo do painel).
func (c *CLI) detailLabel(d string) string {
	switch d {
	case core.DetailShort:
		return L(c.Lang, "curto (short)", "short", "corto (short)")
	case core.DetailPrivate:
		return L(c.Lang, "privado (private)", "private", "privado (private)")
	}
	return L(c.Lang, "completo (full)", "full", "completo (full)")
}

// onOff: "ligado"/"desligado" no idioma (fem = ligada/desligada em pt e es).
func onOff(lang string, b, fem bool) string {
	if b {
		if fem {
			return L(lang, "ligada", "on", "activada")
		}
		return L(lang, "ligado", "on", "activado")
	}
	if fem {
		return L(lang, "desligada", "off", "apagada")
	}
	return L(lang, "desligado", "off", "apagado")
}

// typeLabels: nomes dos tipos no idioma, separados por vírgula.
func typeLabels(lang string, types []string) string {
	var out []string
	for _, t := range types {
		out = append(out, escTypeLabel(lang, t))
	}
	return strings.Join(out, ", ")
}

// unknownType: tipo de aviso que não existe, com a lista dos que existem.
func (c *CLI) unknownType(w string) {
	var all []string
	for _, t := range core.AllTypes {
		all = append(all, core.TypeAlias(c.Lang, t))
	}
	c.say("Tipo de aviso desconhecido: %s. Tipos: %s", "Unknown notice type: %s. Types: %s", "Tipo de aviso desconocido: %s. Tipos: %s", w, strings.Join(all, ", "))
}

// shownMode: o que o usuário ouve. Tipo "com som" mas com som "nenhum" aparece como silencioso.
func shownMode(cfg *core.Config, t, m string) string {
	if m == core.ModeOn {
		if s := cfg.Types[t].Sound; s == "nenhum" || s == "none" {
			return core.ModeSilent
		}
	}
	return m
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

// projectScoped trata "on|off project <nome>" e "on|off this": vale só para o projeto,
// nunca liga/desliga todos os avisos.
func (c *CLI) projectScoped(action string, args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch norm(args[0]) {
	case "project", "projeto", "proyecto":
		c.projectCmd(append([]string{action}, args[1:]...))
		return true
	case "this", "este", "esta", "aqui", "here":
		c.projectCmd([]string{action, "this"})
		return true
	}
	return false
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
	now := time.Now()
	until, ok := core.ParseUntil(strings.Join(args, " "), now)
	if !ok {
		c.say("Duração inválida: use 30m, 1h, 2h, até 18h, até amanhã...", "Invalid duration: use 30m, 1h, 2h, until 6pm, until tomorrow...", "Duración inválida: usa 30m, 1h, 2h, hasta las 18, hasta mañana...")
		return
	}
	c.Cfg.MuteUntil = core.FmtTime(until)
	c.save()
	c.say("Tudo em silêncio até %s. Os avisos continuam aparecendo, sem som.", "Everything muted until %s. Notices still show, without sound.", "Todo en silencio hasta %s. Los avisos siguen apareciendo, sin sonido.", core.FmtUntil(c.Lang, until, now))
}

func (c *CLI) projectCmd(args []string) {
	if len(args) == 0 {
		c.say("Use: /ping mute project <nome> [tempo] | off project <nome> | on project <nome> | mute this", "Use: /ping mute project <name> [time] | off project <name> | on project <name> | mute this", "Usa: /ping mute project <nombre> [tiempo] | off project <nombre> | on project <nombre> | mute this")
		return
	}
	action := norm(args[0])
	rest := args[1:]
	var name string
	var until time.Time
	now := time.Now()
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
	if len(rest) > 0 && action != "on" && action != "ligar" && action != "unmute" {
		u, ok := core.ParseUntil(strings.Join(rest, " "), now)
		if !ok {
			c.say("Duração inválida: %s. Use 30m, 1h, 2h, até 18h, até amanhã... ex.: /ping mute project %s 2h", "Invalid duration: %s. Use 30m, 1h, 2h, until 6pm, until tomorrow... e.g. /ping mute project %s 2h", "Duración inválida: %s. Usa 30m, 1h, 2h, hasta las 18, hasta mañana... ej.: /ping mute project %s 2h", strings.Join(rest, " "), name)
			return
		}
		until = u
	}
	if c.Cfg.Projects == nil {
		c.Cfg.Projects = map[string]core.ProjectCfg{}
	}
	pc := c.Cfg.Projects[name]
	switch action {
	case "mute", "silenciar":
		if until.IsZero() {
			until = now.Add(8 * time.Hour)
		}
		pc.MuteUntil = core.FmtTime(until)
		c.say("Projeto %s em silêncio até %s.", "Project %s muted until %s.", "Proyecto %s en silencio hasta %s.", name, core.FmtUntil(c.Lang, until, now))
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
		c.unknownType(args[0])
		return
	}
	c.Cfg.Only = core.Only{Types: types}
	c.save()
	c.say("Só avisa: %s. /ping all volta ao normal.", "Only notifies: %s. /ping all goes back to normal.", "Solo avisa: %s. /ping all vuelve a lo normal.", typeLabels(c.Lang, types))
}

func (c *CLI) short(args []string) {
	if len(args) == 0 {
		c.say("Respostas com menos de %ds não avisam.", "Answers shorter than %ds do not notify.", "Respuestas de menos de %ds no avisan.", c.Cfg.Filters.ShortSecs)
		return
	}
	if norm(args[0]) == "off" || args[0] == "0" {
		c.Cfg.Filters.ShortSecs = 0
		c.save()
		c.say("Avisa \"terminou\" em toda resposta, mesmo curta.", "Notifies \"done\" on every answer, even short ones.", "Avisa \"terminó\" en toda respuesta, incluso corta.")
		return
	}
	d, ok := core.ParseDuration(args[0])
	if !ok {
		n, err := strconv.Atoi(args[0])
		if err != nil {
			c.say("Use: /ping short <segundos|off>   ex.: /ping short 60", "Use: /ping short <seconds|off>   e.g. /ping short 60", "Usa: /ping short <segundos|off>   ej.: /ping short 60")
			return
		}
		d = time.Duration(n) * time.Second
	} else if _, err := strconv.Atoi(args[0]); err == nil { // número solto = segundos aqui
		n, _ := strconv.Atoi(args[0])
		d = time.Duration(n) * time.Second
	}
	c.Cfg.Filters.ShortSecs = int(d.Seconds())
	c.save()
	c.say("Respostas com menos de %ds não avisam.", "Answers shorter than %ds do not notify.", "Respuestas de menos de %ds no avisan.", c.Cfg.Filters.ShortSecs)
}

func (c *CLI) delay(args []string) {
	if len(args) > 0 {
		t, tok := core.TypeFromAlias(args[0])
		n, err := 0, error(nil)
		if len(args) >= 2 {
			n, err = strconv.Atoi(args[1])
		}
		if len(args) < 2 || !tok || (t != core.TPermission && t != core.TIdle) || err != nil || n < 0 || n > 60 {
			c.say("Use: /ping delay permissão|esperando <0 a 60 segundos>   ex.: /ping delay permissão 5", "Use: /ping delay permission|waiting <0 to 60 seconds>   e.g. /ping delay permission 5", "Usa: /ping delay permiso|esperando <0 a 60 segundos>   ej.: /ping delay permiso 5")
			return
		}
		if t == core.TPermission {
			c.Cfg.Delay.Permission = n
		} else {
			c.Cfg.Delay.Idle = n
		}
		c.save()
	}
	c.say("Espera antes de avisar: permissão %ds, esperando %ds (cancela se você responder).", "Wait before notifying: permission %ds, waiting %ds (cancelled if you answer).", "Espera antes de avisar: permiso %ds, esperando %ds (se cancela si respondes).", c.Cfg.Delay.Permission, c.Cfg.Delay.Idle)
}

func (c *CLI) escalation(args []string) {
	if len(args) > 0 {
		switch norm(args[0]) {
		case "steps", "degraus":
			st, ok := parseSteps(strings.Join(args[1:], ""))
			if !ok {
				c.say("Degraus inválidos: use minutos separados por vírgula, ex.: /ping escalation steps 0,5,15", "Invalid steps: use minutes separated by commas, e.g. /ping escalation steps 0,5,15", "Escalones inválidos: usa minutos separados por coma, ej.: /ping escalation steps 0,5,15")
				return
			}
			c.Cfg.Escalation.Steps = st
		default:
			v, ok := isOn(args[0])
			if !ok {
				c.say("Use: /ping escalation on|off | escalation steps 0,5,15", "Use: /ping escalation on|off | escalation steps 0,5,15", "Usa: /ping escalation on|off | escalation steps 0,5,15")
				return
			}
			c.Cfg.Escalation.Enabled = v
		}
		c.save()
	}
	fmt.Fprintln(c.Out, escalationText(c.Lang, c.Cfg.Escalation))
}

// parseSteps lê "0,5,15" (minutos): todos inteiros >= 0, senão recusa tudo.
func parseSteps(s string) ([]int, bool) {
	if strings.TrimSpace(s) == "" {
		return nil, false
	}
	var st []int
	for _, p := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 0 || n > 24*60 {
			return nil, false
		}
		st = append(st, n)
	}
	sort.Ints(st)
	return st, true
}

// escalationText descreve a insistência em linguagem natural.
func escalationText(lang string, e core.Escalation) string {
	if !e.Enabled {
		return L(lang, "Insistência desligada.", "Insistence off.", "Insistencia desactivada.")
	}
	mn := func(n int) string {
		return fmt.Sprintf(L(lang, "aos %d min", "at %d min", "a los %d min"), n)
	}
	var parts []string
	for i, n := range e.Steps {
		switch i {
		case 0:
			if n == 0 {
				parts = append(parts, L(lang, "aviso agora", "notice now", "aviso ahora"))
			} else {
				parts = append(parts, L(lang, "aviso ", "notice ", "aviso ")+mn(n))
			}
		case 1:
			parts = append(parts, L(lang, "de novo ", "again ", "otra vez ")+mn(n))
		default:
			parts = append(parts, L(lang, "celular ", "phone ", "celular ")+mn(n))
		}
	}
	var types []string
	for _, t := range e.Types {
		types = append(types, escTypeLabel(lang, t))
	}
	return fmt.Sprintf(L(lang, "Insistência ligada: %s · tipos: %s", "Insistence on: %s · types: %s", "Insistencia activada: %s · tipos: %s"),
		strings.Join(parts, ", "), strings.Join(types, ", "))
}

// escTypeLabel: nome curto e legível do tipo (com acento) para frases e listas.
func escTypeLabel(lang, t string) string {
	switch t {
	case core.TPermission:
		return L(lang, "permissão", "permission", "permiso")
	case core.TIdle:
		return L(lang, "esperando", "waiting", "esperando")
	case core.TError:
		return L(lang, "erro", "error", "error")
	}
	return core.TypeAlias(lang, t)
}

// parseAwaySecs aceita segundos inteiros ("180") ou um tempo ("90s", "3m").
func parseAwaySecs(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if n, err := strconv.Atoi(s); err == nil {
		return n, n >= 0 && n <= 24*3600
	}
	d, ok := core.ParseDuration(s)
	if !ok || d > 24*time.Hour {
		return 0, false
	}
	return int(d.Seconds()), true
}

// humanSecs: 45 -> "45 s", 180 -> "3 min", 200 -> "3 min 20 s", 7200 -> "2 h".
func humanSecs(n int) string {
	switch {
	case n < 60:
		return fmt.Sprintf("%d s", n)
	case n < 3600 && n%60 == 0:
		return fmt.Sprintf("%d min", n/60)
	case n < 3600:
		return fmt.Sprintf("%d min %d s", n/60, n%60)
	case n%3600 == 0:
		return fmt.Sprintf("%d h", n/3600)
	}
	return fmt.Sprintf("%d h %d min", n/3600, (n%3600)/60)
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

func (c *CLI) tray(args []string) {
	if len(args) > 0 {
		if norm(args[0]) == "hotkey" || norm(args[0]) == "atalho" {
			if len(args) > 1 {
				hk, ok := core.NormalizeHotkey(strings.Join(args[1:], ""))
				if !ok {
					c.say("Atalho inválido: %s. Use um modificador (Ctrl, Alt, Shift ou Win) mais uma letra, número ou F1-F12, ex.: Ctrl+Shift+F9", "Invalid hotkey: %s. Use a modifier (Ctrl, Alt, Shift or Win) plus a letter, digit or F1-F12, e.g. Ctrl+Shift+F9", "Atajo inválido: %s. Usa un modificador (Ctrl, Alt, Shift o Win) más una letra, número o F1-F12, ej.: Ctrl+Shift+F9", strings.Join(args[1:], " "))
					return
				}
				c.Cfg.Tray.Hotkey = hk
				c.save()
			}
		} else if v, ok := isOn(args[0]); ok {
			c.Cfg.Tray.Enabled = v
			c.save()
		} else {
			c.say("Use: /ping tray on|off | tray hotkey Ctrl+Shift+F9", "Use: /ping tray on|off | tray hotkey Ctrl+Shift+F9", "Usa: /ping tray on|off | tray hotkey Ctrl+Shift+F9")
			return
		}
	}
	switch sys.GOOS {
	case "windows":
		c.say("Pato na bandeja: %s · atalho: %s", "Tray duck: %s · hotkey: %s", "Patito en la bandeja: %s · atajo: %s", onOff(c.Lang, c.Cfg.Tray.Enabled, false), c.Cfg.Tray.Hotkey)
	case "linux":
		c.say("Pato na bandeja: %s", "Tray duck: %s", "Patito en la bandeja: %s", onOff(c.Lang, c.Cfg.Tray.Enabled, false))
		if c.Cfg.Tray.Enabled && !sys.TrayAvailable() {
			c.say("(Este desktop não tem suporte à bandeja (StatusNotifier): o pato não aparece, mas lembretes e insistência continuam. No GNOME, instale a extensão AppIndicator.)",
				"(This desktop has no tray support (StatusNotifier): the duck won't show, but reminders and escalation keep working. On GNOME, install the AppIndicator extension.)",
				"(Este escritorio no tiene soporte de bandeja (StatusNotifier): el patito no aparece, pero recordatorios e insistencia siguen. En GNOME, instala la extensión AppIndicator.)")
		}
		if len(args) > 0 && (norm(args[0]) == "hotkey" || norm(args[0]) == "atalho") {
			c.say("(No Linux não há atalho global; o clique esquerdo no pato abre a sessão que espera há mais tempo.)", "(There is no global hotkey on Linux; a left click on the duck opens the session that waited longest.)", "(En Linux no hay atajo global; el clic izquierdo en el patito abre la sesión que espera hace más tiempo.)")
		}
	default:
		c.say("Pato na bandeja: %s · atalho: %s", "Tray duck: %s · hotkey: %s", "Patito en la bandeja: %s · atajo: %s", onOff(c.Lang, c.Cfg.Tray.Enabled, false), c.Cfg.Tray.Hotkey)
		c.say("(A bandeja e o atalho só existem no Windows e no Linux.)", "(The tray and the hotkey only exist on Windows and Linux.)", "(La bandeja y el atajo solo existen en Windows y Linux.)")
	}
}

func (c *CLI) remind(args []string) {
	if len(args) < 1 {
		c.say("Use: /ping remind <tempo> <texto>   ex.: /ping remind 30m revisar o PR", "Use: /ping remind <time> <text>   e.g. /ping remind 30m review the PR", "Usa: /ping remind <tiempo> <texto>   ej.: /ping remind 30m revisar el PR")
		return
	}
	// aceita "30 min texto" juntando as primeiras palavras que formam a duração
	now := time.Now()
	var due time.Time
	var ok bool
	n := 0
	for i := 1; i <= len(args) && i <= 4; i++ {
		if u, o := core.ParseUntil(strings.Join(args[:i], " "), now); o {
			due, ok, n = u, true, i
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
	id := fmt.Sprintf("r%d", due.UnixMilli())
	core.WithGlobal(func(g *core.Global) {
		g.Reminders = append(g.Reminders, core.Reminder{ID: id, Due: due.Unix(), Text: text, Key: core.ProjectKey(c.CWD)})
	})
	EnsureHost(&c.Cfg)
	if due.YearDay() == now.YearDay() && due.Year() == now.Year() {
		c.say("Lembrete às %s: %s", "Reminder at %s: %s", "Recordatorio a las %s: %s", due.Format("15:04"), text)
	} else {
		c.say("Lembrete para %s: %s", "Reminder for %s: %s", "Recordatorio para %s: %s", core.FmtUntil(c.Lang, due, now), text)
	}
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
		line += " · " + L(c.Lang, "só ", "only ", "solo ") + typeLabels(c.Lang, cfg.Only.Types)
	}
	fmt.Fprintln(c.Out, line)
	fmt.Fprintf(c.Out, "\n%-14s %-12s %s\n", L(c.Lang, "AVISO", "NOTICE", "AVISO"), L(c.Lang, "ESTADO", "STATE", "ESTADO"), L(c.Lang, "SOM", "SOUND", "SONIDO"))
	for _, t := range core.AllTypes {
		m, _, _ := cfg.EffectiveMode(t)
		m = shownMode(cfg, t, m)
		fmt.Fprintf(c.Out, "%-14s %-12s %s\n", core.TypeAlias(c.Lang, t), c.modeLabel(m), c.soundOf(t))
	}
	fmt.Fprintln(c.Out)
	fmt.Fprintf(c.Out, L(c.Lang, "Ignora respostas com menos de %ds · janela já na frente: %s · espera antes de avisar: permissão %ds, esperando %ds\n", "Skips answers shorter than %ds · window already in front: %s · wait before notifying: permission %ds, waiting %ds\n", "Ignora respuestas de menos de %ds · ventana ya al frente: %s · espera antes de avisar: permiso %ds, esperando %ds\n"),
		cfg.Filters.ShortSecs, c.skipLabel(cfg.Filters.SkipFocused), cfg.Delay.Permission, cfg.Delay.Idle)
	fmt.Fprintln(c.Out, escalationText(c.Lang, cfg.Escalation))
	fmt.Fprintf(c.Out, L(c.Lang, "Botão Lembrar: %d min · detalhe: %s · voz: %s\n", "Remind me button: %d min · detail: %s · voice: %s\n", "Botón Recordar: %d min · detalle: %s · voz: %s\n"),
		cfg.SnoozeMin, c.detailLabel(cfg.Detail), onOff(c.Lang, cfg.Voice, true))
	phone := L(c.Lang, "desligado", "off", "apagado")
	if cfg.Phone.Enabled {
		phone = "ntfy " + core.MaskSecret(cfg.Phone.Topic)
	}
	hook := L(c.Lang, "desligado", "off", "apagado")
	if cfg.Webhook.Enabled {
		hook = cfg.Webhook.Kind + " " + core.MaskURL(cfg.Webhook.URL)
	}
	line = fmt.Sprintf(L(c.Lang, "Celular: %s · webhook: %s", "Phone: %s · webhook: %s", "Celular: %s · webhook: %s"), phone, hook)
	if sys.GOOS == "windows" {
		line += L(c.Lang, " · pato na bandeja: ", " · tray duck: ", " · patito en la bandeja: ") + onOff(c.Lang, cfg.Tray.Enabled, false)
	}
	fmt.Fprintln(c.Out, line)
	fmt.Fprintf(c.Out, L(c.Lang, "Regras: %d · modos: %d · horários silenciosos: %d · projetos com ajuste: %d\n", "Rules: %d · modes: %d · quiet hours: %d · projects with their own setting: %d\n", "Reglas: %d · modos: %d · horarios silenciosos: %d · proyectos con ajuste: %d\n"),
		len(cfg.Rules), len(cfg.Modes), len(cfg.Quiet), len(cfg.Projects))
	fmt.Fprintln(c.Out, L(c.Lang, "Ajuda: /ping help", "Help: /ping help", "Ayuda: /ping help"))
}

func (c *CLI) skipLabel(b bool) string {
	if b {
		return L(c.Lang, "não avisa", "no notice", "no avisa")
	}
	return L(c.Lang, "avisa", "notifies", "avisa")
}

// statusJSON: o estado para o painel do mod (sem texto traduzido no formato).
func (c *CLI) statusJSON() {
	cfg := &c.Cfg
	type row struct {
		Type  string `json:"type"`
		Label string `json:"label"`
		Mode  string `json:"mode"`
		Sound string `json:"sound"`
	}
	out := struct {
		Version   string `json:"version"`
		Lang      string `json:"lang"`
		Enabled   bool   `json:"enabled"`
		MuteUntil string `json:"mute_until,omitempty"`
		Mode      string `json:"mode,omitempty"`
		Phone     bool   `json:"phone"`
		Voice     bool   `json:"voice"`
		Detail    string `json:"detail"`
		Rules     int    `json:"rules"`
		Types     []row  `json:"types"`
	}{Version: Version, Lang: c.Lang, Enabled: cfg.Enabled, Mode: cfg.Mode, Voice: cfg.Voice, Detail: cfg.Detail, Rules: len(cfg.Rules)}
	if cfg.MutedAt(time.Now()) {
		if t, ok := core.ParseTime(cfg.MuteUntil); ok {
			out.MuteUntil = t.Local().Format("15:04")
		}
	}
	out.Phone = cfg.Phone.Enabled
	for _, t := range core.AllTypes {
		m, _, _ := cfg.EffectiveMode(t)
		m = shownMode(cfg, t, m)
		out.Types = append(out.Types, row{Type: t, Label: core.TypeAlias(c.Lang, t), Mode: m, Sound: c.soundOf(t)})
	}
	b, _ := json.Marshal(out)
	fmt.Fprintln(c.Out, string(b))
}

// voice: on|off, list, test, auto, <nome da voz>.
func (c *CLI) voice(args []string) {
	if len(args) > 0 {
		switch strings.ToLower(args[0]) {
		case "list", "lista", "listar":
			c.voiceList()
			return
		case "test", "teste", "probar":
			c.voiceTest()
			return
		case "auto", "reset":
			c.Cfg.VoiceName = ""
			c.save()
			c.say("Voz automática: o Ping escolhe a melhor voz local do idioma.", "Automatic voice: Ping picks the best local voice for the language.", "Voz automática: Ping elige la mejor voz local del idioma.")
			return
		}
		if v, ok := isOn(args[0]); ok {
			c.Cfg.Voice = v
			c.save()
		} else {
			name := strings.Join(args, " ")
			v, found := sys.PickVoice(sys.Voices(), c.Lang, name)
			if !found || !strings.Contains(strings.ToLower(v.Name+" "+v.ID), strings.ToLower(name)) {
				c.say("Não achei a voz \"%s\". /ping voice list mostra as instaladas.", "Voice \"%s\" not found. /ping voice list shows the installed ones.", "No encontré la voz \"%s\". /ping voice list muestra las instaladas.", name)
				return
			}
			c.Cfg.VoiceName = v.Name
			c.save()
			c.say("Voz escolhida: %s. /ping voice test para ouvir.", "Voice set: %s. /ping voice test to hear it.", "Voz elegida: %s. /ping voice test para oírla.", v.Name)
			return
		}
	}
	if c.Cfg.Voice {
		c.say("Voz curta ligada (diz só o projeto e o tipo, nunca o texto da resposta).", "Short voice on (says only the project and type, never the answer text).", "Voz corta activada (dice solo el proyecto y el tipo, nunca el texto de la respuesta).")
	} else {
		c.say("Voz desligada (padrão). /ping voice on para ligar.", "Voice off (default). /ping voice on to enable.", "Voz desactivada (por defecto). /ping voice on para activar.")
	}
	if cur := c.currentVoice(); cur != "" {
		c.say("Voz em uso: %s", "Voice in use: %s", "Voz en uso: %s", cur)
	}
}

// currentVoice: nome da voz que seria usada agora ("" = padrão do sistema).
func (c *CLI) currentVoice() string {
	if v, ok := sys.PickVoice(sys.Voices(), c.Lang, c.Cfg.VoiceName); ok {
		return v.Name
	}
	return ""
}

func (c *CLI) voiceList() {
	vs := sys.Voices()
	if len(vs) == 0 {
		c.say("Nenhuma voz local encontrada (vai usar a padrão do sistema, se houver).", "No local voice found (the system default is used, if any).", "No se encontró ninguna voz local (se usa la predeterminada, si hay).")
		return
	}
	cur := c.currentVoice()
	for _, v := range vs {
		mark := " "
		if v.Name == cur {
			mark = "*"
		}
		fmt.Fprintf(c.Out, "%s %s (%s, %s)\n", mark, v.Name, v.Lang, v.Engine)
	}
	c.say("* = voz em uso. /ping voice <nome> escolhe; /ping voice auto volta ao automático.", "* = voice in use. /ping voice <name> picks one; /ping voice auto goes back to automatic.", "* = voz en uso. /ping voice <nombre> elige; /ping voice auto vuelve al automático.")
}

func (c *CLI) voiceTest() {
	proj := L(c.Lang, "exemplo", "example", "ejemplo")
	sys.Speak(core.SpeakPhrase(c.Lang, proj, core.TStop), sys.SpeakOpts{Lang: c.Lang, Voice: c.Cfg.VoiceName})
	c.say("Falando uma amostra (a voz toca em segundo plano).", "Speaking a sample (plays in the background).", "Hablando una muestra (suena en segundo plano).")
}
