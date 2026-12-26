// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// compartirCon es la puerta al menú Compartir del sistema; una prueba la sustituye.
var compartirCon = ui.Compartir

// alCompartir es el mando «Compartir…» de la foto; nil, el sistema no tiene ese menú.
func (a *App) alCompartir(f api.Photo) func(fyne.CanvasObject) {
	if !ui.PuedeCompartir() {
		return nil
	}
	return func(de fyne.CanvasObject) { a.compartirFuera(f, de) }
}

// compartirFuera da la foto, en JPEG y con su edición —la de «Descargar» para compartir—, al
// menú Compartir del sistema. Va en una copia temporal que dura lo que la sesión: AirDrop la
// sigue leyendo cuando el menú ya se ha cerrado.
func (a *App) compartirFuera(f api.Photo, de fyne.CanvasObject) {
	fuente := a.fuenteDe(f)
	if !fuente.disponible() || !fuente.delServidor() {
		return
	}
	gen := a.gen
	a.avisarVisor(a.v.T.T("gallery.downloadingNative", i18n.Vars{"count": 1}))
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		var ruta string
		datos, err := fuente.exportar(c, f, "jpeg")
		if err == nil {
			var borrar func()
			if ruta, borrar, err = ficheros.Temporal(nombreDescarga(f.Name, "jpeg"), bytes.NewReader(datos)); err == nil {
				context.AfterFunc(vida, borrar)
			}
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if err != nil {
				a.avisarVisor(a.textoDeFallo(err))
				return
			}
			a.avisarVisor("")
			_ = compartirCon(nil, de, []string{ruta}, "") // sin nada que compartir no abre nada
		})
	})
}
