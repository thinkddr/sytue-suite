// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// mirarRed es el `useConnectivity` de la web con lo que ya se pide: aquí no hay sistema que
// avise, así que lo dice la respuesta. Sin red, el buzón queda en solo lectura y el lateral
// sin lo que necesita al servidor; el sondeo sigue preguntando, y con la primera respuesta
// —también una de error: contestó— todo vuelve.
func (b *Buzon) mirarRed(err error) {
	var contesto *api.Error
	sin := err != nil && !errors.As(err, &contesto)
	if sin && estadoDe(err) != SinConexion || sin == b.sinRed {
		return
	}
	b.sinRed, b.P.Menu.SinConexion = sin, sin
	if sin && b.P.Ajustes != nil {
		b.P.Ajustes = nil
	}
	b.soloLectura(b.vistaSoloLectura)
	if b.compartido != nil {
		b.ponerFranja() // pedir acceso también necesita red
	}
	b.P.Refrescar()
	if !sin {
		b.repetirLoQueFallo()
	}
}

// repetirLoQueFallo vuelve a pedir sola lo que se quedó a medias (el efecto de
// `falloSinRed` en MailApp.tsx). Lo que sí se ve no se recarga: el delta lo pone al día.
func (b *Buzon) repetirLoQueFallo() {
	if b.P.Menu.EstadoCarpetas == Error {
		b.cargarCarpetas() // sin nada a la vista, abre la recordada y pide su lista
	}
	if e := b.P.Bandeja.Estado; (e == Error || e == SinConexion) && !b.sinVista() {
		if b.consulta != "" {
			b.buscarYa(b.consulta)
		} else {
			b.cargarLista()
		}
	}
	if b.P.Menu.EstadoEtiquetas == Error {
		b.cargarEtiquetas()
	}
	if b.P.Menu.EstadoCuota == Error {
		b.cargarCuota()
	}
	b.cargarProgramados()
}
