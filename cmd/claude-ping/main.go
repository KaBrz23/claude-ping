// claude-ping: avisos nativos para o Claude Code. Um único executável:
//
//	claude-ping hook      lê o JSON do hook no stdin (chamado pelo Claude Code)
//	claude-ping <comando> o /ping (status, mute, rules, phone, doctor...)
//	claude-ping uri <uri> ações dos botões do aviso (claude-ping://...)
//	claude-ping host      bandeja + agendador (iniciado sob demanda)
package main

import (
	"io"
	"os"
	"time"

	"github.com/KaBrz23/claude-ping/internal/app"
	"github.com/KaBrz23/claude-ping/internal/core"
	"github.com/KaBrz23/claude-ping/internal/host"
	"github.com/KaBrz23/claude-ping/internal/sys"
)

var version = "dev"

func readStdin(timeout time.Duration) []byte {
	ch := make(chan []byte, 1)
	go func() {
		b, _ := io.ReadAll(os.Stdin)
		ch <- b
	}()
	select {
	case b := <-ch:
		return b
	case <-time.After(timeout):
		return nil
	}
}

func main() {
	app.Version = version
	args := os.Args[1:]
	if len(args) == 0 {
		os.Exit(runCLI(nil))
	}
	switch args[0] {
	case "hook":
		defer func() { _ = recover() }()
		if b := readStdin(3 * time.Second); len(b) > 0 {
			cfg := core.LoadConfig()
			sys.Register(app.IconPath(&cfg, "app"), cfg.AppName())
			app.RunHook(b)
		}
	case "uri":
		if len(args) > 1 {
			app.HandleURI(args[1])
		}
	case "host":
		cfg := core.LoadConfig()
		sys.Register(app.IconPath(&cfg, "app"), cfg.AppName())
		host.Run()
	case "linux-wait": // Linux: fica vivo para receber o clique nos botões do aviso
		sys.OnURI = app.HandleURI
		sys.RunWaiter(args[1:])
	case "version", "--version", "-v":
		os.Stdout.WriteString("claude-ping " + version + "\n")
	default:
		os.Exit(runCLI(args))
	}
}

func runCLI(args []string) int {
	c := app.NewCLI(os.Stdout)
	sys.Register(app.IconPath(&c.Cfg, "app"), c.Cfg.AppName())
	return c.Run(args)
}
