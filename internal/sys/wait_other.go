//go:build !linux

package sys

// Só o Linux precisa de um processo vivo para receber o clique nas ações do aviso.
func waitActions(id uint32, uris map[string]string) {}
