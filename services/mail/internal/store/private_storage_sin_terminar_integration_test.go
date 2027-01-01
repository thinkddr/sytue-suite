// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// De la captura retenida se contesta qué envíos no estaban terminados al congelar: lo
// enviado, lo rebotado y lo cancelado no; lo que estaba en la cola, retenido o
// reintentándose, sí. Y solo de la captura de su dueño y de la época congelada.
func TestPrivateMailSinTerminarDeLaCaptura(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("mail-sin-terminar")
	acc := seedAccount(ctx, t, st, "source@sytue.eu")
	other := seedAccount(ctx, t, st, "other@sytue.eu")
	encolar := func(blob string) uuid.UUID {
		o := domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{"bob@example.test"}, BlobKey: blob}
		if err := st.Enqueue(ctx, &o); err != nil {
			t.Fatal(err)
		}
		return o.ID
	}
	retener := func(blob string) uuid.UUID {
		o := domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{"bob@example.test"}, BlobKey: blob, Subject: "scheduled"}
		id, err := st.EnqueueHeld(ctx, &o, time.Now().Add(time.Hour), "scheduled")
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	enviado, rebotado, aplazado, enCola := encolar("sent.eml"), encolar("bounced.eml"), encolar("deferred.eml"), encolar("queued.eml")
	programado, cancelado := retener("held.eml"), retener("cancelled.eml")
	if err := st.MarkSent(ctx, enviado); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkBounced(ctx, rebotado, nil, "550"); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkDeferred(ctx, aplazado, nil, "451", time.Now().Add(time.Hour), true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.CancelHeld(ctx, cancelado, acc.ID); err != nil {
		t.Fatal(err)
	}
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, epoch, mailSourceReader([]byte("retained MIME"))); err != nil {
		t.Fatal(err)
	}
	lista, err := st.PrivateStorageUnfinishedOutbound(ctx, acc.Subject, epoch)
	if err != nil {
		t.Fatal(err)
	}
	esperados := []string{aplazado.String(), enCola.String(), programado.String()}
	slices.Sort(esperados)
	if lista.Validate(epoch.String()) != nil || lista.Total != 6 || !slices.Equal(lista.IDs, esperados) {
		t.Fatalf("lista %+v, se esperaban 6 y %v", lista, esperados)
	}
	if _, err := st.PrivateStorageUnfinishedOutbound(ctx, other.Subject, epoch); !errors.Is(err, store.ErrPrivateStorageEpoch) {
		t.Fatalf("otra persona leyó la captura: %v", err)
	}
	if _, err := st.PrivateStorageUnfinishedOutbound(tenantCtx("otra-organizacion"), acc.Subject, epoch); !errors.Is(err, store.ErrPrivateStorageEpoch) {
		t.Fatalf("otra organización leyó la captura: %v", err)
	}
	if _, err := st.PrivateStorageUnfinishedOutbound(ctx, acc.Subject, uuid.New()); !errors.Is(err, store.ErrPrivateStorageEpoch) {
		t.Fatalf("otra época: %v", err)
	}
}
