// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// «Ir a una fecha» en el historial de un canal, gemelo de lib/irAFecha.ts con los mismos
// casos (testdata/compartido.json). El servicio solo sabe servir «lo anterior a este
// instante», así que se busca el último mensaje de antes del día y desde él, el primero de
// ese día (o el que le siga). Todo se descifra aquí.

// ElegirDelDia es el índice del primero desde `inicio`; si no hay ninguno, el del último
// de antes; -1 sin mensajes.
func ElegirDelDia(ms []api.RoomsMessage, inicio time.Time) int {
	for i, m := range ms {
		if !m.CreatedAt.Before(inicio) {
			return i
		}
	}
	return len(ms) - 1
}

// paginasDeFecha son las que se retroceden como mucho buscando el principio del canal.
const paginasDeFecha = 20

// buscarFecha es el id del mensaje al que ir, o "" si el canal no tiene mensajes.
func buscarFecha(ctx context.Context, s Servicio, canal string, inicio time.Time) (string, error) {
	previos, err := s.Messages(ctx, canal, inicio, PorPagina)
	if err != nil {
		return "", err
	}
	if len(previos) > 0 {
		ancla := previos[len(previos)-1]
		cerca, _, err := s.Around(ctx, canal, ancla.ID, PorPagina)
		if err != nil {
			return "", err
		}
		if len(cerca) == 0 {
			cerca = previos
		}
		return cerca[ElegirDelDia(cerca, inicio)].ID, nil
	}
	// No hay nada antes de ese día: es el del principio del canal, o uno anterior.
	primero := ""
	hasta := inicio.AddDate(0, 0, 1)
	for range paginasDeFecha {
		pagina, err := s.Messages(ctx, canal, hasta, PorPagina)
		if err != nil {
			return "", err
		}
		if len(pagina) == 0 || pagina[0].ID == primero {
			break
		}
		primero, hasta = pagina[0].ID, pagina[0].CreatedAt
	}
	return primero, nil
}
