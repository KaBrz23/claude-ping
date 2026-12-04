package core

import (
	"fmt"
	"strings"
	"time"
)

// Facts são os fatos do momento que o chamador coleta (janela, ausência etc.).
type Facts struct {
	Now          time.Time
	Focused      bool // a janela da sessão está na frente
	FocusKnown   bool
	Away         bool
	Presentation bool
	DND          bool
	Duration     int // segundos desde o pedido (-1 = desconhecido)
	GOOS         string
	Forced       bool // /ping test: ignora filtros
}

const (
	RShow   = "show"
	RSilent = "silent"
	RHold   = "hold"
	RSkip   = "skip"
)

type Decision struct {
	Result      string
	Reason      string
	Sound       string // "" = sem som; nome do sistema ou caminho de arquivo
	Urgent      bool   // fica na tela até ser visto
	Phone       bool
	Webhook     bool
	Voice       bool
	Terminal    bool
	Rule        string
	ConsumeOnce bool
}

func skip(why string) Decision { return Decision{Result: RSkip, Reason: why} }

// DefaultSound é o som padrão de cada tipo por sistema.
func DefaultSound(goos, t string) string {
	switch goos {
	case "windows":
		switch t {
		case TStop:
			return "Mail"
		case TPermission:
			return "Looping.Alarm2"
		case TIdle:
			return "IM"
		case TError:
			return "Looping.Alarm6"
		case TReminder:
			return "Reminder"
		}
		return "Default"
	case "darwin":
		switch t {
		case TStop:
			return "Glass"
		case TPermission:
			return "Hero"
		case TIdle:
			return "Ping"
		case TError:
			return "Basso"
		case TReminder:
			return "Submarine"
		}
		return "Pop"
	}
	switch t {
	case TStop:
		return "complete"
	case TPermission:
		return "dialog-warning"
	case TIdle:
		return "message-new-instant"
	case TError:
		return "dialog-error"
	case TReminder:
		return "bell"
	}
	return "bell"
}

// StrongSound é o som usado na escada (5 min).
func StrongSound(goos string) string {
	switch goos {
	case "windows":
		return "Looping.Alarm4"
	case "darwin":
		return "Sosumi"
	}
	return "dialog-error"
}

func IsUrgentType(t string) bool { return t == TPermission || t == TError }

