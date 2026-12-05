package core

import "strings"

// NormalizeHotkey valida e normaliza um atalho como "ctrl+alt+p" -> "Ctrl+Alt+P".
// Mesmas regras do tray (host.parseHotkey): pelo menos um modificador (Ctrl/Alt/Shift/Win)
// mais exatamente uma tecla (letra, dígito ou F1-F12). Função pura, vale em qualquer SO.
func NormalizeHotkey(s string) (string, bool) {
	var ctrl, alt, shift, win bool
	key := ""
	for _, part := range strings.Split(s, "+") {
		p := strings.ToLower(strings.TrimSpace(part))
		switch p {
		case "":
			return "", false
		case "ctrl", "control":
			ctrl = true
		case "alt":
			alt = true
		case "shift":
			shift = true
		case "win", "super", "meta", "cmd":
			win = true
		default:
			if key != "" {
				return "", false
			}
			switch {
			case len(p) == 1 && p[0] >= 'a' && p[0] <= 'z':
				key = strings.ToUpper(p)
			case len(p) == 1 && p[0] >= '0' && p[0] <= '9':
				key = p
			case p[0] == 'f' && len(p) >= 2 && len(p) <= 3:
				n := 0
				for _, c := range p[1:] {
					if c < '0' || c > '9' {
						return "", false
					}
					n = n*10 + int(c-'0')
				}
				if n < 1 || n > 12 {
					return "", false
				}
				key = "F" + p[1:]
				if p[1] == '0' { // "f01" não é F1
					return "", false
				}
			default:
				return "", false
			}
		}
	}
	if key == "" || !(ctrl || alt || shift || win) {
		return "", false
	}
	var out []string
	if ctrl {
		out = append(out, "Ctrl")
	}
	if alt {
		out = append(out, "Alt")
	}
	if shift {
		out = append(out, "Shift")
	}
	if win {
		out = append(out, "Win")
	}
	return strings.Join(append(out, key), "+"), true
}
