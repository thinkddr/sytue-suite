//go:build integration

// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/vaultproof"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// Una cuenta con correo de Matrix cuyo espejo se quedó denegado (se suspendió, y
// la reactivación de Sytue ID no llegó a aplicarse porque Synapse no la
// confirmó) no se queda sin salida: la lectura de la autoridad del correo le da la
// de Matrix (revocada), el traspaso se registra, y desde entonces su bóveda lee su
// autoridad y verifica sus pruebas. Lo de Matrix sigue cortado por el espejo, y lo
// que no recibe por la bóveda también.
func TestAutoridadDelCorreoConElEspejoDeMatrixDenegado(t *testing.T) {
	t.Parallel()
	f := newAuthorityFixture(t)
	ctx := tenantCtx(f.scope.Tenant)
	challenge := f.challenge(t)
	if _, err := f.st.ConfirmMatrixRoot(ctx, f.scope.Subject, f.scope.Product, f.sign(t, challenge.Action)); err != nil {
		t.Fatal(err)
	}
	firmante, reg := firmanteDeBoveda(t, 9, 1)
	sytue := &clavesDeSytueID{err: store.ErrSinClaveDeBoveda}
	f.st.SetClavesBoveda(sytue)
	leer := func() (matrixproof.Authority, error) {
		return f.st.MatrixStorageAuthority(ctx, f.scope.Subject, f.scope.Product)
	}

	if err := f.st.ApplyMatrixAccountAccess(ctx, f.scope.Subject, "suspended", 7, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := f.st.MatrixActorAllowed(ctx, f.scope.Subject); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("el espejo no quedó denegado", err)
	}

	// La de Matrix, revocada por la baja: con ella el cliente ofrece pasar.
	matrix, err := leer()
	if err != nil || vaultproof.IsAuthority(matrix) || matrix.Status != "revoked" || matrix.Generation != 2 {
		t.Fatal("la autoridad de Matrix con el espejo denegado", matrix, err)
	}

	// Lo de Matrix sigue cortado: ni otra raíz ni sus pruebas.
	if _, err := f.st.MatrixRootChangeChallenge(ctx, f.scope.Subject, f.scope.Product, "root.resume", f.epoch, f.target); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("Matrix reanudó su raíz con el espejo denegado", err)
	}
	accion := challenge.Action
	accion.Kind, accion.Nonce = "task.claim", uuid.NewString()
	accion.RequestSHA256, _ = matrixproof.RequestDigest(map[string]string{"task": "espejo"})
	if _, err := f.st.VerifyMatrixStorageAction(ctx, f.scope.Subject, f.scope.Product, accion, f.sign(t, accion)); err == nil {
		t.Fatal("una prueba de Matrix valió con el espejo denegado")
	}

	// El traspaso (una clave posterior a la revocación) se registra y da la bóveda,
	// contada encima de la generación de Matrix.
	sytue.clave, sytue.err = store.ClaveBoveda{Registered: reg, Motivo: "traspaso", Creada: time.Now().Add(time.Minute)}, nil
	boveda, err := leer()
	if err != nil || !vaultproof.IsAuthority(boveda) || boveda.Generation != matrix.Generation+1 {
		t.Fatal("el traspaso con el espejo denegado", boveda, err)
	}
	deBoveda := accion
	deBoveda.Generation, deBoveda.RootKey, deBoveda.Nonce = boveda.Generation, vaultproof.RootKey(reg.Public), uuid.NewString()
	deBoveda.Target = storage.PublicationTarget{RoomID: "!pqv_x:sytue-vault", DeviceID: "pq-x"}
	prueba, err := vaultproof.Sign(firmante, deBoveda)
	if err != nil {
		t.Fatal(err)
	}
	if auth, err := f.st.VerifyMatrixStorageAction(ctx, f.scope.Subject, f.scope.Product, deBoveda, prueba); err != nil || auth.Authority != boveda {
		t.Fatal("la prueba de la bóveda con el espejo denegado", auth, err)
	}
	// Y queda escrito: una continuidad posterior la mantiene.
	sytue.clave = store.ClaveBoveda{Registered: reg, Motivo: "continuidad", Creada: time.Now().Add(2 * time.Minute)}
	if got, err := leer(); err != nil || got != boveda {
		t.Fatal("el traspaso no quedó escrito", got, err)
	}

	// Lo que no recibe por la bóveda: el espejo corta, como siempre.
	if _, err := f.st.MatrixStorageAuthority(ctx, f.scope.Subject, "calendar"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("el calendario se leyó sin el espejo", err)
	}
}

// Una cuenta nueva (sin autoridad de Matrix) con el espejo denegado: su bóveda es
// la autoridad del correo, y sin clave es una cuenta nueva, no un 403.
func TestBovedaNuevaConElEspejoDeMatrixDenegado(t *testing.T) {
	t.Parallel()
	f := newAuthorityFixture(t)
	ctx := tenantCtx(f.scope.Tenant)
	sytue := &clavesDeSytueID{err: store.ErrSinClaveDeBoveda}
	f.st.SetClavesBoveda(sytue)
	if err := f.st.ApplyMatrixTenantAccess(ctx, f.scope.Subject, "removed", 3, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := f.st.MatrixStorageAuthority(ctx, f.scope.Subject, f.scope.Product); !errors.Is(err, matrixproof.ErrRootEnrollment) {
		t.Fatal("una cuenta nueva con el espejo denegado", err)
	}
	_, reg := firmanteDeBoveda(t, 10, 1)
	sytue.clave, sytue.err = store.ClaveBoveda{Registered: reg, Motivo: "alta", Creada: time.Now()}, nil
	if got, err := f.st.MatrixStorageAuthority(ctx, f.scope.Subject, f.scope.Product); err != nil || !vaultproof.IsAuthority(got) || got.Generation != 1 {
		t.Fatal("la bóveda con el espejo denegado", got, err)
	}
	// Dar de alta una raíz de Matrix sigue cortado.
	if _, err := f.st.MatrixRootChallenge(ctx, f.scope.Subject, f.scope.Product, f.epoch, f.target); err == nil {
		t.Fatal("Matrix dio de alta una raíz con el espejo denegado")
	}
}
