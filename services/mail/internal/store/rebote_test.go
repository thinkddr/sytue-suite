// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// Al cerrar una fila que rebota, de sus hermanas del mismo mensaje (D22):
//   - espera a las que se están entregando o se van a intentar antes de que acabe
//     la espera ('queued' sin retener, o 'deferred' con el reintento vencido o
//     dentro de la espera), que pueden rebotar en la misma tanda; no a las
//     aplazadas más allá, que pueden seguir días, ni a las retenidas, ni a las
//     cerradas;
//   - se lleva en su aviso a las que rebotaron por lo mismo y esperaban, también si
//     otro worker las acaba de reclamar para rebotarlas ('sending'), contando el
//     intento que las cierra;
//   - y una que espera no cuenta como en marcha, o dos que rebotan a la vez se
//     esperarían la una a la otra para siempre.
//
// VISTO EN ROJO (2026-12-14), de cuatro maneras, a mano: contando como en marcha a
// la hermana reclamada para rebotar, «una hermana que espera su aviso cuenta como
// en marcha: true»; sin `f.Attempts++`, «la hermana se cierra con 2 intentos;
// quiero 3»; contando todas las 'deferred' como en marcha, «una hermana aplazada
// más allá de la espera hace esperar al rebote»; y sin contar ninguna (el código
// de antes de la revisión), «una hermana aplazada cuyo reintento llega antes de
// que acabe la espera no hace esperar al rebote».
func TestClasificarParaRebotar(t *testing.T) {
	t.Parallel()
	ahora := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	hasta := ahora.Add(time.Minute)
	propia := domain.OutboundMessage{ID: uuid.New(), State: domain.OutSending}
	fila := func(estado domain.OutboundState, hold, pendiente string, reintento time.Time) domain.OutboundMessage {
		return domain.OutboundMessage{ID: uuid.New(), State: estado, Hold: hold, BouncePending: pendiente, Attempts: 2, NextRetryAt: reintento}
	}
	casos := []struct {
		nombre   string
		hermana  domain.OutboundMessage
		enMarcha bool
		juntar   bool
	}{
		{"entregándose", fila(domain.OutSending, "", "", ahora.Add(-time.Hour)), true, false},
		{"en cola para intentarse ya", fila(domain.OutQueued, "", "", ahora), true, false},
		{"programada", fila(domain.OutQueued, "scheduled", "", ahora.Add(-time.Second)), false, false},
		{"aplazada con el reintento vencido", fila(domain.OutDeferred, "", "", ahora.Add(-time.Second)), true, false},
		{"aplazada hasta dentro de la espera", fila(domain.OutDeferred, "", "", hasta), true, false},
		{"aplazada más allá de la espera", fila(domain.OutDeferred, "", "", hasta.Add(time.Second)), false, false},
		{"aplazada y retenida", fila(domain.OutDeferred, "undo", "", ahora.Add(-time.Second)), false, false},
		{"entregada", fila(domain.OutSent, "", "", ahora), false, false},
		{"ya rebotada", fila(domain.OutBounced, "", "", ahora), false, false},
		{"cancelada", fila(domain.OutCancelled, "", "", ahora), false, false},
		{"esperando por lo mismo", fila(domain.OutDeferred, "", "rechazo", ahora), false, true},
		{"reclamada para rebotar por lo mismo", fila(domain.OutSending, "", "rechazo", ahora), false, true},
		{"esperando por otra cosa", fila(domain.OutDeferred, "", "plazo", ahora), false, false},
		{"reclamada para rebotar por otra cosa", fila(domain.OutSending, "", "plazo", ahora), false, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			filas := []domain.OutboundMessage{c.hermana, propia}
			got, enMarcha, hermanas := clasificarParaRebotar(filas, propia.ID, "rechazo", hasta)
			if got == nil || got.ID != propia.ID {
				t.Fatalf("no encuentra la fila que rebota: %+v", got)
			}
			if enMarcha != c.enMarcha {
				switch {
				case c.hermana.BouncePending != "":
					t.Fatalf("una hermana que espera su aviso cuenta como en marcha: %v", enMarcha)
				case c.hermana.State == domain.OutDeferred && c.enMarcha:
					t.Fatal("una hermana aplazada cuyo reintento llega antes de que acabe la espera no hace esperar al rebote")
				case c.hermana.State == domain.OutDeferred:
					t.Fatal("una hermana aplazada más allá de la espera hace esperar al rebote")
				default:
					t.Fatalf("en marcha = %v; quiero %v", enMarcha, c.enMarcha)
				}
			}
			juntada := slices.ContainsFunc(hermanas, func(h domain.OutboundMessage) bool { return h.ID == c.hermana.ID })
			if juntada != c.juntar || len(hermanas) > 1 {
				t.Fatalf("se lleva a la hermana = %v (%d); quiero %v", juntada, len(hermanas), c.juntar)
			}
			if juntada && hermanas[0].Attempts != 3 {
				t.Fatalf("la hermana se cierra con %d intentos; quiero 3", hermanas[0].Attempts)
			}
		})
	}
	if got, _, _ := clasificarParaRebotar([]domain.OutboundMessage{fila(domain.OutSending, "", "", ahora)}, propia.ID, "rechazo", hasta); got != nil {
		t.Fatalf("encuentra una fila que no está: %+v", got)
	}
}
