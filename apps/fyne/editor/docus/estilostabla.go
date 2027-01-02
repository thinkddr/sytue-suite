// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image"
	"image/draw"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// La galería de estilos de tabla (`EstilosDeTabla.tsx`), en Docus y en el texto de una caja de Diapos.

// nombresDeTabla son las claves de las familias, los colores y las partes.
var nombresDeTabla = map[string]string{
	"lineas": "canvasTheme.light", "rejilla": "sheet.gridlines", "media": "watermark.size.medium", "oscura": "table.style.dark",
	"slate": "table.style.slate", "blue": "table.style.blue", "green": "table.style.green", "amber": "table.style.amber",
	"red": "pdf.color.red", "violet": "pdf.color.violet",
	tablas.Encabezado: "table.headerRow", tablas.Total: "data.table.totalsRow", tablas.Filas: "pivot.bandRows",
	tablas.Primera: "table.firstCol", tablas.Ultima: "table.lastCol", tablas.Columnas: "pivot.bandCols",
}

func cuerpoEstilosDeTabla(c *editor.Contexto, f *Folio, _ func()) fyne.CanvasObject {
	o, col := formulario()
	var pintar func()
	poner := func(orden string) { c.Mandar(editor.TablaEstilo, orden); pintar() }
	pintar = func() {
		puesto := f.tablaActual().Estilo()
		muestras := make([]*muestraDeEfecto, 0, len(tablas.Familias)*len(tablas.Colores))
		for _, familia := range tablas.Familias {
			for _, color := range tablas.Colores {
				e, _ := puesto.ConOrden(familia + "-" + color)
				x := nuevaMuestra("", rico.Estilo{}, func() { poner(e.ID()) })
				x.alto, x.dibujo = ui.SueloTactil(tema.Espacio(9)), dibujoDeTabla(e)
				x.Nombre = c.Traducir(nombresDeTabla[familia]) + ", " + c.Traducir(nombresDeTabla[color])
				x.Inerte, x.puesta = c.SoloLectura, puesto.ID() == e.ID()
				muestras = append(muestras, x)
			}
		}
		nada := filaDeAccion(c.Traducir("pivot.style.none"), func() { poner("none") })
		if !puesto.Hay() {
			nada.Disable()
		}
		filas := append(make([]fyne.CanvasObject, 0, 3+len(tablas.Partes)), rejilla(len(tablas.Colores), muestras...), nada, rayaDeCuerpo())
		for _, parte := range tablas.Partes {
			casilla := casillaDe(c.Traducir(nombresDeTabla[parte]), puesto.Con(parte), func(bool) { poner("parte:" + parte) })
			if c.SoloLectura || !puesto.Hay() {
				casilla.Disable()
			}
			filas = append(filas, casilla)
		}
		col.Objects = filas
		ui.Reajustar(col)
	}
	pintar()
	return o
}

// dibujoDeTabla es una tabla de 4 × 4 con ese estilo: una raya hace de texto en cada celda.
func dibujoDeTabla(e tablas.Estilo) fyne.CanvasObject {
	const lado = 4
	sitios := make([]tablas.Sitio, lado*lado)
	for k := range sitios {
		sitios[k] = tablas.Sitio{F: k / lado, C: k % lado, Filas: 1, Columnas: 1}
	}
	aspectos := e.Aspectos(sitios, lado, lado)
	return canvas.NewRaster(func(w, h int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		pinta := func(hex string, x0, y0, x1, y1 int) {
			if c, ok := rico.ColorEscrito("#" + strings.TrimPrefix(hex, "#")); ok {
				draw.Draw(img, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{}, draw.Src)
			}
		}
		fino := max(1, (w+16)/32) // 1 px de la web, en los puntos de esta pantalla
		for k, a := range aspectos {
			s := sitios[k]
			x0, y0, x1, y1 := s.C*w/lado, s.F*h/lado, (s.C+1)*w/lado, (s.F+1)*h/lado
			pinta(a.Fondo, x0, y0, x1, y1)
			// Cada raya la pinta la celda de su izquierda o la de encima.
			if s.F == 0 {
				pinta(a.Bordes[0].Color, x0, y0, x1, y0+fino)
			}
			pinta(a.Bordes[1].Color, x1-fino, y0, x1, y1)
			pinta(a.Bordes[2].Color, x0, y1-fino, x1, y1)
			if s.C == 0 {
				pinta(a.Bordes[3].Color, x0, y0, x0+fino, y1)
			}
			tinta, grueso := a.Tinta, fino
			if tinta == "" {
				tinta = hexDe(rico.Tinta)
			}
			if a.Negrita {
				grueso *= 2
			}
			cx, cy := (x0+x1)/2, (y0+y1)/2
			pinta(tinta, cx-2*fino, cy-grueso/2, cx+2*fino, cy-grueso/2+grueso)
		}
		return img
	})
}
