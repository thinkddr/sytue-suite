// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package montaje

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// vestirDeTelefono es lo que ComprobarRotacion apunta en `recorrido.AlRetratar`: monta la
// app como `conjunto.SoloCon` en un iPhone o un Android —el cromo «papel», la barra de la
// suite sin relleno de ventana, el dedo y las piezas del móvil— y devuelve con qué
// dejarla como estaba.
func vestirDeTelefono(tr *i18n.Translator, producto iconos.Producto) func(fyne.Window) (restaurar func()) {
	return func(w fyne.Window) func() {
		contenido, relleno := w.Canvas().Content(), w.Padded()
		sinTactil, sinMovil := ui.TactilDePrueba(true), ui.MovilDePrueba(true)
		sinPie := ui.PieDePrueba(recorrido.PieDeTelefono)
		barra, soltar := ui.BarraSuiteDePrueba(tr, producto)
		tema.ElegirCromo(tema.CromoPapel)
		w.SetPadded(false)
		w.SetContent(barra.Montar(contenido))
		return func() {
			soltar()
			tema.ElegirCromo("")
			sinPie()
			sinMovil()
			sinTactil()
			w.SetContent(contenido)
			w.SetPadded(relleno)
		}
	}
}
