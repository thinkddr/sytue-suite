// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// # La sombra en tramos
//
// La sombra es UNA imagen del tamaño del panel más su margen. Con un panel tan alto como
// un documento —el folio de Docus mide lo que mide el documento entero— esa imagen
// crece con él: MEDIDO el 2026-12-05 (BenchmarkDocusAbrir), abrir un documento de cien
// párrafos eran 480 ms y 343 MB, el 90 % en desenfocar su sombra, y uno de mil, 5,6 s y
// 3,3 GB. Además una textura así pasa del máximo de una GPU (16.384 px de alto).
//
// En tramos van tres imágenes: lo de arriba y lo de abajo de la sombra de un panel del
// MISMO ancho y poco alto (la plantilla, de la caché como todas), y entre las dos su fila
// del medio, estirada. Es lo mismo que la imagen entera porque el desenfoque de un borde
// recto es igual a lo largo de todo él: la fila del medio de la plantilla es la de
// cualquier altura (se comprueba que sea constante; si no, se pinta entera). Su alto
// conserva la parte fraccionaria del panel, para que el borde de abajo caiga en el mismo
// sitio del píxel.

// EnTramos pinta la sombra en tramos: para un panel que puede ser mucho más alto que la
// ventana. Lo que cuesta ya no depende del alto. Va antes del primer Ajustar.
func (s *Sombra) EnTramos() *Sombra {
	if s.tramos == nil {
		t := &tramosSombra{}
		for _, img := range []**canvas.Image{&t.arriba, &t.medio, &t.abajo} {
			*img = canvas.NewImageFromImage(image.NewNRGBA(image.Rect(0, 0, 1, 1)))
			(*img).FillMode = canvas.ImageFillStretch
		}
		t.caja = container.NewWithoutLayout(t.arriba, t.medio, t.abajo)
		s.tramos, s.hecha = t, false
	}
	return s
}

type tramosSombra struct {
	caja                 *fyne.Container
	arriba, medio, abajo *canvas.Image
	// filasArriba y filasAbajo son las filas de la plantilla de cada tramo, y filas las
	// de la imagen entera que sustituyen: con ellas se reparte el alto al colocarlas.
	// enteras: no hubo plantilla y la imagen entera va en el tramo de arriba.
	filasArriba, filasAbajo, filas int
	enteras                        bool
}

// plantillaTramos es la sombra de un panel de ese ancho y poco alto, y su fila del medio,
// si se puede estirar.
func plantillaTramos(capas []tema.CapaSombra, radio float32, tam fyne.Size, sinInterior bool) (*image.NRGBA, int, bool) {
	margen := margenSombra(capas)
	// Arriba y abajo, lo que el desenfoque y la esquina alcanzan, y algo de holgura.
	alcance := float32(math.Ceil(float64(margen+radio))) + 4
	frac := tam.Height - float32(math.Floor(float64(tam.Height)))
	alto := 2*alcance + frac
	if tam.Height <= 2*alto {
		return nil, 0, false // poco alto: la imagen entera ya es pequeña
	}
	pl := imagenSombra(capas, radio, fyne.NewSize(tam.Width, alto), sinInterior)
	medio := pl.Rect.Dy() / 2
	if medio < 1 || medio+1 >= pl.Rect.Dy() || !filaConstante(pl, medio) {
		return nil, 0, false
	}
	return pl, medio, true
}

func (t *tramosSombra) generar(capas []tema.CapaSombra, radio float32, tam fyne.Size, sinInterior bool) {
	margen := margenSombra(capas)
	t.filas = int(math.Ceil(float64(tam.Height + 2*margen)))
	pl, medio, ok := plantillaTramos(capas, radio, tam, sinInterior)
	t.enteras = !ok
	if t.enteras {
		t.arriba.Image = imagenSombra(capas, radio, tam, sinInterior)
		t.filasArriba, t.filasAbajo = t.filas, 0
		t.medio.Hide()
		t.abajo.Hide()
		t.arriba.Refresh()
		return
	}
	w, h := pl.Rect.Dx(), pl.Rect.Dy()
	t.filasArriba, t.filasAbajo = medio, h-medio-1
	t.arriba.Image = filasDe(pl, w, 0, medio)
	t.medio.Image = filasDe(pl, w, medio, medio+1)
	t.abajo.Image = filasDe(pl, w, medio+1, h)
	t.medio.Show()
	t.abajo.Show()
	for _, img := range []*canvas.Image{t.arriba, t.medio, t.abajo} {
		img.Refresh()
	}
}

// filasDe son esas filas de la imagen, sin copiarlas y contadas desde cero: con un `SubImage`, que
// conserva su sitio, Fyne pinta sin escalar desde el (0,0), donde ya no hay nada.
func filasDe(img *image.NRGBA, w, desde, hasta int) *image.NRGBA {
	return &image.NRGBA{Pix: img.Pix[desde*img.Stride : hasta*img.Stride], Stride: img.Stride, Rect: image.Rect(0, 0, w, hasta-desde)}
}

// colocar reparte los tres tramos en el sitio de la imagen entera, que mide `tam` y
// tiene `filas` filas: cada fila de la plantilla mide lo que una de la entera.
func (t *tramosSombra) colocar(pos fyne.Position, tam fyne.Size) {
	t.caja.Move(pos)
	t.caja.Resize(tam)
	if t.enteras {
		t.arriba.Move(fyne.NewPos(0, 0))
		t.arriba.Resize(tam)
		return
	}
	fila := tam.Height / float32(t.filas)
	arriba, abajo := float32(t.filasArriba)*fila, float32(t.filasAbajo)*fila
	t.arriba.Move(fyne.NewPos(0, 0))
	t.arriba.Resize(fyne.NewSize(tam.Width, arriba))
	t.medio.Move(fyne.NewPos(0, arriba))
	t.medio.Resize(fyne.NewSize(tam.Width, tam.Height-arriba-abajo))
	t.abajo.Move(fyne.NewPos(0, tam.Height-abajo))
	t.abajo.Resize(fyne.NewSize(tam.Width, abajo))
}
