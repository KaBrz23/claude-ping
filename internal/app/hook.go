package app

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
	cnet "github.com/KaBrz23/claude-ping/internal/net"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

// factsOverride permite aos testes fixar os fatos do momento (CLAUDE_PING_FACTS).
type factsOverride struct {
	Focused      *bool `json:"focused"`
	Away         *bool `json:"away"`
	Presentation *bool `json:"presentation"`
	DND          *bool `json:"dnd"`
}

func attentionType(t string) bool {
	switch t {
	case core.TStop, core.TPermission, core.TIdle, core.TError, core.TElicitation:
		return true
	}
	return false
}

var traceStart = time.Now()

// trace imprime marcas de tempo no stderr com CLAUDE_PING_TRACE=1 (medir latência).
func trace(what string) {
	if os.Getenv("CLAUDE_PING_TRACE") == "1" {
		fmt.Fprintf(os.Stderr, "[trace] %-14s %4dms\n", what, time.Since(traceStart).Milliseconds())
	}
}

func dry() bool { return os.Getenv("CLAUDE_PING_DRYRUN") == "1" }

// RunHook trata um evento do Claude Code. Nunca falha para quem chamou.
func RunHook(stdin []byte) {
	defer func() {
		if r := recover(); r != nil && os.Getenv("CLAUDE_PING_DEBUG") == "1" {
			fmt.Fprintln(os.Stderr, "panic:", r)
		}
	}()
	start := time.Now()
	ev, ok := core.ParseEvent(stdin)
	if !ok {
		return
	}
	trace("parse")
	cfg := core.LoadConfig()
	root := core.ProjectKey(ev.CWD)
	cfg.ProjectOverlay(root)
	lang := core.ResolveLang(cfg.Lang)
	now := time.Now()
	project := core.ProjectName(ev.CWD)
	if ev.Type != "" && !dry() {
		sys.Prewarm() // WinRT esquenta em paralelo
	}
	if ev.Type != "" {
		startFacts(&cfg)
	}

	var win core.Window
	needOrigin := ev.Name == "UserPromptSubmit"
	if !needOrigin && !ev.StateOnly() {
		cur := core.ReadSession(ev.SID)
		needOrigin = !sys.ValidWindow(cur.Win)
	}
	if needOrigin {
		if ev.Name == "UserPromptSubmit" {
			win, _ = sys.OriginPrompt(project)
		} else {
			win, _ = sys.Origin(project)
		}
	}

	trace("origin")
	var removeTags []string
	removeAll := false
	sess := core.WithSession(ev.SID, func(s *core.Session) {
		s.CWD, s.Key, s.Project = ev.CWD, root, project
		if ev.CWD != "" {
			s.Branch = core.GitBranch(ev.CWD)
		}
		if ev.Transcript != "" {
			s.Transcript = ev.Transcript
		}
		if win.HWND != 0 || win.App != "" {
			s.Win = win
		}
		switch ev.Name {
		case "UserPromptSubmit":
			s.Started = now.Unix()
			s.Subagents = 0
			for _, p := range s.Pending {
				removeTags = append(removeTags, p.Tag)
			}
			s.Pending = nil
		case "SubagentStart":
			s.Subagents++
			s.SubAt = now.Unix()
		case "SubagentStop":
			if s.Subagents > 0 {
				s.Subagents--
			}
			s.SubAt = now.Unix()
		case "SessionEnd":
			for _, p := range s.Pending {
				removeTags = append(removeTags, p.Tag)
			}
			s.Pending = nil
			removeAll = true
		case "Stop", "StopFailure":
			// a vez voltou para o usuário: permissões/esperas antigas ficaram velhas
			keep := s.Pending[:0]
			for _, p := range s.Pending {
				if p.Type == core.TPermission || p.Type == core.TIdle || p.Type == core.TElicitation {
					removeTags = append(removeTags, p.Tag)
					continue
				}
				keep = append(keep, p)
			}
			s.Pending = keep
		}
	})
	trace("state")
	if !dry() {
		for _, t := range removeTags {
			if t != "" {
				sys.Remove(t, ToastGroup)
			}
		}
	}
	if ev.Name == "SessionEnd" && removeAll {
		core.DeleteSession(ev.SID)
	}
	if ev.StateOnly() || ev.Type == "" {
		if ev.Name == "UserPromptSubmit" && !dry() {
			EnsureHost(&cfg)
		}
		return
	}
	notifyEvent(&cfg, lang, &ev, sess, start, false)
}

