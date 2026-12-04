//go:build !windows

package host

import "github.com/KaBrz23/claude-ping/internal/core"

func startTray(cfg *core.Config) Tray { return nil }
