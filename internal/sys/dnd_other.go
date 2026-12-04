//go:build !windows

package sys

// DNDLevel: só o Windows tem leitura em níveis; nos outros sistemas UserState já devolve o sim/não.
func DNDLevel() int { return DNDUnknown }
