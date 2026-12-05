package app

import (
	"bytes"
	"image/png"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

func TestPhoneQRImage(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	t.Setenv("CLAUDE_PING_LANG", "pt-br")
	t.Setenv("CLAUDE_PING_NOHOST", "1")
	t.Setenv("CLAUDE_PING_NOOPEN", "1")
	viewerOK = func() bool { return true }
	t.Cleanup(func() { viewerOK = sys.CanOpenViewer })
	l := newListener(t)
	var out bytes.Buffer
	run := func(args ...string) string {
		out.Reset()
		c := NewCLI(&out)
		c.CWD = t.TempDir()
		c.Run(args)
		return out.String()
	}
	run("phone", "server", l.srv.URL)
	s := run("phone")
	path := qrPath()
	if !strings.Contains(s, "Abra esta imagem: "+path) {
		t.Fatalf("mensagem: %s", s)
	}
	if strings.ContainsAny(s, "█▀▄") {
		t.Fatalf("QR em texto fora de TTY: %s", s)
	}
	if !strings.Contains(s, "Tópico secreto: "+core.LoadConfig().Phone.Topic) {
		t.Fatalf("tópico sumiu: %s", s)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("PNG inválido: %v", err)
	}
	if bd := img.Bounds(); bd.Dx() < 400 || bd.Dx() != bd.Dy() {
		t.Fatalf("tamanho %v", bd)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
			t.Fatalf("modo %v", st.Mode())
		}
	}
	if s := run("phone", "show", "--text"); !strings.ContainsAny(s, "█▀▄") {
		t.Fatalf("--text deveria imprimir o QR: %s", s)
	}
	viewerOK = func() bool { return false }
	if s := run("phone", "show"); !strings.Contains(s, "Sem janela gráfica aqui. Imagem do QR salva em: "+path) || strings.ContainsAny(s, "█▀▄") {
		t.Fatalf("sem GUI: %s", s)
	}
	viewerOK = func() bool { return true }
	run("phone", "show")
	if _, err := os.Stat(path); err != nil {
		t.Fatal("show deveria manter a imagem")
	}
	run("phone", "reset")
	if _, err := os.Stat(path); err != nil {
		t.Fatal("reset gera a imagem do canal novo")
	}
	run("phone", "off")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("phone off deveria apagar a imagem")
	}
}

func TestPhoneQRResetRemovesOld(t *testing.T) {
	t.Setenv("CLAUDE_PING_DIR", t.TempDir())
	if _, err := writeQR("ntfy://x/y"); err != nil {
		t.Fatal(err)
	}
	(&CLI{}).removeQR()
	if _, err := os.Stat(qrPath()); !os.IsNotExist(err) {
		t.Fatal("removeQR")
	}
	if isTTY(&bytes.Buffer{}) {
		t.Fatal("buffer não é TTY")
	}
}
