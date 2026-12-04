// Package tray guarda os ícones da bandeja (pato) e a parte pura de desenhá-los:
// escolher o tamanho certo dentro do .ico e pintar o número de espera por cima.
// Nada aqui depende do Windows, então dá para testar sem área de trabalho.
package tray

import (
	"bytes"
	"embed"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

//go:embed ico/*.ico
var files embed.FS

// Frames é o número de quadros da animação de espera (attn0..attn3).
const Frames = 4

// Idle devolve os bytes do .ico do pato parado.
func Idle() []byte { return read("ico/idle.ico") }

// Attn devolve os bytes do quadro i (0..3) da animação de espera.
func Attn(i int) []byte {
	names := [Frames]string{"ico/attn0.ico", "ico/attn1.ico", "ico/attn2.ico", "ico/attn3.ico"}
	return read(names[((i%Frames)+Frames)%Frames])
}

func read(name string) []byte {
	b, _ := files.ReadFile(name)
	return b
}

// Decode lê um .ico com entradas PNG e devolve a imagem em want x want:
// usa a menor entrada >= want (ou a maior que houver) e ajusta por vizinho mais próximo.
func Decode(ico []byte, want int) (*image.NRGBA, error) {
	if want <= 0 {
		want = 16
	}
	if len(ico) < 6 || binary.LittleEndian.Uint16(ico[2:]) != 1 {
		return nil, errors.New("ico inválido")
	}
	count := int(binary.LittleEndian.Uint16(ico[4:]))
	if count == 0 || len(ico) < 6+16*count {
		return nil, errors.New("ico sem entradas")
	}
	type ent struct{ size, off, n int }
	var best, biggest *ent
	for i := 0; i < count; i++ {
		e := ico[6+16*i:]
		sz := int(e[0])
		if sz == 0 {
			sz = 256
		}
		c := ent{sz, int(binary.LittleEndian.Uint32(e[12:])), int(binary.LittleEndian.Uint32(e[8:]))}
		if c.off < 0 || c.n <= 0 || c.off+c.n > len(ico) {
			continue
		}
		if biggest == nil || c.size > biggest.size {
			cc := c
			biggest = &cc
		}
		if c.size >= want && (best == nil || c.size < best.size) {
			cc := c
			best = &cc
		}
	}
	if best == nil {
		best = biggest
	}
	if best == nil {
		return nil, errors.New("ico sem entradas válidas")
	}
	src, err := png.Decode(bytes.NewReader(ico[best.off : best.off+best.n]))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, want, want))
	if b.Dx() == want && b.Dy() == want {
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
		return dst, nil
	}
	for y := 0; y < want; y++ {
		for x := 0; x < want; x++ {
			sx := b.Min.X + x*b.Dx()/want
			sy := b.Min.Y + y*b.Dy()/want
			dst.Set(x, y, color.NRGBAModel.Convert(src.At(sx, sy)))
		}
	}
	return dst, nil
}

// BadgeText é o texto do selo: vazio para 0, "9+" acima de 9.
func BadgeText(n int) string {
	switch {
	case n <= 0:
		return ""
	case n > 9:
		return "9+"
	}
	return string(rune('0' + n))
}

// fonte 3x5 (bit 2 = coluna da esquerda)
var glyphs = map[rune][5]uint8{
	'0': {7, 5, 5, 5, 7}, '1': {2, 6, 2, 2, 7}, '2': {7, 1, 7, 4, 7}, '3': {7, 1, 7, 1, 7},
	'4': {5, 5, 7, 1, 1}, '5': {7, 4, 7, 1, 7}, '6': {7, 4, 7, 5, 7}, '7': {7, 1, 1, 1, 1},
	'8': {7, 5, 7, 5, 7}, '9': {7, 5, 7, 1, 7}, '+': {0, 2, 7, 2, 0},
}

// BadgeSize devolve largura e altura (em pixels) do selo de text numa imagem de lado size.
func BadgeSize(text string, size int) (w, h int) {
	if text == "" {
		return 0, 0
	}
	s := scale(size)
	n := len([]rune(text))
	return (n*3+(n-1))*s + 2*s, 5*s + 2*s
}

func scale(size int) int {
	if s := size / 16; s > 1 {
		return s
	}
	return 1
}

// DrawBadge pinta o selo (retângulo vermelho com o texto branco) no canto inferior direito.
func DrawBadge(img *image.NRGBA, text string) {
	if text == "" {
		return
	}
	size := img.Bounds().Dx()
	s := scale(size)
	bw, bh := BadgeSize(text, size)
	x0, y0 := size-bw, size-bh
	red := color.NRGBA{200, 30, 30, 255}
	white := color.NRGBA{255, 255, 255, 255}
	for y := y0; y < y0+bh; y++ {
		for x := x0; x < x0+bw; x++ {
			img.SetNRGBA(x, y, red)
		}
	}
	cx := x0 + s
	cy := y0 + s
	for _, r := range text {
		g := glyphs[r]
		for row := 0; row < 5; row++ {
			for col := 0; col < 3; col++ {
				if g[row]&(1<<uint(2-col)) == 0 {
					continue
				}
				for dy := 0; dy < s; dy++ {
					for dx := 0; dx < s; dx++ {
						img.SetNRGBA(cx+col*s+dx, cy+row*s+dy, white)
					}
				}
			}
		}
		cx += 4 * s
	}
}
