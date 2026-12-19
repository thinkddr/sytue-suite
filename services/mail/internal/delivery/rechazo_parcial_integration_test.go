// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package delivery

import (
	"bytes"
	"context"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/smtptest"
)

// Un mensaje a dos dominios en que el primero acepta a Bea y rechaza (550) a Dave,
// y el segundo rechaza a Eva, da UN aviso de no entrega que nombra a Dave y a Eva
// (D22), no uno por fila. La fila de Bea y Dave se intenta mientras la de Eva se
// está entregando en otra réplica: se cierra como entregada, Bea no lo vuelve a
// recibir, y el aviso de Dave espera en la cola. Cuando la de Eva rebota, se lo
// lleva, y no queda nada que reclamar ni que volver a entregar.
func TestElRechazoParcialSeAvisaConLaHermanaQueRebota(t *testing.T) {
	c := nuevaColaDePrueba(t)
	sender, server := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(address string) string {
		switch address {
		case "dave@example.test", "eva@otro.example.test":
			return "550 5.1.1 No such user"
		}
		return ""
	}})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute})

	acta := c.encolar("Acta", time.Minute, false, "bea@example.test", "dave@example.test")
	var mensaje uuid.UUID
	var hermana uuid.UUID
	if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
		return tx.QueryRow(c.acme, `
			INSERT INTO outbound (tenant, account_id, message_id, mail_from, recipients, blob_key, subject, auto_submitted, state, created_at)
			SELECT tenant, account_id, message_id, mail_from, ARRAY['eva@otro.example.test'], blob_key, subject, auto_submitted, 'sending', created_at
			FROM outbound WHERE tenant = 'acme' AND id = $1
			RETURNING id, message_id`, acta).Scan(&hermana, &mensaje)
	}); err != nil {
		t.Fatal(err)
	}
	// filasDelMensaje: id → (estado, destinatarios, aviso pendiente).
	type fila struct {
		estado, pendiente string
		destinos          []string
	}
	filasDelMensaje := func() map[uuid.UUID]fila {
		t.Helper()
		out := map[uuid.UUID]fila{}
		if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
			rows, err := tx.Query(c.acme, `SELECT id, state, bounce_pending, recipients FROM outbound WHERE tenant = 'acme' AND message_id = $1`, mensaje)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id uuid.UUID
				var f fila
				if err := rows.Scan(&id, &f.estado, &f.pendiente, &f.destinos); err != nil {
					return err
				}
				out[id] = f
			}
			return rows.Err()
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}

	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("primer intento: drainBatch = %d, %v", n, err)
	}
	if got := server.AcceptedRecipients(); len(got) != 1 || !slices.Equal(got[0], []string{"bea@example.test"}) {
		t.Fatalf("primer intento: a quién ha llegado el mensaje: %v", got)
	}
	if n := len(c.avisos()); n != 0 {
		t.Fatalf("con la hermana entregándose, el rechazo parcial avisa ya: %d avisos", n)
	}
	filas := filasDelMensaje()
	if f := filas[acta]; f.estado != "sent" {
		t.Fatalf("la fila de Bea y Dave queda %+v; quiero sent", f)
	}
	var espera uuid.UUID
	for id, f := range filas {
		if id != acta && id != hermana {
			if espera != uuid.Nil || f.estado != "deferred" || f.pendiente != "rechazo" || !slices.Equal(f.destinos, []string{"dave@example.test"}) {
				t.Fatalf("el aviso de Dave no espera en una fila solo para él: %+v", filas)
			}
			espera = id
		}
	}
	if espera == uuid.Nil {
		t.Fatalf("el aviso de Dave no se ha apuntado en la cola: %+v", filas)
	}

	// La réplica que entregaba la de Eva murió y vuelve a la cola: rebota y se lleva
	// el aviso de Dave. La que espera no sale antes (su reintento lleva el margen).
	c.sql(`UPDATE outbound SET state = 'queued', next_retry_at = now() WHERE tenant = 'acme' AND id = $1`, hermana)
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("segundo intento: drainBatch = %d, %v", n, err)
	}
	for _, id := range []uuid.UUID{hermana, espera} {
		if f := filasDelMensaje()[id]; f.estado != "bounced" || f.pendiente != "" {
			t.Fatalf("la fila %s queda %+v; quiero bounced, sin aviso pendiente", id, f)
		}
	}
	avisos := c.avisos()
	if len(avisos) != 1 {
		t.Fatalf("avisos de no entrega en la Entrada de Ana: %d; quiero 1 por mensaje", len(avisos))
	}
	for _, quiero := range []string{
		"Final-Recipient: rfc822; dave@example.test",
		"Final-Recipient: rfc822; eva@otro.example.test",
	} {
		if !bytes.Contains(avisos[0], []byte(quiero)) {
			t.Fatalf("el aviso de no entrega no dice %q:\n%s", quiero, avisos[0])
		}
	}
	if bytes.Contains(avisos[0], []byte("bea@example.test")) {
		t.Fatalf("el aviso de no entrega nombra a Bea, que lo recibió:\n%s", avisos[0])
	}

	// No queda nada que reclamar, ni pasada cualquier espera, y Bea no lo recibe otra vez.
	c.sql(`UPDATE outbound SET next_retry_at = now() - interval '1 second' WHERE tenant = 'acme' AND message_id = $1`, mensaje)
	if n, err := q.drainBatch(context.Background()); err != nil || n != 0 {
		t.Fatalf("tras el aviso queda algo en la cola: drainBatch = %d, %v", n, err)
	}
	if got := server.AcceptedRecipients(); len(got) != 1 {
		t.Fatalf("el mensaje se ha vuelto a entregar: %v", got)
	}
}

