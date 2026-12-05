package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Tipos de aviso (ids internos).
const (
	TStop        = "stop"
	TPermission  = "permission"
	TIdle        = "idle"
	TError       = "error"
	TSubagent    = "subagent"
	TTask        = "task"
	TDenied      = "denied"
	TElicitation = "elicitation"
	TCompact     = "compact"
	TReminder    = "reminder" // lembrete pessoal (não vem de hook)
)

var AllTypes = []string{TStop, TPermission, TIdle, TError, TSubagent, TTask, TDenied, TElicitation, TCompact}

// Modos de um tipo.
const (
	ModeOn     = "on"
	ModeSilent = "silent"
	ModeOff    = "off"
)

type TypeCfg struct {
	Mode  string `json:"mode,omitempty"`
	Sound string `json:"sound,omitempty"`
}

type Filters struct {
	ShortSecs   int  `json:"shortSecs"`    // "terminou" mais curto que isso não avisa (0 = avisa sempre)
	SkipFocused bool `json:"skipFocused"`  // janela da sessão já na frente
	DND         bool `json:"dnd"`          // respeita Não Perturbe (aviso silencioso)
	Presence    bool `json:"presentation"` // modo apresentação/tela cheia: segura
	AwaySecs    int  `json:"awaySecs"`     // parado/bloqueado há tanto tempo = ausente
}

type Delay struct {
	Permission int `json:"permission"`
	Idle       int `json:"idle"`
}

type Quiet struct {
	Days  string   `json:"days"`           // daily|weekdays|weekend|mon,tue,...
	From  string   `json:"from"`           // HH:MM
	To    string   `json:"to"`             // HH:MM (pode cruzar a meia-noite)
	Only  []string `json:"only,omitempty"` // tipos que ainda avisam (com som) nessa janela
	Mode  string   `json:"mode,omitempty"` // silent (padrão) | off
	Label string   `json:"label,omitempty"`
}

type RuleWhen struct {
	Project  string `json:"project,omitempty"`
	Type     string `json:"type,omitempty"`
	Contains string `json:"contains,omitempty"` // palavra na resposta/mensagem
	MinSecs  int    `json:"minSecs,omitempty"`
	Branch   string `json:"branch,omitempty"`
}

type RuleDo struct {
	Channels []string `json:"channels,omitempty"` // screen, phone, webhook, voice
	Sound    string   `json:"sound,omitempty"`
	Urgent   bool     `json:"urgent,omitempty"`
	Mute     bool     `json:"mute,omitempty"`   // não avisa
	Silent   bool     `json:"silent,omitempty"` // avisa sem som
	Force    bool     `json:"force,omitempty"`  // ignora tipo desligado, filtros e horário silencioso
}

type Rule struct {
	ID   string   `json:"id"`
	Text string   `json:"text,omitempty"` // frase original do usuário
	When RuleWhen `json:"when"`
	Do   RuleDo   `json:"do"`
	Off  bool     `json:"off,omitempty"`
}

type Mode struct {
	Types    map[string]string `json:"types,omitempty"` // tipo -> on|silent|off (os não citados ficam off)
	Sound    string            `json:"sound,omitempty"` // som forte para tudo
	Channels []string          `json:"channels,omitempty"`
	Text     string            `json:"text,omitempty"`
}

type ProjectCfg struct {
	MuteUntil string `json:"muteUntil,omitempty"`
	Off       bool   `json:"off,omitempty"`
}

type Escalation struct {
	Enabled bool     `json:"enabled"`
	Steps   []int    `json:"steps"` // minutos: [0,5,15]
	Types   []string `json:"types"`
}

type Phone struct {
	Enabled bool   `json:"enabled"`
	Server  string `json:"server"`
	Topic   string `json:"topic"`
	Private bool   `json:"private"` // sem nome do projeto
	Details bool   `json:"details"` // com trecho
}

type Webhook struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
	Kind    string `json:"kind"` // slack|teams|discord|generic
	Details bool   `json:"details"`
}

type Tray struct {
	Enabled       bool   `json:"enabled"`
	Hotkey        string `json:"hotkey"`
	IdleExitHours int    `json:"idleExitHours"`
}

type Only struct {
	Project string   `json:"project,omitempty"` // chave do projeto
	Types   []string `json:"types,omitempty"`
}

