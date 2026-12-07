// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// EngancharAtras conecta el retorno común de Docus, Calcus y Diapos después de montar
// su raíz en la ventana: documento → portada, papelera → portada, portada → sistema.
// El cierre es el MISMO de la cinta: conserva el guardado de lo que quedara pendiente.
// El lienzo es el de la sección (ui.LienzoDeSeccion), no el real: dentro de un conjunto
// el «atrás» del editor no le llega a otra sección al frente.
func EngancharAtras(raiz fyne.CanvasObject, portada *Portada, abierto func() bool, volver func()) {
	c := ui.LienzoDeSeccion(raiz)
	if c == nil {
		return
	}
	ui.AlAtras(c, func() bool {
		if abierto() {
			volver()
			return true
		}
		if portada.Papelera() != nil {
			portada.CerrarPapelera()
			return true
		}
		return false
	})
}
