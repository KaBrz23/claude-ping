package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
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
		fmt.Fprintf(c.Out, "%s%s  %s\n", r.ID, off, describeRule(c.Lang, r))
		if r.Text != "" {
			fmt.Fprintf(c.Out, "    %s\n", r.Text)
		}
	}
}

func describeRule(lang string, r core.Rule) string {
	var when, do []string
	w := r.When
	if w.Type != "" {
		when = append(when, L(lang, "tipo ", "type ", "tipo ")+escTypeLabel(lang, w.Type))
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
		when = append(when, L(lang, "duração ≥ ", "duration ≥ ", "duración ≥ ")+humanSecs(w.MinSecs))
	}
	if len(when) == 0 {
		when = []string{L(lang, "sempre", "always", "siempre")}
	}
	d := r.Do
	for _, ch := range d.Channels {
		switch ch {
		case "phone":
			ch = L(lang, "celular", "phone", "celular")
		case "voice":
			ch = L(lang, "voz", "voice", "voz")
		case "screen":
			ch = L(lang, "tela", "screen", "pantalla")
		}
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
				c.unknownType(t)
				return
			}
			r.When.Type = tt
		}
		r.When.Project = pa.flags["project"]
		r.When.Contains = pa.flags["contains"]
		r.When.Branch = pa.flags["branch"]
		if m := pa.flags["min"]; m != "" {
			d, ok := core.ParseDuration(m)
			if !ok {
				c.say("Duração inválida em --min: %s. Use 30s, 5m, 1h...", "Invalid duration in --min: %s. Use 30s, 5m, 1h...", "Duración inválida en --min: %s. Usa 30s, 5m, 1h...", m)
				return
			}
			r.When.MinSecs = int(d.Seconds())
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
		if len(pa.pos) < 2 {
			c.say("Use: /ping mode rm <nome>", "Use: /ping mode rm <name>", "Usa: /ping mode rm <nombre>")
			return
		}
		if _, ok := c.Cfg.Modes[pa.pos[1]]; !ok {
			c.say("Não existe o modo %s (veja /ping mode list).", "There is no mode %s (see /ping mode list).", "No existe el modo %s (ver /ping mode list).", pa.pos[1])
			return
		}
		delete(c.Cfg.Modes, pa.pos[1])
		if c.Cfg.Mode == pa.pos[1] {
			c.Cfg.Mode = ""
		}
		c.save()
		c.say("Modo %s apagado.", "Mode %s deleted.", "Modo %s borrado.", pa.pos[1])
	case "add", "novo", "criar", "set":
		if len(pa.pos) < 2 {
			c.say("Use: /ping mode add <nome> --types error,permission --sound X --phone", "Use: /ping mode add <name> --types error,permission --sound X --phone", "Usa: /ping mode add <nombre> --types error,permission --sound X --phone")
			return
		}
		name := pa.pos[1]
		m := core.Mode{Types: map[string]string{}, Sound: pa.flags["sound"], Text: pa.flags["text"]}
		for _, w := range splitList(pa.flags["types"]) {
			st := core.ModeOn
			if i := strings.Index(w, ":"); i >= 0 {
				s, ok := stateWord(w[i+1:])
				if !ok || i == 0 {
					c.say("Formato inválido em --types: %s. Use tipo:estado com on, silent ou off, ex.: --types permission:silent,idle:off", "Invalid --types value: %s. Use type:state with on, silent or off, e.g. --types permission:silent,idle:off", "Formato inválido en --types: %s. Usa tipo:estado con on, silent u off, ej.: --types permission:silent,idle:off", w)
					return
				}
				st = s
				w = w[:i]
			}
			t, ok := core.TypeFromAlias(w)
			if !ok {
				c.unknownType(w)
				return
			}
			m.Types[t] = st
		}
		if len(m.Types) == 0 {
			c.say("O modo precisa de --types, ex.: --types error,permission:silent (os tipos que ficam de fora não avisam com o modo ligado).", "The mode needs --types, e.g. --types error,permission:silent (types left out do not notify while the mode is on).", "El modo necesita --types, ej.: --types error,permission:silent (los tipos que quedan fuera no avisan con el modo activado).")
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
			ts = append(ts, escTypeLabel(c.Lang, t)+"="+c.modeLabel(s))
		}
		sort.Strings(ts)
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
				c.unknownType(bad)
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
			only = L(c.Lang, " · ainda avisa: ", " · still notifies: ", " · aún avisa: ") + typeLabels(c.Lang, q.Only)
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
		c.phoneQR(true, hasText(args))
		c.phoneTest()
	case "test", "testar":
		c.phoneTest()
	case "off", "desligar":
		p.Enabled = false
		c.save()
		c.removeQR()
		c.say("Celular desligado (o canal fica guardado; /ping phone liga de novo).", "Phone off (the channel is kept; /ping phone turns it back on).", "Celular apagado (el canal se guarda; /ping phone lo activa).")
	case "show", "qr", "mostrar":
		if p.Topic == "" {
			c.say("Celular ainda não configurado. Use /ping phone", "Phone not set up yet. Use /ping phone", "Celular aún no configurado. Usa /ping phone")
			return
		}
		c.phoneQR(false, hasText(args))
	case "reset":
		p.Topic = cnet.NewTopic()
		p.Enabled = true
		c.save()
		c.removeQR()
		c.say("Canal novo criado; o antigo não recebe mais nada.", "New channel created; the old one receives nothing anymore.", "Canal nuevo creado; el anterior ya no recibe nada.")
		c.phoneQR(true, hasText(args))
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
		c.say("Use: /ping phone [test|off|private on|details on|reset|server <url>|show [--text]]", "Use: /ping phone [test|off|private on|details on|reset|server <url>|show [--text]]", "Usa: /ping phone [test|off|private on|details on|reset|server <url>|show [--text]]")
	}
}

