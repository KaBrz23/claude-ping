//go:build windows

package host

import (
	"strings"
	"testing"
	"time"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
)

func TestParseHotkey(t *testing.T) {
	cases := []struct {
		in   string
		mods uint32
		vk   uint32
		ok   bool
	}{
		{"Ctrl+Alt+P", modControl | modAlt | modNoRepeat, 'P', true},
		{" ctrl + shift + 7 ", modControl | modShift | modNoRepeat, '7', true},
		{"Win+F12", modWin | modNoRepeat, 0x7B, true},
		{"alt+f1", modAlt | modNoRepeat, 0x70, true},
		{"P", 0, 0, false},
		{"Ctrl+Alt", 0, 0, false},
		{"Ctrl+A+B", 0, 0, false},
		{"Ctrl+F13", 0, 0, false},
		{"Ctrl+", 0, 0, false},
		{"", 0, 0, false},
		{"Ctrl+Enter", 0, 0, false},
	}
	for _, c := range cases {
		m, vk, ok := parseHotkey(c.in)
		if ok != c.ok || (ok && (m != c.mods || vk != c.vk)) {
			t.Errorf("%q: got %#x %#x %v, want %#x %#x %v", c.in, m, vk, ok, c.mods, c.vk, c.ok)
		}
	}
}

func TestWaitLabel(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	it := app.WaitItem{Session: core.Session{Project: "a&b"}, Pending: core.Pending{Type: "stop", Since: now.Unix() - 125}}
	got := waitLabel("en", it, now)
	if !strings.HasPrefix(got, "a&&b · ") || !strings.HasSuffix(got, "2min 05s") {
		t.Errorf("label = %q", got)
	}
	long := app.WaitItem{Session: core.Session{Project: strings.Repeat("x", 200)}, Pending: it.Pending}
	if n := len([]rune(waitLabel("en", long, now))); n > 80 {
		t.Errorf("label too long: %d", n)
	}
}

func TestTipText(t *testing.T) {
	if tipText("en", 0) != core.T("en", "tray.none") || tipText("en", 3) != core.T("en", "tray.tip", 3) {
		t.Error("tip text")
	}
}
