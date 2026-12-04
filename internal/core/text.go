package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	reFence  = regexp.MustCompile("(?s)```.*?```")
	reCode   = regexp.MustCompile("`([^`]*)`")
	reLink   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	reMark   = regexp.MustCompile(`(?m)^\s*(#{1,6}|[-*+>]|\d+[.)])\s+`)
	reEmph   = regexp.MustCompile(`[*_~]{1,3}`)
	reSpaces = regexp.MustCompile(`\s+`)
)

// Snippet limpa markdown e devolve um trecho curto (começo da resposta).
func Snippet(s string, max int) string {
	if s == "" {
		return ""
	}
	s = reFence.ReplaceAllString(s, " ")
	s = reLink.ReplaceAllString(s, "$1")
	s = reCode.ReplaceAllString(s, "$1")
	s = reMark.ReplaceAllString(s, "")
	s = reEmph.ReplaceAllString(s, "")
	s = strings.TrimSpace(reSpaces.ReplaceAllString(s, " "))
	return Cut(s, max)
}

// Cut corta em palavra e põe reticências.
func Cut(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)[:max]
	out := string(r)
	if i := strings.LastIndexAny(out, " .,;:!?"); i > max/2 {
		out = out[:i]
	}
	return strings.TrimRight(out, " .,;:!?") + "…"
}

// FmtDur: 45s | 2min 10s | 1h 05min
func FmtDur(secs int) string {
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	if secs < 3600 {
		return fmt.Sprintf("%dmin %02ds", secs/60, secs%60)
	}
	return fmt.Sprintf("%dh %02dmin", secs/3600, (secs%3600)/60)
}

// GitBranch lê .git/HEAD sem executar git (sobe a partir do cwd; suporta worktrees).
func GitBranch(cwd string) string {
	d := filepath.Clean(cwd)
	for i := 0; i < 12 && d != ""; i++ {
		gp := filepath.Join(d, ".git")
		st, err := os.Stat(gp)
		if err == nil {
			gitdir := gp
			if !st.IsDir() { // worktree/submodule: arquivo "gitdir: <caminho>"
				b, err := os.ReadFile(gp)
				if err != nil {
					return ""
				}
				l := strings.TrimSpace(string(b))
				if !strings.HasPrefix(l, "gitdir:") {
					return ""
				}
				gitdir = strings.TrimSpace(strings.TrimPrefix(l, "gitdir:"))
				if !filepath.IsAbs(gitdir) {
					gitdir = filepath.Join(d, gitdir)
				}
			}
			b, err := os.ReadFile(filepath.Join(gitdir, "HEAD"))
			if err != nil {
				return ""
			}
			h := strings.TrimSpace(string(b))
			if strings.HasPrefix(h, "ref:") {
				ref := strings.TrimSpace(strings.TrimPrefix(h, "ref:"))
				return strings.TrimPrefix(ref, "refs/heads/")
			}
			if len(h) >= 7 {
				return h[:7]
			}
			return ""
		}
		p := filepath.Dir(d)
		if p == d {
			break
		}
		d = p
	}
	return ""
}

// TranscriptSize devolve o tamanho do arquivo (0 se não existe).
func TranscriptSize(path string) int64 {
	if path == "" {
		return 0
	}
	if st, err := os.Stat(path); err == nil {
		return st.Size()
	}
	return 0
}

// MaskSecret mostra só as pontas de um segredo.
func MaskSecret(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "••••"
	}
	return s[:3] + "••••••••••" + s[len(s)-3:]
}

// MaskURL esconde o caminho (que costuma ser o segredo) de uma URL de webhook.
func MaskURL(u string) string {
	i := strings.Index(u, "://")
	if i < 0 {
		return MaskSecret(u)
	}
	rest := u[i+3:]
	j := strings.Index(rest, "/")
	if j < 0 {
		return u
	}
	return u[:i+3] + rest[:j] + "/••••••••"
}
