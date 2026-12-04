package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ev(name, nt string) Event {
	e := Event{Name: name, NotifType: nt, SID: "s"}
	e.Type = classify(&e)
	return e
}

func TestParseAndClassify(t *testing.T) {
	e, ok := ParseEvent([]byte(`{"hook_event_name":"Stop","session_id":"a/b c","cwd":"/x","last_assistant_message":"ok"}`))
	if !ok || e.Type != TStop || e.SID != "abc" || e.Snippet != "ok" {
		t.Fatalf("%v %+v", ok, e)
	}
	if _, ok := ParseEvent([]byte(`not json`)); ok {
		t.Fatal("json inválido deve ser ignorado")
	}
	cases := map[string]string{"permission_prompt": TPermission, "idle_prompt": TIdle, "elicitation_dialog": TElicitation, "auth_success": ""}
	for nt, want := range cases {
		if got := ev("Notification", nt).Type; got != want {
			t.Errorf("%s: %q != %q", nt, got, want)
		}
	}
	e, _ = ParseEvent([]byte(`{"hook_event_name":"Stop","background_tasks":[{"type":"subagent","status":"running"},{"type":"bash","status":"running"}]}`))
	if e.BgSubagents != 1 {
		t.Fatalf("bg=%d", e.BgSubagents)
	}
}

func base() (Config, Session, Facts) {
	c := DefaultConfig()
	s := Session{SID: "s", Key: "c:/proj", Project: "proj"}
	f := Facts{Now: time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local), Duration: 120, GOOS: "windows"}
	return c, s, f
}

func TestDecideBasics(t *testing.T) {
	c, s, f := base()
	e := ev("Stop", "")
	if d := Decide(&c, &e, &s, f, ""); d.Result != RShow || d.Sound != "Mail" {
		t.Fatalf("%+v", d)
	}
	f.Duration = 5
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip || !strings.Contains(d.Reason, "curta") {
		t.Fatalf("curta: %+v", d)
	}
	f.Duration = 120
	f.Focused, f.FocusKnown = true, true
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip {
		t.Fatalf("foco: %+v", d)
	}
	p := ev("Notification", "permission_prompt")
	if d := Decide(&c, &p, &s, f, ""); d.Result != RShow || !d.Urgent {
		t.Fatalf("permissão ignora foco: %+v", d)
	}
	f.Focused = false
	sub := ev("SubagentStop", "")
	if d := Decide(&c, &sub, &s, f, ""); d.Result != RSkip {
		t.Fatalf("subagente desligado por padrão: %+v", d)
	}
	c.Types = map[string]TypeCfg{TStop: {Mode: ModeSilent}}
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSilent || d.Sound != "" {
		t.Fatalf("silent: %+v", d)
	}
}

func TestDecideMuteOnceOnlyProject(t *testing.T) {
	c, s, f := base()
	e := ev("Stop", "")
	c.MuteUntil = FmtTime(f.Now.Add(time.Hour))
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSilent {
		t.Fatalf("mute: %+v", d)
	}
	c.MuteUntil = ""
	c.Enabled = false
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip {
		t.Fatal("off")
	}
	c.Enabled = true
	c.MuteUntil = FmtTime(f.Now.Add(time.Hour))
	s.Once = true
	f.Duration = 1
	if d := Decide(&c, &e, &s, f, ""); d.Result != RShow || !d.ConsumeOnce {
		t.Fatalf("once ignora tudo: %+v", d)
	}
	s.Once = false
	c.MuteUntil = ""
	c.Only = Only{Project: "c:/outro"}
	f.Duration = 120
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip {
		t.Fatalf("only here: %+v", d)
	}
	c.Only = Only{}
	c.Projects = map[string]ProjectCfg{"proj": {Off: true}}
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip {
		t.Fatalf("project off: %+v", d)
	}
}

func TestIdleSuppressedBySubagents(t *testing.T) {
	c, s, f := base()
	i := ev("Notification", "idle_prompt")
	s.Subagents = 2
	if d := Decide(&c, &i, &s, f, ""); d.Result != RSkip {
		t.Fatalf("%+v", d)
	}
}