func (c *CLI) setFlag(f *bool, args []string, onPT, offPT, onEN, offEN, onES, offES string) {
	v := true
	if len(args) > 0 {
		b, ok := isOn(args[0])
		if !ok {
			c.say("Use: on ou off", "Use: on or off", "Usa: on u off")
			return
		}
		v = b
	}
	*f = v
	c.save()
	if v {
		c.say(onPT, onEN, onES)
	} else {
		c.say(offPT, offEN, offES)
	}
}

func hasText(args []string) bool {
	for _, a := range args {
		if a == "--text" {
			return true
		}
	}
	return false
}

func (c *CLI) phoneQR(first, forceText bool) {
	p := c.Cfg.Phone
	u := cnet.DeepLink(p.Server, p.Topic, c.Cfg.AppName())
	if path, err := writeQR(u); err != nil {
		c.say("Não consegui gerar a imagem do QR: %v", "Could not create the QR image: %v", "No pude crear la imagen del QR: %v", err)
	} else if !viewerOK() {
		c.say("Sem janela gráfica aqui. Imagem do QR salva em: %s (ou digite o tópico no app, abaixo).", "No graphical window here. QR image saved at: %s (or type the topic in the app, below).", "Sin ventana gráfica aquí. Imagen del QR guardada en: %s (o escribe el tema en la app, abajo).", path)
	} else if openImage(path) {
		c.say("Abri o QR numa janela de imagem: %s", "Opened the QR in an image window: %s", "Abrí el QR en una ventana de imagen: %s", path)
	} else {
		c.say("Abra esta imagem: %s", "Open this image: %s", "Abre esta imagen: %s", path)
	}
	if forceText || isTTY(c.Out) {
		if qr, err := cnet.QRText(u); err == nil {
			fmt.Fprintln(c.Out, qr)
		}
	}
	c.say("1) Instale o app ntfy no celular (Android/iOS).", "1) Install the ntfy app on your phone (Android/iOS).", "1) Instala la app ntfy en el celular (Android/iOS).")
	c.say("2) Aponte a CÂMERA do celular para o QR: no Android abre o app ntfy já inscrito neste canal.", "2) Point the phone CAMERA at the QR: on Android it opens the ntfy app already subscribed to this channel.", "2) Apunta la CÁMARA del celular al QR: en Android abre la app ntfy ya suscrita a este canal.")
	c.say("3) Se não abrir (por exemplo no iPhone), abra o ntfy, toque em + e digite o tópico abaixo.", "3) If it does not open (for example on iPhone), open ntfy, tap + and type the topic below.", "3) Si no abre (por ejemplo en iPhone), abre ntfy, toca + y escribe el tema de abajo.")
	c.say("Servidor: %s", "Server: %s", "Servidor: %s", strings.TrimRight(p.Server, "/"))
	if !isDefaultNtfy(p.Server) {
		c.say("Servidor próprio: no app, ative \"Usar outro servidor\" e informe o endereço acima.", "Custom server: in the app, turn on \"Use another server\" and enter the address above.", "Servidor propio: en la app, activa \"Usar otro servidor\" e indica la dirección de arriba.")
	}
	c.say("Tópico secreto: %s", "Secret topic: %s", "Tema secreto: %s", p.Topic)
	c.say("Quem souber o tópico lê seus avisos: não compartilhe. /ping phone reset troca o canal.", "Anyone who knows the topic can read your notices: do not share it. /ping phone reset changes the channel.", "Quien sepa el tema puede leer tus avisos: no lo compartas. /ping phone reset cambia el canal.")
	c.say("O celular recebe só o tipo do aviso, o projeto e a hora (o texto da resposta só com /ping phone details on).", "The phone gets only the notice type, the project and the time (the answer text only with /ping phone details on).", "El celular recibe solo el tipo de aviso, el proyecto y la hora (el texto de la respuesta solo con /ping phone details on).")
	c.say("Ele recebe quando você está ausente, quando um aviso fica 15 min sem resposta ou quando uma regra manda.", "It gets a notice when you are away, when a notice has had no answer for 15 min, or when a rule says so.", "Recibe avisos cuando estás ausente, cuando un aviso lleva 15 min sin respuesta o cuando una regla lo pide.")
}

