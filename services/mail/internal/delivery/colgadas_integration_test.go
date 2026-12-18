// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package delivery

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// El barrido cierra una fila colgada con la misma regla que cualquier intento
// fallido: si aún está en plazo, vuelve a la cola con su backoff; si ya lo agotó,
// rebota y quien escribió recibe el aviso. Devolverla a la cola sin más dejaba dar
// vueltas para siempre a una que tumba el proceso al entregarse.
func TestElBarridoAplicaElPlazoALasFilasColgadas(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	acme := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	ana, err := st.EnsureAccount(acme, "sub-ana", "ana@acme.sytue.eu", "Ana", 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	almacen := &almacenEnMemoria{objetos: map[string][]byte{}}
	q := NewQueueWorker(st, almacen, nil, slog.New(slog.DiscardHandler), QueueConfig{RetryWindow: time.Hour})

	encolar := func(asunto string) uuid.UUID {
		t.Helper()
		fila := &domain.OutboundMessage{
			AccountID:  ana.ID,
			From:       "ana@acme.sytue.eu",
			BlobKey:    "messages/ana/" + asunto + ".eml",
			Recipients: []string{"bea@example.test"},
		}
		if err := st.Enqueue(acme, fila); err != nil {
			t.Fatal(err)
		}
		return fila.ID
	}
	enPlazo, vencida := encolar("en-plazo"), encolar("vencida")
	if reclamadas, err := st.ClaimDue(context.Background(), 10); err != nil || len(reclamadas) != 2 {
		t.Fatalf("ClaimDue = %d, %v", len(reclamadas), err)
	}
	// Las dos se quedan colgadas; una se encoló hace diez minutos y la otra hace
	// dos horas, más que el plazo de una.
	if err := h.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
		if _, e := tx.Exec(acme, `UPDATE outbound SET updated_at = now() - interval '31 minutes',
			created_at = now() - interval '10 minutes' WHERE tenant = 'acme' AND id = $1`, enPlazo); e != nil {
			return e
		}
		_, e := tx.Exec(acme, `UPDATE outbound SET updated_at = now() - interval '31 minutes',
			created_at = now() - interval '2 hours', last_error = '450 4.2.1 espera' WHERE tenant = 'acme' AND id = $1`, vencida)
		return e
	}); err != nil {
		t.Fatal(err)
	}

	q.recuperarColgadas(context.Background())

	leer := func(id uuid.UUID) (estado string, siguiente time.Time) {
		t.Helper()
		if err := h.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
			return tx.QueryRow(acme, `SELECT state, next_retry_at FROM outbound WHERE tenant = 'acme' AND id = $1`, id).
				Scan(&estado, &siguiente)
		}); err != nil {
			t.Fatal(err)
		}
		return estado, siguiente
	}
	if estado, siguiente := leer(enPlazo); estado != "deferred" || !siguiente.After(time.Now()) {
		t.Fatalf("la colgada en plazo queda %s para %v; quiero deferred, con su backoff", estado, siguiente)
	}
	if estado, _ := leer(vencida); estado != "bounced" {
		t.Fatalf("la colgada que agotó su plazo queda %s; quiero bounced", estado)
	}
	entrada, err := st.MailboxByRole(acme, ana.ID, domain.RoleInbox)
	if err != nil {
		t.Fatal(err)
	}
	avisos, err := st.ListMessages(acme, entrada.ID, 10, time.Time{}, uuid.Nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(avisos) != 1 {
		t.Fatalf("avisos en la Entrada de Ana: %d, quiero 1 (el de la vencida)", len(avisos))
	}
	if aviso := almacen.objetos[avisos[0].BlobKey]; !bytes.Contains(aviso, []byte("se qued")) || !bytes.Contains(aviso, []byte("450 4.2.1")) {
		t.Fatalf("el aviso no dice que se quedó a medias ni lo que dijo el destino antes:\n%s", aviso)
	}
}
