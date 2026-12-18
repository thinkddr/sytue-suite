// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// avisoApuntado es un aviso que el worker deja a quien escribió, con las
// direcciones de la fila de la que habla y cuántos cierres de hermanas se habían
// pedido ya a la cola cuando se escribió.
type avisoApuntado struct {
	destinatarios []string
	a             aviso
	cierresAntes  int
}

// workerQueApuntaAvisos es workerConCola apuntando también de qué direcciones habla
// cada aviso: en un rechazo parcial, solo de las rechazadas. Con `caido`, el aviso
// no se puede dejar (S3 o la Entrada caídos).
func workerQueApuntaAvisos(cola *colaQueRecuerda, emisor Sender, caido ...bool) (*QueueWorker, func() []avisoApuntado) {
	q, _ := workerConCola(cola, emisor, QueueConfig{BaseBackoff: time.Minute})
	var mu sync.Mutex
	var avisos []avisoApuntado
	q.avisar = func(_ context.Context, it domain.OutboundMessage, a aviso) error {
		cola.mu.Lock()
		cierres := len(cola.hermanasCerradas)
		cola.mu.Unlock()
		mu.Lock()
		defer mu.Unlock()
		avisos = append(avisos, avisoApuntado{destinatarios: slices.Clone(it.Recipients), a: a, cierresAntes: cierres})
		if len(caido) > 0 && caido[0] {
			return errors.New("almacén caído")
		}
		return nil
	}
	return q, func() []avisoApuntado {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(avisos)
	}
}

// filaDeTres es una fila de Ana a tres direcciones del mismo dominio: el destino
// acepta a Bea, aplaza a Carl (si `conAplazado`) y no conoce a Dave.
func filaDeTres(conAplazado bool) (domain.OutboundMessage, Sender) {
	fila := filaDeAna(time.Hour, 0)
	fila.Recipients = []string{"bea@example.test", "carl@example.test", "dave@example.test"}
	parcial := &EntregaParcial{Rechazados: []RechazoRCPT{{Destinatario: "dave@example.test", Err: rechazo550}}}
	if conAplazado {
		parcial.Aplazados = []RechazoRCPT{{Destinatario: "carl@example.test", Err: aplazamiento451}}
	}
	return fila, emisorQueContesta{err: parcial}
}

// Cuando el destino rechaza solo a parte de las direcciones de una fila, su aviso se
// junta con el de las hermanas del mismo mensaje, como el rechazo de la fila entera
// (D22): el cierre del rechazo (Store.RebotarParte) se lleva en el aviso a las
// hermanas que rebotaron por lo mismo y esperaban, y el aviso habla solo de las
// rechazadas. Las hermanas se cierran (CerrarHermanasAvisadas) después de escribir
// el aviso, no antes. La fila sigue su camino: entregada si no queda nadie, o
// aplazada con quien falta.
//
// VISTO EN ROJO (2026-12-14): sobre cerrarParcial de antes, que avisaba de las
// rechazadas sin pasar por la cola, «con aplazado false: el rechazo parcial no se
// cierra en la cola: 0 cierres»; y sin pasar al aviso las hermanas que devuelve
// RebotarParte, «el aviso nombra 0 filas hermanas; quiero 1 (1 avisos)». Con
// RebotarParte cerrando ya a las hermanas y el worker sin cerrarlas, «con aplazado
// false: las hermanas se cierran 0 veces, 0 antes de que su aviso esté escrito;
// quiero una, después»; y cerrándolas antes de avisar, «se cierran 1 veces, 1 antes
// de que su aviso esté escrito».
func TestElRechazoParcialSeJuntaConLasHermanas(t *testing.T) {
	for _, conAplazado := range []bool{false, true} {
		hermana := domain.OutboundMessage{
			ID: uuid.New(), Recipients: []string{"eva@otro.example.test"}, Attempts: 1,
			LastError: "SMTP error 550: no such user here",
		}
		cola := &colaQueRecuerda{parte: store.ReboteAgrupado{Resultado: store.ReboteAvisa, Hermanas: []domain.OutboundMessage{hermana}}}
		fila, emisor := filaDeTres(conAplazado)
		q, avisos := workerQueApuntaAvisos(cola, emisor)
		q.deliver(context.Background(), fila)

		if len(cola.partes) != 1 {
			t.Fatalf("con aplazado %v: el rechazo parcial no se cierra en la cola: %d cierres", conAplazado, len(cola.partes))
		}
		p := cola.partes[0]
		if p.id != fila.ID || !slices.Equal(p.rechazados, []string{"dave@example.test"}) || p.causa != "rechazo" ||
			p.motivo != motivoDe([]RechazoRCPT{{Destinatario: "dave@example.test", Err: rechazo550}}) {
			t.Fatalf("con aplazado %v: el rechazo parcial se cierra como %+v", conAplazado, p)
		}
		hechos := avisos()
		if len(hechos) != 1 || len(hechos[0].a.otras) != 1 || hechos[0].a.otras[0].ID != hermana.ID {
			n := -1
			if len(hechos) == 1 {
				n = len(hechos[0].a.otras)
			}
			t.Fatalf("con aplazado %v: el aviso nombra %d filas hermanas; quiero 1 (%d avisos)", conAplazado, n, len(hechos))
		}
		if !slices.Equal(hechos[0].destinatarios, []string{"dave@example.test"}) || hechos[0].a.causa != avisoRechazo ||
			len(hechos[0].a.respuestas) != 1 {
			t.Fatalf("con aplazado %v: el aviso habla de %v (%+v); quiero solo de dave, rechazo y su respuesta", conAplazado, hechos[0].destinatarios, hechos[0].a)
		}
		if len(cola.hermanasCerradas) != 1 || hechos[0].cierresAntes != 0 {
			t.Fatalf("con aplazado %v: las hermanas se cierran %d veces, %d antes de que su aviso esté escrito; quiero una, después",
				conAplazado, len(cola.hermanasCerradas), hechos[0].cierresAntes)
		}
		if c := cola.hermanasCerradas[0]; c.tenant != fila.Tenant || !slices.Equal(c.ids, []uuid.UUID{hermana.ID}) || c.causa != "rechazo" {
			t.Fatalf("con aplazado %v: se cierran como hermanas %+v; quiero la del aviso, de %s, por rechazo", conAplazado, c, fila.Tenant)
		}
		filaSigue(t, cola, fila.ID, conAplazado)
	}
}

