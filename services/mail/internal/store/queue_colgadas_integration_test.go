// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// Una fila que se queda en 'sending' —el cierre falló, o el proceso murió
// entregando— la recupera el barrido cuando vence su arriendo, y solo entonces: la
// que se acaba de reclamar sigue siendo de quien la entrega. Mientras está colgada,
// su cuenta no puede pasar a la bóveda (ErrPrivateStorageBusy); cerrada por el
// worker, sí. Es entrega al menos una vez: se reintenta aunque el destino ya la
// tuviera.
func TestUnaFilaColgadaVuelveALaColaYNoBloqueaLaBoveda(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("mail-colgada")
	acc := seedAccount(ctx, t, st, "colgada@sytue.eu")
	inbox, err := st.MailboxByRole(ctx, acc.ID, domain.RoleInbox)
	if err != nil {
		t.Fatal(err)
	}
	seedMessage(ctx, t, st, acc, inbox.ID, "original", "a@example.test", nil)
	fila := &domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{"a@example.test"}, BlobKey: "outbound.eml"}
	if err := st.Enqueue(ctx, fila); err != nil {
		t.Fatal(err)
	}
	if reclamadas, err := st.ClaimDue(context.Background(), 10); err != nil || len(reclamadas) != 1 {
		t.Fatalf("ClaimDue = %d, %v", len(reclamadas), err)
	}
	const arriendo = 30 * time.Minute

	// Recién reclamada es de quien la entrega: el barrido no la toca.
	if filas, err := st.RecuperarEnviosColgados(context.Background(), arriendo); err != nil || len(filas) != 0 {
		t.Fatalf("con la fila recién reclamada, el barrido devolvió %d (%v); quiero 0", len(filas), err)
	}
	epoch := uuid.New()
	fuente := mailSourceReader(bytes.Repeat([]byte("x"), 100))
	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, epoch, fuente); !errors.Is(err, store.ErrPrivateStorageBusy) {
		t.Fatalf("con la fila en vuelo, pasar a la bóveda = %v; quiero ErrPrivateStorageBusy", err)
	}

	// Nadie la cierra (el proceso murió entregando) y pasa el arriendo.
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE outbound SET updated_at = now() - interval '31 minutes'
			WHERE tenant = 'mail-colgada' AND id = $1`, fila.ID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	filas, err := st.RecuperarEnviosColgados(context.Background(), arriendo)
	if err != nil || len(filas) != 1 || filas[0].ID != fila.ID {
		t.Fatalf("vencido el arriendo, el barrido devolvió %v (%v); quiero esa fila", filas, err)
	}
	// La devuelve con lo que el worker necesita para cerrarla (cuándo se encoló,
	// cuántos intentos lleva, a quién iba) y renovada: un segundo barrido, de esta
	// réplica o de otra, no la toma también.
	if got := filas[0]; got.CreatedAt.IsZero() || got.Attempts != 0 || len(got.Recipients) != 1 || got.Tenant != "mail-colgada" {
		t.Fatalf("la fila recuperada llega incompleta: %+v", got)
	}
	if filas, err := st.RecuperarEnviosColgados(context.Background(), arriendo); err != nil || len(filas) != 0 {
		t.Fatalf("segunda pasada: %d (%v); quiero 0", len(filas), err)
	}

	// El worker la cierra como un intento fallido más (aquí, a la cola otra vez).
	if err := st.MarkDeferred(context.Background(), fila.ID, nil, "la entrega se quedó a medias", time.Now(), false); err != nil {
		t.Fatal(err)
	}
	var (
		estado   string
		intentos int
	)
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT state, attempts FROM outbound WHERE tenant = 'mail-colgada' AND id = $1`, fila.ID).
			Scan(&estado, &intentos)
	}); err != nil {
		t.Fatal(err)
	}
	if estado != "deferred" || intentos != 1 {
		t.Fatalf("la fila cerrada queda %s, %d intentos; quiero deferred y 1", estado, intentos)
	}

	// Ya no está en vuelo: la cuenta puede pasar a la bóveda. (Por la API, antes
	// de congelar, la cola rebota con aviso lo que sigue pendiente, como esta fila:
	// QueueWorker.CerrarAntesDeLaBoveda. Aquí se prueba solo el almacén.)
	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, epoch, fuente); err != nil {
		t.Fatalf("devuelta a la cola, pasar a la bóveda = %v", err)
	}
}