type Config struct {
	Lang       string                `json:"lang,omitempty"`
	Name       string                `json:"name,omitempty"` // nome do remetente nos avisos (padrão "Claude Code")
	Enabled    bool                  `json:"enabled"`
	MuteUntil  string                `json:"muteUntil,omitempty"`
	Types      map[string]TypeCfg    `json:"types,omitempty"`
	Filters    Filters               `json:"filters"`
	Delay      Delay                 `json:"delay"`
	Detail     string                `json:"detail"` // full|short|private
	Quiet      []Quiet               `json:"quiet,omitempty"`
	Rules      []Rule                `json:"rules,omitempty"`
	Modes      map[string]Mode       `json:"modes,omitempty"`
	Mode       string                `json:"mode,omitempty"`
	Projects   map[string]ProjectCfg `json:"projects,omitempty"` // por nome (minúsculo) ou chave
	Only       Only                  `json:"only,omitempty"`
	Escalation Escalation            `json:"escalation"`
	SnoozeMin  int                   `json:"snoozeMin"`
	Voice      bool                  `json:"voice"`
	VoiceName  string                `json:"voiceName,omitempty"` // voz escolhida ("" = automática)
	Phone      Phone                 `json:"phone"`
	Webhook    Webhook               `json:"webhook"`
	Tray       Tray                  `json:"tray"`
	Terminal   bool                  `json:"terminal"` // OSC 9 no terminal
	Icon       string                `json:"icon,omitempty"`
	Burst      bool                  `json:"burst"` // agrupa rajadas
}

// DefaultAppName é o remetente dos avisos: identifica de onde veio.
const DefaultAppName = "Claude Code"

// AppName devolve o nome do remetente configurado.
func (c *Config) AppName() string {
	if n := strings.TrimSpace(c.Name); n != "" {
		return n
	}
	return DefaultAppName
}

func DefaultConfig() Config {
	return Config{
		Enabled: true,
		Filters: Filters{ShortSecs: 30, SkipFocused: true, DND: true, Presence: true, AwaySecs: 180},
		Delay:   Delay{Permission: 3, Idle: 2},
		Detail:  DetailFull,
		Escalation: Escalation{Enabled: true, Steps: []int{0, 5, 15},
			Types: []string{TPermission, TIdle, TError}},
		SnoozeMin: 10,
		Phone:     Phone{Server: "https://ntfy.sh"},
		Tray:      Tray{Enabled: true, Hotkey: "Ctrl+Alt+P", IdleExitHours: 8},
		Burst:     true,
	}
}

// TypeMode devolve o modo efetivo de um tipo na config (sem modos nomeados).
func (c *Config) TypeMode(t string) string {
	if tc, ok := c.Types[t]; ok && tc.Mode != "" {
		return tc.Mode
	}
	switch t {
	case TStop, TPermission, TIdle, TError, TReminder:
		return ModeOn
	}
	return ModeOff
}

func LoadConfig() Config {
	c := DefaultConfig()
	b, err := os.ReadFile(ConfigPath())
	if err != nil {
		return c
	}
	c.Detail = "" // vazio = o arquivo não tem `detail`: migra das chaves antigas (padrão full)
	_ = json.Unmarshal(b, &c) // campos ausentes mantêm o padrão
	var old struct {
		Privacy *bool `json:"privacy"`
		Snippet *bool `json:"snippet"`
	}
	_ = json.Unmarshal(b, &old)
	c.migrateDetail(old.Privacy, old.Snippet)
	return c
}

// migrateDetail converte as chaves antigas (privacy/snippet) no nível detail quando o config não tem `detail`.
func (c *Config) migrateDetail(privacy, snippet *bool) {
	switch c.Detail {
	case DetailFull, DetailShort, DetailPrivate:
		return
	}
	switch {
	case privacy != nil && *privacy:
		c.Detail = DetailPrivate
	case snippet != nil && !*snippet:
		c.Detail = DetailShort
	default:
		c.Detail = DetailFull
	}
}

// Níveis de detalhe do aviso.
const (
	DetailFull    = "full"
	DetailShort   = "short"
	DetailPrivate = "private"
)

// NextDetail gira full -> short -> private -> full.
func NextDetail(d string) string {
	switch d {
	case DetailFull:
		return DetailShort
	case DetailShort:
		return DetailPrivate
	}
	return DetailFull
}

func (c *Config) Save() error {
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(ConfigPath(), b, 0o600)
}