// Si el aviso del rechazo parcial no se puede dejar, las hermanas que iba a nombrar
// no se cierran: siguen esperando en la cola con su aviso pendiente y avisan ellas,
// pasada la espera. Cerrarlas antes, en la misma transacción que apunta el rechazo,
// las dejaba cerradas sin que nadie las nombrara nunca si el aviso fallaba o la
// réplica moría entre medias (la revisión de la tanda 11). La fila sigue su camino.
//
// VISTO EN ROJO (2026-12-14): cerrando las hermanas aunque el aviso falle, «con
// aplazado false: con el aviso caído se cierran 1 veces las hermanas que nombraba».
func TestElRechazoParcialSinAvisoNoCierraLasHermanas(t *testing.T) {
	for _, conAplazado := range []bool{false, true} {
		hermana := domain.OutboundMessage{ID: uuid.New(), Recipients: []string{"eva@otro.example.test"}, Attempts: 1}
		cola := &colaQueRecuerda{parte: store.ReboteAgrupado{Resultado: store.ReboteAvisa, Hermanas: []domain.OutboundMessage{hermana}}}
		fila, emisor := filaDeTres(conAplazado)
		q, avisos := workerQueApuntaAvisos(cola, emisor, true)
		q.deliver(context.Background(), fila)
		if n := len(avisos()); n != 1 {
			t.Fatalf("con aplazado %v: el aviso del rechazo parcial se intenta %d veces; quiero 1", conAplazado, n)
		}
		if n := len(cola.hermanasCerradas); n != 0 {
			t.Fatalf("con aplazado %v: con el aviso caído se cierran %d veces las hermanas que nombraba", conAplazado, n)
		}
		filaSigue(t, cola, fila.ID, conAplazado)
	}
}

// Si una hermana del mismo mensaje se está entregando, el rechazo parcial no avisa
// todavía: su aviso queda pendiente en la cola (Store.RebotarParte) y sale con el de
// la hermana, o solo, pasada la espera. Y si apuntarlo falla, se avisa ya, solo,
// como antes: quien escribió tiene que enterarse. En los dos casos la fila sigue su
// camino.
//
// VISTO EN ROJO (2026-12-14): sobre cerrarParcial de antes, «con aplazado false: el
// rechazo parcial que espera avisa ya (1 avisos)»; y quitando a mano el aviso cuando
// RebotarParte falla, «con aplazado false: con la cola caída no se avisa del rechazo
// parcial (0 avisos)».
func TestElRechazoParcialEsperaALaHermanaQueSeEntrega(t *testing.T) {
	for _, conAplazado := range []bool{false, true} {
		cola := &colaQueRecuerda{parte: store.ReboteAgrupado{Resultado: store.ReboteEspera}}
		fila, emisor := filaDeTres(conAplazado)
		q, avisos := workerQueApuntaAvisos(cola, emisor)
		q.deliver(context.Background(), fila)
		if n := len(avisos()); n != 0 {
			t.Fatalf("con aplazado %v: el rechazo parcial que espera avisa ya (%d avisos)", conAplazado, n)
		}
		filaSigue(t, cola, fila.ID, conAplazado)

		cola = &colaQueRecuerda{fallarParte: true}
		fila, emisor = filaDeTres(conAplazado)
		q, avisos = workerQueApuntaAvisos(cola, emisor)
		q.deliver(context.Background(), fila)
		hechos := avisos()
		if len(hechos) != 1 {
			t.Fatalf("con aplazado %v: con la cola caída no se avisa del rechazo parcial (%d avisos)", conAplazado, len(hechos))
		}
		if !slices.Equal(hechos[0].destinatarios, []string{"dave@example.test"}) || len(hechos[0].a.otras) != 0 {
			t.Fatalf("con aplazado %v: con la cola caída el aviso habla de %v y %d hermanas; quiero solo de dave", conAplazado, hechos[0].destinatarios, len(hechos[0].a.otras))
		}
		filaSigue(t, cola, fila.ID, conAplazado)
	}
}

// filaSigue comprueba que la fila del rechazo parcial sigue su camino: entregada si
// no queda nadie por recibirlo, o aplazada si queda alguien.
func filaSigue(t *testing.T, cola *colaQueRecuerda, id uuid.UUID, conAplazado bool) {
	t.Helper()
	if conAplazado {
		if len(cola.diferidas) != 1 || cola.diferidas[0].id != id || len(cola.enviadas) != 0 {
			t.Fatalf("con alguien aplazado, la fila no queda aplazada: %d aplazadas, %d entregadas", len(cola.diferidas), len(cola.enviadas))
		}
		return
	}
	if len(cola.enviadas) != 1 || cola.enviadas[0] != id || len(cola.diferidas) != 0 {
		t.Fatalf("sin nadie aplazado, la fila no queda entregada: %d entregadas, %d aplazadas", len(cola.enviadas), len(cola.diferidas))
	}
}
