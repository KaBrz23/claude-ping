package sys

import (
	"reflect"
	"testing"
)

func TestInhibitTargets(t *testing.T) {
	if got := inhibitTargets([]string{"org.freedesktop.DBus", "org.foo"}); len(got) != 0 {
		t.Errorf("sem serviços conhecidos: %+v", got)
	}
	got := inhibitTargets([]string{"org.gnome.SessionManager", "org.freedesktop.PowerManagement", "org.freedesktop.PowerManagement.Inhibit"})
	if len(got) != 2 {
		t.Fatalf("alvos = %+v", got)
	}
	if got[0].Method != "org.gnome.SessionManager.IsInhibited" || !reflect.DeepEqual(got[0].Args, []any{uint32(8)}) {
		t.Errorf("gnome: %+v", got[0])
	}
	if got[1].Name != "org.freedesktop.PowerManagement" || got[1].Method != "org.freedesktop.PowerManagement.Inhibit.HasInhibit" || got[1].Args != nil {
		t.Errorf("pm: %+v", got[1])
	}
	only := inhibitTargets([]string{"org.freedesktop.PowerManagement.Inhibit"})
	if len(only) != 1 || only[0].Name != "org.freedesktop.PowerManagement.Inhibit" {
		t.Errorf("nome alternativo: %+v", only)
	}
}

func TestBoolReply(t *testing.T) {
	if !boolReply([]any{true}) || boolReply([]any{false}) || boolReply(nil) || boolReply([]any{"x"}) || boolReply([]any{true, true}) {
		t.Error("boolReply")
	}
}

func TestParseActiveWindow(t *testing.T) {
	cases := map[string]uint64{
		"_NET_ACTIVE_WINDOW(WINDOW): window id # 0x3e00007\n": 0x3e00007,
		"_NET_ACTIVE_WINDOW(WINDOW): window id # 0x0\n":       0,
		"_NET_ACTIVE_WINDOW:  not found.\n":                   0,
		"":                                                    0,
		"lixo # ":                                             0,
	}
	for in, want := range cases {
		if got := parseActiveWindow(in); got != want {
			t.Errorf("%q = %#x, quero %#x", in, got, want)
		}
	}
}

func TestParseXpropWindow(t *testing.T) {
	out := "_NET_WM_STATE(ATOM) = _NET_WM_STATE_MAXIMIZED_VERT, _NET_WM_STATE_FULLSCREEN\nWM_CLASS(STRING) = \"xeyes\", \"XEyes\"\n"
	fs, class := parseXpropWindow(out)
	if !fs || !reflect.DeepEqual(class, []string{"xeyes", "xeyes"}) {
		t.Errorf("fs=%v class=%v", fs, class)
	}
	fs, class = parseXpropWindow("_NET_WM_STATE(ATOM) = _NET_WM_STATE_ABOVE\nWM_CLASS(STRING) = \"a\", \"B\"\n")
	if fs || len(class) != 2 {
		t.Errorf("sem tela cheia: fs=%v class=%v", fs, class)
	}
	fs, _ = parseXpropWindow("_NET_WM_STATE:  not found.\nWM_CLASS:  not found.\n")
	if fs {
		t.Error("propriedade ausente não é tela cheia")
	}
	// o nome parecido não conta
	if fs, _ = parseXpropWindow("_NET_WM_STATE(ATOM) = _NET_WM_STATE_FULLSCREEN_EXTRA\n"); fs {
		t.Error("token parecido")
	}
}

func TestFullscreenIsPresentation(t *testing.T) {
	cases := []struct {
		name   string
		active uint64
		wid    uint64
		fs     bool
		class  []string
		want   bool
	}{
		{"vídeo em tela cheia", 5, 9, true, []string{"mpv"}, true},
		{"sem tela cheia", 5, 9, false, []string{"mpv"}, false},
		{"janela do próprio terminal", 9, 9, true, []string{"foo"}, false},
		{"terminal por classe", 5, 0, true, []string{"xterm", "xterm"}, false},
		{"sem janela ativa", 0, 0, true, nil, false},
		{"classe desconhecida sem WINDOWID", 5, 0, true, nil, true},
	}
	for _, c := range cases {
		if got := fullscreenIsPresentation(c.active, c.wid, c.fs, c.class); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
