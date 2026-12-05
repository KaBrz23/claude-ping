package sys

import "os/exec"

// TerminalNotifierInstalled diz se o terminal-notifier está no PATH (o doctor do macOS usa;
// só ele dá o clique que foca a janela). Nos outros sistemas não importa.
func TerminalNotifierInstalled() bool {
	_, err := exec.LookPath("terminal-notifier")
	return err == nil
}
