// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image/color"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// # Las formas, los gráficos, los diagramas y los conectores son el MISMO SVG
//
// La web pinta todo lo que no es texto ni imagen con un `<svg>` en línea cuyo viewBox es
// la caja en píxeles del escenario (`renderBox`, `SlideChartView`, `SmartArtView`,
// `ConnectorLayer`). Aquí se escribe ese mismo SVG, número a número, y lo rasteriza
// `iconos.DeSVG` a píxeles de dispositivo: no hay una segunda geometría que se separe
// de la de la web con el tiempo. El texto va aparte (`oksvg` no pinta `<text>`): lo
// coloca el lienzo con `canvas.Text` en la línea base que el SVG le habría dado.

var n2 = figuras.N2

// formaDe es la forma de una caja, para dibujarla.
func formaDe(c Caja) dibujo.Forma {
	return dibujo.Forma{Forma: c.Forma, Relleno: c.Relleno, Trazo: c.Trazo, Raya: c.Raya, Grosor: c.Grosor, PuntaInicio: cierto(c.PuntaInicio)}
}

// ---- el texto de una forma (slides/textoForma.ts) ----

// htmlFormaVacia es lo que hay en una forma vacía al empezar a escribir en ella.
const htmlFormaVacia = `<p style="text-align:center"><br></p>`

// rellenoForma es el de una forma que no dice el suyo (`SHAPE_FILL`).
const rellenoForma = "#475569"

func esLinea(c Caja) bool { return c.Tipo == "shape" && (c.Forma == "line" || c.Forma == "arrow") }

// seEscribe dice si en la caja se escribe: las de texto y cualquier forma que no sea una línea.
func seEscribe(c Caja) bool { return esTexto(c) || c.Tipo == "shape" && !esLinea(c) }

// tintaDe es la del texto de la caja que no dice la suya: la de la diapositiva o, en una forma
// sobre cuyo relleno no se lee, blanca o negra.
func tintaDe(c Caja, tinta color.NRGBA) color.NRGBA {
	if c.Tipo != "shape" {
		return tinta
	}
	relleno := c.Relleno
	if relleno == "" {
		relleno = rellenoForma
	}
	if t, ok := editor.Hex(model.TintaDeForma(relleno, hexDe(tinta))); ok {
		return t
	}
	return tinta
}

// textoDeForma es el texto de una forma, encima de ella: gira con ella y se transparenta, y ni se
// voltea ni da sombra. En el reflejo sale también, debajo del suyo.
func (l *Lienzo) textoDeForma(c Caja, pos fyne.Position, tam fyne.Size, k float32, v Visuales) []fyne.CanvasObject {
	if c.Tipo != "shape" || textoPlano(c.HTML) == "" {
		return nil
	}
	v.Tinta = tintaDe(c, v.Tinta)
	return dibujo.Aplicar(l.pintarTexto(c, pos, tam, k, v), pos, tam, dibujo.Aspecto{Giro: GiroDe(c), Reflejo: escena.SanearReflejo(c.Reflejo), Opacidad: OpacidadDe(c), K: k})
}

// punto es un punto del escenario, en px.
type punto struct{ x, y float64 }

var acotar = figuras.Acotar
