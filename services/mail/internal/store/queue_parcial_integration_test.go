// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// Cuando el destino acepta a unos destinatarios y aplaza a otros, la fila se queda
// solo con los aplazados, también si al rendirse rebota; y sin decir quiénes
// quedan, se queda con los que tenía.
func TestMarkDeferredSeQuedaSoloConLosPendientes(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	acc := seedAccount(ctx, t, st, "ada@sytue.eu")
	o := &domain.OutboundMessage{
		AccountID: acc.ID, From: "ada@sytue.eu", BlobKey: "messages/x.eml",
		Recipients: []string{"bea@example.com", "carl@example.com", "dave@example.com"},
	}
	if err := st.Enqueue(ctx, o); err != nil {
		t.Fatal(err)
	}
	fila := func() (estado string, destinatarios []string, intentos int, siguiente time.Time) {
		t.Helper()
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT state, recipients, attempts, next_retry_at FROM outbound WHERE tenant = 'acme' AND id = $1`, o.ID).
				Scan(&estado, &destinatarios, &intentos, &siguiente)
		}); err != nil {
			t.Fatal(err)
		}
		return estado, destinatarios, intentos, siguiente
	}
	soloCarl := []string{"carl@example.com"}
	cuando := time.Now().Add(3 * 24 * time.Hour).Truncate(time.Second)

	if err := st.MarkDeferred(context.Background(), o.ID, soloCarl, "carl: 450", cuando, true); err != nil {
		t.Fatalf("MarkDeferred: %v", err)
	}
	if estado, destinatarios, intentos, siguiente := fila(); estado != "deferred" || !slices.Equal(destinatarios, soloCarl) ||
		intentos != 1 || !siguiente.Equal(cuando) {
		t.Fatalf("tras aplazar a carl: %s %v, %d intentos, siguiente %v (quiero %v)", estado, destinatarios, intentos, siguiente, cuando)
	}
	if err := st.MarkDeferred(context.Background(), o.ID, nil, "450", cuando, true); err != nil {
		t.Fatal(err)
	}
	if _, destinatarios, _, _ := fila(); !slices.Equal(destinatarios, soloCarl) {
		t.Fatalf("sin decir quiénes quedan, la fila cambió de destinatarios: %v", destinatarios)
	}

	// Al rendirse rebota, y el aviso nombra a quien de verdad no lo recibió.
	if err := st.Enqueue(ctx, o); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkBounced(context.Background(), o.ID, soloCarl, "carl: 450"); err != nil {
		t.Fatalf("MarkBounced: %v", err)
	}
	if estado, destinatarios, _, _ := fila(); estado != "bounced" || !slices.Equal(destinatarios, soloCarl) {
		t.Fatalf("al rebotar: %s %v", estado, destinatarios)
	}
}