// Un mensaje a dos dominios: el de Eva ya la rechazó y su fila espera para avisar
// con una hermana; el otro acepta a Bea y rechaza a Dave, sin nadie más en marcha.
// El aviso del rechazo parcial nombra a Dave y a Eva, y la fila de Eva se cierra
// DESPUÉS de escribirlo. Si el aviso no se puede dejar (el almacén caído), la de
// Eva no se cierra: sigue esperando con su aviso pendiente y, cuando le llega su
// turno, avisa ella. Lo que el destino contestó a Dave (su 5.1.1) sigue en el aviso,
// que es de la fila que lo intentó. Antes se cerraba en la misma transacción que apuntaba el
// rechazo y, si el aviso fallaba o la réplica moría entre medias, nadie avisaba
// nunca de Eva (la revisión de la tanda 11).
func TestElRechazoParcialCierraALasHermanasSoloSiAvisa(t *testing.T) {
	for _, caido := range []bool{false, true} {
		c := nuevaColaDePrueba(t)
		sender, server := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(address string) string {
			if address == "dave@example.test" {
				return "550 5.1.1 No such user"
			}
			return ""
		}})
		q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute})

		acta := c.encolar("Acta", time.Minute, false, "bea@example.test", "dave@example.test")
		var eva uuid.UUID
		if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
			return tx.QueryRow(c.acme, `
				INSERT INTO outbound (tenant, account_id, message_id, mail_from, recipients, blob_key, subject, auto_submitted,
				                      state, attempts, last_error, bounce_pending, next_retry_at, created_at)
				-- next_retry_at lleva el margen de 1 h de store.margenDelRebote (como la línea 204):
				-- con 30 min sin sumar el margen, ClaimDue la reclamaba antes que a acta.
				SELECT tenant, account_id, message_id, mail_from, ARRAY['eva@otro.example.test'], blob_key, subject, auto_submitted,
				       'deferred', 1, 'SMTP error 550: 5.1.1 No such user', 'rechazo', now() + interval '1 hour 30 minutes', created_at
				FROM outbound WHERE tenant = 'acme' AND id = $1
				RETURNING id`, acta).Scan(&eva)
		}); err != nil {
			t.Fatal(err)
		}
		c.almacen.caido.Store(caido)

		if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
			t.Fatalf("caído %v: drainBatch = %d, %v", caido, n, err)
		}
		if got := server.AcceptedRecipients(); len(got) != 1 || !slices.Equal(got[0], []string{"bea@example.test"}) {
			t.Fatalf("caído %v: a quién ha llegado el mensaje: %v", caido, got)
		}
		if estado, _ := c.estado(acta); estado != "sent" {
			t.Fatalf("caído %v: la fila de Bea y Dave queda %s; quiero sent", caido, estado)
		}
		var estado, pendiente string
		var intentos int
		if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
			return tx.QueryRow(c.acme, `SELECT state, bounce_pending, attempts FROM outbound WHERE tenant = 'acme' AND id = $1`, eva).
				Scan(&estado, &pendiente, &intentos)
		}); err != nil {
			t.Fatal(err)
		}
		c.almacen.caido.Store(false)
		avisos := c.avisos()

		if caido {
			if estado != "deferred" || pendiente != "rechazo" || intentos != 1 || len(avisos) != 0 {
				t.Fatalf("con el aviso caído, la fila de Eva queda %s/%q con %d intentos y hay %d avisos; quiero que siga esperando",
					estado, pendiente, intentos, len(avisos))
			}
			// Le llega su turno y avisa ella: la reclama la cola y la rebota.
			c.sql(`UPDATE outbound SET next_retry_at = now() + interval '1 hour' - interval '1 second' WHERE tenant = 'acme' AND id = $1`, eva)
			if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
				t.Fatalf("la fila de Eva no vuelve a la cola: drainBatch = %d, %v", n, err)
			}
			if estado, _ := c.estado(eva); estado != "bounced" {
				t.Fatalf("la fila de Eva queda %s tras su turno; quiero bounced", estado)
			}
			avisos = c.avisos()
			if len(avisos) != 1 || !bytes.Contains(avisos[0], []byte("Final-Recipient: rfc822; eva@otro.example.test")) {
				t.Fatalf("de Eva no avisa nadie: %d avisos", len(avisos))
			}
			continue
		}
		if estado != "bounced" || pendiente != "" || intentos != 2 {
			t.Fatalf("con el aviso escrito, la fila de Eva queda %s/%q con %d intentos; quiero bounced, sin espera y 2", estado, pendiente, intentos)
		}
		if len(avisos) != 1 {
			t.Fatalf("avisos de no entrega en la Entrada de Ana: %d; quiero 1 por mensaje", len(avisos))
		}
		for _, quiero := range []string{
			"Final-Recipient: rfc822; dave@example.test",
			"Final-Recipient: rfc822; eva@otro.example.test",
			"Status: 5.1.1",
		} {
			if !bytes.Contains(avisos[0], []byte(quiero)) {
				t.Fatalf("el aviso de no entrega no dice %q:\n%s", quiero, avisos[0])
			}
		}
		if bytes.Contains(avisos[0], []byte("bea@example.test")) {
			t.Fatalf("el aviso de no entrega nombra a Bea, que lo recibió:\n%s", avisos[0])
		}
	}
}
