// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// importCipherObjects guarda lo que se sube: solo debe llegar cifrado.
type importCipherObjects struct{ bodies map[string][]byte }

func (o *importCipherObjects) Put(_ context.Context, _ tenancy.Tenant, key string, body io.Reader, size int64, _ objectstore.PutOptions) error {
	raw, err := io.ReadAll(io.LimitReader(body, size+1))
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(raw, []byte("age-encryption.org/v1")) {
		return errors.New("se subió algo que no es age")
	}
	o.bodies[key] = raw
	return nil
}

func (o *importCipherObjects) Get(_ context.Context, _ tenancy.Tenant, key string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(o.bodies[key])), nil
}

// Con el buzón en la bóveda, la importación planifica en el buzón de SISTEMA de la
// cadena (no llama a la admisión en claro) y lo que espera en la cola, más lo
// nuevo, no pasa de la cuota de la cuenta.
func TestImportarALaBovedaUsaUnBuzonDeSistemaYRespetaLaCuota(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 15*time.Second)
	defer cancel()
	st := store.New(h.Pool)
	account, err := st.EnsureAccount(ctx, "import-owner", "import@example.test", "Import", 4096)
	if err != nil {
		t.Fatal(err)
	}
	sent, err := st.MailboxByRole(ctx, account.ID, domain.RoleSent)
	if err != nil {
		t.Fatal(err)
	}
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(ctx, account.Subject, epoch, func(context.Context, string) (io.ReadCloser, error) {
		return nil, errors.New("empty mailbox has no body")
	}); err != nil {
		t.Fatal(err)
	}
	scope := storage.Scope{Tenant: "acme", Subject: account.Subject, Product: "mail"}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	plan := ingress.KeyPlan{Version: 1, Scope: scope, Epoch: epoch.String(), Generation: 1, Profile: ingress.Profile, Recipient: identity.Recipient().String()}
	plan.KeyID = ingress.PublicFingerprint(plan.Recipient)
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		return pg.EnrollPrivateIngress(ctx, tx, pg.PrivateIngressConfig{Scope: scope, Epoch: epoch}, plan, storage.PublicationTarget{RoomID: "!private:matrix.test", DeviceID: "OWNER"}, "fixture public signing key")
	}); err != nil {
		t.Fatal(err)
	}

	recipient := store.ResolvedAddress{Tenant: "acme", Subject: account.Subject, AccountID: account.ID, Address: account.Address}
	roles := []domain.SpecialUse{domain.RoleSent, domain.RoleArchive, domain.RoleInbox}
	legacy := func(store.LegacyImport) error {
		return errors.New("la importación a la bóveda pasó por la admisión en claro")
	}
	route, err := st.AdmitImport(ctx, recipient, roles, 2000, legacy)
	if err != nil || route == nil || route.MailboxID != sent.ID || route.Key != plan {
		t.Fatalf("plan de la importación: %+v %v", route, err)
	}
	objects := &importCipherObjects{bodies: map[string][]byte{}}
	raw := bytes.Repeat([]byte("x"), 2000)
	envelope := model.InboundEnvelope{ID: uuid.NewString(), MailboxID: route.MailboxID.String(), Size: int64(len(raw)), ReceivedAt: time.Date(2023, 1, 2, 3, 4, 5, 0, time.UTC), Import: &model.ImportTarget{MailboxRole: "sent"}}
	if err := st.PersistPrivateInbound(ctx, objects, *route, envelope, raw); err != nil {
		t.Fatal(err)
	}
	if len(objects.bodies) != 1 {
		t.Fatalf("objetos subidos: %d", len(objects.bodies))
	}

	// Lo sellado (algo más de 2000 bytes cifrados) más 2000 no cabe en 4096; más
	// 100, sí. Sin PostgreSQL aquí, este test está escrito pero no se ha ejecutado;
	// la cuenta en sí la vigila TestImportFits.
	if _, err := st.AdmitImport(ctx, recipient, roles, 2000, legacy); !errors.Is(err, domain.ErrQuotaExceeded) {
		t.Fatalf("la cola pasó de la cuota: %v", err)
	}
	if _, err := st.AdmitImport(ctx, recipient, roles, 100, legacy); err != nil {
		t.Fatalf("lo que cabe no entró: %v", err)
	}
}

// Con el buzón en claro, la admisión de la importación elige y crea la carpeta en
// la MISMA transacción que guarda el mensaje.
func TestImportarEnClaroCreaLaCarpetaEnLaAdmision(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 15*time.Second)
	defer cancel()
	st := store.New(h.Pool)
	account := seedAccount(ctx, t, st, "legacy-import@example.test")
	recipient := store.ResolvedAddress{Tenant: "acme", Subject: account.Subject, AccountID: account.ID, Address: account.Address}
	var created domain.Mailbox
	route, err := st.AdmitImport(ctx, recipient, []domain.SpecialUse{domain.RoleArchive, domain.RoleInbox}, 10, func(admission store.LegacyImport) error {
		mailboxes, err := admission.Mailboxes(ctx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(mailboxes, func(m domain.Mailbox) bool { return m.Role == domain.RoleInbox }) {
			return errors.New("la admisión no ve la Entrada")
		}
		if _, err := admission.CreateMailbox(ctx, "a/b"); !errors.Is(err, domain.ErrInvalidAddress) {
			return errors.New("se creó una carpeta con un nombre que el servidor no admite")
		}
		created, err = admission.CreateMailbox(ctx, "Proyectos")
		return err
	})
	if err != nil || route != nil {
		t.Fatalf("admisión en claro: %+v %v", route, err)
	}
	mailboxes, err := st.ListMailboxes(ctx, account.ID)
	if err != nil || !slices.ContainsFunc(mailboxes, func(m domain.Mailbox) bool { return m.ID == created.ID && m.Name == "Proyectos" }) {
		t.Fatalf("la carpeta creada no está: %+v %v", mailboxes, err)
	}
}
