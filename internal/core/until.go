package core

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultTomorrow é a hora de "até amanhã" / "until tomorrow" sem hora (09:00 local).
const DefaultTomorrow = 9

var (
	clockRe       = regexp.MustCompile(`^(\d{1,2})(?:(?::|h)(\d{2})|h)?(am|pm)?$`)
	untilWords    = map[string]bool{"ate": true, "until": true, "till": true, "hasta": true, "by": true}
	tomorrowWords = map[string]bool{"amanha": true, "tomorrow": true, "manana": true}
	todayWords    = map[string]bool{"hoje": true, "today": true, "hoy": true}
	fillerWords   = map[string]bool{"as": true, "a": true, "las": true, "la": true, "at": true, "o": true, "de": true, "el": true}
	// "até o almoço" etc.: hora fixa do dia.
	namedTimes = map[string]int{"almoco": 12, "lunch": 12, "lunchtime": 12, "almuerzo": 12, "fim do dia": 18, "end of day": 18, "eod": 18, "fin del dia": 18, "noite": 20, "tonight": 20, "night": 20, "noche": 20}
)

func normWords(s string) []string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("ã", "a", "ç", "c", "ê", "e", "é", "e", "õ", "o", "á", "a", "í", "i", "ó", "o", "ú", "u", "â", "a", "ô", "o", "ñ", "n", "à", "a").Replace(s)
	return strings.Fields(s)
}

// parseClock lê "18h", "18:30", "18h30", "6pm", "6:30pm", "18" (hora, minuto).
func parseClock(w string) (int, int, bool) {
	m := clockRe.FindStringSubmatch(w)
	if m == nil {
		return 0, 0, false
	}
	h, _ := strconv.Atoi(m[1])
	min := 0
	if m[2] != "" {
		min, _ = strconv.Atoi(m[2])
	}
	switch m[3] {
	case "am", "pm":
		if h < 1 || h > 12 {
			return 0, 0, false
		}
		h %= 12
		if m[3] == "pm" {
			h += 12
		}
	}
	if h > 23 || min > 59 {
		return 0, 0, false
	}
	return h, min, true
}

// ParseUntil resolve um tempo para um instante futuro: duração ("30m", "2h30m", ver ParseDuration)
// ou horário do relógio local: "até 18h", "until 6pm", "hasta las 18", "até 18:30", "até amanhã"
// (amanhã 09:00), "amanhã 8h", "tomorrow 8am", "até o almoço". Horário sem dia = próxima ocorrência.
// "18h" sozinho continua sendo duração (18 horas); para horário use "até 18h", "18:30" ou "6pm".
func ParseUntil(s string, now time.Time) (time.Time, bool) {
	ws := normWords(s)
	if len(ws) == 0 {
		return time.Time{}, false
	}
	fail := func() (time.Time, bool) { // não é horário: tenta como duração ("2h30m")
		if d, ok := ParseDuration(s); ok {
			return now.Add(d), true
		}
		return time.Time{}, false
	}
	explicit := false // tem "até"/dia/hora inequívoca
	if untilWords[ws[0]] {
		explicit = true
		ws = ws[1:]
	}
	day := 0 // 0 = próxima ocorrência, 1 = amanhã
	dayWord := false
	hour, min, haveTime := 0, 0, false
	for i := 0; i < len(ws); i++ {
		w := ws[i]
		switch {
		case tomorrowWords[w] && !dayWord:
			day, dayWord = 1, true
		case todayWords[w] && !dayWord:
			dayWord = true
		case fillerWords[w]:
			// ignora
		case !haveTime:
			if h, ok := namedTimes[w]; ok {
				hour, haveTime, explicit = h, true, true
				continue
			}
			if i+1 < len(ws) {
				if h, ok := namedTimes[w+" "+ws[i+1]]; ok {
					hour, haveTime, explicit = h, true, true
					i++
					continue
				}
				if i+2 < len(ws) {
					if h, ok := namedTimes[w+" "+ws[i+1]+" "+ws[i+2]]; ok {
						hour, haveTime, explicit = h, true, true
						i += 2
						continue
					}
				}
			}
			h, mi, ok := parseClock(w)
			if !ok {
				return fail()
			}
			// "6 pm" separado
			if i+1 < len(ws) && (ws[i+1] == "pm" || ws[i+1] == "am") {
				h2, mi2, ok2 := parseClock(w + ws[i+1])
				if !ok2 {
					return fail()
				}
				h, mi, ok = h2, mi2, true
				i++
			}
			hour, min, haveTime = h, mi, true
			if strings.Contains(w, ":") || strings.HasSuffix(w, "am") || strings.HasSuffix(w, "pm") || ws[len(ws)-1] == "pm" || ws[len(ws)-1] == "am" {
				explicit = true
			}
		default:
			return fail()
		}
	}
	if dayWord {
		explicit = true
	}
	if !explicit || (!haveTime && !dayWord) {
		return fail() // sem "até"/dia/hora inequívoca: é uma duração.
	}
	if !haveTime {
		hour = DefaultTomorrow // "até amanhã"; "até hoje" cai no próximo 09:00
	}
	t := time.Date(now.Year(), now.Month(), now.Day()+day, hour, min, 0, 0, now.Location())
	if !t.After(now) {
		t = time.Date(now.Year(), now.Month(), now.Day()+day+1, hour, min, 0, 0, now.Location())
	}
	return t, true
}

// FmtUntil descreve o instante para a pessoa: "18:00" se for hoje, "amanhã 09:00" se for amanhã,
// "02/01 09:00" depois disso.
func FmtUntil(lang string, t, now time.Time) string {
	clock := t.Format("15:04")
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	days := int(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, now.Location()).Sub(today).Hours()/24 + 0.5)
	switch {
	case days <= 0:
		return clock
	case days == 1:
		switch {
		case strings.HasPrefix(lang, "pt"):
			return "amanhã " + clock
		case strings.HasPrefix(lang, "es"):
			return "mañana " + clock
		}
		return "tomorrow " + clock
	}
	if strings.HasPrefix(lang, "en") || lang == "" {
		return t.Format("01/02 ") + clock
	}
	return t.Format("02/01 ") + clock
}
