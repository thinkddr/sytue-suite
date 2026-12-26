// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/draw"
	"math/rand"
	"testing"
)

// Copiar lo que no cambia da lo mismo, byte a byte, que fundirlo: en cualquier modo y opacidad,
// con máscara o sin ella, y con capas opacas, vacías, a medias o con colores que no caben en su alfa.
func TestComponerCapaComoPixelAPixel(t *testing.T) {
	rnd := rand.New(rand.NewSource(7)) //nolint:gosec // Datos de prueba.
	r := &rasterizador{}
	relleno := func(m *image.RGBA) {
		for y := range m.Rect.Dy() {
			clase := rnd.Intn(5)
			for x := range m.Rect.Dx() {
				p := m.Pix[m.PixOffset(m.Rect.Min.X+x, m.Rect.Min.Y+y):]
				a := [...]int{255, 0, rnd.Intn(256), 255 * rnd.Intn(2), 128}[clase]
				if clase == 0 && y%4 == 3 && x == m.Rect.Dx()-1 {
					a = 254 // la fila es opaca salvo el último
				}
				p[3] = byte(a & 0xFF)
				for k := range 3 {
					p[k] = byte(rnd.Intn(a+1) & 0xFF)
					if rnd.Intn(200) == 0 {
						p[k] = 255
					}
				}
			}
		}
	}
	for n := range 400 {
		caja := image.Rect(3, 2, 3+1+rnd.Intn(40), 30)
		dst, capa := image.NewRGBA(caja), image.NewRGBA(caja)
		relleno(dst)
		relleno(capa)
		var mascara *image.Alpha
		if n%3 == 0 {
			mascara = image.NewAlpha(caja)
			for y := range caja.Dy() {
				clase := rnd.Intn(4)
				for x := range caja.Dx() {
					mascara.Pix[y*mascara.Stride+x] = [...]byte{0, 255, byte(rnd.Intn(256) & 0xFF), byte(255 * rnd.Intn(2) & 0xFF)}[clase]
				}
			}
			if n%9 == 0 { // una que no llega a toda la zona: fuera de ella no se ve nada
				x, y := caja.Min.X+rnd.Intn(caja.Dx()), rnd.Intn(30)
				mascara = mascara.SubImage(image.Rect(x, y, x+rnd.Intn(30), y+rnd.Intn(30))).(*image.Alpha)
			}
		}
		alfa := [...]float64{1, 1, 0.5, 0}[rnd.Intn(4)]
		como := r.fusionDe([...]string{"", "normal", "multiply", "luminosity"}[rnd.Intn(4)], ningunaLibre)
		zona := image.Rect(caja.Min.X+rnd.Intn(caja.Dx()), 4, caja.Max.X, 28)

		espera := image.NewRGBA(caja)
		copy(espera.Pix, dst.Pix)
		for y := zona.Min.Y; y < zona.Max.Y; y++ {
			for x := zona.Min.X; x < zona.Max.X; x++ {
				o := capa.PixOffset(x, y)
				if am := alfa * valorDeMascara(mascara, x, y); capa.Pix[o+3] > 0 && am > 0 {
					componerPixel(espera.Pix[o:o+4], capa.Pix[o:o+4], am, como)
				}
			}
		}
		componerCapa(dst, capa, como, alfa, mascara, zona)
		if !bytes.Equal(dst.Pix, espera.Pix) {
			t.Fatalf("%d: %q con %g no da lo mismo", n, como.modo, alfa)
		}
		for y := zona.Min.Y; y < zona.Max.Y; y++ {
			for x := zona.Min.X; x < zona.Max.X; x++ {
				if o := capa.PixOffset(x, y); capa.Pix[o+3] != 0 {
					t.Fatalf("%d: queda capa en %d,%d", n, x, y)
				}
			}
		}
	}
}

func TestMascaraPorAlfa(t *testing.T) {
	capa := image.NewRGBA(image.Rect(0, 0, 9, 7))
	for i := range capa.Pix {
		capa.Pix[i] = byte(i * 37 & 0xFF)
	}
	var alReves [256]byte
	for i := range alReves {
		alReves[i] = byte(255 - i)
	}
	zona := image.Rect(2, 1, 8, 5)
	for _, tabla := range []*[256]byte{nil, &alReves} {
		m := mascaraPorAlfa(capa, capa.Rect, zona, tabla)
		for y := range 7 {
			for x := range 9 {
				var a byte
				if (image.Point{X: x, Y: y}).In(zona) {
					a = capa.Pix[capa.PixOffset(x, y)+3]
				}
				if tabla != nil {
					a = 255 - a
				}
				if hay := m.AlphaAt(x, y).A; hay != a {
					t.Fatalf("%d,%d: %d y no %d", x, y, hay, a)
				}
			}
		}
	}
}

// Un rectángulo que tapa la caja no se suaviza; uno que no la tapa, sí.
func TestMascaraDeUnRectangulo(t *testing.T) {
	caja := image.Rect(10, 20, 23, 31)
	for _, c := range []struct {
		s     []punto
		cubre bool
	}{
		{[]punto{{10, 20}, {23, 20}, {23, 31}, {10, 31}, {10, 20}}, true},
		{[]punto{{0, 0}, {0, 90}, {90, 90}, {90, 0}}, true},
		{[]punto{{10.5, 20}, {23, 20}, {23, 31}, {10.5, 31}, {10.5, 20}}, false},
		{[]punto{{10, 20}, {22.5, 20}, {22.5, 31}, {10, 31}, {10, 20}}, false},
		{[]punto{{10, 20.25}, {23, 20.25}, {23, 31}, {10, 31}, {10, 20.25}}, false},
		{[]punto{{10, 20}, {23, 20}, {23, 30}, {10, 30}, {10, 20}}, false},
		{[]punto{{0, 20}, {9, 20}, {9, 31}, {0, 31}, {0, 20}}, false}, // a la izquierda, sin tocarla
		{[]punto{{30, 20}, {40, 20}, {40, 31}, {30, 31}, {30, 20}}, false},
		{[]punto{{10, 0}, {23, 0}, {23, 9}, {10, 9}, {10, 0}}, false},
		{[]punto{{10, 40}, {23, 40}, {23, 49}, {10, 49}, {10, 40}}, false},
		{[]punto{{16, 0}, {40, 25}, {16, 50}, {-10, 25}, {16, 0}}, false}, // un rombo
	} {
		subs := [][]punto{c.s}
		if cubreLaCaja(subs, caja) != c.cubre {
			t.Error(c.s, !c.cubre)
		}
		r, err := nuevoRasterizador(60, 60, 1)
		if err != nil {
			t.Fatal(err)
		}
		r.tmp = bytes.Repeat([]byte{77}, 500)
		m := r.mascara(subs, caja)
		// Como lo hace la biblioteca, y sin mirar lo que quedara de antes en el búfer.
		z := r.z
		z.Reset(caja.Dx(), caja.Dy())
		z.DrawOp = draw.Src
		for k, p := range c.s {
			if x, y := p.x-10, p.y-20; k == 0 {
				z.MoveTo(x, y)
			} else {
				z.LineTo(x, y)
			}
		}
		z.ClosePath()
		espera := image.NewAlpha(caja)
		z.Draw(espera, caja, image.Opaque, image.Point{})
		if !bytes.Equal(m.Pix, espera.Pix) {
			t.Error(c.s, "no da lo mismo")
		}
	}
}