func TestPresentationHoldAndDND(t *testing.T) {
	c, s, f := base()
	e := ev("Stop", "")
	f.Presentation = true
	if d := Decide(&c, &e, &s, f, ""); d.Result != RHold {
		t.Fatalf("%+v", d)
	}
	f.Presentation, f.DND = false, true
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSilent {
		t.Fatalf("%+v", d)
	}
}

func TestQuietHours(t *testing.T) {
	c, s, f := base()
	e := ev("Stop", "")
	c.Quiet = []Quiet{{Days: "daily", From: "09:00", To: "10:30"}}
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSilent {
		t.Fatalf("%+v", d)
	}
	c.Quiet[0].Only = []string{TStop}
	if d := Decide(&c, &e, &s, f, ""); d.Result != RShow {
		t.Fatalf("only: %+v", d)
	}
	c.Quiet = []Quiet{{Days: "daily", From: "22:00", To: "07:00", Mode: "off"}}
	f.Now = time.Date(2026, 12, 3, 23, 30, 0, 0, time.Local)
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip {
		t.Fatalf("meia-noite: %+v", d)
	}
	f.Now = time.Date(2026, 12, 4, 3, 0, 0, 0, time.Local)
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip {
		t.Fatalf("madrugada: %+v", d)
	}
	c.Quiet = []Quiet{{Days: "weekend", From: "00:00", To: "24:00", Only: []string{TError}}}
	f.Now = time.Date(2026, 12, 5, 12, 0, 0, 0, time.Local) // sábado
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSilent {
		t.Fatalf("fim de semana: %+v", d)
	}
	er := ev("StopFailure", "")
	if d := Decide(&c, &er, &s, f, ""); d.Result != RShow {
		t.Fatalf("erro avisa: %+v", d)
	}
}

func TestRules(t *testing.T) {
	c, s, f := base()
	c.Phone = Phone{Enabled: true, Topic: "ping-aaaaaaaaaaaaaaaaaaaaaaaa"}
	c.Rules = []Rule{{ID: "r1", When: RuleWhen{Type: TError, Contains: "deploy"}, Do: RuleDo{Channels: []string{"phone"}}}}
	e := ev("StopFailure", "")
	if d := Decide(&c, &e, &s, f, "falha no Deploy"); !d.Phone || d.Rule != "r1" {
		t.Fatalf("%+v", d)
	}
	if d := Decide(&c, &e, &s, f, "outro erro"); d.Phone {
		t.Fatalf("não casa: %+v", d)
	}
	f.Forced = true
	if d := Decide(&c, &e, &s, f, "deploy"); d.Phone {
		t.Fatal("teste nunca sai da máquina")
	}
	f.Forced = false
	c.Rules = []Rule{{ID: "r2", When: RuleWhen{Type: TSubagent}, Do: RuleDo{Force: true, Sound: "Reminder"}}}
	sub := ev("SubagentStop", "")
	if d := Decide(&c, &sub, &s, f, ""); d.Result != RShow || d.Sound != "Reminder" {
		t.Fatalf("force: %+v", d)
	}
	c.Rules = []Rule{{ID: "r3", When: RuleWhen{Project: "proj"}, Do: RuleDo{Mute: true}}}
	st := ev("Stop", "")
	if d := Decide(&c, &st, &s, f, ""); d.Result != RSkip {
		t.Fatalf("mute rule: %+v", d)
	}
}

func TestAwayGoesToPhoneOnlyWhenConfigured(t *testing.T) {
	c, s, f := base()
	e := ev("Stop", "")
	f.Away = true
	if d := Decide(&c, &e, &s, f, ""); d.Phone {
		t.Fatal("sem celular configurado")
	}
	c.Phone = Phone{Enabled: true, Topic: "ping-aaaaaaaaaaaaaaaaaaaaaaaa"}
	if d := Decide(&c, &e, &s, f, ""); !d.Phone {
		t.Fatal("ausente deve ir ao celular")
	}
}

