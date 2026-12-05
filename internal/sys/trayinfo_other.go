//go:build !linux

package sys

import "runtime"

// TrayAvailable: só o Windows tem a bandeja (no Linux ver trayinfo_linux.go).
func TrayAvailable() bool { return runtime.GOOS == "windows" }
