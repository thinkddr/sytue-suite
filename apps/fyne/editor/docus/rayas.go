// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Las rayas de un subrayado y de un tachado (`office/efectos/rayas.go`): cómo se pintan y lo que las pone
// en el panel de los efectos.

// rayasDe pinta las de un texto que empieza en `pos`, en su línea base: las suyas y, en `pista`, las de la
// marca de elemento en la que esté, que son dobles si ha cambiado de sitio (`text-decoration-style: double`).
func rayasDe(objs []fyne.CanvasObject, e rico.Estilo, pista color.NRGBA, z float32, pos fyne.Position, ancho float32) []fyne.CanvasObject {
	grosor := max(e.Tamano/16, 1)
	debajo, enMedio := max(e.Tamano*0.1, 1), -e.Tamano*0.3
	raya := func(col color.NRGBA, y float32, clase string) {
		alto := grosor
		switch clase {
		case efectos.RayaDoble:
			doble := canvas.NewRectangle(col)
			doble.Resize(fyne.NewSize(ancho*z, grosor*z))
			doble.Move(pos.AddXY(0, (y+2*grosor)*z))
			objs = append(objs, doble)
		case efectos.RayaGruesa:
			alto *= 2
		case efectos.RayaOndulada:
			alto *= 3
		}
		var o fyne.CanvasObject = canvas.NewRectangle(col)
		if pinta := tramas[clase]; pinta != nil {
			o = canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
				c := col
				c.A = uint8(math.Round(float64(c.A) * pinta(float64(x)+0.5, float64(y)+0.5, float64(w), float64(h))))
				return c
			})
		}
		o.Resize(fyne.NewSize(ancho*z, alto*z))
		o.Move(pos.AddXY(0, y*z))
		objs = append(objs, o)
	}
	doble := func(si bool) string {
		if si {
			return efectos.RayaDoble
		}
		return ""
	}
	if e.Subrayado {
		col := e.Color
		if c, ok := rico.ColorEscrito("#" + e.Raya.Color); ok {
			col = c
		}
		raya(col, debajo, e.Raya.Clase)
	}
	if e.Tachado {
		raya(e.Color, enMedio, doble(e.TachadoDoble))
	}
	switch e.Pista.Clase {
	case model.MarcaInsercion:
		raya(pista, debajo, doble(e.Pista.Movido))
	case model.MarcaBorrado:
		raya(pista, enMedio, doble(e.Pista.Movido))
	case model.MarcaFormato: // solo la barra al margen
	}
	return objs
}

// tramas son las rayas que no son un rectángulo: cuánto cubren de un punto suyo, de 0 a 1.
var tramas = map[string]func(x, y, ancho, alto float64) float64{
	efectos.RayaPuntos:  func(x, _, _, alto float64) float64 { return siCabe(math.Mod(x, 2*alto) < alto) },
	efectos.RayaGuiones: func(x, _, _, alto float64) float64 { return siCabe(math.Mod(x, 6*alto) < 4*alto) },
	efectos.RayaOndulada: func(x, y, ancho, alto float64) float64 {
		ondas := max(1, math.Round(ancho/(2*alto))) // enteras: empalman con las del texto de al lado
		grueso := alto / 3
		seno, coseno := math.Sincos(2 * math.Pi * ondas * x / ancho)
		alza := (alto - grueso) / 2
		pendiente := alza * 2 * math.Pi * ondas / ancho * coseno
		lejos := math.Abs(y-alto/2-float64(alza*seno)) / math.Hypot(1, pendiente)
		return min(max(grueso/2-lejos+0.5, 0), 1)
	},
}

func siCabe(si bool) float64 {
	if si {
		return 1
	}
	return 0
}

// rayar es la orden `underlineStyle`: sobre lo elegido o, sin nada elegido, la palabra del cursor.
func (f *Folio) rayar(orden string) {
	if _, ok := (efectos.Raya{}).ConOrden(orden); !ok {
		return
	}
	f.enPalabra(func() {
		f.porTramos(func(e *rico.Edicion, d, h int) {
			e.Rayar(d, h, func(r efectos.Raya) efectos.Raya { r, _ = r.ConOrden(orden); return r })
		})
	})
}

// nombreDeRaya es la clave de cada una de [efectos.Rayas].
var nombreDeRaya = map[string]string{
	"single": "border.style.solid", efectos.RayaDoble: "border.style.double", efectos.RayaGruesa: "border.width.thick",
	efectos.RayaPuntos: "border.style.dotted", efectos.RayaGuiones: "border.style.dashed", efectos.RayaOndulada: "pdf.tool.squiggle",
}

// filasDeRayas son, en el panel de los efectos, la galería de rayas del subrayado, su color y el tachado
// doble.
func filasDeRayas(c *editor.Contexto, est rico.Estilo, paleta []string, poner func(editor.Comando, string)) []fyne.CanvasObject {
	muestras := make([]*muestraDeEfecto, 0, len(efectos.Rayas))
	for _, clase := range efectos.Rayas {
		x := nuevaMuestra("ab", rico.Estilo{Peso: 400, Tamano: 16, Color: rico.Tinta, Subrayado: true}, func() { poner(editor.EstiloSubrayado, clase) })
		x.estilo.Raya, _ = efectos.Raya{}.ConOrden(clase)
		x.alto = ui.SueloTactil(tema.Espacio(8))
		x.Nombre, x.Inerte = c.Traducir(nombreDeRaya[clase]), c.SoloLectura
		x.puesta = est.Subrayado && est.Raya.Clase == x.estilo.Raya.Clase
		muestras = append(muestras, x)
	}
	actual := "transparent"
	if est.Subrayado && est.Raya.Color != "" {
		actual = "#" + est.Raya.Color
	}
	linea := c.Traducir("pdf.objects.line")
	tinta := editor.NuevaMuestraCinta(c, iconos.EdColorTexto, linea, actual, paleta, func(v string) {
		poner(editor.EstiloSubrayado, "color:"+strings.TrimPrefix(v, "transparent"))
	})
	tinta.Inerte = c.SoloLectura
	doble := casillaDe(c.Traducir("format.doubleStrike"), est.Tachado && est.TachadoDoble, func(bool) { poner(editor.TachadoDoble, "") })
	if c.SoloLectura {
		doble.Disable()
	}
	return []fyne.CanvasObject{
		rayaDeCuerpo(), ui.NuevoRotulo(c.Traducir("format.underlineStyle"), tema.TextoXS, ui.Normal, "text-muted"),
		rejilla(len(muestras), muestras...), filaAjuste(linea, tinta), doble,
	}
}
