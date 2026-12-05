package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
	cnet "github.com/KaBrz23/claude-ping/internal/net"
)

// listener guarda os corpos recebidos (servidor local; nada sai da máquina).
type listener struct {
	mu     sync.Mutex
	bodies []string
	srv    *httptest.Server
}

func newListener(t *testing.T) *listener {
	t.Helper()
	cnet.AllowInsecure = true
	l := &listener{}
	l.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		l.mu.Lock()
		l.bodies = append(l.bodies, string(b))
		l.mu.Unlock()
	}))
	t.Cleanup(func() { l.srv.Close(); cnet.AllowInsecure = false })
	return l
}

func (l *listener) raw(t *testing.T) string {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.bodies) == 0 {
		t.Fatal("nada chegou no servidor")
	}
	return l.bodies[len(l.bodies)-1]
}

func (l *listener) last(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(l.raw(t)), &m); err != nil {
		t.Fatalf("corpo não é JSON: %v", err)
	}
	return m
}

func (l *listener) count() int { l.mu.Lock(); defer l.mu.Unlock(); return len(l.bodies) }

func extCfg(url string) *core.Config {
	cfg := core.DefaultConfig()
	cfg.Phone = core.Phone{Enabled: true, Server: url, Topic: cnet.NewTopic()}
	cfg.Webhook = core.Webhook{Enabled: true, URL: url + "/hook", Kind: "generic"}
	return &cfg
}

var extSess = core.Session{SID: "s", Project: "cliente-secreto"}
var extComp = Composed{Title: "Terminou", Body: "corpo", Snippet: "trecho confidencial da resposta"}

// Só tipo, projeto e hora saem da máquina; o trecho só com "details on"; privacidade esconde o projeto em TODOS os campos.
func TestSendExternalWebhookAndPhoneContent(t *testing.T) {
	l := newListener(t)
	cfg := extCfg(l.srv.URL)

	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, false, true, false)
	m := l.last(t)
	if m["project"] != "cliente-secreto" || m["type"] != core.TStop || m["time"] == "" {
		t.Fatalf("webhook genérico sem tipo/projeto/hora: %s", l.raw(t))
	}
	if strings.Contains(l.raw(t), "trecho confidencial") {
		t.Fatalf("o trecho saiu sem 'details on': %s", l.raw(t))
	}

	cfg.Webhook.Details = true
	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, false, true, false)
	if !strings.Contains(l.raw(t), "trecho confidencial") {
		t.Fatalf("'webhook details on' deveria enviar o trecho: %s", l.raw(t))
	}

	// privacidade: nem o campo "project" do JSON genérico pode ter o nome (vazava antes)
	cfg.Detail = core.DetailPrivate
	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, false, true, false)
	if strings.Contains(l.raw(t), "cliente-secreto") || strings.Contains(l.raw(t), "trecho confidencial") {
		t.Fatalf("detail private vazou o projeto ou o trecho no webhook: %s", l.raw(t))
	}

	// celular: padrão sem trecho; private tira o projeto; details traz o trecho (mas não com privacidade)
	cfg.Detail = core.DetailFull
	n := l.count()
	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, true, false, false)
	if l.count() != n+1 {
		t.Fatal("o push não chegou no servidor ntfy de teste")
	}
	m = l.last(t)
	if m["topic"] != cfg.Phone.Topic || !strings.Contains(m["message"].(string), "cliente-secreto") || strings.Contains(l.raw(t), "trecho") {
		t.Fatalf("push padrão: %s", l.raw(t))
	}
	cfg.Phone.Private = true
	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, true, false, false)
	if strings.Contains(l.raw(t), "cliente-secreto") {
		t.Fatalf("phone private vazou o projeto: %s", l.raw(t))
	}
	cfg.Phone.Private, cfg.Phone.Details = false, true
	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, true, false, false)
	if !strings.Contains(l.raw(t), "trecho confidencial") {
		t.Fatalf("phone details on deveria trazer o trecho: %s", l.raw(t))
	}
	cfg.Detail = core.DetailPrivate
	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, true, false, false)
	if strings.Contains(l.raw(t), "trecho confidencial") || strings.Contains(l.raw(t), "cliente-secreto") {
		t.Fatalf("detail private vale mais que details: %s", l.raw(t))
	}
}

func TestSendExternalPriorityAndDisabled(t *testing.T) {
	l := newListener(t)
	cfg := extCfg(l.srv.URL)
	SendExternal(cfg, "en", &extSess, core.TError, extComp, true, true, false, false)
	if p := l.last(t)["priority"]; p != float64(4) {
		t.Fatalf("urgente = prioridade 4, veio %v", p)
	}
	SendExternal(cfg, "en", &extSess, core.TError, extComp, true, true, false, true)
	if p := l.last(t)["priority"]; p != float64(5) {
		t.Fatalf("escada = prioridade 5, veio %v", p)
	}
	n := l.count()
	cfg.Phone.Enabled, cfg.Webhook.Enabled = false, false
	SendExternal(cfg, "en", &extSess, core.TStop, extComp, false, true, true, false)
	if l.count() != n {
		t.Fatal("canais desligados não podem enviar nada")
	}
}

