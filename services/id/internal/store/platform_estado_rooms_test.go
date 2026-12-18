// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Eliminar desde la plataforma una organización ya suspendida volvía a esperar a
// Rooms aunque sus miembros se revocaron al suspenderla, y con Rooms caído daba
// 503. Si Rooms confirmó esa revocación (organizations.matrix_revoked_at), la
// retirada va al outbox y la eliminación sigue. Si no se sabe —suspendida antes de
// que hubiera guardián, o con el guardián quitado—, espera como siempre, y también
// suspender y eliminar una activa.
//
// VISTO EN ROJO (2026-12-13): con la regla de antes (espera a Rooms en todo lo que
// no sea reactivar), «suspended → deleted (confirmada): esperar a Rooms = 1;
// quiero por el outbox = 2», y lo mismo en deleted → deleted (confirmada). Sin
// mirar la marca, «suspended → deleted (sin confirmar): por el outbox = 2; quiero
// esperar a Rooms = 1», y lo mismo en merged → deleted. Sin mirar el estado de
// antes, «active → deleted (confirmada): por el outbox = 2; quiero esperar a
// Rooms = 1».
func TestEliminarUnaOrganizacionYaRetiradaNoEsperaARooms(t *testing.T) {
	const (
		activa     = domain.StatusActive
		suspendida = domain.StatusSuspended
		borrada    = domain.StatusDeleted
		fusionada  = domain.Status("merged")
	)
	for _, caso := range []struct {
		antes, despues domain.Status
		confirmada     bool
		quiero         retiradaDeOrganizacion
	}{
		{suspendida, borrada, true, retiradaPorElOutbox},
		{borrada, borrada, true, retiradaPorElOutbox},
		// No se sabe si se confirmó: espera, como siempre.
		{suspendida, borrada, false, retiradaEsperandoARooms},
		{fusionada, borrada, false, retiradaEsperandoARooms},
		// Una marca que quedara en una activa no vale: eliminarla la retira ahora.
		{activa, borrada, true, retiradaEsperandoARooms},
		{activa, borrada, false, retiradaEsperandoARooms},
		// Suspender espera siempre, también una ya suspendida.
		{activa, suspendida, false, retiradaEsperandoARooms},
		{suspendida, suspendida, true, retiradaEsperandoARooms},
		{borrada, suspendida, true, retiradaEsperandoARooms},
		// Reactivar no retira nada.
		{suspendida, activa, true, sinRetirada},
		{borrada, activa, false, sinRetirada},
	} {
		got := comoRetirarDesdeLaPlataforma(caso.antes, caso.despues, caso.confirmada)
		if got != caso.quiero {
			confirmada := " (sin confirmar)"
			if caso.confirmada {
				confirmada = " (confirmada)"
			}
			t.Errorf("%s → %s%s: %s; quiero %s", caso.antes, caso.despues, confirmada, nombreDeRetirada(got), nombreDeRetirada(caso.quiero))
		}
	}
}

func nombreDeRetirada(r retiradaDeOrganizacion) string {
	switch r {
	case sinRetirada:
		return "sin retirada = 0"
	case retiradaEsperandoARooms:
		return "esperar a Rooms = 1"
	case retiradaPorElOutbox:
		return "por el outbox = 2"
	}
	return "¿?"
}
