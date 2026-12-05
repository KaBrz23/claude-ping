//go:build linux

package sni

import "image"

// FromNRGBA converte uma imagem para o formato do StatusNotifierItem (ARGB32, bytes A,R,G,B).
func FromNRGBA(img *image.NRGBA) Pixmap {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := make([]byte, 0, w*h*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.NRGBAAt(x, y)
			pix = append(pix, c.A, c.R, c.G, c.B)
		}
	}
	return Pixmap{W: int32(w), H: int32(h), Pix: pix}
}