// notifyEvent decide e entrega um aviso vindo de um hook (ou de /ping test, forced).
func notifyEvent(cfg *core.Config, lang string, ev *core.Event, sess core.Session, start time.Time, forced bool) {
	t := ev.Type
	now := time.Now()
	dur := -1
	if t == core.TStop && sess.Started > 0 {
		dur = int(now.Unix() - sess.Started)
		if dur < 0 {
			dur = 0
		}
	}
	comp := Compose(lang, cfg, ev, dur)

	// registra o que espera por você (a bandeja e a escada usam isto)
	pid := fmt.Sprintf("%s-%d", t, now.UnixMilli())
	if attentionType(t) && !forced {
		size := core.TranscriptSize(ev.Transcript)
		waiting := (t == core.TPermission && cfg.Delay.Permission > 0) || (t == core.TIdle && cfg.Delay.Idle > 0)
		sess = core.WithSession(ev.SID, func(s *core.Session) {
			for i := len(s.Pending) - 1; i >= 0; i-- {
				if s.Pending[i].Type == t {
					s.Pending = append(s.Pending[:i], s.Pending[i+1:]...)
				}
			}
			s.Pending = append(s.Pending, core.Pending{ID: pid, Type: t, Since: now.Unix(), Body: comp.Body,
				Snippet: comp.Snippet, Size: size, Waiting: waiting, Dur: dur, Tag: toastTag(ev.SID, t)})
		})
	}

	// espera curta: se você respondeu nesse meio-tempo, o aviso não faz mais sentido
	if !forced {
		delay := 0
		if t == core.TPermission {
			delay = cfg.Delay.Permission
		} else if t == core.TIdle {
			delay = cfg.Delay.Idle
		}
		if delay > 0 && waitCancelled(ev, pid, delay) {
			core.AppendLog(core.LogEntry{At: now.Format(time.RFC3339), SID: ev.SID, Project: sess.Project, Event: ev.Name, Type: t, Result: core.RSkip, Reason: "você respondeu antes do aviso"})
			return
		}
		sess = core.ReadSession(ev.SID)
	}

	// duplicado: "esperando" depois de um "terminou" que ainda não foi visto
	if t == core.TIdle && !forced {
		for _, p := range sess.Pending {
			if p.Type == core.TStop && !p.Waiting {
				removePending(ev.SID, pid)
				logDecision(ev, &sess, core.Decision{Result: core.RSkip, Reason: "já avisou que terminou"}, start)
				return
			}
		}
	}

	facts := collectFacts(cfg, &sess, now, dur, forced)
	if sess.Subagents > 0 && sess.SubAt > 0 && now.Unix()-sess.SubAt > 1800 {
		sess.Subagents = 0
	}
	d := core.Decide(cfg, ev, &sess, facts, comp.Body+" "+comp.Snippet+" "+ev.Message+" "+ev.Snippet)

	if d.ConsumeOnce {
		core.WithSession(ev.SID, func(s *core.Session) { s.Once = false })
	}
	switch d.Result {
	case core.RSkip:
		if !forced {
			removePending(ev.SID, pid)
		}
		logDecision(ev, &sess, d, start)
		return
	case core.RHold:
		if !forced {
			core.WithSession(ev.SID, func(s *core.Session) {
				if p := s.FindPending(pid); p != nil {
					p.Waiting, p.Held = false, true
				}
			})
			core.WithGlobal(func(g *core.Global) { g.HeldCount++ })
			EnsureHost(cfg)
		}
		logDecision(ev, &sess, d, start)
		return
	}

	trace("decided")
	toast := BuildToast(lang, cfg, &sess, comp, t, d, pid, now)
	if !forced && !d.Urgent && cfg.Burst {
		if merge, title, body := burstMerge(cfg, lang, &sess, now); merge {
			toast = sys.Toast{Tag: "burst", Group: ToastGroup, Title: title, Body: body, Icon: IconPath(cfg, "app"),
				Attr: now.Format("15:04"), Silent: true}
			d.Sound = ""
			d.Reason = "rajada agrupada"
		}
	}

	var shownErr error
	if dry() {
		b, _ := json.Marshal(map[string]any{"decision": d, "toast": toast})
		fmt.Println(string(b))
	} else {
		shownErr = sys.Notify(toast)
	}
	trace("shown")
	shownAt := time.Since(start)
	if shownErr != nil {
		d.Reason = "falha ao mostrar: " + shownErr.Error()
	}
	logDecision(ev, &sess, d, start)
	_ = shownAt

	if !forced {
		core.WithSession(ev.SID, func(s *core.Session) {
			if p := s.FindPending(pid); p != nil {
				p.Waiting = false
			}
		})
	}

	// o que não pode atrasar o aviso vem depois dele
	var wg sync.WaitGroup
	if !dry() {
		if d.Phone || d.Webhook {
			wg.Add(1)
			go func() {
				defer wg.Done()
				SendExternal(cfg, lang, &sess, t, comp, d.Urgent, d.Phone, d.Webhook, false)
			}()
		}
		if d.Terminal {
			sys.TerminalBell(toast.Title + ": " + toast.Body)
		}
		if d.Voice {
			sys.Speak(speakText(lang, &sess, t))
		}
		sys.PlaySoundFile(toast)
		if !forced {
			EnsureHost(cfg)
		}
	}
	wg.Wait()
}