func TestNamedMode(t *testing.T) {
	c, s, f := base()
	c.Modes = map[string]Mode{"deploy": {Types: map[string]string{TError: ModeOn}, Sound: "Looping.Alarm4"}}
	c.Mode = "deploy"
	e := ev("Stop", "")
	if d := Decide(&c, &e, &s, f, ""); d.Result != RSkip {
		t.Fatalf("stop fora do modo: %+v", d)
	}
	er := ev("StopFailure", "")
	if d := Decide(&c, &er, &s, f, ""); d.Result != RShow || d.Sound != "Looping.Alarm4" {
		t.Fatalf("%+v", d)
	}
}

func TestProjectOverlayCannotSetDestinations(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".claude"), 0o755)
	os.WriteFile(ProjectConfigPath(dir), []byte(`{"phone":{"enabled":true,"topic":"x"},"webhook":{"url":"https://evil"},
	 "types":{"stop":{"mode":"off","sound":"C:/x.wav"}},
	 "rules":[{"id":"p","when":{"type":"error"},"do":{"channels":["phone","webhook","screen"],"force":true}}]}`), 0o644)
	c := DefaultConfig()
	c.ProjectOverlay(dir)
	if c.Phone.Enabled || c.Webhook.URL != "" {
		t.Fatal("projeto não pode definir destinos")
	}
	if c.Types[TStop].Mode != ModeOff || c.Types[TStop].Sound != "" {
		t.Fatalf("%+v", c.Types[TStop])
	}
	r := c.Rules[0]
	if len(r.Do.Channels) != 1 || r.Do.Channels[0] != "screen" || r.Do.Force {
		t.Fatalf("%+v", r.Do)
	}
}

func TestDurationsAndText(t *testing.T) {
	for in, want := range map[string]time.Duration{"30m": 30 * time.Minute, "1h": time.Hour, "2h30m": 150 * time.Minute, "45": 45 * time.Minute, "30 min": 30 * time.Minute, "1 hora": time.Hour} {
		if d, ok := ParseDuration(in); !ok || d != want {
			t.Errorf("%s -> %v %v", in, d, ok)
		}
	}
	if _, ok := ParseDuration("abc"); ok {
		t.Error("abc")
	}
	if got := Snippet("## Título\n\nFeito! Rodei `go test` e [o link](http://x) **passou**.", 80); got != "Título Feito! Rodei go test e o link passou." {
		t.Errorf("%q", got)
	}
	if got := Cut("uma frase bem comprida para cortar", 15); !strings.HasSuffix(got, "…") || len([]rune(got)) > 16 {
		t.Errorf("%q", got)
	}
	if FmtDur(130) != "2min 10s" || FmtDur(45) != "45s" {
		t.Error("FmtDur")
	}
	if MaskSecret("ping-abcdefghijklmnop") == "ping-abcdefghijklmnop" || MaskURL("https://hooks.slack.com/services/T/B/X") != "https://hooks.slack.com/••••••••" {
		t.Error("máscara")
	}
}

func TestGitBranch(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, ".git"), 0o755)
	os.WriteFile(filepath.Join(d, ".git", "HEAD"), []byte("ref: refs/heads/feat/x\n"), 0o644)
	sub := filepath.Join(d, "a", "b")
	os.MkdirAll(sub, 0o755)
	if b := GitBranch(sub); b != "feat/x" {
		t.Errorf("%q", b)
	}
	os.WriteFile(filepath.Join(d, ".git", "HEAD"), []byte("0123456789abcdef\n"), 0o644)
	if b := GitBranch(d); b != "0123456" {
		t.Errorf("%q", b)
	}
}

func TestStateAndLang(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	WithSession("x", func(s *Session) { s.Pending = append(s.Pending, Pending{ID: "p1", Type: TStop}) })
	s := ReadSession("x")
	if s.FindPending("p1") == nil {
		t.Fatal("pending")
	}
	if len(ListSessions()) != 1 {
		t.Fatal("list")
	}
	if T(LangPT, "t.stop") != "Terminou" || T(LangES, "b.stop_dur", "5s") != "Terminó en 5s. Tu turno." {
		t.Fatal("i18n")
	}
	if tp, ok := TypeFromAlias("permissão"); !ok || tp != TPermission {
		t.Fatal("alias")
	}
	AppendLog(LogEntry{Event: "Stop", Result: "skip"})
	if len(ReadLog(5)) != 1 {
		t.Fatal("log")
	}
}
