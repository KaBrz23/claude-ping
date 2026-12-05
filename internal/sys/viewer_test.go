package sys

import (
	"errors"
	"testing"
)

func TestViewerCommand(t *testing.T) {
	look := func(have ...string) func(string) (string, error) {
		return func(n string) (string, error) {
			for _, h := range have {
				if h == n {
					return n, nil
				}
			}
			return "", errors.New("no")
		}
	}
	envOf := func(kv ...string) func(string) string {
		m := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return func(k string) string { return m[k] }
	}
	cases := []struct {
		name string
		goos string
		env  func(string) string
		have []string
		want string
	}{
		{"windows", "windows", envOf(), nil, "shell"},
		{"windows ssh", "windows", envOf("SSH_CONNECTION", "x"), nil, ""},
		{"mac", "darwin", envOf(), nil, "open"},
		{"mac ssh tty", "darwin", envOf("SSH_TTY", "/dev/pts/1"), nil, ""},
		{"linux x11", "linux", envOf("DISPLAY", ":0"), []string{"xdg-open"}, "xdg-open"},
		{"linux wayland", "linux", envOf("WAYLAND_DISPLAY", "w0"), []string{"xdg-open"}, "xdg-open"},
		{"linux sem display", "linux", envOf(), []string{"xdg-open"}, ""},
		{"linux sem xdg-open", "linux", envOf("DISPLAY", ":0"), nil, ""},
		{"linux ssh", "linux", envOf("DISPLAY", ":0", "SSH_CONNECTION", "1"), []string{"xdg-open"}, ""},
		{"wsl wslview", "linux", envOf("WSL_DISTRO_NAME", "Ubuntu"), []string{"wslview", "xdg-open"}, "wslview"},
		{"wsl sem wslview", "linux", envOf("WSL_DISTRO_NAME", "Ubuntu", "DISPLAY", ":0"), []string{"xdg-open"}, ""},
		{"freebsd", "freebsd", envOf("DISPLAY", ":0"), []string{"xdg-open"}, ""},
	}
	for _, c := range cases {
		got, ok := ViewerCommand(c.goos, c.env, look(c.have...))
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%s: got %q,%v want %q", c.name, got, ok, c.want)
		}
	}
}