func speakText(lang string, sess *core.Session, t string) string {
	name := sess.Project
	if name == "" {
		name = "Claude"
	}
	return name + ", " + strings.ToLower(core.T(lang, "t."+t))
}

func removePending(sid, id string) {
	core.WithSession(sid, func(s *core.Session) { s.RemovePending(id) })
}

func logDecision(ev *core.Event, sess *core.Session, d core.Decision, start time.Time) {
	core.AppendLog(core.LogEntry{At: time.Now().Format(time.RFC3339), SID: ev.SID, Project: sess.Project,
		Event: ev.Name, Type: ev.Type, Result: d.Result, Reason: d.Reason, Ms: time.Since(start).Milliseconds()})
}

// waitCancelled espera `secs` e devolve true se o usuário respondeu (aviso apagado do estado
// ou o transcript cresceu depois do aviso).
func waitCancelled(ev *core.Event, pid string, secs int) bool {
	base := core.TranscriptSize(ev.Transcript)
	end := time.Now().Add(time.Duration(secs) * time.Second)
	for time.Now().Before(end) {
		time.Sleep(150 * time.Millisecond)
		s := core.ReadSession(ev.SID)
		if s.FindPending(pid) == nil {
			return true
		}
		if ev.Transcript != "" && core.TranscriptSize(ev.Transcript) > base {
			removePending(ev.SID, pid)
			return true
		}
	}
	return false
}

type sysFacts struct{ pres, quiet, away bool }

var factsCh chan sysFacts

// startFacts consulta o sistema (apresentação, ausência) em paralelo com o resto do hook.
func startFacts(cfg *core.Config) {
	factsCh = make(chan sysFacts, 1)
	needAway := cfg.Phone.Enabled || cfg.Webhook.Enabled
	secs := cfg.Filters.AwaySecs
	go func() {
		var r sysFacts
		r.pres, r.quiet = sys.UserState()
		if needAway {
			r.away = sys.Away(secs)
		}
		factsCh <- r
	}()
}

