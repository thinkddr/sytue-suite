// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math/rand/v2"
	"testing"
)

// recomponerConAlfa lee el JPEG fila a fila y da los mismos píxeles que
// leerlo con At, que es como estaba: en color (4:2:0, que es lo que escribe
// image/jpeg), en gris y en CMYK, que el lector de filas no sabe leer y sigue
// por At; de tamaños impares, con la máscara más pequeña, más grande, vacía o
// corta.
func TestRecomponerConAlfaComoAt(t *testing.T) {
	rnd := rand.New(rand.NewPCG(13931, 2))
	for caso := range 70 {
		w, h := 1+rnd.IntN(40), 1+rnd.IntN(30)
		var src image.Image
		var b bytes.Buffer
		switch {
		case caso >= 60:
			w, h = 8, 8
			b.Write(jpegCMYKPlano([4]byte{
				byte(rnd.IntN(256)), byte(rnd.IntN(256)),
				byte(rnd.IntN(256)), byte(rnd.IntN(256)),
			}))
			src = image.NewCMYK(image.Rect(0, 0, w, h))
		case caso%3 == 0:
			g := image.NewGray(image.Rect(0, 0, w, h))
			for i := range g.Pix {
				g.Pix[i] = byte(rnd.IntN(256))
			}
			src = g
		default:
			c := image.NewRGBA(image.Rect(0, 0, w, h))
			for i := range c.Pix {
				c.Pix[i] = byte(rnd.IntN(256))
				if i%4 == 3 {
					c.Pix[i] = 0xff
				}
			}
			src = c
		}
		if caso < 60 {
			if err := jpeg.Encode(&b, src, &jpeg.Options{Quality: 30 + rnd.IntN(70)}); err != nil {
				t.Fatal(err)
			}
		}
		alfa := &mascaraAlfa{ancho: 1 + rnd.IntN(2*w), alto: 1 + rnd.IntN(2*h)}
		if caso%7 == 0 {
			alfa.ancho = 0
		}
		alfa.datos = make([]byte, max(alfa.ancho, 0)*alfa.alto)
		for i := range alfa.datos {
			alfa.datos[i] = byte(rnd.IntN(256))
		}
		if caso%5 == 0 {
			// Una /SMask corta: lo que no trae es opaco.
			alfa.datos = alfa.datos[:rnd.IntN(len(alfa.datos)+1)]
		}

		l := &lienzo{soloRaster: true}
		if _, ok := l.recomponerConAlfa(b.Bytes(), alfa); !ok {
			t.Fatalf("caso %d: no recompone", caso)
		}
		got, ok := l.ultimaImagen.(*image.NRGBA)
		if !ok {
			t.Fatalf("caso %d: no deja una NRGBA sino %T", caso, l.ultimaImagen)
		}
		quiero := recomponerConAt(t, b.Bytes(), alfa)
		if !bytes.Equal(got.Pix, quiero.Pix) {
			t.Fatalf("caso %d (%d×%d, %T): no da los píxeles de At", caso, w, h, src)
		}
	}
}

// recomponerConAt es recomponerConAlfa como estaba: cada píxel por At.
func recomponerConAt(t *testing.T, datos []byte, alfa *mascaraAlfa) *image.NRGBA {
	t.Helper()
	src, err := decodificarJPEG(datos)
	if err != nil {
		t.Fatal(err)
	}
	src = paraXImageEntera(src) // la croma, ampliada como al pintar
	b := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, g, bl, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out.SetNRGBA(x, y, color.NRGBA{
				R: byte(r >> 8 & 0xFF), G: byte(g >> 8 & 0xFF), B: byte(bl >> 8 & 0xFF),
				A: alfa.valor(x, y, b.Dx(), b.Dy()),
			})
		}
	}
	return out
}
