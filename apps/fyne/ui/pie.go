// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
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

// PieSeguro es lo que el sistema reserva bajo el contenido en un teléfono o una tableta.
// Sin lienzo todavía —una pieza que se coloca antes de su primer pintado— vale el de la
// ventana: en el teléfono no hay otra.
func PieSeguro(o fyne.CanvasObject) float32 {
	c := lienzoDelPie(o)
	if c == nil {
		return 0
	}
	segura, total := areaDelLienzo(c)
	_, util := c.InteractiveArea()
	return max(total.Height-segura.Y-util.Height, 0)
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
	if c := lienzoDelPie(o); c == nil || c.Size().Width >= Estrecho {
		return 0
	}
	return PieSeguro(o)
}

// FondoHastaElPie da a `fondo` la medida de su pieza y, si lo que hay en pantalla llega al
// borde de abajo, también el pie. `o` es la pieza. En ancho, la hoja de Marco se separa de
// ese borde y no hay nada que prolongar.
func FondoHastaElPie(o, fondo fyne.CanvasObject, tam fyne.Size) {
	if c := lienzoDelPie(o); c != nil {
		b := barraSuiteDe(c)
		if c.Size().Width < Estrecho || !tema.EsMarco() || (b != nil && b.hojaASangre) {
			tam.Height += PieSeguro(o)
		}
	}
	fondo.Resize(tam)
}
