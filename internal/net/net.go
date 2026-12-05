// Package net: tudo que sai da máquina (celular via ntfy, webhook) com as travas do escopo:
// só HTTPS, limite de 3 s, falha em silêncio, nunca segue redirecionamento para HTTP.
package net

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

// AllowInsecure só é ligado nos testes (servidor local).
var AllowInsecure = false

var Timeout = 3 * time.Second

func client() *http.Client {
	return &http.Client{
		Timeout: Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" && !AllowInsecure {
				return errors.New("redirecionamento para http recusado")
			}
			if len(via) > 2 {
				return errors.New("redirecionamentos demais")
			}
			return nil
		},
	}
}

func checkURL(raw string) (*neturl.URL, error) {
	u, err := neturl.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, errors.New("URL inválida")
	}
	if u.Scheme != "https" && !AllowInsecure {
		return nil, errors.New("só HTTPS é aceito")
	}
	return u, nil
}

func post(raw string, body []byte) error {
	if _, err := checkURL(raw); err != nil {
		return err
	}
	req, err := http.NewRequest("POST", raw, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "claude-ping")
	resp, err := client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// Message é o que sai da máquina. O chamador já aplicou privacidade.
type Message struct {
	Title    string
	Body     string
	Priority int // 1..5 (ntfy)
	Tags     []string
	Project  string
	Type     string
	Time     string
}

// NewTopic cria um tópico secreto aleatório (26 caracteres base32 minúsculos = 130 bits).
func NewTopic() string {
	const alpha = "abcdefghijklmnopqrstuvwxyz234567"
	b := make([]byte, 26)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alpha[int(b[i])%len(alpha)]
	}
	return "ping-" + string(b)
}

func ValidTopic(t string) bool {
	if len(t) < 20 {
		return false
	}
	for _, c := range t {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// SendNtfy publica no servidor ntfy (JSON, aceita UTF-8).
func SendNtfy(server, topic string, m Message) error {
	if !ValidTopic(topic) {
		return errors.New("tópico fraco ou inválido")
	}
	server = strings.TrimRight(server, "/")
	payload := map[string]any{"topic": topic, "title": m.Title, "message": m.Body, "priority": m.Priority}
	if len(m.Tags) > 0 {
		payload["tags"] = m.Tags
	}
	b, _ := json.Marshal(payload)
	return post(server, b)
}

// SubscribeURL é o endereço do tópico (QR e instruções).
func SubscribeURL(server, topic string) string {
	return strings.TrimRight(server, "/") + "/" + topic
}

// DeepLink monta o link ntfy://host[:porta][/prefixo]/topico[?display=...][&secure=false]
// que o app ntfy do Android abre já inscrito no tópico (https não é aceito como deep link).
// Servidor sem esquema é tratado como https; http leva secure=false.
func DeepLink(server, topic, display string) string {
	server = strings.TrimSpace(server)
	if server == "" {
		server = "https://ntfy.sh"
	}
	if !strings.Contains(server, "://") {
		server = "https://" + server
	}
	host, prefix, insecure := "ntfy.sh", "", false
	if u, err := neturl.Parse(server); err == nil && u.Host != "" {
		host = u.Host
		prefix = strings.Trim(u.Path, "/")
		insecure = strings.EqualFold(u.Scheme, "http")
	}
	link := "ntfy://" + host + "/"
	if prefix != "" {
		link += prefix + "/"
	}
	link += topic
	var q []string
	if display = strings.TrimSpace(display); display != "" {
		q = append(q, "display="+strings.ReplaceAll(neturl.QueryEscape(display), "+", "%20"))
	}
	if insecure {
		q = append(q, "secure=false")
	}
	if len(q) > 0 {
		link += "?" + strings.Join(q, "&")
	}
	return link
}

// QRPNG gera o QR como imagem PNG (512 px, correção média, margem branca).
// Em terminais com espaçamento entre linhas o QR em texto distorce; a imagem sempre escaneia.
func QRPNG(content string) ([]byte, error) {
	return qrcode.Encode(content, qrcode.Medium, 512)
}

// QRText desenha o QR no terminal com meio-blocos.
func QRText(content string) (string, error) {
	q, err := qrcode.New(content, qrcode.Low)
	if err != nil {
		return "", err
	}
	bm := q.Bitmap()
	var sb strings.Builder
	n := len(bm)
	for y := 0; y < n; y += 2 {
		for x := 0; x < n; x++ {
			top := bm[y][x]
			bot := y+1 < n && bm[y+1][x]
			switch {
			case top && bot:
				sb.WriteString("█")
			case top:
				sb.WriteString("▀")
			case bot:
				sb.WriteString("▄")
			default:
				sb.WriteString(" ")
			}
		}
		sb.WriteString("\n")
	}
	return sb.String(), nil
}

// SendWebhook envia para Slack, Teams, Discord ou genérico.
func SendWebhook(url, kind string, m Message) error {
	text := m.Title
	if m.Body != "" {
		text += ": " + m.Body
	}
	var payload any
	switch kind {
	case "slack":
		payload = map[string]any{"text": text}
	case "discord":
		payload = map[string]any{"content": text}
	case "teams":
		payload = map[string]any{
			"type": "message",
			"attachments": []any{map[string]any{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"content": map[string]any{
					"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
					"type":    "AdaptiveCard", "version": "1.4",
					"body": []any{map[string]any{"type": "TextBlock", "text": text, "wrap": true}},
				},
			}},
		}
	default:
		payload = map[string]any{"title": m.Title, "message": m.Body, "project": m.Project, "type": m.Type, "time": m.Time}
	}
	b, _ := json.Marshal(payload)
	return post(url, b)
}

// DetectKind adivinha o tipo pelo endereço.
func DetectKind(raw string) string {
	l := strings.ToLower(raw)
	switch {
	case strings.Contains(l, "hooks.slack.com"):
		return "slack"
	case strings.Contains(l, "discord.com/api/webhooks"), strings.Contains(l, "discordapp.com/api/webhooks"):
		return "discord"
	case strings.Contains(l, "webhook.office.com"), strings.Contains(l, "logic.azure.com"), strings.Contains(l, "powerplatform.com"):
		return "teams"
	}
	return "generic"
}

// ValidWebhook confere esquema/host.
func ValidWebhook(raw string) error {
	_, err := checkURL(raw)
	return err
}
