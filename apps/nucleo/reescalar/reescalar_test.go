// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package reescalar

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math/rand/v2"
	"runtime"
	"testing"

	xdraw "golang.org/x/image/draw"
)

// Da los mismos bytes que x/image, de cada tipo de imagen y en cualquier proporción, y sin su búfer.
func TestIgualQueXImage(t *testing.T) {
	az := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // ruido repetible para una prueba, no un secreto
	ruido := func(p []byte) {
		for i := range p {
			p[i] = byte(az.Uint32())
		}
	}
	caja := image.Rect(3, 5, 3+97, 5+61)
	rgba, nrgba, gris, pal := image.NewRGBA(caja), image.NewNRGBA(caja), image.NewGray(caja), image.NewPaletted(caja, color.Palette{color.Black, color.White, color.NRGBA{R: 200, A: 90}})
	ruido(nrgba.Pix)
	ruido(gris.Pix)
	draw.Draw(rgba, caja, nrgba, caja.Min, draw.Src)
	for i := range pal.Pix {
		pal.Pix[i] = byte(az.IntN(3))
	}
	origenes := map[string]image.Image{"rgba": rgba, "nrgba": nrgba, "gris": gris, "paleta": pal}
	for _, s := range []image.YCbCrSubsampleRatio{image.YCbCrSubsampleRatio444, image.YCbCrSubsampleRatio422, image.YCbCrSubsampleRatio420, image.YCbCrSubsampleRatio440, image.YCbCrSubsampleRatio411} {
		m := image.NewYCbCr(caja, s)
		ruido(m.Y)
		ruido(m.Cb)
		ruido(m.Cr)
		origenes[s.String()] = m
	}
	for nombre, src := range origenes {
		for _, m := range []image.Point{{X: 97, Y: 61}, {X: 94, Y: 59}, {X: 13, Y: 9}, {X: 1, Y: 1}, {X: 210, Y: 7}, {X: 150, Y: 133}} {
			for _, de := range []image.Rectangle{caja, image.Rect(10, 7, 71, 60)} {
				r := image.Rectangle{Max: m}.Add(image.Pt(2, 4))
				a, b := image.NewRGBA(r), image.NewRGBA(r)
				xdraw.CatmullRom.Scale(a, r, src, de, xdraw.Src, nil)
				Escalar(b, src, de)
				if !bytes.Equal(a.Pix, b.Pix) {
					t.Errorf("%s de %v a %v no sale igual", nombre, de, m)
				}
				c, d := image.NewNRGBA(r), image.NewNRGBA(r)
				xdraw.CatmullRom.Scale(c, r, src, de, xdraw.Src, nil)
				Escalar(d, src, de)
				if !bytes.Equal(c.Pix, d.Pix) {
					t.Errorf("%s de %v a %v no sale igual con el alfa suelto", nombre, de, m)
				}
				xdraw.BiLinear.Scale(a, r, src, de, xdraw.Src, nil)
				Bilineal(b, src, de)
				if !bytes.Equal(a.Pix, b.Pix) {
					t.Errorf("%s de %v a %v no sale igual con el bilineal", nombre, de, m)
				}
			}
		}
	}

	pagina, dst := image.NewRGBA(image.Rect(0, 0, 1888, 2672)), image.NewRGBA(image.Rect(0, 0, 1824, 2583))
	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	Escalar(dst, pagina, pagina.Rect)
	runtime.ReadMemStats(&despues)
	if mb := (despues.TotalAlloc - antes.TotalAlloc) >> 20; mb > 2 {
		t.Errorf("reescalar una página reserva %d MB", mb)
	}
}

func BenchmarkPagina(b *testing.B)     { medir(b, image.Rect(0, 0, 1888, 2672), 1824, 2583) }
func BenchmarkMiniatura(b *testing.B)  { medir(b, image.Rect(0, 0, 1888, 2672), 124, 177) }
func BenchmarkFotoCorreo(b *testing.B) { medir(b, image.Rect(0, 0, 4000, 3000), 1600, 1200) }

func medir(b *testing.B, caja image.Rectangle, w, h int) {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for nombre, src := range map[string]image.Image{"rgba": image.NewRGBA(caja), "jpeg": image.NewYCbCr(caja, image.YCbCrSubsampleRatio420)} {
		b.Run(nombre+"/ximage", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				xdraw.CatmullRom.Scale(dst, dst.Rect, src, caja, xdraw.Src, nil)
			}
		})
		b.Run(nombre+"/nuestro", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Escalar(dst, src, caja)
			}
		})
	}
}
