// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Las puertas al sistema, para que una prueba las sustituya.
var (
	enlacesDeCorreo      = escritorio.EnlacesDeCorreo
	pedirEnlacesDeCorreo = escritorio.PedirEnlacesDeCorreo
)

// casillaDeEnlaces es «Usar Sytue Mail para los enlaces de correo». Marcada no se toca: para
// dejar de usarla se elige otro programa, y eso se hace en el sistema.
func (p *PaginaAjustes) casillaDeEnlaces(rotulo string) *ui.Eleccion {
	c := ui.NuevaCasilla(rotulo, func(bool) {
		if p.AlPedirEnlaces != nil {
			p.AlPedirEnlaces()
		}
	})
	c.SinEtiqueta, c.Marcada = true, *p.EnlacesDeCorreo
	if c.Marcada {
		c.Disable()
	}
	return c
}

func (b *Buzon) pedirEnlaces() { b.leerEnlaces(true) }

// leerEnlaces mira quién abre los enlaces de correo; con `pidiendo`, los pide antes. La casilla
// enseña lo que contesta el sistema y no lo que se ha pulsado: en Windows la persona aún
// tiene que elegirlo en Configuración.
func (b *Buzon) leerEnlaces(pidiendo bool) {
	app := fyne.CurrentApp()
	id, nombre := app.UniqueID(), app.Metadata().Name
	pedir(b, func(context.Context) (bool, error) {
		var fallo error
		if pidiendo {
			fallo = pedirEnlacesDeCorreo(id, nombre)
		}
		son, err := enlacesDeCorreo(id)
		if fallo != nil {
			err = fallo
		}
		return son, err
	}, func(son bool, err error) {
		p := b.P.Ajustes
		if p == nil || err != nil && !pidiendo {
			return // sin saberlo no se ofrece
		}
		p.EnlacesDeCorreo = &son
		if err != nil {
			b.avisarConAccion(ui.AvisoPeligro, b.P.T.T("shell.os.mailLinks", nil), "", "common.retry", b.pedirEnlaces)
		}
		b.P.Refrescar()
	})
}
