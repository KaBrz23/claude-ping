//go:build darwin

package sys

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func waitPresentation(want bool, d time.Duration) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if p, _ := UserState(); p == want {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

// Roda só no CI de macOS real (PING_REAL_MACOS=1).
func TestRealMacOSPresentation(t *testing.T) {
	if os.Getenv("PING_REAL_MACOS") != "1" {
		t.Skip("PING_REAL_MACOS != 1")
	}
	if !waitPresentation(false, 3*time.Second) {
		t.Skip("já há uma assertion de tela no runner; teste não conclusivo")
	}
	c := exec.Command("caffeinate", "-d", "-t", "30")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Process.Kill() }()
	if !waitPresentation(true, 5*time.Second) {
		out, _ := exec.Command("pmset", "-g", "assertions").CombinedOutput()
		t.Fatalf("caffeinate -d não foi detectado como apresentação. pmset:\n%s", out)
	}
	_ = c.Process.Kill()
	_, _ = c.Process.Wait()
	if !waitPresentation(false, 5*time.Second) {
		t.Fatal("depois de matar o caffeinate ainda detecta apresentação")
	}
}

func TestRealMacOSOsascriptSound(t *testing.T) {
	if os.Getenv("PING_REAL_MACOS") != "1" {
		t.Skip("PING_REAL_MACOS != 1")
	}
	if out, err := exec.Command("osascript", "-e", `display notification "x" sound name "Glass"`).CombinedOutput(); err != nil {
		t.Fatalf("osascript falhou: %v\n%s", err, out)
	}
	// o mesmo script que o Ping monta
	s := osascriptNotification("Claude Code", Toast{Title: "t", Body: "x", Sound: "Glass"})
	if out, err := exec.Command("osascript", "-e", s).CombinedOutput(); err != nil {
		t.Fatalf("osascript do Ping falhou: %v\n%s", err, out)
	}
}
