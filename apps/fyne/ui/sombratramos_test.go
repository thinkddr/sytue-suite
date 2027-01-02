// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/software"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLaSombraEnTramosEsLaEntera: los tres tramos (lo de arriba de la plantilla, su fila
// del medio repetida y lo de abajo) dan, fila a fila, la imagen de la sombra entera de un
// panel alto, con medidas diádicas y sin serlo (el folio de Docus a 96 ppp), con y sin
// recorte del interior; la plantilla es pequeña, y en la pantalla los tramos ocupan
// justo el sitio de la imagen entera.
// VISTO EN ROJO con la plantilla sin la parte fraccionaria del alto (el borde de abajo
// cae una fila más arriba) y con el tramo de abajo una fila más corto.
func TestLaSombraEnTramosEsLaEntera(t *testing.T) {
	if conRaza {
		t.Skip("desenfoque puro sin concurrencia; corre en la pasada sin -race de validar-fyne-ui")
	}
	t.Parallel()
	pagina := []tema.CapaSombra{
		{DesplY: 1, Desenfoque: 3, Color: color.NRGBA{R: 15, G: 23, B: 42, A: 25}},
		{DesplY: 4, Desenfoque: 12, Color: color.NRGBA{R: 15, G: 23, B: 42, A: 20}},
	}
	for _, capas := range [][]tema.CapaSombra{pagina, tema.Sombra(tema.SombraMD, tema.Oscuro)} {
		for _, radio := range []float32{0, 8} {
			for _, tam := range []fyne.Size{{Width: 600, Height: 3000}, {Width: 793.7, Height: 5123.3}, {Width: 901.75, Height: 2503.6}} {
				for _, sin := range []bool{false, true} {
					entera := pintarSombra(capas, radio, tam, sin)
					pl, medio, ok := plantillaTramos(capas, radio, tam, sin)
					if !ok {
						t.Fatalf("radio %g, %v: sin plantilla, el guardián no miraría los tramos", radio, tam)
					}
					if pl.Rect.Dy() > 400 || pl.Rect.Dx() != entera.Rect.Dx() {
						t.Fatalf("la plantilla mide %v y la entera %v", pl.Rect, entera.Rect)
					}
					abajo := pl.Rect.Dy() - medio - 1
					filas := entera.Rect.Dy()
					fila := func(img *image.NRGBA, y int) []byte { return img.Pix[y*img.Stride:][:4*img.Rect.Dx()] }
					for y := range filas {
						var de []byte
						switch {
						case y < medio:
							de = fila(pl, y)
						case y >= filas-abajo:
							de = fila(pl, y-(filas-pl.Rect.Dy()))
						default:
							de = fila(pl, medio)
						}
						if !bytes.Equal(de, fila(entera, y)) {
							t.Fatalf("radio %g, %v, sin interior %v: la fila %d de %d no es la de la entera", radio, tam, sin, y, filas)
						}
					}

					s := NuevaSombraCon(func(tema.Variante) []tema.CapaSombra { return capas }, radio).EnTramos()
					if sin {
						s.SinInterior()
					}
					s.Ajustar(fyne.NewPos(40, 30), tam, tema.Claro)
					m := margenSombra(capas)
					tr := s.tramos
					if tr.enteras || tr.caja.Position() != fyne.NewPos(40-m, 30-m) {
						t.Fatalf("los tramos están en %v (enteras %v)", tr.caja.Position(), tr.enteras)
					}
					alto := tam.Height + 2*m
					unaFila := alto / float32(filas)
					if !igualesF(tr.arriba.Size().Height, float32(medio)*unaFila) || !igualesF(tr.abajo.Size().Height, float32(abajo)*unaFila) ||
						!igualesF(tr.abajo.Position().Y+tr.abajo.Size().Height, alto) ||
						!igualesF(tr.medio.Position().Y, tr.arriba.Size().Height) || !igualesF(tr.medio.Position().Y+tr.medio.Size().Height, tr.abajo.Position().Y) {
						t.Fatalf("los tramos no cubren justo la imagen entera: %v %v, %v %v, %v %v",
							tr.arriba.Position(), tr.arriba.Size(), tr.medio.Position(), tr.medio.Size(), tr.abajo.Position(), tr.abajo.Size())
					}
				}
			}
		}
	}
}

func igualesF(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-3 }

// TestLosTramosSePintanEnteros: en la pantalla, la sombra en tramos es la entera, píxel a píxel, con lo
// de abajo incluido. VISTO EN ROJO con los tramos recortados con `SubImage`: los últimos 40 px no salían.
func TestLosTramosSePintanEnteros(t *testing.T) {
	capas := func(tema.Variante) []tema.CapaSombra {
		return []tema.CapaSombra{
			{Extension: 1, Color: color.NRGBA{R: 17, G: 35, B: 43, A: 36}},
			{DesplY: 2, Desenfoque: 8, Extension: -2, Color: color.NRGBA{R: 17, G: 35, B: 43, A: 41}},
		}
	}
	pinta := func(s *Sombra) *image.NRGBA {
		s.Ajustar(fyne.NewPos(20, 20), fyne.NewSize(60, 400), tema.Claro)
		c := software.NewCanvas()
		c.SetPadded(false)
		c.SetContent(container.NewWithoutLayout(s.Objeto()))
		c.Resize(fyne.NewSize(100, 450))
		out := image.NewNRGBA(image.Rect(0, 0, 100, 450))
		draw.Draw(out, out.Rect, c.Capture(), image.Point{}, draw.Src)
		return out
	}
	entera, tramos := pinta(NuevaSombraCon(capas, 0)), pinta(NuevaSombraCon(capas, 0).EnTramos())
	for y := range 450 {
		for x := range 100 {
			a, b := entera.NRGBAAt(x, y), tramos.NRGBAAt(x, y)
			if d := int(a.R) - int(b.R); d > 1 || d < -1 {
				t.Fatalf("en %d,%d la entera pinta %v y los tramos %v", x, y, a, b)
			}
		}
	}
	if entera.NRGBAAt(50, 419) == entera.NRGBAAt(50, 440) || entera.NRGBAAt(19, 200) == entera.NRGBAAt(2, 200) {
		t.Fatal("no hay filete ni halo que mirar")
	}
}
