package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Window descreve a janela de onde a sessão roda (Windows: HWND).
type Window struct {
	HWND  uint64 `json:"hwnd,omitempty"`
	PID   uint32 `json:"pid,omitempty"`
	App   string `json:"app,omitempty"` // rótulo ("VS Code", "Terminal"...)
	Exe   string `json:"exe,omitempty"`
	Title string `json:"title,omitempty"`
	Shell string `json:"shell,omitempty"` // Git Bash, PowerShell, cmd...
	Tab   string `json:"tab,omitempty"`   // título da aba (Windows Terminal), se achou
}

// Pending é algo esperando por você (aviso mostrado e ainda não visto).
type Pending struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Since   int64  `json:"since"`          // unix
	Body    string `json:"body,omitempty"` // texto do aviso (para repetir)
	Snippet string `json:"snippet,omitempty"`
	Size    int64  `json:"size,omitempty"` // tamanho do transcript quando surgiu (detecta resposta)
	Step    int    `json:"step"`           // degrau da escada já feito
	Snooze  int64  `json:"snooze,omitempty"`
	Held    bool   `json:"held,omitempty"` // segurado (apresentação)
	Phoned  bool   `json:"phoned,omitempty"`
	Waiting bool   `json:"waiting,omitempty"` // ainda no atraso curto (não mostrado)
	Dur     int    `json:"dur,omitempty"`
	Tag     string `json:"tag,omitempty"`
}

type Session struct {
	SID        string    `json:"sid"`
	CWD        string    `json:"cwd"`
	Key        string    `json:"key"`
	Project    string    `json:"project"`
	Branch     string    `json:"branch,omitempty"`
	Started    int64     `json:"started,omitempty"` // último UserPromptSubmit
	Subagents  int       `json:"subagents,omitempty"`
	SubAt      int64     `json:"subAt,omitempty"`
	Win        Window    `json:"win"`
	Transcript string    `json:"transcript,omitempty"`
	Once       bool      `json:"once,omitempty"`
	Pending    []Pending `json:"pending,omitempty"`
	Updated    int64     `json:"updated"`
}

func (s *Session) FindPending(id string) *Pending {
	for i := range s.Pending {
		if s.Pending[i].ID == id {
			return &s.Pending[i]
		}
	}
	return nil
}

func (s *Session) RemovePending(id string) {
	out := s.Pending[:0]
	for _, p := range s.Pending {
		if p.ID != id {
			out = append(out, p)
		}
	}
	s.Pending = out
}

// ---- arquivo com trava ----

func lockFile(path string) func() {
	lp := path + ".lock"
	_ = os.MkdirAll(filepath.Dir(lp), 0o700)
	deadline := time.Now().Add(1500 * time.Millisecond)
	for {
		f, err := os.OpenFile(lp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(lp) }
		}
		if st, e2 := os.Stat(lp); e2 == nil && time.Since(st.ModTime()) > 4*time.Second {
			_ = os.Remove(lp) // trava velha de processo que morreu
			continue
		}
		if time.Now().After(deadline) {
			return func() {} // segue sem trava: pior caso é perder uma atualização
		}
		time.Sleep(8 * time.Millisecond)
	}
}

func sessionPath(sid string) string { return filepath.Join(StateDir(), sid+".json") }

func loadSession(sid string) Session {
	var s Session
	if b, err := os.ReadFile(sessionPath(sid)); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	s.SID = sid
	return s
}

// WithSession lê, deixa fn alterar e grava o estado da sessão (atômico, com trava).
func WithSession(sid string, fn func(s *Session)) Session {
	_ = os.MkdirAll(StateDir(), 0o700)
	unlock := lockFile(sessionPath(sid))
	defer unlock()
	s := loadSession(sid)
	fn(&s)
	s.Updated = time.Now().Unix()
	if b, err := json.Marshal(&s); err == nil {
		_ = writeAtomic(sessionPath(sid), b, 0o600)
	}
	return s
}

func ReadSession(sid string) Session { return loadSession(sid) }

func DeleteSession(sid string) {
	_ = os.Remove(sessionPath(sid))
}

// ListSessions devolve as sessões conhecidas (ignora as paradas há mais de 3 dias e as apaga).
func ListSessions() []Session {
	ents, err := os.ReadDir(StateDir())
	if err != nil {
		return nil
	}
	var out []Session
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".json") || strings.HasPrefix(n, "_") {
			continue
		}
		sid := strings.TrimSuffix(n, ".json")
		s := loadSession(sid)
		if s.Updated > 0 && time.Since(time.Unix(s.Updated, 0)) > 72*time.Hour {
			_ = os.Remove(filepath.Join(StateDir(), n))
			continue
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Updated > out[j].Updated })
	return out
}

// ---- estado global (rajadas, lembretes, host) ----

type Reminder struct {
	ID   string `json:"id"`
	Due  int64  `json:"due"`
	Text string `json:"text"`
	Key  string `json:"key,omitempty"` // projeto (para lembrar de uma sessão)
	SID  string `json:"sid,omitempty"`
	Type string `json:"type,omitempty"` // tipo original, se veio de "lembrar em 10 min"
	Body string `json:"body,omitempty"`
}

type Global struct {
	Recent    []int64    `json:"recent,omitempty"` // instantes (unix ms) dos últimos avisos mostrados
	RecentWho []string   `json:"recentWho,omitempty"`
	Reminders []Reminder `json:"reminders,omitempty"`
	HostStart int64      `json:"hostStart,omitempty"`
	HeldCount int        `json:"heldCount,omitempty"`
}

func globalPath() string { return filepath.Join(StateDir(), "_global.json") }

func WithGlobal(fn func(g *Global)) Global {
	_ = os.MkdirAll(StateDir(), 0o700)
	unlock := lockFile(globalPath())
	defer unlock()
	var g Global
	if b, err := os.ReadFile(globalPath()); err == nil {
		_ = json.Unmarshal(b, &g)
	}
	fn(&g)
	if b, err := json.Marshal(&g); err == nil {
		_ = writeAtomic(globalPath(), b, 0o600)
	}
	return g
}

func ReadGlobal() Global {
	var g Global
	if b, err := os.ReadFile(globalPath()); err == nil {
		_ = json.Unmarshal(b, &g)
	}
	return g
}

// ---- log de decisões (para o doctor explicar por que não apareceu) ----

type LogEntry struct {
	At      string `json:"at"`
	SID     string `json:"sid,omitempty"`
	Project string `json:"project,omitempty"`
	Event   string `json:"event"`
	Type    string `json:"type,omitempty"`
	Result  string `json:"result"` // show|silent|hold|skip
	Reason  string `json:"reason,omitempty"`
	Rule    string `json:"rule,omitempty"` // id da regra que casou (show/silent/skip)
	Ms      int64  `json:"ms,omitempty"`
}

const logMax = 80

func AppendLog(e LogEntry) {
	_ = os.MkdirAll(Dir(), 0o700)
	b, _ := json.Marshal(e)
	p := LogPath()
	if st, err := os.Stat(p); err == nil && st.Size() > 24*1024 {
		trimLog(p)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = f.Write(append(b, '\n'))
	_ = f.Close()
}

func trimLog(p string) {
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) > logMax/2 {
		lines = lines[len(lines)-logMax/2:]
	}
	_ = os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

func ReadLog(n int) []LogEntry {
	b, err := os.ReadFile(LogPath())
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	var out []LogEntry
	for _, l := range lines {
		var e LogEntry
		if json.Unmarshal([]byte(l), &e) == nil {
			out = append(out, e)
		}
	}
	return out
}
