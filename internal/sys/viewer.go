package sys

import (
	"os"
	"os/exec"
	"runtime"
)

// ViewerCommand decide, sem efeitos, como abrir uma imagem no visualizador padrão.
// Devolve o comando ("shell" = ShellExecute no Windows) e false quando não há interface
// gráfica (SSH, Linux sem DISPLAY/WAYLAND_DISPLAY, sem xdg-open; no WSL só wslview).
func ViewerCommand(goos string, env func(string) string, lookPath func(string) (string, error)) (string, bool) {
	if env("SSH_CONNECTION") != "" || env("SSH_TTY") != "" {
		return "", false
	}
	has := func(n string) bool { _, err := lookPath(n); return err == nil }
	switch goos {
	case "windows":
		return "shell", true
	case "darwin":
		return "open", true
	case "linux":
		if env("WSL_DISTRO_NAME") != "" || env("WSL_INTEROP") != "" {
			if has("wslview") {
				return "wslview", true
			}
			return "", false
		}
		if env("DISPLAY") == "" && env("WAYLAND_DISPLAY") == "" {
			return "", false
		}
		if has("xdg-open") {
			return "xdg-open", true
		}
	}
	return "", false
}

// CanOpenViewer aplica ViewerCommand ao sistema atual.
func CanOpenViewer() bool {
	_, ok := ViewerCommand(runtime.GOOS, os.Getenv, exec.LookPath)
	return ok
}

// OpenViewer abre a imagem sem bloquear; false se não há visualizador ou falhou.
func OpenViewer(path string) bool {
	name, ok := ViewerCommand(runtime.GOOS, os.Getenv, exec.LookPath)
	if !ok || path == "" {
		return false
	}
	if name == "shell" {
		OpenURI(path)
		return true
	}
	c := exec.Command(name, path)
	if err := c.Start(); err != nil {
		return false
	}
	go func() { _ = c.Wait() }()
	return true
}
