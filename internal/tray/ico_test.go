package tray

import "testing"

func TestBadgeText(t *testing.T) {
	for n, want := range map[int]string{-1: "", 0: "", 1: "1", 9: "9", 10: "9+", 99: "9+"} {
		if got := BadgeText(n); got != want {
			t.Errorf("BadgeText(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestDecodeAndBadge(t *testing.T) {
	for _, ico := range [][]byte{Idle(), Attn(0), Attn(1), Attn(2), Attn(3), Attn(7)} {
		for _, sz := range []int{16, 20, 24, 32, 40, 64} {
			img, err := Decode(ico, sz)
			if err != nil {
				t.Fatalf("size %d: %v", sz, err)
			}
			if img.Bounds().Dx() != sz || img.Bounds().Dy() != sz {
				t.Fatalf("size %d: got %v", sz, img.Bounds())
			}
			DrawBadge(img, "9+") // não pode sair do quadro (SetNRGBA ignora fora, mas o canto precisa ser vermelho)
			c := img.NRGBAAt(sz-1, sz-1)
			if c.R != 200 || c.A != 255 {
				t.Errorf("size %d: canto do selo = %v", sz, c)
			}
		}
	}
	if _, err := Decode([]byte("lixo"), 16); err == nil {
		t.Error("esperava erro")
	}
}
