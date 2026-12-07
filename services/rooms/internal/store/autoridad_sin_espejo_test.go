// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/vaultproof"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// espejoDenegado es la transacción de la autoridad con el espejo de Matrix
// denegado: con la puerta del espejo no llega a leer; sin ella lee `lectura`.
func espejoDenegado(lectura lecturaAutoridad, err error) func(context.Context, string, string, bool) (lecturaAutoridad, error) {
	return func(_ context.Context, _, _ string, espejoOpcional bool) (lecturaAutoridad, error) {
		if !espejoOpcional {
			return lecturaAutoridad{}, domain.ErrMatrixIdentityDenied
		}
		return lectura, err
	}
}

// Con el espejo de Matrix denegado (una cuenta activa en Sytue ID cuya
// reactivación Synapse no confirmó), la autoridad del correo se sigue leyendo y
// decidiendo igual: la bóveda si es suya, la de Matrix tal cual (con la que el
// cliente ofrece pasar) y una cuenta nueva si no hay ninguna. Lo que no recibe
// por la bóveda, o un Rooms sin registro de claves, sigue cortado por el espejo.
//
// VISTO EN ROJO (2026-12-06), con bovedaSinEspejo devolviendo siempre false: «la
// bóveda del correo con el espejo denegado: {Version:0 Scope:{Tenant: Subject:
// Product:} UserID: RootKey: Generation:0 Status:}, rooms: Matrix identity denied
// by the account lifecycle mirror: chat: no eres miembro o tu rol no lo permite».
func TestLaAutoridadDelCorreoNoDependeDelEspejoDeMatrix(t *testing.T) {
	_, reg, ctx, a := cbBoveda(t)
	scope := a.Scope
	ultimo := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	sinMatrix := lecturaAutoridad{scope: scope, matrix: matrixproof.Authority{Version: 1, Scope: scope}}
	matrix := matrixproof.Authority{Version: 1, Scope: scope, UserID: storage.IsolatedMatrixUserPrefix(scope) + "matrix.test", RootKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", Generation: 5, Status: "revoked"}
	alta := clavesFijas{reg: reg, motivo: "alta", creada: ultimo.Add(time.Hour)}

	st := &Store{clavesBoveda: alta, lecturaAutoridad: espejoDenegado(sinMatrix, matrixproof.ErrRootEnrollment)}
	got, err := st.MatrixStorageAuthority(ctx, cbSujeto, "mail")
	if err != nil || !vaultproof.IsAuthority(got) || got.Generation != reg.Generation || got.RootKey != vaultproof.RootKey(reg.Public) {
		t.Fatalf("la bóveda del correo con el espejo denegado: %+v, %v", got, err)
	}

	// El traspaso ya escrito sobre Matrix 4: la bóveda, contada encima.
	st.lecturaAutoridad = espejoDenegado(lecturaAutoridad{scope: scope, matrix: matrix, traspaso: estadoTraspaso{hecho: true, base: 4, ultimo: ultimo}}, nil)
	if got, err := st.MatrixStorageAuthority(ctx, cbSujeto, "mail"); err != nil || !vaultproof.IsAuthority(got) || got.Generation != reg.Generation+4 {
		t.Fatalf("el traspaso con el espejo denegado: %+v, %v", got, err)
	}

	// Matrix sin traspaso: la suya, tal cual.
	st = &Store{clavesBoveda: clavesFijas{err: ErrSinClaveDeBoveda}, lecturaAutoridad: espejoDenegado(lecturaAutoridad{scope: scope, matrix: matrix, traspaso: estadoTraspaso{ultimo: ultimo}}, nil)}
	if got, err := st.MatrixStorageAuthority(ctx, cbSujeto, "mail"); err != nil || got != matrix {
		t.Fatalf("Matrix con el espejo denegado: %+v, %v", got, err)
	}

	// Ninguna: una cuenta nueva, como siempre.
	st.lecturaAutoridad = espejoDenegado(sinMatrix, matrixproof.ErrRootEnrollment)
	if _, err := st.MatrixStorageAuthority(ctx, cbSujeto, "mail"); !errors.Is(err, matrixproof.ErrRootEnrollment) {
		t.Fatalf("una cuenta nueva con el espejo denegado: %v", err)
	}

	// Lo que no recibe por la bóveda, y un Rooms sin registro de claves: el espejo corta.
	for nombre, caso := range map[string]struct {
		st      *Store
		product string
	}{
		"calendario":          {&Store{clavesBoveda: alta}, "calendar"},
		"sin registro (mail)": {&Store{}, "mail"},
	} {
		caso.st.lecturaAutoridad = espejoDenegado(sinMatrix, matrixproof.ErrRootEnrollment)
		if _, err := caso.st.MatrixStorageAuthority(ctx, cbSujeto, caso.product); !errors.Is(err, domain.ErrMatrixIdentityDenied) || !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("%s pasó sin el espejo: %v", nombre, err)
		}
	}
}