// qrPath é a imagem local do QR (contém o tópico secreto; apagada em phone off/reset).
func qrPath() string { return filepath.Join(core.Dir(), "phone-qr.png") }

func writeQR(link string) (string, error) {
	b, err := cnet.QRPNG(link)
	if err != nil {
		return "", err
	}
	path := qrPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func (c *CLI) removeQR() { _ = os.Remove(qrPath()) }

// openImage abre a imagem no visualizador padrão sem bloquear (false = não abriu).
// CLAUDE_PING_NOOPEN=1 e binários de teste não abrem janelas.
var openImage = func(path string) bool {
	if os.Getenv("CLAUDE_PING_NOOPEN") == "1" || testing.Testing() {
		return false
	}
	return sys.OpenViewer(path)
}

// viewerOK: há interface gráfica para abrir a imagem (trocável nos testes).
var viewerOK = sys.CanOpenViewer

// isTTY diz se a saída é um terminal de verdade (no painel do VS Code não é).
func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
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
		c.say("Webhook %s configurado (%s). Ele recebe quando você está ausente, quando um aviso fica 15 min sem resposta ou quando uma regra manda. Teste: /ping webhook test", "Webhook %s set up (%s). It gets a notice when you are away, when a notice has had no answer for 15 min, or when a rule says so. Test: /ping webhook test", "Webhook %s configurado (%s). Recibe avisos cuando estás ausente, cuando un aviso lleva 15 min sin respuesta o cuando una regla lo pide. Prueba: /ping webhook test", w.Kind, core.MaskURL(w.URL))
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
			c.unknownType(args[0])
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
	if sys.GOOS == "darwin" {
		if sys.TerminalNotifierInstalled() {
			fmt.Fprintln(c.Out, "terminal-notifier: OK "+L(c.Lang, "(clique no aviso foca a janela)", "(clicking a notice focuses the window)", "(el clic en el aviso enfoca la ventana)"))
		} else {
			fmt.Fprintln(c.Out, "terminal-notifier: "+L(c.Lang, "FALTA: sem ele o clique no aviso não foca a janela. Instale com: brew install terminal-notifier", "MISSING: without it clicking a notice does not focus the window. Install with: brew install terminal-notifier", "FALTA: sin él el clic en el aviso no enfoca la ventana. Instálalo con: brew install terminal-notifier"))
		}
		fmt.Fprintln(c.Out, L(c.Lang, "Botões no aviso: indisponíveis no macOS (exigem um app assinado). O Foco/Não Perturbe é respeitado pelo macOS no aviso e no som por nome; som de arquivo próprio e voz ignoram o Foco.", "Notice buttons: unavailable on macOS (they need a signed app). Focus/Do Not Disturb is honored by macOS for the notice and named sounds; custom sound files and voice ignore Focus.", "Botones en el aviso: no disponibles en macOS (exigen una app firmada). macOS respeta Foco/No molestar en el aviso y el sonido por nombre; los archivos de sonido propios y la voz ignoran el Foco."))
	}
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
		fmt.Fprintf(c.Out, "  %s  %-10s %-12s %-8s %s %s\n", t.Local().Format("15:04:05"), e.Event, e.Type, e.Result, ruleSuffix(c.Lang, reasonLabel(c.Lang, e.Reason), e.Rule), msLabel(e.Ms))
	}
}

