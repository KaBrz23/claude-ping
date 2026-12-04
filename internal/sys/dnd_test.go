package sys

import "testing"

// O Não Perturbe do Windows vem do WNF (0 desligado, 1 só prioridade, 2 só alarmes); erro = desconhecido.
func TestDndLevelFromWnf(t *testing.T) {
	cases := []struct {
		status, size, val uint32
		want              int
	}{
		{0, 4, 0, DNDOff},
		{0, 4, 1, DNDPriority},
		{0, 4, 2, DNDAlarms},
		{0, 4, 7, DNDAlarms},
		{0, 0, 0, DNDOff},                   // nunca publicado: ninguém ligou
		{0xC0000023, 4, 1, DNDUnknown},      // STATUS_BUFFER_TOO_SMALL
		{0xC0000001, 0, 0, DNDUnknown},      // qualquer erro do NT
	}
	for _, c := range cases {
		if got := dndLevelFromWnf(c.status, c.size, c.val); got != c.want {
			t.Errorf("dndLevelFromWnf(%#x,%d,%d) = %d, esperado %d", c.status, c.size, c.val, got, c.want)
		}
	}
}

// QUNS_QUIET_TIME (6) é só a primeira hora depois de instalar o Windows: não pode contar como apresentação nem como Não Perturbe.
func TestPresentationFromUNS(t *testing.T) {
	want := map[uint32]bool{1: false, 2: true, 3: true, 4: true, 5: false, 6: false, 7: false}
	for s, w := range want {
		if got := presentationFromUNS(s); got != w {
			t.Errorf("presentationFromUNS(%d) = %v, esperado %v", s, got, w)
		}
	}
}