// ProjectCfgFor procura a config do projeto por nome (minúsculo) ou chave.
func (c *Config) ProjectCfgFor(sess *Session) (ProjectCfg, bool) {
	if c.Projects == nil {
		return ProjectCfg{}, false
	}
	if p, ok := c.Projects[strings.ToLower(sess.Project)]; ok {
		return p, true
	}
	if p, ok := c.Projects[sess.Key]; ok {
		return p, true
	}
	return ProjectCfg{}, false
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// RuleMatches avalia a condição de uma regra.
func RuleMatches(r *Rule, t string, sess *Session, text string, dur int) bool {
	if r.Off {
		return false
	}
	w := r.When
	if w.Type != "" && w.Type != t {
		return false
	}
	if w.Project != "" && !containsFold(sess.Project, w.Project) && !containsFold(sess.Key, w.Project) {
		return false
	}
	if w.Branch != "" && !containsFold(sess.Branch, w.Branch) {
		return false
	}
	if w.Contains != "" && !containsFold(text, w.Contains) {
		return false
	}
	if w.MinSecs > 0 && dur < w.MinSecs {
		return false
	}
	return true
}

// QuietActive diz se algum horário silencioso cobre o instante; devolve a janela.
func QuietActive(qs []Quiet, now time.Time) (*Quiet, bool) {
	for i := range qs {
		q := &qs[i]
		if dayMatches(q.Days, now.Weekday()) && inWindow(q.From, q.To, now) {
			return q, true
		}
		// janela que cruzou a meia-noite e começou ontem
		if timeLess(q.To, q.From) {
			y := now.Add(-24 * time.Hour)
			if dayMatches(q.Days, y.Weekday()) && inWindow(q.From, q.To, now) {
				return q, true
			}
		}
	}
	return nil, false
}

func hm(s string) (int, bool) {
	var h, m int
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return 0, false
	}
	if s == "24:00" {
		return 1440, true
	}
	h, m = atoi(parts[0]), atoi(parts[1])
	if h > 23 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func timeLess(a, b string) bool {
	x, ok1 := hm(a)
	y, ok2 := hm(b)
	return ok1 && ok2 && x < y
}

func inWindow(from, to string, now time.Time) bool {
	f, ok1 := hm(from)
	t, ok2 := hm(to)
	if !ok1 || !ok2 {
		return false
	}
	cur := now.Hour()*60 + now.Minute()
	if f == t {
		return false
	}
	if f < t {
		return cur >= f && cur < t
	}
	return cur >= f || cur < t // cruza a meia-noite
}

var dayNames = map[string]time.Weekday{
	"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday,
	"thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday,
}

func dayMatches(spec string, d time.Weekday) bool {
	spec = strings.ToLower(strings.TrimSpace(spec))
	switch spec {
	case "", "daily", "all":
		return true
	case "weekdays":
		return d >= time.Monday && d <= time.Friday
	case "weekend":
		return d == time.Saturday || d == time.Sunday
	}
	for _, p := range strings.Split(spec, ",") {
		if wd, ok := dayNames[strings.TrimSpace(p)]; ok && wd == d {
			return true
		}
	}
	return false
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// EffectiveMode: modo do tipo considerando o modo nomeado ativo.
func (c *Config) EffectiveMode(t string) (mode string, modeSound string, extra []string) {
	mode = c.TypeMode(t)
	if c.Mode != "" {
		if m, ok := c.Modes[c.Mode]; ok {
			if v, ok := m.Types[t]; ok {
				mode = v
			} else {
				mode = ModeOff
			}
			return mode, m.Sound, m.Channels
		}
	}
	return mode, "", nil
}

// Decide aplica toda a cadeia de filtros e devolve o que fazer com o aviso.
// `text` é o conteúdo (corpo + trecho) usado pelas regras.
func Decide(cfg *Config, ev *Event, sess *Session, f Facts, text string) Decision {
	t := ev.Type
	if t == "" {
		return skip("sem aviso")
	}
	force := f.Forced
	var d Decision

	if !cfg.Enabled && !force {
		return skip("desligado (/ping off)")
	}
	// regras (cumulativas)
	var ruleMute, ruleSilent, ruleForce bool
	var ruleSound string
	var chans []string
	for i := range cfg.Rules {
		r := &cfg.Rules[i]
		if !RuleMatches(r, t, sess, text, f.Duration) {
			continue
		}
		d.Rule = r.ID
		ruleMute = ruleMute || r.Do.Mute
		ruleSilent = ruleSilent || r.Do.Silent
		ruleForce = ruleForce || r.Do.Force
		d.Urgent = d.Urgent || r.Do.Urgent
		if r.Do.Sound != "" {
			ruleSound = r.Do.Sound
		}
		chans = append(chans, r.Do.Channels...)
	}
	if ruleMute && !force {
		return Decision{Result: RSkip, Reason: "regra " + d.Rule + " silencia", Rule: d.Rule}
	}
	force = force || ruleForce
	if sess.Once && t == TStop {
		force = true
		d.ConsumeOnce = true
	}

	mode, modeSound, modeCh := cfg.EffectiveMode(t)
	chans = append(chans, modeCh...)
	silent := ruleSilent

	if !force {
		if pc, ok := cfg.ProjectCfgFor(sess); ok {
			if pc.Off {
				return skip("projeto desligado")
			}
			if tm, ok := ParseTime(pc.MuteUntil); ok && tm.After(f.Now) {
				silent = true
			}
		}
		if cfg.Only.Project != "" && sess.Key != cfg.Only.Project {
			return skip("só uma sessão avisa (/ping only here)")
		}
		if len(cfg.Only.Types) > 0 && !contains(cfg.Only.Types, t) {
			return skip("só " + strings.Join(cfg.Only.Types, ",") + " avisam")
		}
		if mode == ModeOff {
			return skip("tipo desligado")
		}
		if mode == ModeSilent {
			silent = true
		}
		if cfg.MutedAt(f.Now) {
			silent = true
		}
		if t == TStop && cfg.Filters.ShortSecs > 0 && f.Duration >= 0 && f.Duration < cfg.Filters.ShortSecs {
			return skip("resposta curta")
		}
		if t == TIdle && sess.Subagents > 0 {
			return skip("subagente rodando")
		}
		if t == TIdle && ev.BgSubagents > 0 {
			return skip("subagente rodando")
		}
		if cfg.Filters.SkipFocused && f.FocusKnown && f.Focused && !IsUrgentType(t) && !d.Urgent {
			return skip("janela em foco")
		}
		if q, ok := QuietActive(cfg.Quiet, f.Now); ok && !contains(q.Only, t) {
			if q.Mode == "off" {
				return skip("horário silencioso")
			}
			silent = true
		}
		if cfg.Filters.Presence && f.Presentation {
			return Decision{Result: RHold, Reason: "modo apresentação", Rule: d.Rule}
		}
		if cfg.Filters.DND && f.DND {
			silent = true
		}
	}

	d.Result = RShow
	if silent {
		d.Result = RSilent
	} else {
		d.Sound = DefaultSound(f.GOOS, t)
		if tc, ok := cfg.Types[t]; ok && tc.Sound != "" {
			d.Sound = tc.Sound
		}
		if modeSound != "" {
			d.Sound = modeSound
		}
		if ruleSound != "" {
			d.Sound = ruleSound
		}
		if d.Sound == "nenhum" || d.Sound == "none" {
			d.Sound = ""
		}
	}
	d.Urgent = d.Urgent || IsUrgentType(t)
	d.Terminal = cfg.Terminal
	wantsExternal := f.Away || contains(chans, "phone") || contains(chans, "webhook")
	if cfg.Phone.Enabled && cfg.Phone.Topic != "" && (f.Away || contains(chans, "phone")) {
		d.Phone = true
	}
	if cfg.Webhook.Enabled && cfg.Webhook.URL != "" && wantsExternal && (f.Away || contains(chans, "webhook")) {
		d.Webhook = true
	}
	if (cfg.Voice || contains(chans, "voice")) && d.Result == RShow {
		d.Voice = true
	}
	if f.Forced { // teste: nunca sai da máquina
		d.Phone, d.Webhook = false, false
	}
	return d
}

// SoundList: nomes de som do sistema que o /ping aceita.
func SoundList(goos string) []string {
	switch goos {
	case "windows":
		l := []string{"Default", "IM", "Mail", "Reminder", "SMS"}
		for i := 1; i <= 10; i++ {
			n := ""
			if i > 1 {
				n = fmt.Sprint(i)
			}
			l = append(l, "Looping.Alarm"+n)
		}
		for i := 1; i <= 10; i++ {
			n := ""
			if i > 1 {
				n = fmt.Sprint(i)
			}
			l = append(l, "Looping.Call"+n)
		}
		return l
	case "darwin":
		return []string{"Basso", "Blow", "Bottle", "Frog", "Funk", "Glass", "Hero", "Morse", "Ping", "Pop", "Purr", "Sosumi", "Submarine", "Tink"}
	}
	return []string{"bell", "complete", "dialog-error", "dialog-information", "dialog-warning", "message", "message-new-instant", "service-login", "suspend-error"}
}
