// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build js

package sesion

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// TrabajoFondo no se usa en WebAssembly.
type TrabajoFondo struct {
	Witness   auth.TestigoTrabajo
	Scope     storage.Scope
	HTTP      api.Session
	WorkLease offline.WorkLease
	Journal   *offline.Store
}

// AbrirTrabajoPrivado no está disponible en WebAssembly.
func (EnFondo) AbrirTrabajoPrivado(context.Context, string) (TrabajoFondo, error) {
	return TrabajoFondo{}, auth.ErrTrabajoSesion
}
