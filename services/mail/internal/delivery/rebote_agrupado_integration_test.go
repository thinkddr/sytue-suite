// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package delivery

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/smtptest"
)

// Un mensaje a dos dominios que lo rechazan los dos da UN aviso de no entrega que
// nombra a las dos direcciones (D22), no uno por dominio. Las filas se intentan de
// una en una: la primera rebota con su hermana todavía en la cola y espera; la
// segunda rebota después y se la lleva. Ninguna se vuelve a entregar, y las dos
// quedan cerradas.
func TestLaColaAvisaDelReboteUnaVezPorMensaje(t *testing.T) {
	c := nuevaColaDePrueba(t)
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(string) string { return "550 5.1.1 unknown recipient" }})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute})

	acta := c.encolar("Acta", time.Minute, false, "bea@example.test")
	var hermana uuid.UUID
	if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
		return tx.QueryRow(c.acme, `
			INSERT INTO outbound (tenant, account_id, message_id, mail_from, recipients, blob_key, subject, auto_submitted, state, created_at)
			SELECT tenant, account_id, message_id, mail_from, ARRAY['eva@otro.example.test'], blob_key, subject, auto_submitted, 'queued', created_at
			FROM outbound WHERE tenant = 'acme' AND id = $1
			RETURNING id`, acta).Scan(&hermana)
	}); err != nil {
		t.Fatal(err)
	}

	for vez := 1; vez <= 2; vez++ {
		if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
			t.Fatalf("intento %d: drainBatch = %d, %v", vez, n, err)
		}
	}
	// La que esperaba ya está cerrada: no queda nada que reclamar, ni ahora ni
	// pasada su espera.
	c.sql(`UPDATE outbound SET next_retry_at = now() - interval '1 second' WHERE tenant = 'acme' AND id = ANY($1)`, []uuid.UUID{acta, hermana})
	if n, err := q.drainBatch(context.Background()); err != nil || n != 0 {
		t.Fatalf("tras el aviso queda algo en la cola: drainBatch = %d, %v", n, err)
	}
	for _, id := range []uuid.UUID{acta, hermana} {
		if estado, _ := c.estado(id); estado != "bounced" {
			t.Fatalf("la fila %s queda %s; quiero bounced", id, estado)
		}
	}
	avisos := c.avisos()
	if len(avisos) != 1 {
		t.Fatalf("avisos de no entrega en la Entrada de Ana: %d; quiero 1 por mensaje", len(avisos))
	}
	for _, quiero := range []string{
		"Subject: No se ha podido entregar: Acta",
		"Final-Recipient: rfc822; bea@example.test",
		"Final-Recipient: rfc822; eva@otro.example.test",
	} {
		if !bytes.Contains(avisos[0], []byte(quiero)) {
			t.Fatalf("el aviso de no entrega no dice %q:\n%s", quiero, avisos[0])
		}
	}
	if n := strings.Count(string(avisos[0]), "Action: failed"); n != 2 {
		t.Fatalf("el informe para los programas lleva %d «Action: failed»; quiero 2:\n%s", n, avisos[0])
	}
}

// El caso más común de rebote, el plazo agotado, también da UN aviso por mensaje.
// Las filas de un mensaje comparten created_at, así que su último reintento cae en
// el mismo instante, y la cola las reclama de una en una: las que rebotan primero
// esperan a las hermanas aplazadas cuyo reintento ya ha llegado, y la última se las
// lleva a todas. Antes de la revisión del 2026-12-14 solo se esperaba a las que se
// estaban entregando o estaban en 'queued', y aquí salían tres avisos iguales.
func TestElPlazoAgotadoAvisaUnaVezPorMensaje(t *testing.T) {
	c := nuevaColaDePrueba(t)
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(string) string { return "451 4.7.0 greylisted, try again later" }})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute, RetryWindow: time.Hour})

	acta := c.encolar("Acta", 2*time.Hour, false, "bea@example.test")
	filas := make([]uuid.UUID, 0, 3)
	filas = append(filas, acta)
	for _, destino := range []string{"eva@otro.example.test", "fil@tercero.example.test"} {
		var hermana uuid.UUID
		if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
			return tx.QueryRow(c.acme, `
				INSERT INTO outbound (tenant, account_id, message_id, mail_from, recipients, blob_key, subject, auto_submitted, state, created_at)
				SELECT tenant, account_id, message_id, mail_from, ARRAY[$2::text], blob_key, subject, auto_submitted, 'queued', created_at
				FROM outbound WHERE tenant = 'acme' AND id = $1
				RETURNING id`, acta, destino).Scan(&hermana)
		}); err != nil {
			t.Fatal(err)
		}
		filas = append(filas, hermana)
	}
	// Las tres, aplazadas y con el último reintento vencido a la vez.
	c.sql(`UPDATE outbound SET state = 'deferred', attempts = 6, last_error = 'todos los MX fallaron: SMTP error 451: greylisted',
		next_retry_at = now() - interval '1 second' WHERE tenant = 'acme' AND id = ANY($1)`, filas)

	for vez := 1; vez <= 3; vez++ {
		if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
			t.Fatalf("intento %d: drainBatch = %d, %v", vez, n, err)
		}
	}
	for _, id := range filas {
		if estado, _ := c.estado(id); estado != "bounced" {
			t.Fatalf("la fila %s queda %s; quiero bounced", id, estado)
		}
	}
	avisos := c.avisos()
	if len(avisos) != 1 {
		t.Fatalf("avisos de no entrega en la Entrada de Ana: %d; quiero 1 por mensaje", len(avisos))
	}
	for _, quiero := range []string{
		"Final-Recipient: rfc822; bea@example.test",
		"Final-Recipient: rfc822; eva@otro.example.test",
		"Final-Recipient: rfc822; fil@tercero.example.test",
	} {
		if !bytes.Contains(avisos[0], []byte(quiero)) {
			t.Fatalf("el aviso de no entrega no dice %q:\n%s", quiero, avisos[0])
		}
	}
}