func writeAtomic(path string, b []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// ProjectOverlay lê a config do projeto e aplica SÓ filtros/tipos/regras locais.
// Nunca aceita destinos (phone, webhook) nem canais de saída nas regras.
func (c *Config) ProjectOverlay(projectRoot string) {
	if projectRoot == "" {
		return
	}
	b, err := os.ReadFile(ProjectConfigPath(projectRoot))
	if err != nil {
		return
	}
	var p struct {
		Enabled *bool              `json:"enabled"`
		Types   map[string]TypeCfg `json:"types"`
		Rules   []Rule             `json:"rules"`
		Filters *struct {
			ShortSecs *int `json:"shortSecs"`
		} `json:"filters"`
	}
	if json.Unmarshal(b, &p) != nil {
		return
	}
	if p.Enabled != nil && !*p.Enabled {
		c.Enabled = false
	}
	for k, v := range p.Types {
		if c.Types == nil {
			c.Types = map[string]TypeCfg{}
		}
		cur := c.Types[k]
		if v.Mode != "" {
			cur.Mode = v.Mode
		}
		// som de arquivo vindo de projeto não é aceito (poderia apontar para qualquer caminho)
		if v.Sound != "" && !strings.ContainsAny(v.Sound, `/\`) {
			cur.Sound = v.Sound
		}
		c.Types[k] = cur
	}
	if p.Filters != nil && p.Filters.ShortSecs != nil {
		c.Filters.ShortSecs = *p.Filters.ShortSecs
	}
	for _, r := range p.Rules {
		var ch []string
		for _, x := range r.Do.Channels {
			if x == "screen" || x == "voice" {
				ch = append(ch, x)
			}
		}
		r.Do.Channels = ch
		r.Do.Force = false
		r.Do.Sound = strings.TrimSpace(r.Do.Sound)
		if strings.ContainsAny(r.Do.Sound, `/\`) {
			r.Do.Sound = ""
		}
		c.Rules = append(c.Rules, r)
	}
}

// ---- tempo ----

func (c *Config) MutedAt(now time.Time) bool {
	t, ok := ParseTime(c.MuteUntil)
	return ok && t.After(now)
}

func ParseTime(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, s)
	return t, err == nil
}

func FmtTime(t time.Time) string { return t.Format(time.RFC3339) }

// ParseDuration aceita 30m, 1h, 2h30m, 45, 90s, "30 min", "1 hora", "2h", "1d".
func ParseDuration(s string) (time.Duration, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return 0, false
	}
	r := strings.NewReplacer(" ", "", "minutos", "m", "minutes", "m", "minuto", "m", "minute", "m", "mins", "m", "min", "m",
		"horas", "h", "hours", "h", "hora", "h", "hour", "h", "hrs", "h",
		"segundos", "s", "seconds", "s", "segundo", "s", "second", "s", "secs", "s", "sec", "s",
		"dias", "d", "dia", "d", "days", "d", "day", "d")
	s = r.Replace(s)
	const maxDur = 10 * 365 * 24 * time.Hour // evita estouro de int64 ("mute 999999999d" virava um instante no passado)
	var total time.Duration
	num := ""
	add := func(n int, unit time.Duration) bool {
		if n > int(maxDur/unit) {
			return false
		}
		total += time.Duration(n) * unit
		return total <= maxDur
	}
	for _, ch := range s {
		switch {
		case ch >= '0' && ch <= '9':
			num += string(ch)
		case ch == 'h' || ch == 'm' || ch == 's' || ch == 'd':
			if num == "" {
				return 0, false
			}
			n := atoi(num)
			num = ""
			unit := map[rune]time.Duration{'h': time.Hour, 'm': time.Minute, 's': time.Second, 'd': 24 * time.Hour}[ch]
			if !add(n, unit) {
				return 0, false
			}
		default:
			return 0, false
		}
	}
	if num != "" && !add(atoi(num), time.Minute) { // número solto = minutos
		return 0, false
	}
	return total, total > 0
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
		if n > 1<<30 {
			break
		}
	}
	return n
}

// ProjectKey: raiz do repositório git (sobe procurando .git) ou o próprio cwd.
func ProjectKey(cwd string) string {
	if cwd == "" {
		return ""
	}
	cwd = filepath.Clean(cwd)
	d := cwd
	for i := 0; i < 12; i++ {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return normPath(d)
		}
		p := filepath.Dir(d)
		if p == d {
			break
		}
		d = p
	}
	return normPath(cwd)
}

func normPath(p string) string {
	p = filepath.ToSlash(filepath.Clean(p))
	if len(p) > 1 && p[1] == ':' { // drive do Windows em minúsculo
		p = strings.ToLower(p[:1]) + p[1:]
	}
	return strings.TrimRight(p, "/")
}

// ProjectName: nome de exibição (basename da chave).
func ProjectName(cwd string) string {
	k := ProjectKey(cwd)
	if k == "" {
		return ""
	}
	i := strings.LastIndex(k, "/")
	if i >= 0 && i < len(k)-1 {
		return k[i+1:]
	}
	return k
}
