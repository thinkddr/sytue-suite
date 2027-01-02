// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"
)

// El pie de la pantalla: la barra de inicio del iPhone o la de gestos de Android. El
// driver la deja fuera del contenido y ahí se veía el fondo de la ventana, una banda gris
// bajo una lista blanca. Los mandos se quedan donde están; lo que baja es la pintura, y
// cada pieza baja la SUYA: el color depende de qué pantalla esté abierta. Lo vigila la
// regla «banda» de ui/recorrido.

// pieDePrueba es el pie que simula un guardián: el driver de pruebas no tiene.
var pieDePrueba float32

// PieDePrueba simula un teléfono con `alto` de barra de inicio. Solo pruebas; devuelve con
// qué volver a como estaba.
func PieDePrueba(alto float32) (restaurar func()) {
	antes := pieDePrueba
	pieDePrueba = alto
	return func() { pieDePrueba = antes }
}

// areaDelLienzo es dónde empieza el contenido en la pantalla y cuánto mide ella entera.
func areaDelLienzo(c fyne.Canvas) (segura fyne.Position, total fyne.Size) {
	segura, _ = c.InteractiveArea()
	return segura, c.Size().AddWidthHeight(0, pieDePrueba)
}

// AreaUtil es el ancho en que caben los mandos y el alto de la ventana: con lo que se decide
// si algo va de teléfono y cuánto mide un diálogo. Con el ancho de la pantalla entera, un
// iPhone tumbado (874, de los que son útiles 750) mezclaba piezas de los dos lados del corte
// de 768. El alto se queda entero porque lo útil encoge con el teclado de iOS.
func AreaUtil(c fyne.Canvas) fyne.Size {
	_, util := c.InteractiveArea()
	return fyne.NewSize(util.Width, c.Size().Height)
}

// PieSeguro es lo que el sistema reserva bajo el contenido en un teléfono o una tableta.
// Sin lienzo todavía —una pieza que se coloca antes de su primer pintado— vale el de la
// ventana: en el teléfono no hay otra.
func PieSeguro(o fyne.CanvasObject) float32 {
	c := lienzoDelPie(o)
	if c == nil {
		return 0
	}
	return margenInferior(c) + pieDePrueba
}

func margenInferior(c fyne.Canvas) float32 {
	pos, util := c.InteractiveArea()
	return max(c.Size().Height-pos.Y-util.Height, 0)
}

func lienzoDelPie(o fyne.CanvasObject) fyne.Canvas {
	if !EsTactil() {
		return nil
	}
	if c := lienzoDe(o); c != nil {
		return c
	}
	if a := fyne.CurrentApp(); a != nil {
		if ws := a.Driver().AllWindows(); len(ws) > 0 {
			return ws[0].Canvas()
		}
	}
	return nil
}

// pieDelCajon es el pie en estrecho, donde el menú es un cajón que llega abajo. En ancho,
// el que va bajo el menú fijo lo pinta el montaje (colocarNavegacionSegura).
func pieDelCajon(o fyne.CanvasObject) float32 {
	if c := lienzoDelPie(o); c == nil || AreaUtil(c).Width >= Estrecho {
		return 0
	}
	return PieSeguro(o)
}

// FondoHastaElPie da a `fondo` la medida de su pieza y, si lo que hay en pantalla llega al
// borde de abajo, también el pie. `o` es la pieza.
func FondoHastaElPie(o, fondo fyne.CanvasObject, tam fyne.Size) {
	fondo.Resize(tam.AddWidthHeight(0, PieSeguro(o)))
}
