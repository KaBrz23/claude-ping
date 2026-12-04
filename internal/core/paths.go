// Package core reúne a lógica pura do claude-ping (config, eventos, decisão,
// regras, estado, textos). Nada aqui toca janelas ou rede: tudo é testável.
package core

import (
	"os"
	"path/filepath"
)

// Dir é a pasta de dados do claude-ping (config, estado, log).
// CLAUDE_PING_DIR sobrescreve (testes); senão <CLAUDE_CONFIG_DIR|~/.claude>/claude-ping.
func Dir() string {
	if d := os.Getenv("CLAUDE_PING_DIR"); d != "" {
		return d
	}
	base := os.Getenv("CLAUDE_CONFIG_DIR")
	if base == "" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, ".claude")
	}
	return filepath.Join(base, "claude-ping")
}

func ConfigPath() string { return filepath.Join(Dir(), "config.json") }
func StateDir() string   { return filepath.Join(Dir(), "state") }
func LogPath() string    { return filepath.Join(Dir(), "log.jsonl") }

// ProjectConfigPath é a config opcional de um projeto (só filtros; nunca destinos).
func ProjectConfigPath(projectRoot string) string {
	return filepath.Join(projectRoot, ".claude", "claude-ping.json")
}
