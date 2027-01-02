// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"cmp"
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// # Los widgets de un equipo sin cuenta (ADR 0116)
//
// Sin cuenta, la app publica lo de este equipo con la época de este equipo (`equipo.epoca`,
// ajustes.AbrirEpocaEquipo) en vez de con la de la sesión. Las dos no conviven: al pasar de
// una a otra se borra lo publicado con la anterior, y el lector no lo enseñaría aunque
// quedara (Entorno.generacion).

// AbrirEquipo es el alcance con el que publica una app sin cuenta. La primera vez borra lo
// que hubiera publicado la cuenta. Sin lector nativo, ErrSinLector.
func AbrirEquipo(ctx context.Context) (Scope, error) {
	if !hayLector() {
		return Scope{}, ErrSinLector
	}
	if equipo := ajustes.Leer().Equipo; equipo == "" || equipo == ajustes.EquipoIlegible {
		if err := Clear(ctx); err != nil {
			return Scope{}, err
		}
	}
	soltar, err := ajustes.Cerrojo(ctx)
	if err != nil {
		return Scope{}, err
	}
	defer soltar()
	epoca, err := ajustes.AbrirEpocaEquipo()
	return Capture(epoca), err
}

// CerrarEquipo borra lo publicado sin cuenta y su época. Lo llama la app al abrir con
// cuenta; si no hay nada de este equipo, no hace nada.
func CerrarEquipo(ctx context.Context) error {
	if ajustes.Leer().Equipo == "" {
		return nil
	}
	if err := Clear(ctx); err != nil {
		return err
	}
	return ajustes.CerrarEpocaEquipo()
}

// epocaEnCurso es la época con la que se publica ahora: la de este equipo sin cuenta o la de
// la sesión.
func epocaEnCurso() string {
	e := ajustes.Leer()
	return cmp.Or(e.Equipo, e.Epoca)
}