// Comandos phone/webhook do CLI contra o servidor local: configurar, testar, private, details, reset, show, off.
func TestCLIPhoneAndWebhookCommands(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	t.Setenv("CLAUDE_PING_LANG", "en")
	t.Setenv("CLAUDE_PING_NOHOST", "1")
	l := newListener(t)
	var out strings.Builder
	cwd := t.TempDir()
	run := func(args ...string) string {
		out.Reset()
		c := NewCLI(&out)
		c.CWD = cwd
		c.Run(args)
		return out.String()
	}

	run("phone", "server", l.srv.URL)
	s := run("phone")
	if !strings.Contains(s, "Secret topic") || !strings.Contains(s, "Test push sent") {
		t.Fatalf("phone: %s", s)
	}
	cfg := core.LoadConfig()
	topic := cfg.Phone.Topic
	if !cfg.Phone.Enabled || !cnet.ValidTopic(topic) || l.last(t)["topic"] != topic {
		t.Fatalf("config/push do phone: %+v", cfg.Phone)
	}
	if run("phone", "show"); core.LoadConfig().Phone.Topic != topic {
		t.Fatal("show não pode trocar o tópico")
	}
	run("phone", "private", "on")
	run("phone", "test")
	if !core.LoadConfig().Phone.Private {
		t.Fatal("private on não gravou")
	}
	if strings.Contains(l.raw(t), "·") && !strings.Contains(l.raw(t), "a session") {
		t.Fatalf("phone private deveria trocar o projeto por 'a session': %s", l.raw(t))
	}
	run("phone", "details", "on")
	if !core.LoadConfig().Phone.Details {
		t.Fatal("details on não gravou")
	}
	run("phone", "reset")
	if core.LoadConfig().Phone.Topic == topic {
		t.Fatal("reset deveria criar outro tópico")
	}
	run("phone", "off")
	if core.LoadConfig().Phone.Enabled {
		t.Fatal("phone off")
	}

	// webhook
	run("webhook", l.srv.URL+"/hook")
	if w := core.LoadConfig().Webhook; !w.Enabled || w.Kind != "generic" {
		t.Fatalf("webhook: %+v", w)
	}
	n := l.count()
	if s := run("webhook", "test"); !strings.Contains(s, "Test sent") || l.count() != n+1 {
		t.Fatalf("webhook test: %s", s)
	}
	if m := l.last(t); m["type"] != "test" {
		t.Fatalf("corpo do teste: %v", m)
	}
	run("webhook", "details", "on")
	if !core.LoadConfig().Webhook.Details {
		t.Fatal("webhook details")
	}
	run("webhook", "off")
	n = l.count()
	if s := run("webhook", "test"); l.count() != n || !strings.Contains(s, "not set up") {
		t.Fatalf("webhook off não deve enviar: %s", s)
	}
}

// Sem https o CLI recusa o endereço do webhook e o servidor ntfy.
func TestCLIRefusesPlainHTTP(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	t.Setenv("CLAUDE_PING_LANG", "en")
	cnet.AllowInsecure = false
	var out strings.Builder
	c := NewCLI(&out)
	c.Run([]string{"webhook", "http://example.com/x"})
	c.Run([]string{"phone", "server", "http://example.com"})
	cfg := core.LoadConfig()
	if cfg.Webhook.Enabled || cfg.Phone.Server != "https://ntfy.sh" {
		t.Fatalf("http foi aceito: %+v / %+v", cfg.Webhook, cfg.Phone)
	}
	if !strings.Contains(out.String(), "HTTPS") {
		t.Fatalf("mensagem: %s", out.String())
	}
}

// O degrau de 15 min da escada vai para celular e webhook; antes do tempo, ou com tipo fora da escada, nada sai.
func TestEscalationLaterStepsGoToPhone(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir()) // escalate grava o degrau no estado da sessão
	l := newListener(t)
	cfg := extCfg(l.srv.URL)
	now := time.Now()
	s := core.Session{SID: "esc", Project: "demo"}

	p := &core.Pending{ID: "p1", Type: core.TPermission, Since: now.Add(-16 * time.Minute).Unix(), Step: 1, Body: "corpo"}
	escalate(cfg, "en", &s, p, now)
	if l.count() != 2 { // celular + webhook
		t.Fatalf("degrau de 15 min deveria enviar para celular e webhook, enviou %d", l.count())
	}
	n := l.count()
	p2 := &core.Pending{ID: "p2", Type: core.TPermission, Since: now.Add(-6 * time.Minute).Unix(), Step: 1}
	escalate(cfg, "en", &s, p2, now)
	p3 := &core.Pending{ID: "p3", Type: core.TStop, Since: now.Add(-20 * time.Minute).Unix(), Step: 1}
	escalate(cfg, "en", &s, p3, now)
	if l.count() != n {
		t.Fatal("antes dos 15 min, ou com tipo fora da escada, não pode enviar")
	}
}
