package app

import (
	"fmt"
	neturl "net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

// HandleURI trata os links claude-ping:// dos botões do aviso (e da bandeja).
func HandleURI(raw string) {
	defer func() { _ = recover() }()
	u, err := neturl.Parse(raw)
	if err != nil || u.Scheme != "claude-ping" {
		return
	}
	q := u.Query()
	switch strings.ToLower(u.Host) {
	case "focus":
		FocusSession(q.Get("sid"))
	case "snooze":
		min, _ := strconv.Atoi(q.Get("min"))
		Snooze(q.Get("sid"), q.Get("id"), min)
	case "reminder-done":
		// só fecha
	}
}

// FocusSession leva para a janela da sessão (e dá o aviso como visto).
func FocusSession(sid string) {
	if sid == "" {
		return
	}
	cfg := core.LoadConfig()
	s := core.ReadSession(sid)
	// VS Code/Cursor: o link do editor abre/foca a janela do projeto
	switch s.Win.App {
	case "vscode", "cursor", "windsurf":
		if s.CWD != "" {
			scheme := "vscode"
			if s.Win.App == "cursor" {
				scheme = "cursor"
			} else if s.Win.App == "windsurf" {
				scheme = "windsurf"
			}
			sys.OpenURI(scheme + "://file/" + strings.ReplaceAll(s.CWD, `\`, "/"))
		}
	}
	if !sys.Focus(s.Win) {
		// janela guardada sumiu: tenta descobrir de novo
		if w, _ := sys.Origin(s.Project); w.HWND != 0 {
			sys.Focus(w)
		}
	} else {
		sys.FocusTab(s.Win, s.Project)
	}
	MarkAllSeen(sid, &cfg)
}

// MarkAllSeen: tira os avisos da sessão da tela e do estado (você voltou).
func MarkAllSeen(sid string, cfg *core.Config) {
	var tags []string
	core.WithSession(sid, func(s *core.Session) {
		for _, p := range s.Pending {
			tags = append(tags, p.Tag)
		}
		s.Pending = nil
	})
	for _, t := range tags {
		if t != "" {
			sys.Remove(t, ToastGroup)
		}
	}
}

// Snooze: "Lembrar em N min" — tira o aviso e agenda um lembrete.
func Snooze(sid, id string, min int) {
	cfg := core.LoadConfig()
	if min <= 0 {
		min = cfg.SnoozeMin
	}
	if min <= 0 {
		min = 10
	}
	var p core.Pending
	var sess core.Session
	sess = core.WithSession(sid, func(s *core.Session) {
		if x := s.FindPending(id); x != nil {
			p = *x
			x.Snooze = time.Now().Add(time.Duration(min) * time.Minute).Unix()
		}
	})
	if p.ID == "" {
		return
	}
	sys.Remove(p.Tag, ToastGroup)
	core.WithGlobal(func(g *core.Global) {
		g.Reminders = append(g.Reminders, core.Reminder{ID: "snooze-" + id, Due: time.Now().Add(time.Duration(min) * time.Minute).Unix(),
			SID: sid, Key: sess.Key, Type: p.Type, Body: p.Body, Text: sess.Project})
	})
	EnsureHost(&cfg)
}

// Waiting devolve os pendentes (não segurados) de todas as sessões, do que espera há mais tempo.
type WaitItem struct {
	Session core.Session
	Pending core.Pending
}

func WaitingItems() []WaitItem {
	var out []WaitItem
	for _, s := range core.ListSessions() {
		for _, p := range s.Pending {
			if p.Waiting {
				continue
			}
			out = append(out, WaitItem{s, p})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Pending.Since < out[j].Pending.Since })
	return out
}

// FocusLongest foca a sessão que espera há mais tempo (atalho global).
func FocusLongest() bool {
	items := WaitingItems()
	if len(items) == 0 {
		return false
	}
	FocusSession(items[0].Session.SID)
	return true
}

// ---- agendador do host ----

// HostState guarda a memória do host entre as voltas (não vai para disco).
type HostState struct {
	focusSince map[string]time.Time
	heldShown  bool
	LastSeen   time.Time // último evento de hook visto
}

func NewHostState() *HostState {
	return &HostState{focusSince: map[string]time.Time{}, LastSeen: time.Now()}
}

// HostTick roda a cada ~2 s: lembretes, escada, "visto", avisos segurados. Devolve o número esperando.
func HostTick(hs *HostState, cfg *core.Config, now time.Time) int {
	lang := core.ResolveLang(cfg.Lang)
	pres, _ := sys.UserState()
	waiting := 0
	sessions := core.ListSessions()
	for _, s := range sessions {
		if s.Updated > 0 && time.Unix(s.Updated, 0).After(hs.LastSeen) {
			hs.LastSeen = time.Unix(s.Updated, 0)
		}
		for _, p := range s.Pending {
			if p.Waiting {
				continue
			}
			sid, pp := s.SID, p
			// visto: janela da sessão ficou na frente por 2 voltas, ou o transcript cresceu (respondeu)
			focused, known := sys.IsFocused(s.Win, s.Project)
			if known && focused {
				if t, ok := hs.focusSince[sid]; !ok {
					hs.focusSince[sid] = now
				} else if now.Sub(t) >= 1500*time.Millisecond {
					core.WithSession(sid, func(x *core.Session) { x.RemovePending(pp.ID) })
					sys.Remove(pp.Tag, ToastGroup)
					delete(hs.focusSince, sid)
					continue
				}
			} else {
				delete(hs.focusSince, sid)
			}
			if (pp.Type == core.TPermission || pp.Type == core.TElicitation) && s.Transcript != "" && pp.Size > 0 && core.TranscriptSize(s.Transcript) > pp.Size {
				core.WithSession(sid, func(x *core.Session) { x.RemovePending(pp.ID) })
				sys.Remove(pp.Tag, ToastGroup)
				continue
			}
			if pp.Held {
				if !pres {
					core.WithSession(sid, func(x *core.Session) {
						if y := x.FindPending(pp.ID); y != nil {
							y.Held = false
						}
					})
				}
				waiting++
				continue
			}
			waiting++
			if pp.Snooze > now.Unix() {
				continue
			}
			escalate(cfg, lang, &s, &pp, now)
		}
	}
	// lembretes vencidos
	var due []core.Reminder
	core.WithGlobal(func(g *core.Global) {
		keep := g.Reminders[:0]
		for _, r := range g.Reminders {
			if r.Due <= now.Unix() {
				due = append(due, r)
			} else {
				keep = append(keep, r)
			}
		}
		g.Reminders = keep
		if !pres && g.HeldCount > 0 {
			g.HeldCount = 0
			hs.heldShown = false
			due = append(due, core.Reminder{ID: "held", Type: "held", Due: now.Unix()})
		}
	})
	for _, r := range due {
		fireReminder(cfg, lang, r)
	}
	return waiting
}

func escalate(cfg *core.Config, lang string, s *core.Session, p *core.Pending, now time.Time) {
	if !cfg.Escalation.Enabled || !contains(cfg.Escalation.Types, p.Type) {
		return
	}
	steps := cfg.Escalation.Steps
	idx := p.Step + 1
	if idx >= len(steps) {
		return
	}
	if now.Unix() < p.Since+int64(steps[idx])*60 {
		return
	}
	core.WithSession(s.SID, func(x *core.Session) {
		if y := x.FindPending(p.ID); y != nil {
			y.Step = idx
		}
	})
	waited := core.FmtDur(int(now.Unix() - p.Since))
	comp := Composed{
		Title: core.T(lang, "esc.title", core.T(lang, "t."+p.Type)),
		Body:  core.T(lang, "esc.body", waited), Snippet: p.Body,
	}
	if idx == 1 {
		ev := &core.Event{SID: s.SID, Type: p.Type}
		d := core.Decision{Result: core.RShow, Sound: core.StrongSound(sys.GOOS), Urgent: true}
		t := BuildToast(lang, cfg, s, comp, p.Type, d, p.ID, now)
		t.Tag = p.Tag
		_ = sys.Notify(t)
		sys.PlaySoundFile(t)
		sys.Flash(s.Win)
		_ = ev
		return
	}
	// degraus seguintes: celular/webhook (e a tela de novo, sem som)
	if cfg.Phone.Enabled || cfg.Webhook.Enabled {
		SendExternal(cfg, lang, s, p.Type, comp, true, cfg.Phone.Enabled, cfg.Webhook.Enabled, true)
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func fireReminder(cfg *core.Config, lang string, r core.Reminder) {
	now := time.Now()
	if r.Type == "held" {
		_ = sys.Notify(sys.Toast{Tag: "held", Group: ToastGroup, Title: core.T(lang, "held.title"),
			Body: core.T(lang, "held.body", len(WaitingItems())), Icon: IconPath(cfg, "app"), Attr: now.Format("15:04"), Sound: core.DefaultSound(sys.GOOS, core.TIdle)})
		return
	}
	title := core.T(lang, "t.reminder")
	body := r.Text
	icon := IconPath(cfg, "reminder")
	t := sys.Toast{Tag: "rem-" + r.ID, Group: ToastGroup, Title: title, Body: body, Icon: icon,
		Attr: now.Format("15:04"), Sound: core.DefaultSound(sys.GOOS, core.TReminder), Urgent: true}
	if r.SID != "" {
		s := core.ReadSession(r.SID)
		if r.Type != "" {
			t.Title = core.T(lang, "rem.snoozed", core.T(lang, "t."+r.Type))
			t.Body = r.Body
			t.Icon = IconPath(cfg, r.Type)
			t.Attr = fmt.Sprintf("%s · %s", s.Project, now.Format("15:04"))
		}
		t.Launch = focusURI(r.SID)
		label := core.T(lang, "btn.open")
		if l := AppLabel(lang, s.Win); l != "" {
			label = core.T(lang, "btn.open_in", l)
		}
		t.Buttons = []sys.Button{{Label: label, URI: t.Launch}}
		// o lembrete adiado volta a valer como pendência
		core.WithSession(r.SID, func(x *core.Session) {
			for i := range x.Pending {
				if x.Pending[i].Type == r.Type {
					x.Pending[i].Snooze = 0
				}
			}
		})
	}
	_ = sys.Notify(t)
	sys.PlaySoundFile(t)
	if cfg.Voice {
		sys.Speak(core.SpeakText(body), sys.SpeakOpts{Lang: lang, Voice: cfg.VoiceName})
	}
}
