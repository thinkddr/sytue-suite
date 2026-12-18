// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElHistorialSeQuedaEnElTope es `capAtBottom` de la web: con la vista abajo, lo que
// llega deja el historial en TopeHistorial (sale el más viejo y vuelve a haber
// anteriores); con la vista arriba, leyendo lo de antes, no se recorta.
// VISTO EN ROJO sin recortar (el historial crecía con cada mensaje) y recortando también
// con la vista arriba.
func TestElHistorialSeQuedaEnElTope(t *testing.T) {
	s := servicioConDos()
	todos := mensajesDeBanco(TopeHistorial + 3)
	s.mensajes["c1"] = todos[:TopeHistorial]
	sa, _, _ := salaEn(t, s, 1280)
	sa.Arrancar(context.Background())
	h := sa.P.Canal.Historial
	if len(h.Mensajes) != TopeHistorial || !h.Abajo() {
		t.Fatalf("abre con %d mensajes (abajo: %v)", len(h.Mensajes), h.Abajo())
	}
	h.HayAnteriores = false // el canal, agotado
	llega := func(m api.RoomsMessage) {
		t.Helper()
		pagina := s.mensajes["c1"]
		s.mensajes["c1"] = append(slices.Clone(pagina[len(pagina)-PorPagina+1:]), m)
		carga, _ := json.Marshal(api.RoomsMessage{ID: m.ID, ChannelID: "c1", AuthorSub: m.AuthorSub})
		sa.alLlegar(api.RoomsEvent{Type: "message", ChannelID: "c1", Subject: m.AuthorSub, Payload: carga})
	}
	llega(todos[TopeHistorial])
	llega(todos[TopeHistorial+1])
	if n := len(h.Mensajes); n != TopeHistorial || h.Mensajes[0].ID != todos[2].ID || h.Mensajes[n-1].ID != todos[TopeHistorial+1].ID {
		t.Fatalf("con la vista abajo quedan %d mensajes, de %s a %s", n, h.Mensajes[0].ID, h.Mensajes[n-1].ID)
	}
	if !h.HayAnteriores {
		t.Error("lo recortado sigue en el servidor y no hay anteriores que pedir")
	}
	scrollHistorial(t, h).ScrollToTop()
	llega(todos[TopeHistorial+2])
	if n := len(h.Mensajes); n != TopeHistorial+1 || h.Mensajes[0].ID != todos[2].ID {
		t.Fatalf("leyendo arriba se recorta: quedan %d, desde %s", n, h.Mensajes[0].ID)
	}
}
