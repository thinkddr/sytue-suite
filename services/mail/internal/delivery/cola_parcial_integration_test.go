// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package delivery

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/smtptest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// almacenEnMemoria es el almacén de objetos de la cola sin S3, que en el CI no hay.
type almacenEnMemoria struct {
	mu      sync.Mutex
	objetos map[string][]byte
	// caido hace fallar las escrituras, como un S3 que no contesta: el aviso de la
	// cola no se puede dejar.
	caido atomic.Bool
}

func (a *almacenEnMemoria) Put(_ context.Context, _ tenancy.Tenant, key string, r io.Reader, _ int64, _ objectstore.PutOptions) error {
	if a.caido.Load() {
		return errors.New("almacén caído")
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.objetos[key] = raw
	return nil
}

func (a *almacenEnMemoria) Get(_ context.Context, _ tenancy.Tenant, key string) (io.ReadCloser, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	raw, ok := a.objetos[key]
	if !ok {
		return nil, errors.New("no existe")
	}
	return io.NopCloser(bytes.NewReader(raw)), nil
}

// El correo interno a varias personas del mismo dominio sale en UNA fila de la cola
// y se entrega en nuestro propio MX, que aplaza en RCPT a quien tiene que pasar a
// la bóveda. Con la cola de verdad: Bea, en legacy, lo recibe en el primer intento
// y una sola vez; de Dave, que no existe, se avisa ya a Ana, sin nombrar a nadie
// más; y la fila se queda solo con Carl, que lo recibe cuando su buzón vuelve a
// aceptar, sin que Bea lo reciba otra vez.
func TestLaColaEntregaALosAceptadosYSoloReintentaALosAplazados(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	acme := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	ana, err := st.EnsureAccount(acme, "sub-ana", "ana@acme.sytue.eu", "Ana", 1<<30)
	if err != nil {
		t.Fatal(err)
	}

	almacen := &almacenEnMemoria{objetos: map[string][]byte{
		"messages/ana/acta.eml": []byte("From: ana@acme.sytue.eu\r\nTo: bea@example.test, carl@example.test, dave@example.test\r\nSubject: Acta\r\n\r\nhola\r\n"),
	}}
	var carlYaRecibe atomic.Bool
	sender, server := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(address string) string {
		if address == "carl@example.test" && carlYaRecibe.Load() {
			return ""
		}
		return destinoQueAplazaYRechaza(address)
	}})
	q := NewQueueWorker(st, almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute})

	fila := &domain.OutboundMessage{
		AccountID: ana.ID, From: "ana@acme.sytue.eu", BlobKey: "messages/ana/acta.eml",
		Recipients: []string{"bea@example.test", "carl@example.test", "dave@example.test"},
	}
	if err := st.Enqueue(acme, fila); err != nil {
		t.Fatal(err)
	}
	leerFila := func() (estado string, destinatarios []string, intentos int) {
		t.Helper()
		if err := h.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
			return tx.QueryRow(acme, `SELECT state, recipients, attempts FROM outbound WHERE tenant = 'acme' AND id = $1`, fila.ID).
				Scan(&estado, &destinatarios, &intentos)
		}); err != nil {
			t.Fatal(err)
		}
		return estado, destinatarios, intentos
	}

	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("drainBatch = %d, %v", n, err)
	}
	if got := server.AcceptedRecipients(); len(got) != 1 || !slices.Equal(got[0], []string{"bea@example.test"}) {
		t.Fatalf("primer intento: a quién ha llegado el mensaje: %v", got)
	}
	if estado, destinatarios, intentos := leerFila(); estado != "deferred" || !slices.Equal(destinatarios, []string{"carl@example.test"}) || intentos != 1 {
		t.Fatalf("la fila queda %s con %v y %d intentos; quiero deferred, solo carl y 1", estado, destinatarios, intentos)
	}

	// El aviso de no entrega está en la Entrada de Ana y nombra solo a Dave.
	entrada, err := st.MailboxByRole(acme, ana.ID, domain.RoleInbox)
	if err != nil {
		t.Fatal(err)
	}
	avisos, err := st.ListMessages(acme, entrada.ID, 10, time.Time{}, uuid.Nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(avisos) != 1 {
		t.Fatalf("avisos en la Entrada de Ana: %d, quiero 1", len(avisos))
	}
	aviso := almacen.objetos[avisos[0].BlobKey]
	if !bytes.Contains(aviso, []byte("dave@example.test")) ||
		bytes.Contains(aviso, []byte("carl@example.test")) || bytes.Contains(aviso, []byte("bea@example.test")) {
		t.Fatalf("el aviso tiene que nombrar solo a dave:\n%s", aviso)
	}

	// Carl ya acepta: el reintento se lo da a él solo, y Bea no lo recibe otra vez.
	carlYaRecibe.Store(true)
	if err := h.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
		_, e := tx.Exec(acme, `UPDATE outbound SET next_retry_at = now() WHERE tenant = 'acme' AND id = $1`, fila.ID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("reintento: drainBatch = %d, %v", n, err)
	}
	if got := server.AcceptedRecipients(); len(got) != 2 || !slices.Equal(got[1], []string{"carl@example.test"}) {
		t.Fatalf("reintento: a quién ha llegado el mensaje: %v", got)
	}
	if estado, _, _ := leerFila(); estado != "sent" {
		t.Fatalf("tras el reintento la fila queda %s, quiero sent", estado)
	}
}