func collectFacts(cfg *core.Config, sess *core.Session, now time.Time, dur int, forced bool) core.Facts {
	f := core.Facts{Now: now, Duration: dur, GOOS: sys.GOOS, Forced: forced}
	f.Focused, f.FocusKnown = sys.IsFocused(sess.Win, sess.Project)
	if factsCh != nil {
		r := <-factsCh
		factsCh = nil
		f.Presentation, f.DND, f.Away = r.pres, r.quiet, r.away
	} else {
		f.Presentation, f.DND = sys.UserState()
		if cfg.Phone.Enabled || cfg.Webhook.Enabled {
			f.Away = sys.Away(cfg.Filters.AwaySecs)
		}
	}
	if v := os.Getenv("CLAUDE_PING_FACTS"); v != "" {
		var o factsOverride
		if json.Unmarshal([]byte(v), &o) == nil {
			if o.Focused != nil {
				f.Focused, f.FocusKnown = *o.Focused, true
			}
			if o.Away != nil {
				f.Away = *o.Away
			}
			if o.Presentation != nil {
				f.Presentation = *o.Presentation
			}
			if o.DND != nil {
				f.DND = *o.DND
			}
		}
	}
	return f
}

// burstMerge: 3 avisos em 8 s viram um só ("agrupa rajadas").
func burstMerge(cfg *core.Config, lang string, sess *core.Session, now time.Time) (bool, string, string) {
	merge := false
	count := 0
	var names []string
	core.WithGlobal(func(g *core.Global) {
		ms := now.UnixMilli()
		var rt []int64
		var rw []string
		for i, t := range g.Recent {
			if ms-t < 8000 && i < len(g.RecentWho) {
				rt = append(rt, t)
				rw = append(rw, g.RecentWho[i])
			}
		}
		rt = append(rt, ms)
		rw = append(rw, sess.Project)
		g.Recent, g.RecentWho = rt, rw
		if len(rt) >= 3 {
			merge, count = true, len(rt)
			seen := map[string]bool{}
			for _, w := range rw {
				if w != "" && !seen[w] {
					seen[w] = true
					names = append(names, w)
				}
			}
		}
	})
	if !merge {
		return false, "", ""
	}
	return true, core.T(lang, "burst.title"), core.T(lang, "burst.body", count, strings.Join(names, ", "))
}

// SendExternal manda o aviso para o celular/webhook respeitando privacidade. Falha em silêncio.
func SendExternal(cfg *core.Config, lang string, sess *core.Session, t string, c Composed, urgent, phone, webhook, escalated bool) {
	proj := sess.Project
	if cfg.Phone.Private || cfg.Privacy {
		proj = core.T(lang, "phone.privacy")
	}
	when := time.Now().Format("15:04")
	title := cfg.AppName() + " · " + c.Title
	body := proj + " · " + when
	if cfg.Phone.Details && !cfg.Privacy && c.Snippet != "" {
		body += "\n" + c.Snippet
	}
	prio := 3
	if urgent {
		prio = 4
	}
	if escalated {
		prio = 5
	}
	title0 := c.Title
	if phone && cfg.Phone.Enabled {
		_ = cnet.SendNtfy(cfg.Phone.Server, cfg.Phone.Topic, cnet.Message{Title: title, Body: body, Priority: prio, Tags: []string{"duck"}})
	}
	if webhook && cfg.Webhook.Enabled {
		wb := sess.Project + " · " + when
		if cfg.Webhook.Details && !cfg.Privacy && c.Snippet != "" {
			wb += " · " + c.Snippet
		}
		whProj := sess.Project
		if cfg.Privacy {
			wb = core.T(lang, "phone.privacy") + " · " + when
			whProj = core.T(lang, "phone.privacy") // o campo "project" do JSON genérico também vazava o nome
		}
		_ = cnet.SendWebhook(cfg.Webhook.URL, cfg.Webhook.Kind, cnet.Message{Title: cfg.AppName() + " · " + title0, Body: wb, Project: whProj, Type: t, Time: when})
	}
}
