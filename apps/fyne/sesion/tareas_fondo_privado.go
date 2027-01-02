// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js

package sesion

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// TrabajoFondo son los recursos privados atados al testigo persistente de la sesión para
// una TareaEnFondo sin ventana ni Suite: usa exactamente los mismos mecanismos que la app
// abierta —testigo de trabajo, arrendamiento compartido (intermediario en Android o
// cerrojo de fichero), HTTP vinculado a ese testigo y diario cifrado de la bóveda— para
// que un cierre de sesión o cambio de cuenta desde otra app lo corte al momento y cuente
// o descarte sus subidas pendientes al salir.
type TrabajoFondo struct {
	Witness   auth.TestigoTrabajo
	Scope     storage.Scope
	HTTP      api.Session
	WorkLease offline.WorkLease
	Journal   *offline.Store
}

// AbrirTrabajoPrivado captura el testigo de trabajo, abre el diario cifrado de la bóveda
// de esta app y devuelve el arrendamiento y el cliente HTTP vinculados a la sesión actual.
func (f EnFondo) AbrirTrabajoPrivado(ctx context.Context, product string) (TrabajoFondo, error) {
	identity, scope, err := f.validarTrabajoPrivado(ctx, product)
	if err != nil {
		return TrabajoFondo{}, err
	}
	witness, err := f.Almacen.TestigoTrabajo(ctx)
	if err != nil {
		return TrabajoFondo{}, err
	}
	if witness.Almacen != f.Almacen.Identificador() || witness.Acceso.Identidad != identity.IdentidadSesion() {
		return TrabajoFondo{}, auth.ErrTrabajoSesion
	}
	if err := witness.Validar(); err != nil {
		return TrabajoFondo{}, err
	}
	lease := offline.ReentrantWorkLease(ArrendamientoTrabajoPrivado(witness, scope))
	journal, err := f.abrirDiarioTrabajo(ctx, lease)
	if err != nil {
		return TrabajoFondo{}, err
	}
	if err := witness.Validar(); err != nil {
		return TrabajoFondo{}, err
	}
	bound := sesionDriveSistema{
		sesion:    f.Auth,
		identidad: identity,
		vigente: func(job context.Context) bool {
			return ctx.Err() == nil && job.Err() == nil && witness.Validar() == nil && f.Auth.SnapshotIdentity() == identity
		},
	}
	return TrabajoFondo{
		Witness:   witness,
		Scope:     scope,
		HTTP:      bound,
		WorkLease: lease,
		Journal:   journal,
	}, nil
}

func (f EnFondo) validarTrabajoPrivado(ctx context.Context, product string) (auth.IdentitySnapshot, storage.Scope, error) {
	if err := ctx.Err(); err != nil {
		return auth.IdentitySnapshot{}, storage.Scope{}, err
	}
	if f.Auth == nil || f.Almacen == nil || !ProductoConDiarioBoveda(product) {
		return auth.IdentitySnapshot{}, storage.Scope{}, auth.ErrTrabajoSesion
	}
	app := f.App
	if !storage.Product(app) || (app != product && storage.NativeReturnApp(product, app) == "") {
		return auth.IdentitySnapshot{}, storage.Scope{}, auth.ErrTrabajoSesion
	}
	identity := f.Auth.SnapshotIdentity()
	scope := storage.Scope{Tenant: identity.Organization, Subject: identity.Subject, Product: product}
	if !scope.Valid() || identity.IdentidadSesion() == "" {
		return auth.IdentitySnapshot{}, storage.Scope{}, auth.ErrTrabajoSesion
	}
	return identity, scope, nil
}

func (f EnFondo) abrirDiarioTrabajo(ctx context.Context, lease offline.WorkLease) (*offline.Store, error) {
	release, err := lease(ctx)
	if err != nil {
		return nil, err
	}
	var dir string
	if f.host != "" && f.host != f.App {
		dir, err = directorioDiarioBovedaConjunto(f.host, f.App)
	} else {
		dir, err = directorioDiarioBoveda(f.App)
	}
	if err != nil {
		release()
		return nil, err
	}
	journal, err := offline.OpenContext(ctx, dir)
	release()
	if err != nil {
		return nil, err
	}
	if journal == nil || !journal.Encrypted() {
		return nil, offline.ErrEncryptedStore
	}
	return journal, nil
}
