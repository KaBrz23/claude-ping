package app

import (
	"strings"
	"testing"
	"time"

	"github.com/KaBrz23/claude-ping/internal/core"
)

func hostEnv(t *testing.T) {
	t.Helper()
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	t.Setenv("CLAUDE_PING_LANG", "en")
	t.Setenv("CLAUDE_PING_NOHOST", "1")
}

// /ping remind grava o lembrete; o host dispara o vencido e mantém o que ainda não venceu.
func TestRemindersAreStoredAndFired(t *testing.T) {
	hostEnv(t)
	run := func(args ...string) string {
		var sb strings.Builder
		c := NewCLI(&sb)
		c.CWD = t.TempDir()
		c.Run(args)
		return sb.String()
	}
	if s := run("remind", "30", "min", "revisar", "o", "PR"); !strings.Contains(s, "revisar o PR") {
		t.Fatalf("remind 30 min: %s", s)
	}
	run("remind", "2h", "deploy")
	g := core.ReadGlobal()
	if len(g.Reminders) != 2 {
		t.Fatalf("esperava 2 lembretes, tem %d", len(g.Reminders))
	}
	if d := time.Until(time.Unix(g.Reminders[0].Due, 0)); d < 29*time.Minute || d > 31*time.Minute {
		t.Fatalf("30 min virou %v", d)
	}
	if s := run("reminders"); !strings.Contains(s, "revisar o PR") || !strings.Contains(s, "deploy") {
		t.Fatalf("reminders: %s", s)
	}

	// vence o primeiro
	core.WithGlobal(func(g *core.Global) { g.Reminders[0].Due = time.Now().Add(-time.Second).Unix() })
	cfg := core.LoadConfig()
	HostTick(NewHostState(), &cfg, time.Now())
	g = core.ReadGlobal()
	if len(g.Reminders) != 1 || g.Reminders[0].Text != "deploy" {
		t.Fatalf("o vencido deveria sair e o outro ficar: %+v", g.Reminders)
	}
	run("reminders", "clear")
	if len(core.ReadGlobal().Reminders) != 0 {
		t.Fatal("reminders clear")
	}
	if s := run("remind", "xyz", "algo"); !strings.Contains(s, "Did not understand") {
		t.Fatalf("tempo inválido: %s", s)
	}
}

// "Lembrar em N min": o aviso fica adiado, o lembrete vence depois e volta a valer como pendência.
func TestSnoozeSchedulesReminderAndComesBack(t *testing.T) {
	hostEnv(t)
	core.WithSession("sn", func(s *core.Session) {
		s.Project, s.Key = "demo", "c:/demo"
		s.Pending = []core.Pending{{ID: "p1", Type: core.TPermission, Since: time.Now().Unix(), Body: "precisa de você", Tag: "sn-permission"}}
	})
	Snooze("sn", "p1", 5)
	s := core.ReadSession("sn")
	if s.Pending[0].Snooze <= time.Now().Unix() {
		t.Fatal("o pendente deveria ficar adiado")
	}
	g := core.ReadGlobal()
	if len(g.Reminders) != 1 || g.Reminders[0].ID != "snooze-p1" || g.Reminders[0].SID != "sn" {
		t.Fatalf("lembrete do adiamento: %+v", g.Reminders)
	}
	if d := time.Until(time.Unix(g.Reminders[0].Due, 0)); d < 4*time.Minute || d > 6*time.Minute {
		t.Fatalf("adiou por %v, esperado ~5 min", d)
	}
	// vence: dispara e o pendente volta a valer
	core.WithGlobal(func(g *core.Global) { g.Reminders[0].Due = time.Now().Add(-time.Second).Unix() })
	cfg := core.LoadConfig()
	HostTick(NewHostState(), &cfg, time.Now())
	if len(core.ReadGlobal().Reminders) != 0 {
		t.Fatal("o lembrete adiado deveria ter disparado")
	}
	if core.ReadSession("sn").Pending[0].Snooze != 0 {
		t.Fatal("depois do lembrete o pendente volta a valer (Snooze=0)")
	}
	// id desconhecido não cria lembrete
	Snooze("sn", "nao-existe", 5)
	if len(core.ReadGlobal().Reminders) != 0 {
		t.Fatal("adiar um aviso que não existe não agenda nada")
	}
}

// Avisos segurados pela apresentação são liberados (um aviso "segurados") quando ela termina.
func TestHeldNoticesReleasedWhenPresentationEnds(t *testing.T) {
	hostEnv(t)
	core.WithGlobal(func(g *core.Global) { g.HeldCount = 3 })
	cfg := core.LoadConfig()
	HostTick(NewHostState(), &cfg, time.Now()) // sem apresentação neste ambiente de teste
	if core.ReadGlobal().HeldCount != 0 {
		t.Fatal("HeldCount deveria zerar quando não há apresentação")
	}
}

// A escada: o degrau de 5 min é na tela (marca o degrau), o de 15 min vai para fora; Waiting/snooze não insistem.
func TestEscalateMarksStep(t *testing.T) {
	hostEnv(t)
	cfg := core.DefaultConfig()
	now := time.Now()
	core.WithSession("es", func(s *core.Session) {
		s.Project = "demo"
		s.Pending = []core.Pending{{ID: "p1", Type: core.TError, Since: now.Add(-6 * time.Minute).Unix(), Body: "x", Tag: "es-error"}}
	})
	s := core.ReadSession("es")
	p := s.Pending[0]
	escalate(&cfg, "en", &s, &p, now)
	if got := core.ReadSession("es").Pending[0].Step; got != 1 {
		t.Fatalf("depois de 6 min o degrau deveria ser 1, é %d", got)
	}
	// logo depois, sem passar pelos 15 min, não avança
	s = core.ReadSession("es")
	p = s.Pending[0]
	escalate(&cfg, "en", &s, &p, now)
	if got := core.ReadSession("es").Pending[0].Step; got != 1 {
		t.Fatalf("não deveria avançar antes dos 15 min: %d", got)
	}
	// escada desligada não insiste
	cfg.Escalation.Enabled = false
	p2 := core.Pending{ID: "p2", Type: core.TError, Since: now.Add(-20 * time.Minute).Unix()}
	escalate(&cfg, "en", &s, &p2, now)
}
