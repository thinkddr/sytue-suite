// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package exportar

import (
	"context"
	"errors"
	"os"

	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
)

// exportarCuadernos exporta en dir, si p es Notepads, sus cuadernos SQLite de la carpeta
// almacenDir (`local/cuadernos`), abiertos en solo lectura y con el mismo repositorio que
// usa la app. hay es falso para las demás apps y mientras Notepads no los haya estrenado:
// entonces lo que hay que exportar sigue en su almacén de registros de antes, y quien
// llama va a él.
func exportarCuadernos(ctx context.Context, p, almacenDir, sujeto, dir string) (hay bool, err error) {
	if p != "notes" {
		return false, nil
	}
	x, err := cuadernos.AbrirLectura(ctx, almacenDir, sujeto)
	if errors.Is(err, cuadernos.ErrSinMigrar) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	repo, err := x.Repositorio()
	if err != nil {
		return true, err
	}
	defer repo.Close() //nolint:contextcheck // cerrar no depende de ctx: se cierra también si ya se canceló
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return true, err
	}
	return true, Cuadernos(ctx, repo, dir)
}
