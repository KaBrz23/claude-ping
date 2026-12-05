package sys

import (
	"reflect"
	"strings"
	"testing"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestToastXML(t *testing.T) {
	x := ToastXML(Toast{
		Title: `Terminou <b> & "x"`, Body: "corpo", Snippet: "trecho", Attr: "proj · main",
		Icon: `C:\icons\app.png`, Urgent: true, Launch: "claude-ping://focus?sid=1&x=2",
		Buttons: []Button{{Label: "Abrir", URI: "claude-ping://focus?sid=1"}},
		Sound:   "Mail",
	}, false)
	for _, want := range []string{
		`scenario="reminder"`,
		`activationType="protocol" launch="claude-ping://focus?sid=1&amp;x=2"`,
		`<text>Terminou &lt;b&gt; &amp; &quot;x&quot;</text>`,
		`<text placement="attribution">proj · main</text>`,
		`src="file:///C:/icons/app.png"`,
		`<action content="Abrir" arguments="claude-ping://focus?sid=1" activationType="protocol"/>`,
		`<action content="OK" arguments="dismiss" activationType="system"/>`,
		`<audio src="ms-winsoundevent:Notification.Mail"/>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("ToastXML sem %q:\n%s", want, x)
		}
	}
	if !strings.Contains(ToastXML(Toast{Title: "a", Sound: "Mail"}, true), `<audio silent="true"/>`) {
		t.Error("som de arquivo deve silenciar o áudio do toast")
	}
	if !strings.Contains(ToastXML(Toast{Title: "a", Sound: "Mail", Silent: true}, false), `<audio silent="true"/>`) {
		t.Error("Silent deve silenciar")
	}
	if strings.Contains(ToastXML(Toast{Title: "a\x01b"}, false), "\x01") {
		t.Error("caractere de controle não pode ir para o XML")
	}
}

func TestIsFilePath(t *testing.T) {
	for s, want := range map[string]bool{"Mail": false, "": false, "/usr/x.wav": true, `C:\x.wav`: true, "dialog-error": false} {
		if IsFilePath(s) != want {
			t.Errorf("IsFilePath(%q) != %v", s, want)
		}
	}
}

func TestAppleScriptString(t *testing.T) {
	cases := map[string]string{
		`oi`:                               `"oi"`,
		`diz "oi"`:                         `"diz \"oi\""`,
		`a\b`:                              `"a\\b"`,
		"l1\nl2":                           `"l1" & linefeed & "l2"`,
		"x\x01y":                           `"xy"`,
		"tab\tx":                           `"tab\tx"`,
		`"; do shell script "rm -rf /"; "`: `"\"; do shell script \"rm -rf /\"; \""`,
	}
	for in, want := range cases {
		if got := appleScriptString(in); got != want {
			t.Errorf("appleScriptString(%q) = %s, quero %s", in, got, want)
		}
	}
}

func TestOsascriptNotification(t *testing.T) {
	got := osascriptNotification(`Claude "Code"`, Toast{Title: "Terminou", Body: "corpo", Attr: "p", Sound: "Glass"})
	want := `display notification "corpo" & linefeed & "p" with title "Claude \"Code\"" subtitle "Terminou" sound name "Glass"`
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	if s := osascriptNotification("A", Toast{Title: "T", Sound: "/x/y.wav"}); strings.Contains(s, "sound name") {
		t.Errorf("som de arquivo não vai no osascript: %s", s)
	}
	if s := osascriptNotification("A", Toast{Title: "T", Sound: "Glass", Silent: true}); strings.Contains(s, "sound name") {
		t.Errorf("Silent não pode ter som: %s", s)
	}
}

func TestNotifierArgs(t *testing.T) {
	tt := Toast{Tag: "perm", Group: "ping", Title: "Permissão", Body: "pede", Attr: "p", Icon: "/i.png",
		Launch: "claude-ping://focus?sid=1", Sound: "Hero"}
	got := notifierArgs("Claude Code", tt, "/opt/it's/claude-ping", "com.apple.Terminal", true)
	want := []string{"-title", "Claude Code", "-message", "pede\np", "-subtitle", "Permissão", "-group", "ping.perm",
		"-contentImage", "/i.png", "-execute", `'/opt/it'\''s/claude-ping' uri 'claude-ping://focus?sid=1'`, "-sound", "Hero"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	got = notifierArgs("X", Toast{Title: "So titulo", Sound: "/a.wav"}, "/x", "com.apple.Terminal", false)
	want = []string{"-title", "X", "-message", "So titulo", "-activate", "com.apple.Terminal"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestMacSoundInsideNotification(t *testing.T) {
	tt := Toast{Title: "T", Body: "b", Sound: "Glass"}
	if got := notifierArgs("A", tt, "", "com.apple.Terminal", false); !reflect.DeepEqual(got[len(got)-2:], []string{"-sound", "Glass"}) {
		t.Errorf("terminal-notifier sem -sound: %q", got)
	}
	if s := osascriptNotification("A", tt); !strings.HasSuffix(s, `sound name "Glass"`) {
		t.Errorf("osascript sem sound name: %s", s)
	}
	// arquivo próprio e Silent: nada no aviso (o arquivo toca por afplay, fora do Foco)
	for _, x := range []Toast{{Title: "T", Sound: "/a/b.aiff"}, {Title: "T", Sound: "Glass", Silent: true}} {
		if strings.Contains(strings.Join(notifierArgs("A", x, "", "b", false), " "), "-sound") || strings.Contains(osascriptNotification("A", x), "sound name") {
			t.Errorf("som não deveria ir no aviso: %+v", x)
		}
	}
}

func TestGroupIDAndList(t *testing.T) {
	if groupID("", "") != "" || groupID("g", "") != "" || groupID("", "t") != "t" || groupID("g", "t") != "g.t" {
		t.Error("groupID")
	}
	out := "GroupID\tTitle\tSubtitle\tMessage\tDelivered At\nping.a\tx\ty\tz\t2026\nother\tx\ty\tz\t2026\nping.b\tx\ty\tz\t2026\n"
	if got := parseNotifierList(out, "ping."); !reflect.DeepEqual(got, []string{"ping.a", "ping.b"}) {
		t.Errorf("parseNotifierList = %q", got)
	}
}

func TestParseHIDIdle(t *testing.T) {
	out := "    | |   \"HIDIdleTime\" = 4231085750\n    | |   \"Other\" = 1\n"
	if got := parseHIDIdle(out); got != 4 {
		t.Errorf("parseHIDIdle = %d", got)
	}
	if parseHIDIdle("nada") != 0 {
		t.Error("sem HIDIdleTime deve ser 0")
	}
}

func TestParseLsappinfoBundle(t *testing.T) {
	for in, want := range map[string]string{
		`"CFBundleIdentifier"="com.apple.Terminal"` + "\n": "com.apple.Terminal",
		`"bundleid"="com.microsoft.VSCode"`:                "com.microsoft.VSCode",
		`"CFBundleIdentifier"=[ NULL ]`:                    "",
		"":                                                 "",
	} {
		if got := parseLsappinfoBundle(in); got != want {
			t.Errorf("parseLsappinfoBundle(%q) = %q", in, got)
		}
	}
}

func TestBundleFromEnv(t *testing.T) {
	cases := []struct {
		env             map[string]string
		wantApp, wantID string
	}{
		{map[string]string{"TERM_PROGRAM": "vscode"}, "vscode", "com.microsoft.VSCode"},
		{map[string]string{"TERM_PROGRAM": "vscode", "CURSOR_TRACE_ID": "x"}, "cursor", "com.todesktop.230313mzl4w4u92"},
		{map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, "terminal", "com.apple.Terminal"},
		{map[string]string{"TERM_PROGRAM": "iTerm.app"}, "iterm", "com.googlecode.iterm2"},
		{map[string]string{"TERM_PROGRAM": "WezTerm"}, "wezterm", "com.github.wez.wezterm"},
		{map[string]string{"TERM_PROGRAM": "ghostty"}, "ghostty", "com.mitchellh.ghostty"},
		{map[string]string{"TERM_PROGRAM": "WarpTerminal"}, "warp", "dev.warp.Warp-Stable"},
		{map[string]string{"__CFBundleIdentifier": "com.googlecode.iterm2", "TERM_PROGRAM": "tmux"}, "iterm", "com.googlecode.iterm2"},
		{map[string]string{"__CFBundleIdentifier": "com.microsoft.VSCodeInsiders"}, "vscode", "com.microsoft.VSCodeInsiders"},
		{map[string]string{"__CFBundleIdentifier": "org.example.Term"}, "term", "org.example.Term"},
		{map[string]string{}, "", ""},
	}
	for _, c := range cases {
		a, b := bundleFromEnv(envMap(c.env))
		if a != c.wantApp || b != c.wantID {
			t.Errorf("%v -> (%q,%q), quero (%q,%q)", c.env, a, b, c.wantApp, c.wantID)
		}
	}
}

func TestProcParsing(t *testing.T) {
	ps := " 100     1 /sbin/launchd\n 200   100 /Applications/Visual Studio Code.app/Contents/MacOS/Electron\n 300   200 -zsh\n 400   300 claude\n"
	procs := parsePS(ps)
	if procs[200].Name != "/Applications/Visual Studio Code.app/Contents/MacOS/Electron" || procs[200].PPID != 100 {
		t.Fatalf("parsePS: %+v", procs[200])
	}
	chain := walkChain(procs, 400)
	if !reflect.DeepEqual(chain, []string{"claude", "zsh", "Electron", "launchd"}) {
		t.Errorf("chain = %q", chain)
	}
	if shellFromChain(chain) != "zsh" {
		t.Errorf("shell = %q", shellFromChain(chain))
	}
	comm, ppid, ok := parseProcStat("1234 (my (weird) name) S 987 1 1 0")
	if !ok || comm != "my (weird) name" || ppid != 987 {
		t.Errorf("parseProcStat = %q %d %v", comm, ppid, ok)
	}
	if _, _, ok := parseProcStat("lixo"); ok {
		t.Error("parseProcStat aceitou lixo")
	}
	// ciclo não pode travar
	cyc := map[int]procEntry{1: {PPID: 2, Name: "a"}, 2: {PPID: 3, Name: "b"}, 3: {PPID: 2, Name: "c"}}
	if got := walkChain(cyc, 3); len(got) != 2 {
		t.Errorf("ciclo: %q", got)
	}
}

func TestDetectApp(t *testing.T) {
	cases := []struct {
		env   map[string]string
		chain []string
		want  string
	}{
		{map[string]string{"TERM_PROGRAM": "vscode"}, []string{"claude", "bash", "node"}, "vscode"},
		{map[string]string{"TERM_PROGRAM": "vscode"}, []string{"claude", "bash", "cursor"}, "cursor"},
		{map[string]string{"TERM_PROGRAM": "vscode", "CURSOR_TRACE_ID": "1"}, nil, "cursor"},
		{map[string]string{}, []string{"claude", "bash", "gnome-terminal-", "systemd"}, "gnome-terminal"},
		{map[string]string{}, []string{"claude", "fish", "konsole"}, "konsole"},
		{map[string]string{"KITTY_WINDOW_ID": "3"}, []string{"claude"}, "kitty"},
		{map[string]string{"WT_SESSION": "abc"}, []string{"claude", "bash", "init"}, "wt"},
		{map[string]string{}, []string{"claude", "bash"}, ""},
	}
	for _, c := range cases {
		if got := detectApp(envMap(c.env), c.chain); got != c.want {
			t.Errorf("detectApp(%v, %q) = %q, quero %q", c.env, c.chain, got, c.want)
		}
	}
}

func TestParseWindowID(t *testing.T) {
	for in, want := range map[string]uint64{"": 0, "123": 123, "0x1f": 31, "0X1F": 31, " 77\n": 77, "abc": 0} {
		if got := parseWindowID(in); got != want {
			t.Errorf("parseWindowID(%q) = %d", in, got)
		}
	}
}

func TestOscBell(t *testing.T) {
	if got := oscBell("a\x1b]0;evil\x07b\nc"); got != "\x1b]9;a ]0;evil b c\x07" {
		t.Errorf("oscBell = %q", got)
	}
}

func TestHasDisplay(t *testing.T) {
	if hasDisplay(envMap(nil)) {
		t.Error("sem variáveis não há tela")
	}
	if !hasDisplay(envMap(map[string]string{"DISPLAY": ":0"})) || !hasDisplay(envMap(map[string]string{"WAYLAND_DISPLAY": "wayland-0"})) {
		t.Error("DISPLAY/WAYLAND_DISPLAY indicam tela")
	}
}

func TestBuildFdo(t *testing.T) {
	tt := Toast{Urgent: true, Launch: "claude-ping://focus?sid=1", Sound: "dialog-warning", Icon: "/i.png",
		Buttons: []Button{{Label: "Abrir", URI: "claude-ping://focus?sid=1"}, {Label: "Lembrar", URI: "claude-ping://snooze?sid=1&min=10"}}}
	s := buildFdo(tt, []string{"actions", "body-markup", "sound"}, true)
	if s.Urgency != 2 || s.Timeout != 0 || s.ImagePath != "/i.png" || s.SoundName != "dialog-warning" {
		t.Errorf("spec = %+v", s)
	}
	if !reflect.DeepEqual(s.Actions, []string{"default", "", "b0", "Abrir", "b1", "Lembrar"}) || s.URIs["b1"] != "claude-ping://snooze?sid=1&min=10" {
		t.Errorf("actions = %q %v", s.Actions, s.URIs)
	}
	s = buildFdo(Toast{Sound: "complete", Buttons: tt.Buttons}, nil, false)
	if s.Urgency != 1 || s.Timeout != -1 || s.SoundName != "" || len(s.Actions) != 0 || len(s.URIs) != 0 || s.ImagePath != "" {
		t.Errorf("sem capacidades: %+v", s)
	}
	if s := buildFdo(Toast{Sound: "/a.wav"}, []string{"sound"}, false); s.SoundName != "" {
		t.Error("som de arquivo não vai no hint")
	}
}

func TestFdoBody(t *testing.T) {
	tt := Toast{Body: "a <b> & c", Snippet: "s"}
	if got := fdoBody(tt, true); got != "a &lt;b&gt; &amp; c\ns" {
		t.Errorf("com markup: %q", got)
	}
	if got := fdoBody(tt, false); got != "a <b> & c\ns" {
		t.Errorf("sem markup: %q", got)
	}
}

func TestWaitArgsRoundTrip(t *testing.T) {
	uris := map[string]string{"default": "claude-ping://focus?sid=1&a=b=c", "b1": "claude-ping://snooze?sid=1"}
	a := waitArgs(42, uris)
	if a[0] != "linux-wait" || a[1] != "42" {
		t.Fatalf("args = %q", a)
	}
	id, got, ok := ParseWaitArgs(a[1:])
	if !ok || id != 42 || !reflect.DeepEqual(got, uris) {
		t.Errorf("round trip: %d %v %v", id, got, ok)
	}
	id, got, ok = ParseWaitArgs([]string{"7", "claude-ping://focus?sid=2"})
	if !ok || id != 7 || got["default"] != "claude-ping://focus?sid=2" || got["open"] != got["default"] {
		t.Errorf("uri única: %d %v %v", id, got, ok)
	}
	for _, bad := range [][]string{nil, {"x"}, {"0", "a=b"}, {"abc", "a=b"}} {
		if _, _, ok := ParseWaitArgs(bad); ok {
			t.Errorf("ParseWaitArgs(%q) deveria falhar", bad)
		}
	}
}

func TestSoundCommands(t *testing.T) {
	none := func(string) bool { return false }
	only := func(names ...string) func(string) bool {
		return func(n string) bool {
			for _, x := range names {
				if x == n {
					return true
				}
			}
			return false
		}
	}
	yes := func(string) bool { return true }
	if got := freedeskSoundCmd("complete", only("canberra-gtk-play"), none); !reflect.DeepEqual(got, []string{"canberra-gtk-play", "-i", "complete"}) {
		t.Errorf("canberra: %q", got)
	}
	if got := freedeskSoundCmd("complete", only("paplay"), yes); !reflect.DeepEqual(got, []string{"paplay", "/usr/share/sounds/freedesktop/stereo/complete.oga"}) {
		t.Errorf("paplay: %q", got)
	}
	if freedeskSoundCmd("complete", only("paplay"), none) != nil || freedeskSoundCmd("", yes, yes) != nil {
		t.Error("sem arquivo/nome não toca")
	}
	if got := fileSoundCmd("/a.wav", only("aplay")); !reflect.DeepEqual(got, []string{"aplay", "-q", "/a.wav"}) {
		t.Errorf("aplay: %q", got)
	}
	if got := fileSoundCmd("/a.wav", only("paplay", "aplay")); got[0] != "paplay" {
		t.Errorf("preferência: %q", got)
	}
	if fileSoundCmd("/a.wav", none) != nil {
		t.Error("sem player")
	}
}
