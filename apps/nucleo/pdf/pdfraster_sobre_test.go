package pdf

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"

	"golang.org/x/image/draw"
)

// TestSobreConMascaraComoDrawMask compara sobreConMascara con draw.DrawMask de
// un color uniforme, que es lo que sustituye: máscaras con tramos vacíos,
// llenos y de cualquier valor, cortados a cualquier altura de los ocho bytes;
// colores opacos, translúcidos y transparentes; y zonas que se salen del
// destino o de la máscara, con orígenes que no son cero.
func TestSobreConMascaraComoDrawMask(t *testing.T) {
	rng := rand.New(rand.NewPCG(1905, 4))
	byteAlAzar := func() byte { return byte(rng.IntN(256)) }
	for caso := 0; caso < 3000; caso++ {
		dw, dh := 1+rng.IntN(40), 1+rng.IntN(8)
		dmin := image.Pt(rng.IntN(5)-2, rng.IntN(5)-2)
		dst := image.NewRGBA(image.Rectangle{Min: dmin, Max: dmin.Add(image.Pt(dw, dh))})
		for i := range dst.Pix {
			dst.Pix[i] = byteAlAzar()
		}

		mw, mh := 1+rng.IntN(45), 1+rng.IntN(9)
		mmin := image.Pt(rng.IntN(7)-3, rng.IntN(7)-3)
		m := image.NewAlpha(image.Rectangle{Min: mmin, Max: mmin.Add(image.Pt(mw, mh))})
		for i := 0; i < len(m.Pix); {
			n := min(1+rng.IntN(12), len(m.Pix)-i)
			switch rng.IntN(4) {
			case 0: // vacío
			case 1:
				for k := i; k < i+n; k++ {
					m.Pix[k] = 0xff
				}
			case 2:
				for k := i; k < i+n; k++ {
					m.Pix[k] = byteAlAzar()
				}
			default:
				// Un tramo lleno con un solo byte distinto.
				for k := i; k < i+n; k++ {
					m.Pix[k] = 0xff
				}
				m.Pix[i+rng.IntN(n)] = byte(rng.IntN(255))
			}
			i += n
		}

		c := color.NRGBA{R: byteAlAzar(), G: byteAlAzar(), B: byteAlAzar(), A: 0xff}
		switch rng.IntN(4) {
		case 0:
			c.A = byteAlAzar()
		case 1:
			c.A = 0
		}

		r0 := image.Pt(rng.IntN(dw+6)-3+dmin.X, rng.IntN(dh+4)-2+dmin.Y)
		r := image.Rectangle{Min: r0, Max: r0.Add(image.Pt(rng.IntN(dw+6), rng.IntN(dh+4)))}
		mp := image.Pt(rng.IntN(mw+6)-3+mmin.X, rng.IntN(mh+4)-2+mmin.Y)

		want := image.NewRGBA(dst.Rect)
		copy(want.Pix, dst.Pix)
		draw.DrawMask(want, r, image.NewUniform(c), image.Point{}, m, mp, draw.Over)
		got := image.NewRGBA(dst.Rect)
		copy(got.Pix, dst.Pix)
		sobreConMascara(got, r, c, m, mp)
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("caso %d: color %v, zona %v, mp %v, destino %v, máscara %v: distinto de draw.DrawMask",
				caso, c, r, mp, dst.Rect, m.Rect)
		}
	}
}
