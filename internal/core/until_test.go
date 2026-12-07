package core

import (
	"testing"
	"time"
)

func TestParseUntil(t *testing.T) {
	loc := time.FixedZone("T", -3*3600)
	now := time.Date(2026, 12, 7, 14, 30, 0, 0, loc) // segunda 14:30
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, loc) }
	cases := []struct {
		in   string
		want time.Time
	}{
		{"30m", now.Add(30 * time.Minute)},
		{"2h30m", now.Add(150 * time.Minute)},
		{"1h30", now.Add(90 * time.Minute)},
		{"18h", now.Add(18 * time.Hour)}, // sozinho é duração
		{"45", now.Add(45 * time.Minute)},
		{"até 18h", at(7, 18, 0)},
		{"ate 18:30", at(7, 18, 30)},
		{"until 6pm", at(7, 18, 0)},
		{"until 6:15 pm", at(7, 18, 15)},
		{"hasta las 18", at(7, 18, 0)},
		{"até as 18h", at(7, 18, 0)},
		{"até 9h", at(8, 9, 0)}, // já passou hoje: próxima ocorrência
		{"until 2:30pm", at(8, 14, 30)},
		{"até amanhã", at(8, 9, 0)},
		{"until tomorrow", at(8, 9, 0)},
		{"hasta mañana", at(8, 9, 0)},
		{"amanhã 8h", at(8, 8, 0)},
		{"amanhã às 8h", at(8, 8, 0)},
		{"tomorrow 8am", at(8, 8, 0)},
		{"mañana a las 7:45", at(8, 7, 45)},
		{"até o almoço", at(8, 12, 0)},
		{"18:30", at(7, 18, 30)},
		{"6pm", at(7, 18, 0)},
		{"until 12am", at(8, 0, 0)},
	}
	for _, c := range cases {
		got, ok := ParseUntil(c.in, now)
		if !ok || !got.Equal(c.want) {
			t.Errorf("ParseUntil(%q) = %v, %v; want %v", c.in, got, ok, c.want)
		}
	}
	for _, in := range []string{"", "abc", "até", "até 25h", "until 13pm", "até 18h99", "amanhã banana", "tomorrow 8 8 8"} {
		if got, ok := ParseUntil(in, now); ok {
			t.Errorf("ParseUntil(%q) = %v, want invalid", in, got)
		}
	}
}

func TestFmtUntil(t *testing.T) {
	loc := time.FixedZone("T", -3*3600)
	now := time.Date(2026, 12, 7, 14, 30, 0, 0, loc)
	cases := []struct {
		lang, want string
		t          time.Time
	}{
		{"pt-br", "18:00", time.Date(2026, 12, 7, 18, 0, 0, 0, loc)},
		{"pt-br", "amanhã 09:00", time.Date(2026, 12, 8, 9, 0, 0, 0, loc)},
		{"en", "tomorrow 09:00", time.Date(2026, 12, 8, 9, 0, 0, 0, loc)},
		{"es", "mañana 09:00", time.Date(2026, 12, 8, 9, 0, 0, 0, loc)},
		{"pt-br", "10/12 09:00", time.Date(2026, 12, 10, 9, 0, 0, 0, loc)},
		{"en", "12/10 09:00", time.Date(2026, 12, 10, 9, 0, 0, 0, loc)},
	}
	for _, c := range cases {
		if got := FmtUntil(c.lang, c.t, now); got != c.want {
			t.Errorf("FmtUntil(%s) = %q, want %q", c.lang, got, c.want)
		}
	}
}
