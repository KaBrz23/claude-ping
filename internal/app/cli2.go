package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
	cnet "github.com/KaBrz23/claude-ping/internal/net"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

func splitList(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func typeIDs(list string) ([]string, string) {
	var out []string
	for _, w := range splitList(list) {
		t, ok := core.TypeFromAlias(w)
		if !ok {
			return nil, w
		}
		out = append(out, t)
	}
	return out, ""
}

// ---- regras ----

func (c *CLI) rulesList() {
	if len(c.Cfg.Rules) == 0 {
		c.say("Nenhuma regra. Exemplo: /ping se o deploy falhar, me manda no celular", "No rules. Example: /ping if the deploy fails, send it to my phone", "Ninguna regla. Ejemplo: /ping si el deploy falla, mándamelo al celular")
		return
	}
	for _, r := range c.Cfg.Rules {
		off := ""
		if r.Off {
			off = L(c.Lang, " [desligada]", " [off]", " [apagada]")
		}
		fmt.Fprintf(c.Out, "%s%s  %s\n    %s\n", r.ID, off, describeRule(c.Lang, r), r.Text)
	}
}

func describeRule(lang string, r core.Rule) string {
	var when, do []string
	w := r.When
	if w.Type != "" {
		when = append(when, L(lang, "tipo ", "type ", "tipo ")+core.TypeAlias(lang, w.Type))
	}
	if w.Project != "" {
		when = append(when, L(lang, "projeto ", "project ", "proyecto ")+w.Project)
	}
	if w.Contains != "" {
		when = append(when, L(lang, "contém \"", "contains \"", "contiene \"")+w.Contains+"\"")
	}
	if w.Branch != "" {
		when = append(when, "branch "+w.Branch)
	}
	if w.MinSecs > 0 {
		when = append(when, L(lang, "duração ≥ ", "duration ≥ ", "duración ≥ ")+core.FmtDur(w.MinSecs))
	}
	if len(when) == 0 {
		when = []string{L(lang, "sempre", "always", "siempre")}
	}
	d := r.Do
	for _, ch := range d.Channels {
		do = append(do, ch)
	}
	if d.Sound != "" {
		do = append(do, L(lang, "som ", "sound ", "sonido ")+filepath.Base(d.Sound))
	}
	if d.Urgent {
		do = append(do, L(lang, "urgente", "urgent", "urgente"))
	}
	if d.Mute {
		do = append(do, L(lang, "silenciar", "mute", "silenciar"))
	}
	if d.Silent {
		do = append(do, L(lang, "sem som", "no sound", "sin sonido"))
	}
	if d.Force {
		do = append(do, L(lang, "ignora filtros", "ignores filters", "ignora filtros"))
	}
	return strings.Join(when, " + ") + " → " + strings.Join(do, ", ")
}

func (c *CLI) rule(pa parsed) {
	if len(pa.pos) == 0 {
		c.rulesList()
		return
	}
	sub := norm(pa.pos[0])
	switch sub {
	case "add", "novo", "criar", "nueva":
		var r core.Rule
		if t := pa.flags["type"]; t != "" {
			tt, ok := core.TypeFromAlias(t)
			if !ok {
				c.say("Aviso desconhecido: %s", "Unknown notification: %s", "Aviso desconocido: %s", t)
				return
			}
			r.When.Type = tt
		}
		r.When.Project = pa.flags["project"]
		r.When.Contains = pa.flags["contains"]
		r.When.Branch = pa.flags["branch"]
		if m := pa.flags["min"]; m != "" {
			if d, ok := core.ParseDuration(m); ok {
				r.When.MinSecs = int(d.Seconds())
			}
		}
		for _, ch := range []string{"phone", "webhook", "voice", "screen"} {
			if pa.flags[ch] == "true" {
				r.Do.Channels = append(r.Do.Channels, ch)
			}
		}
		if ch := pa.flags["channels"]; ch != "" {
			r.Do.Channels = append(r.Do.Channels, splitList(ch)...)
		}
		r.Do.Sound = pa.flags["sound"]
		r.Do.Urgent = pa.flags["urgent"] == "true"
		r.Do.Mute = pa.flags["mute"] == "true"
		r.Do.Silent = pa.flags["silent"] == "true"
		r.Do.Force = pa.flags["force"] == "true"
		r.Text = pa.flags["text"]
		if r.Do.Channels == nil && r.Do.Sound == "" && !r.Do.Urgent && !r.Do.Mute && !r.Do.Silent {
			c.say("A regra precisa de uma ação (--phone, --sound, --urgent, --mute...).", "The rule needs an action (--phone, --sound, --urgent, --mute...).", "La regla necesita una acción (--phone, --sound, --urgent, --mute...).")
			return
		}
		if r.When == (core.RuleWhen{}) {
			c.say("A regra precisa de uma condição (--type, --project, --contains...).", "The rule needs a condition (--type, --project, --contains...).", "La regla necesita una condición (--type, --project, --contains...).")
			return
		}
		if contains(r.Do.Channels, "phone") && !c.Cfg.Phone.Enabled {
			c.say("Atenção: o celular ainda não está configurado (/ping phone); a regra fica guardada.", "Note: the phone is not set up yet (/ping phone); the rule is saved anyway.", "Atención: el celular aún no está configurado (/ping phone); la regla queda guardada.")
		}
		n := 1
		for {
			id := fmt.Sprintf("r%d", n)
			used := false
			for _, x := range c.Cfg.Rules {
				if x.ID == id {
					used = true
				}
			}
			if !used {
				r.ID = id
				break
			}
			n++
		}
		c.Cfg.Rules = append(c.Cfg.Rules, r)
		c.save()
		c.say("Regra %s criada: %s", "Rule %s created: %s", "Regla %s creada: %s", r.ID, describeRule(c.Lang, r))
	case "rm", "del", "apagar", "remover", "delete", "borrar":
		if len(pa.pos) < 2 {
			c.say("Use: /ping rule rm <id>", "Use: /ping rule rm <id>", "Usa: /ping rule rm <id>")
			return
		}
		q := strings.ToLower(strings.Join(pa.pos[1:], " "))
		var keep []core.Rule
		removed := 0
		for _, r := range c.Cfg.Rules {
			if strings.ToLower(r.ID) == q || (len(q) >= 4 && strings.Contains(strings.ToLower(r.Text), q)) {
				removed++
				continue
			}
			keep = append(keep, r)
		}
		if removed == 0 {
			c.say("Nenhuma regra bate com \"%s\" (veja /ping rules).", "No rule matches \"%s\" (see /ping rules).", "Ninguna regla coincide con \"%s\" (ver /ping rules).", q)
			return
		}
		c.Cfg.Rules = keep
		c.save()
		c.say("%d regra(s) apagada(s).", "%d rule(s) deleted.", "%d regla(s) borrada(s).", removed)
	case "on", "off":
		if len(pa.pos) < 2 {
			return
		}
		for i := range c.Cfg.Rules {
			if c.Cfg.Rules[i].ID == pa.pos[1] {
				c.Cfg.Rules[i].Off = sub == "off"
			}
		}
		c.save()
		c.rulesList()
	default:
		c.rulesList()
	}
}

// ---- modos ----

func (c *CLI) mode(pa parsed) {
	if len(pa.pos) == 0 {
		c.modeList()
		return
	}
	sub := norm(pa.pos[0])
	switch sub {
	case "list", "lista", "listar":
		c.modeList()
	case "off", "none", "nenhum", "normal":
		c.Cfg.Mode = ""
		c.save()
		c.say("Modo desligado: avisos normais.", "Mode off: normal notices.", "Modo apagado: avisos normales.")
	case "rm", "del", "apagar", "remover":
		if len(pa.pos) > 1 {
			delete(c.Cfg.Modes, pa.pos[1])
			if c.Cfg.Mode == pa.pos[1] {
				c.Cfg.Mode = ""
			}
			c.save()
			c.say("Modo %s apagado.", "Mode %s deleted.", "Modo %s borrado.", pa.pos[1])
		}
	case "add", "novo", "criar", "set":
		if len(pa.pos) < 2 {
			c.say("Use: /ping mode add <nome> --types error,permission --sound X --phone", "Use: /ping mode add <name> --types error,permission --sound X --phone", "Usa: /ping mode add <nombre> --types error,permission --sound X --phone")
			return
		}
		name := pa.pos[1]
		m := core.Mode{Types: map[string]string{}, Sound: pa.flags["sound"], Text: pa.flags["text"]}
		for _, w := range splitList(pa.flags["types"]) {
			st := core.ModeOn
			if i := strings.Index(w, ":"); i > 0 {
				if s, ok := stateWord(w[i+1:]); ok {
					st = s
				}
				w = w[:i]
			}
			t, ok := core.TypeFromAlias(w)
			if !ok {
				c.say("Aviso desconhecido: %s", "Unknown notification: %s", "Aviso desconocido: %s", w)
				return
			}
			m.Types[t] = st
		}
		if len(m.Types) == 0 {
			c.say("O modo precisa de --types (os outros avisos ficam desligados).", "The mode needs --types (other notices stay off).", "El modo necesita --types (los demás avisos quedan apagados).")
			return
		}
		for _, ch := range []string{"phone", "webhook", "voice"} {
			if pa.flags[ch] == "true" {
				m.Channels = append(m.Channels, ch)
			}
		}
		if c.Cfg.Modes == nil {
			c.Cfg.Modes = map[string]core.Mode{}
		}
		c.Cfg.Modes[name] = m
		c.save()
		c.say("Modo %s criado. Ative com /ping mode %s", "Mode %s created. Turn it on with /ping mode %s", "Modo %s creado. Actívalo con /ping mode %s", name, name)
	default:
		name := pa.pos[0]
		if sub == "use" || sub == "usar" || sub == "ativar" {
			if len(pa.pos) < 2 {
				return
			}
			name = pa.pos[1]
		}
		if _, ok := c.Cfg.Modes[name]; !ok {
			c.say("Não existe o modo %s (veja /ping mode list).", "There is no mode %s (see /ping mode list).", "No existe el modo %s (ver /ping mode list).", name)
			return
		}
		c.Cfg.Mode = name
		c.save()
		c.say("Modo %s ligado. /ping mode off para voltar.", "Mode %s on. /ping mode off to go back.", "Modo %s activado. /ping mode off para volver.", name)
	}
}

func (c *CLI) modeList() {
	if len(c.Cfg.Modes) == 0 {
		c.say("Nenhum modo. Exemplo: /ping cria um modo deploy: só erro e permissão, som alto, celular", "No modes. Example: /ping create a deploy mode: only error and permission, loud sound, phone", "Ningún modo. Ejemplo: /ping crea un modo deploy: solo error y permiso, sonido alto, celular")
		return
	}
	for n, m := range c.Cfg.Modes {
		act := ""
		if n == c.Cfg.Mode {
			act = " *"
		}
		var ts []string
		for t, s := range m.Types {
			ts = append(ts, core.TypeAlias(c.Lang, t)+"="+s)
		}
		fmt.Fprintf(c.Out, "%s%s: %s %s %s\n", n, act, strings.Join(ts, ","), m.Sound, strings.Join(m.Channels, "+"))
	}
}

// ---- horários silenciosos ----

func (c *CLI) quiet(pa parsed) {
	sub := "list"
	if len(pa.pos) > 0 {
		sub = norm(pa.pos[0])
	}
	switch sub {
	case "add", "novo", "criar":
		q := core.Quiet{Days: pa.flags["days"], From: pa.flags["from"], To: pa.flags["to"], Label: pa.flags["text"]}
		if q.Days == "" {
			q.Days = "daily"
		}
		if pa.flags["off"] == "true" {
			q.Mode = "off"
		}
		if o := pa.flags["only"]; o != "" {
			ids, bad := typeIDs(o)
			if bad != "" {
				c.say("Aviso desconhecido: %s", "Unknown notification: %s", "Aviso desconocido: %s", bad)
				return
			}
			q.Only = ids
		}
		if !validHM(q.From) || !validHM(q.To) {
			c.say("Use horas como 12:00 (--from 12:00 --to 13:00).", "Use times like 12:00 (--from 12:00 --to 13:00).", "Usa horas como 12:00 (--from 12:00 --to 13:00).")
			return
		}
		c.Cfg.Quiet = append(c.Cfg.Quiet, q)
		c.save()
		c.say("Horário silencioso %d criado.", "Quiet hours %d created.", "Horario silencioso %d creado.", len(c.Cfg.Quiet))
	case "rm", "del", "apagar":
		if len(pa.pos) > 1 {
			n := atoiSafe(pa.pos[1])
			if n >= 1 && n <= len(c.Cfg.Quiet) {
				c.Cfg.Quiet = append(c.Cfg.Quiet[:n-1], c.Cfg.Quiet[n:]...)
				c.save()
			}
		}
		c.quietList()
	case "clear", "limpar":
		c.Cfg.Quiet = nil
		c.save()
		c.say("Horários silenciosos apagados.", "Quiet hours cleared.", "Horarios silenciosos borrados.")
	default:
		c.quietList()
	}
}

func validHM(s string) bool {
	return len(s) >= 4 && strings.Contains(s, ":") && (s == "24:00" || func() bool {
		p := strings.SplitN(s, ":", 2)
		h, m := atoiSafe(p[0]), atoiSafe(p[1])
		return h < 24 && m < 60
	}())
}

func (c *CLI) quietList() {
	if len(c.Cfg.Quiet) == 0 {
		c.say("Nenhum horário silencioso.", "No quiet hours.", "Ningún horario silencioso.")
		return
	}
	for i, q := range c.Cfg.Quiet {
		mode := L(c.Lang, "sem som", "no sound", "sin sonido")
		if q.Mode == "off" {
			mode = L(c.Lang, "sem aviso", "no notice", "sin aviso")
		}
		only := ""
		if len(q.Only) > 0 {
			only = L(c.Lang, " · ainda avisa: ", " · still notifies: ", " · aún avisa: ") + strings.Join(q.Only, ",")
		}
		fmt.Fprintf(c.Out, "%d) %s %s-%s %s%s %s\n", i+1, q.Days, q.From, q.To, mode, only, q.Label)
	}
}

// ---- celular e webhook ----

func (c *CLI) phone(args []string) {
	p := &c.Cfg.Phone
	sub := ""
	if len(args) > 0 {
		sub = norm(args[0])
	}
	switch sub {
	case "", "setup", "configurar":
		if p.Topic == "" || !cnet.ValidTopic(p.Topic) {
			p.Topic = cnet.NewTopic()
		}
		if p.Server == "" {
			p.Server = "https://ntfy.sh"
		}
		p.Enabled = true
		c.save()
		c.phoneQR(true)
		c.phoneTest()
	case "test", "testar":
		c.phoneTest()
	case "off", "desligar":
		p.Enabled = false
		c.save()
		c.say("Celular desligado (o canal fica guardado; /ping phone liga de novo).", "Phone off (the channel is kept; /ping phone turns it back on).", "Celular apagado (el canal se guarda; /ping phone lo activa).")
	case "show", "qr", "mostrar":
		if p.Topic == "" {
			c.say("Celular ainda não configurado. Use /ping phone", "Phone not set up yet. Use /ping phone", "Celular aún no configurado. Usa /ping phone")
			return
		}
		c.phoneQR(false)
	case "reset":
		p.Topic = cnet.NewTopic()
		p.Enabled = true
		c.save()
		c.say("Canal novo criado; o antigo não recebe mais nada.", "New channel created; the old one receives nothing anymore.", "Canal nuevo creado; el anterior ya no recibe nada.")
		c.phoneQR(true)
		c.phoneTest()
	case "private", "privado":
		c.setFlag(&p.Private, args[1:], "Celular sem o nome do projeto.", "Celular com o nome do projeto.", "Phone without the project name.", "Phone with the project name.", "Celular sin el nombre del proyecto.", "Celular con el nombre del proyecto.")
	case "details", "detalhes":
		c.setFlag(&p.Details, args[1:], "Celular com o trecho da resposta.", "Celular só com tipo, projeto e hora.", "Phone with the response snippet.", "Phone with type, project and time only.", "Celular con el fragmento de la respuesta.", "Celular solo con tipo, proyecto y hora.")
	case "server", "servidor":
		if len(args) < 2 {
			c.say("Servidor: %s", "Server: %s", "Servidor: %s", p.Server)
			return
		}
		if err := cnet.ValidWebhook(args[1]); err != nil {
			c.say("Servidor recusado: %v", "Server refused: %v", "Servidor rechazado: %v", err)
			return
		}
		p.Server = strings.TrimRight(args[1], "/")
		c.save()
		c.say("Servidor ntfy: %s", "ntfy server: %s", "Servidor ntfy: %s", p.Server)
	default:
		c.say("Use: /ping phone [test|off|private on|details on|reset|server <url>|show]", "Use: /ping phone [test|off|private on|details on|reset|server <url>|show]", "Usa: /ping phone [test|off|private on|details on|reset|server <url>|show]")
	}
}

func (c *CLI) setFlag(f *bool, args []string, onPT, offPT, onEN, offEN, onES, offES string) {
	v := true
	if len(args) > 0 {
		if b, ok := isOn(args[0]); ok {
			v = b
		}
	}
	*f = v
	c.save()
	if v {
		c.say(onPT, onEN, onES)
	} else {
		c.say(offPT, offEN, offES)
	}
}

func (c *CLI) phoneQR(first bool) {
	p := c.Cfg.Phone
	u := cnet.SubscribeURL(p.Server, p.Topic)
	qr, err := cnet.QRText(u)
	if err == nil {
		fmt.Fprintln(c.Out, qr)
	}
	c.say("No celular: instale o app ntfy (Android/iOS), toque em + e escaneie o QR (ou digite o tópico).", "On your phone: install the ntfy app (Android/iOS), tap + and scan the QR (or type the topic).", "En el celular: instala la app ntfy (Android/iOS), toca + y escanea el QR (o escribe el tema).")
	c.say("Tópico secreto: %s", "Secret topic: %s", "Tema secreto: %s", p.Topic)
	c.say("Quem souber o tópico lê seus avisos: não compartilhe. /ping phone reset troca o canal.", "Anyone who knows the topic can read your notices: do not share it. /ping phone reset changes the channel.", "Quien sepa el tema puede leer tus avisos: no lo compartas. /ping phone reset cambia el canal.")
	c.say("Só vão para o celular: tipo, projeto e hora (sem trecho). Envio só quando você está ausente, na escada de 15 min ou por regra.", "Only type, project and time go to the phone (no snippet). Sent only when you are away, on the 15 min step or by rule.", "Solo van al celular: tipo, proyecto y hora (sin fragmento). Se envía solo si estás ausente, en la escalera de 15 min o por regla.")
}

func (c *CLI) phoneTest() {
	p := c.Cfg.Phone
	if p.Topic == "" {
		c.say("Celular não configurado. Use /ping phone", "Phone not set up. Use /ping phone", "Celular no configurado. Usa /ping phone")
		return
	}
	proj := core.ProjectName(c.CWD)
	if p.Private {
		proj = core.T(c.Lang, "phone.privacy")
	}
	err := cnet.SendNtfy(p.Server, p.Topic, cnet.Message{Title: c.Cfg.AppName() + ": " + L(c.Lang, "teste", "test", "prueba"), Body: proj + " · " + time.Now().Format("15:04"), Priority: 3, Tags: []string{"duck"}})
	if err != nil {
		c.say("Push de teste falhou: %v", "Test push failed: %v", "El push de prueba falló: %v", err)
		return
	}
	c.say("Push de teste enviado. Chegou no celular?", "Test push sent. Did it reach your phone?", "Push de prueba enviado. ¿Llegó al celular?")
}

func (c *CLI) webhook(args []string) {
	w := &c.Cfg.Webhook
	if len(args) == 0 {
		st := L(c.Lang, "desligado", "off", "apagado")
		if w.Enabled {
			st = w.Kind + " " + core.MaskURL(w.URL)
		}
		c.say("Webhook: %s", "Webhook: %s", "Webhook: %s", st)
		return
	}
	switch norm(args[0]) {
	case "off", "desligar":
		w.Enabled = false
		c.save()
		c.say("Webhook desligado.", "Webhook off.", "Webhook apagado.")
	case "test", "testar":
		if !w.Enabled {
			c.say("Webhook não configurado.", "Webhook not set up.", "Webhook no configurado.")
			return
		}
		err := cnet.SendWebhook(w.URL, w.Kind, cnet.Message{Title: c.Cfg.AppName() + ": " + L(c.Lang, "teste", "test", "prueba"), Body: core.ProjectName(c.CWD) + " · " + time.Now().Format("15:04"), Project: core.ProjectName(c.CWD), Type: "test", Time: time.Now().Format("15:04")})
		if err != nil {
			c.say("Teste falhou: %v", "Test failed: %v", "La prueba falló: %v", err)
			return
		}
		c.say("Teste enviado.", "Test sent.", "Prueba enviada.")
	case "details", "detalhes":
		c.setFlag(&w.Details, args[1:], "Webhook com o trecho da resposta.", "Webhook sem trecho.", "Webhook with the response snippet.", "Webhook without snippet.", "Webhook con el fragmento.", "Webhook sin fragmento.")
	default:
		if err := cnet.ValidWebhook(args[0]); err != nil {
			c.say("Endereço recusado: %v", "Address refused: %v", "Dirección rechazada: %v", err)
			return
		}
		w.URL = args[0]
		w.Kind = cnet.DetectKind(args[0])
		w.Enabled = true
		c.save()
		c.say("Webhook %s configurado (%s). Envia só em ausência, escada ou regra. Teste: /ping webhook test", "Webhook %s set up (%s). Sends only when away, on the ladder or by rule. Test: /ping webhook test", "Webhook %s configurado (%s). Envía solo en ausencia, escalera o regla. Prueba: /ping webhook test", w.Kind, core.MaskURL(w.URL))
	}
}

// ---- sons ----

func (c *CLI) sounds(args []string) {
	list := core.SoundList(sys.GOOS)
	fmt.Fprintln(c.Out, L(c.Lang, "Sons do sistema:", "System sounds:", "Sonidos del sistema:"), strings.Join(list, ", "))
	fmt.Fprintln(c.Out, L(c.Lang, "Também vale um arquivo seu (.wav no Windows; .aiff/.mp3 no Mac; .oga/.wav no Linux) ou \"nenhum\".", "Your own file also works (.wav on Windows; .aiff/.mp3 on Mac; .oga/.wav on Linux) or \"none\".", "También vale un archivo tuyo (.wav en Windows; .aiff/.mp3 en Mac; .oga/.wav en Linux) o \"ninguno\"."))
	if os.Getenv("CLAUDE_PING_DRYRUN") == "1" {
		return
	}
	names := []string{}
	if len(args) > 0 && norm(args[0]) == "all" {
		names = list
	} else {
		for _, t := range core.AllTypes {
			names = append(names, "type:"+t)
		}
	}
	fmt.Fprintln(c.Out, L(c.Lang, "Tocando (um aviso que vai sendo trocado):", "Playing (one notice being replaced):", "Reproduciendo (un aviso que se va reemplazando):"))
	for _, n := range names {
		sound, label := n, n
		if strings.HasPrefix(n, "type:") {
			t := strings.TrimPrefix(n, "type:")
			sound = core.DefaultSound(sys.GOOS, t)
			if tc, ok := c.Cfg.Types[t]; ok && tc.Sound != "" && tc.Sound != "nenhum" {
				sound = tc.Sound
			}
			label = core.TypeAlias(c.Lang, t) + " (" + filepath.Base(sound) + ")"
		}
		fmt.Fprintln(c.Out, "  "+label)
		t := sys.Toast{Tag: "sounds", Group: ToastGroup, Title: "Ping", Body: label, Icon: IconPath(&c.Cfg, "app"), Sound: sound}
		_ = sys.Notify(t)
		sys.PlaySoundFile(t)
		time.Sleep(1700 * time.Millisecond)
	}
	sys.Remove("sounds", ToastGroup)
}

// ---- teste ----

func sampleEvent(t, sid, cwd string) core.Event {
	ev := core.Event{SID: sid, CWD: cwd, Type: t}
	switch t {
	case core.TStop:
		ev.Name, ev.Snippet = "Stop", "Refactored the parser and all tests pass."
	case core.TPermission:
		ev.Name, ev.NotifType, ev.Message = "Notification", "permission_prompt", "Claude needs your permission to use Bash"
	case core.TIdle:
		ev.Name, ev.NotifType, ev.Message = "Notification", "idle_prompt", "Claude is waiting for your input"
	case core.TError:
		ev.Name, ev.ErrorKind = "StopFailure", "rate_limit"
	case core.TSubagent:
		ev.Name, ev.AgentType, ev.Snippet = "SubagentStop", "code-reviewer", "Found two small issues."
	case core.TTask:
		ev.Name, ev.TaskSubject = "TaskCompleted", "Update the changelog"
	case core.TDenied:
		ev.Name, ev.ToolName = "PermissionDenied", "Bash"
	case core.TElicitation:
		ev.Name, ev.Server = "Elicitation", "github"
	case core.TCompact:
		ev.Name, ev.Trigger = "PreCompact", "auto"
	}
	return ev
}

func (c *CLI) test(args []string) {
	types := core.AllTypes
	if len(args) > 0 {
		t, ok := core.TypeFromAlias(args[0])
		if !ok {
			c.say("Aviso desconhecido: %s", "Unknown notification: %s", "Aviso desconocido: %s", args[0])
			return
		}
		types = []string{t}
	}
	project := core.ProjectName(c.CWD)
	var win core.Window
	{
		win, _ = sys.OriginPrompt(project)
	}
	sess := core.Session{SID: "ping-test", CWD: c.CWD, Key: core.ProjectKey(c.CWD), Project: project, Branch: core.GitBranch(c.CWD), Win: win}
	for i, t := range types {
		ev := sampleEvent(t, "ping-test", c.CWD)
		s2 := sess
		s2.SID = "ping-test"
		if i > 0 {
			time.Sleep(450 * time.Millisecond)
		}
		notifyEvent(&c.Cfg, c.Lang, &ev, s2, time.Now(), true)
		c.say("Aviso de teste enviado: %s.", "Test notice sent: %s.", "Aviso de prueba enviado: %s.", core.TypeAlias(c.Lang, t))
	}
}

// ---- doctor ----

func (c *CLI) doctor() {
	ok := func(b bool) string {
		if b {
			return "OK"
		}
		return L(c.Lang, "FALTA", "MISSING", "FALTA")
	}
	fmt.Fprintf(c.Out, "Ping %s · %s/%s · %s\n", Version, runtime.GOOS, runtime.GOARCH, c.Lang)
	fmt.Fprintf(c.Out, "%s: %s\n", L(c.Lang, "Dados", "Data", "Datos"), core.Dir())
	_, cerr := os.Stat(core.ConfigPath())
	fmt.Fprintf(c.Out, "%s: %s (%s)\n", L(c.Lang, "Configuração", "Config", "Configuración"), core.ConfigPath(), map[bool]string{true: L(c.Lang, "existe", "exists", "existe"), false: L(c.Lang, "padrão (ainda não criada)", "defaults (not created yet)", "por defecto (aún no creada)")}[cerr == nil])
	root := PluginRoot()
	_, ierr := os.Stat(filepath.Join(root, "icons", "app.png"))
	fmt.Fprintf(c.Out, "%s: %s · %s: %s\n", L(c.Lang, "Plugin", "Plugin", "Plugin"), root, L(c.Lang, "ícones", "icons", "iconos"), ok(ierr == nil))
	{
		fmt.Fprintf(c.Out, "%s: %s\n", L(c.Lang, "Executável de segundo plano", "Background executable", "Ejecutable de segundo plano"), sys.GuiExe())
	}
	fmt.Fprintf(c.Out, "%s: %v\n", L(c.Lang, "Host (bandeja/lembretes) rodando", "Host (tray/reminders) running", "Host (bandeja/recordatorios) activo"), HostRunning())
	project := core.ProjectName(c.CWD)
	w, chain := sys.OriginPrompt(project)
	fmt.Fprintf(c.Out, "%s: app=%s (%s) shell=%s hwnd=%d · %s\n", L(c.Lang, "Janela de origem detectada", "Detected origin window", "Ventana de origen detectada"), w.App, AppLabel(c.Lang, w), w.Shell, w.HWND, strings.Join(chain, " < "))
	pres, quiet := sys.UserState()
	fmt.Fprintf(c.Out, "%s: %s=%v %s=%v%s · %s=%ds · %s=%v\n", L(c.Lang, "Agora", "Now", "Ahora"),
		L(c.Lang, "apresentação", "presentation", "presentación"), pres, "DND", quiet, c.dndDetail(), L(c.Lang, "parado", "idle", "inactivo"), sys.UserIdleSecs(), L(c.Lang, "bloqueado", "locked", "bloqueado"), sys.Locked())
	if c.Cfg.Phone.Enabled {
		fmt.Fprintf(c.Out, "%s: ntfy %s %s\n", L(c.Lang, "Celular", "Phone", "Celular"), c.Cfg.Phone.Server, core.MaskSecret(c.Cfg.Phone.Topic))
	}
	if c.Cfg.Webhook.Enabled {
		fmt.Fprintf(c.Out, "Webhook: %s %s\n", c.Cfg.Webhook.Kind, core.MaskURL(c.Cfg.Webhook.URL))
	}
	fmt.Fprintln(c.Out)
	fmt.Fprintln(c.Out, L(c.Lang, "Últimas decisões (por que um aviso apareceu ou não):", "Last decisions (why a notice showed or not):", "Últimas decisiones (por qué un aviso apareció o no):"))
	entries := core.ReadLog(12)
	if len(entries) == 0 {
		fmt.Fprintln(c.Out, "  "+L(c.Lang, "nada ainda: nenhum evento chegou. Os hooks do plugin estão ativos? (/plugin)", "nothing yet: no event arrived. Are the plugin hooks active? (/plugin)", "nada aún: no llegó ningún evento. ¿Están activos los hooks del plugin? (/plugin)"))
	}
	for _, e := range entries {
		t, _ := time.Parse(time.RFC3339, e.At)
		fmt.Fprintf(c.Out, "  %s  %-10s %-12s %-8s %s %s\n", t.Local().Format("15:04:05"), e.Event, e.Type, e.Result, e.Reason, msLabel(e.Ms))
	}
}

// dndDetail: no Windows mostra o nível lido do Não Perturbe (desligado, só prioridade, só alarmes).
func (c *CLI) dndDetail() string {
	switch sys.DNDLevel() {
	case sys.DNDOff:
		return " (" + L(c.Lang, "Não Perturbe desligado", "Do Not Disturb off", "No molestar apagado") + ")"
	case sys.DNDPriority:
		return " (" + L(c.Lang, "Não Perturbe: só prioridade", "Do Not Disturb: priority only", "No molestar: solo prioridad") + ")"
	case sys.DNDAlarms:
		return " (" + L(c.Lang, "Não Perturbe: só alarmes", "Do Not Disturb: alarms only", "No molestar: solo alarmas") + ")"
	}
	if sys.GOOS == "windows" {
		return " (" + L(c.Lang, "Não Perturbe: o Windows não respondeu", "Do Not Disturb: Windows did not answer", "No molestar: Windows no respondió") + ")"
	}
	return ""
}

func msLabel(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return fmt.Sprintf("(%dms)", ms)
}

func atoiSafe(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}
