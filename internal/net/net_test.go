package net

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTopic(t *testing.T) {
	a, b := NewTopic(), NewTopic()
	if a == b || len(a) < 20 || !ValidTopic(a) {
		t.Fatalf("%s %s", a, b)
	}
	if ValidTopic("curto") || ValidTopic("com espaco aqui 12345678901") {
		t.Fatal("tópico fraco aceito")
	}
}

func TestHTTPSOnly(t *testing.T) {
	AllowInsecure = false
	if err := SendNtfy("http://example.com", NewTopic(), Message{Title: "x"}); err == nil {
		t.Fatal("http deve ser recusado")
	}
	if err := SendWebhook("http://example.com/x", "slack", Message{}); err == nil {
		t.Fatal("http deve ser recusado")
	}
	if ValidWebhook("ftp://x/y") == nil {
		t.Fatal("ftp")
	}
}

func TestNtfyPayloadAndTimeout(t *testing.T) {
	AllowInsecure = true
	defer func() { AllowInsecure = false }()
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
	}))
	defer srv.Close()
	topic := NewTopic()
	if err := SendNtfy(srv.URL, topic, Message{Title: "Terminou", Body: "proj · 10:00", Priority: 4}); err != nil {
		t.Fatal(err)
	}
	if got["topic"] != topic || got["title"] != "Terminou" || got["message"] != "proj · 10:00" {
		t.Fatalf("%v", got)
	}
	if strings.Contains(string(mustJSON(got)), "snippet") {
		t.Fatal("payload não deve ter trecho")
	}
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(600 * time.Millisecond) }))
	defer slow.Close()
	old := Timeout
	Timeout = 150 * time.Millisecond
	defer func() { Timeout = old }()
	start := time.Now()
	if err := SendNtfy(slow.URL, topic, Message{}); err == nil || time.Since(start) > 500*time.Millisecond {
		t.Fatalf("timeout não respeitado: %v %v", err, time.Since(start))
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }

func TestWebhookKinds(t *testing.T) {
	AllowInsecure = true
	defer func() { AllowInsecure = false }()
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	}))
	defer srv.Close()
	for kind, key := range map[string]string{"slack": `"text"`, "discord": `"content"`, "teams": `AdaptiveCard`, "generic": `"project"`} {
		if err := SendWebhook(srv.URL, kind, Message{Title: "Erro", Body: "proj", Project: "proj"}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(body, key) {
			t.Errorf("%s: %s", kind, body)
		}
	}
	if DetectKind("https://hooks.slack.com/services/x") != "slack" || DetectKind("https://discord.com/api/webhooks/1/x") != "discord" {
		t.Fatal("DetectKind")
	}
}

func TestQR(t *testing.T) {
	s, err := QRText("https://ntfy.sh/ping-abcdefghijklmnopqrstuvwxyz")
	if err != nil || !strings.Contains(s, "█") || strings.Count(s, "\n") < 10 {
		t.Fatalf("%v %q", err, s)
	}
}

func TestDeepLink(t *testing.T) {
	cases := []struct{ server, display, want string }{
		{"https://ntfy.sh", "Claude Code", "ntfy://ntfy.sh/tp?display=Claude%20Code"},
		{"", "Ping", "ntfy://ntfy.sh/tp?display=Ping"},
		{"https://ntfy.example.com:8443/pre/fix/", "Ping", "ntfy://ntfy.example.com:8443/pre/fix/tp?display=Ping"},
		{"http://10.0.0.5:2586", "Ping", "ntfy://10.0.0.5:2586/tp?display=Ping&secure=false"},
		{"https://ntfy.sh", "Ação & café", "ntfy://ntfy.sh/tp?display=A%C3%A7%C3%A3o%20%26%20caf%C3%A9"},
		{"https://ntfy.sh", "", "ntfy://ntfy.sh/tp"},
	}
	for _, c := range cases {
		if got := DeepLink(c.server, "tp", c.display); got != c.want {
			t.Errorf("DeepLink(%q,%q) = %q, want %q", c.server, c.display, got, c.want)
		}
	}
	if s, err := QRText(DeepLink("https://ntfy.sh", "ping-abcdefghijklmnopqrstuvwxyz", "Claude Code")); err != nil || s == "" {
		t.Fatalf("QR do deep link: %v", err)
	}
}
