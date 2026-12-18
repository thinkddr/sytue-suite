// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package delivery

import (
	"bytes"
	"context"
	"errors"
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

// Antes de congelar la cuenta de Ana para pasarla a la bóveda, lo que su cola aún
// no ha entregado rebota con aviso en su Entrada (que se copia a la bóveda): una
// fila aplazada —Bea, a quien escribió, también espera a pasar— y una recién
// encolada. La programada no se toca: esa la ofrece la bóveda. Y mientras haya
// una entrega en vuelo no se rebota nada, porque la copia tampoco empezaría.
func TestAntesDeLaBovedaLaColaRebotaLoPendienteConAviso(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	acme := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	ana, err := st.EnsureAccount(acme, "sub-ana", "ana@acme.sytue.eu", "Ana", 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	almacen := &almacenEnMemoria{objetos: map[string][]byte{}}
	q := NewQueueWorker(st, almacen, nil, slog.New(slog.DiscardHandler), QueueConfig{})

	encolar := func(nombre string) uuid.UUID {
		t.Helper()
		fila := &domain.OutboundMessage{
			AccountID:  ana.ID,
			From:       "ana@acme.sytue.eu",
			BlobKey:    "messages/ana/" + nombre + ".eml",
			Recipients: []string{"bea@acme.sytue.eu"},
		}
		if err := st.Enqueue(acme, fila); err != nil {
			t.Fatal(err)
		}
		return fila.ID
	}
	sql := func(consulta string, args ...any) {
		t.Helper()
		if err := h.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
			_, e := tx.Exec(acme, consulta, args...)
			return e
		}); err != nil {
			t.Fatal(err)
		}
	}
	estado := func(id uuid.UUID) string {
		t.Helper()
		var e string
		if err := h.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
			return tx.QueryRow(acme, `SELECT state FROM outbound WHERE tenant = 'acme' AND id = $1`, id).Scan(&e)
		}); err != nil {
			t.Fatal(err)
		}
		return e
	}

	aplazada, recien, enVuelo := encolar("aplazada"), encolar("recien"), encolar("en-vuelo")
	sql(`UPDATE outbound SET state = 'deferred', attempts = 3, last_error = '450 4.2.1 espera a la bóveda' WHERE tenant = 'acme' AND id = $1`, aplazada)
	sql(`UPDATE outbound SET state = 'sending' WHERE tenant = 'acme' AND id = $1`, enVuelo)
	luego := &domain.OutboundMessage{
		AccountID:  ana.ID,
		From:       "ana@acme.sytue.eu",
		BlobKey:    "messages/ana/programada.eml",
		Recipients: []string{"bea@acme.sytue.eu"},
		Subject:    "Luego",
	}
	programada, err := st.EnqueueHeld(acme, luego, time.Now().Add(24*time.Hour), domain.HoldScheduled)
	if err != nil {
		t.Fatal(err)
	}

	// Con una entrega en vuelo, la copia no empezaría: no se rebota nada.
	if err := q.CerrarAntesDeLaBoveda(acme, "sub-ana"); !errors.Is(err, store.ErrPrivateStorageBusy) {
		t.Fatalf("con una entrega en vuelo = %v; quiero ErrPrivateStorageBusy", err)
	}
	if estado(aplazada) != "deferred" || estado(recien) != "queued" {
		t.Fatalf("con una entrega en vuelo se tocó lo pendiente: %s, %s", estado(aplazada), estado(recien))
	}

	// Acabada la entrega en vuelo, lo pendiente rebota y la programada se queda.
	sql(`UPDATE outbound SET state = 'sent' WHERE tenant = 'acme' AND id = $1`, enVuelo)
	if err := q.CerrarAntesDeLaBoveda(acme, "sub-ana"); err != nil {
		t.Fatal(err)
	}
	if estado(aplazada) != "bounced" || estado(recien) != "bounced" {
		t.Fatalf("lo pendiente queda %s y %s; quiero bounced", estado(aplazada), estado(recien))
	}
	if e := estado(programada); e != "queued" {
		t.Fatalf("la programada queda %s; quiero queued, para que la ofrezca la bóveda", e)
	}
	entrada, err := st.MailboxByRole(acme, ana.ID, domain.RoleInbox)
	if err != nil {
		t.Fatal(err)
	}
	avisos, err := st.ListMessages(acme, entrada.ID, 10, time.Time{}, uuid.Nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(avisos) != 2 {
		t.Fatalf("avisos en la Entrada de Ana: %d; quiero 2", len(avisos))
	}
	conLoQueDijo := 0
	for _, a := range avisos {
		aviso := almacen.objetos[a.BlobKey]
		if !bytes.Contains(aviso, []byte("bóveda")) {
			t.Fatalf("el aviso no dice que es por pasar a la bóveda:\n%s", aviso)
		}
		if bytes.Contains(aviso, []byte("450 4.2.1")) {
			conLoQueDijo++
		}
	}
	if conLoQueDijo != 1 {
		t.Fatalf("el aviso de la aplazada tiene que decir lo que contestó el destino (%d de 2 lo dicen)", conLoQueDijo)
	}

	// Una segunda vez no queda nada que rebotar.
	if err := q.CerrarAntesDeLaBoveda(acme, "sub-ana"); err != nil {
		t.Fatal(err)
	}
	if avisos, _ := st.ListMessages(acme, entrada.ID, 10, time.Time{}, uuid.Nil); len(avisos) != 2 {
		t.Fatalf("una segunda vez rebota otra vez: %d avisos", len(avisos))
	}
}
