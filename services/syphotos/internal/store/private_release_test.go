// SPDX-License-Identifier: Apache-2.0
package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// sinVariantes cumple el puerto de variantes sin implementarlo: la suelta no abre S3.
type sinVariantes struct{ retainedVariantStore }

// La suelta solo baja a la base con el ámbito de Photos de la organización de la
// petición. Con otro producto, otra organización o sin persona contesta
// ErrPrivateStorageScope, que es un 409 `storage_identity_changed` y no un 500, sin
// abrir transacción. El almacén de esta prueba no tiene base: si la suelta llegara a
// ella, entraría en pánico.
//
// VISTO EN ROJO (2026-12-06) haciendo que Release abriera la transacción por su cuenta
// (p.store.pool.InTenantTx) en vez de por ownerTx: «la suelta llegó a la base con
// {acme alice calendar}: runtime error: invalid memory address or nil pointer
// dereference».
func TestReleaseSoloBajaConElAmbitoDePhotos(t *testing.T) {
	source := &PrivateSource{store: &Store{}, objects: sinVariantes{}}
	release := pg.PrivateStorageRelease{Epoch: uuid.New(), AuthTime: time.Now(), AMR: []string{"pwd"}}
	acme := tenancy.Into(t.Context(), tenancy.Tenant{Slug: "acme"})
	soltar := func(ctx context.Context, scope storage.Scope) (err error) {
		defer func() {
			if fallo := recover(); fallo != nil {
				t.Fatalf("la suelta llegó a la base con %v: %v", scope, fallo)
			}
		}()
		return source.Release(ctx, scope, release)
	}
	for _, scope := range []storage.Scope{
		{Tenant: "acme", Subject: "alice", Product: "calendar"},
		{Tenant: "other", Subject: "alice", Product: "photos"},
		{Tenant: "acme", Subject: "", Product: "photos"},
	} {
		if err := soltar(acme, scope); !errors.Is(err, pg.ErrPrivateStorageScope) {
			t.Fatalf("%v: %v", scope, err)
		}
	}
	// Sin organización en el contexto tampoco.
	if err := soltar(t.Context(), storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}); !errors.Is(err, pg.ErrPrivateStorageScope) {
		t.Fatal("sin organización:", err)
	}
}