// reasonLabel: o log guarda o motivo da decisão em português; o doctor mostra no idioma do usuário.
func reasonLabel(lang, r string) string {
	if lang == core.LangPT || r == "" {
		return r
	}
	exact := map[string][2]string{
		"sem aviso":                             {"no notice", "sin aviso"},
		"desligado (/ping off)":                 {"off (/ping off)", "apagado (/ping off)"},
		"projeto desligado":                     {"project off", "proyecto apagado"},
		"só uma sessão avisa (/ping only here)": {"only one session notifies (/ping only here)", "solo una sesión avisa (/ping only here)"},
		"tipo desligado":                        {"type off", "tipo apagado"},
		"resposta curta":                        {"short response", "respuesta corta"},
		"subagente rodando":                     {"subagent running", "subagente en ejecución"},
		"janela em foco":                        {"window in focus", "ventana en foco"},
		"horário silencioso":                    {"quiet hours", "horario silencioso"},
		"modo apresentação":                     {"presentation mode", "modo presentación"},
		"rajada agrupada":                       {"burst grouped", "ráfaga agrupada"},
		"você respondeu antes do aviso":         {"you answered before the notice", "respondiste antes del aviso"},
		"já avisou que terminou":                {"already notified it finished", "ya avisó que terminó"},
	}
	if v, ok := exact[r]; ok {
		return L(lang, r, v[0], v[1])
	}
	switch {
	case strings.HasPrefix(r, "regra ") && strings.HasSuffix(r, " silencia"):
		id := strings.TrimSuffix(strings.TrimPrefix(r, "regra "), " silencia")
		return L(lang, r, "rule "+id+" mutes", "regla "+id+" silencia")
	case strings.HasPrefix(r, "só ") && strings.HasSuffix(r, " avisam"):
		mid := strings.TrimSuffix(strings.TrimPrefix(r, "só "), " avisam")
		return L(lang, r, "only "+mid+" notify", "solo "+mid+" avisan")
	case strings.HasPrefix(r, "falha ao mostrar: "):
		rest := strings.TrimPrefix(r, "falha ao mostrar: ")
		return L(lang, r, "failed to show: "+rest, "fallo al mostrar: "+rest)
	}
	return r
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

// ruleSuffix junta o id da regra que casou ao motivo mostrado no doctor.
func ruleSuffix(lang, reason, rule string) string {
	if rule == "" {
		return reason
	}
	return strings.TrimSpace(reason + " [" + L(lang, "regra ", "rule ", "regla ") + rule + "]")
}

func isDefaultNtfy(server string) bool {
	s := strings.ToLower(strings.TrimRight(strings.TrimSpace(server), "/"))
	return s == "" || s == "https://ntfy.sh" || s == "ntfy.sh"
}
