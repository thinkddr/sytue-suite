// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package indice

import (
	"context"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// filasDeBases son las filas de las bases de la carpeta dir de Bases: las vivas de su
// base SQLite (`local/tablas`), abierta en solo lectura, o, mientras Bases no la haya
// estrenado (y pasado a ella su almacén de antes), las de su diario `registros.jsonl`.
// Las dos dan el mismo JSON de cada fila: la migración lo copia tal cual. Sin ningún
// cerrojo y sin escribir nada.
func filasDeBases(dir string) ([]almacen.Fila, error) {
	ctx, fin := context.WithTimeout(context.Background(), PlazoCorreo)
	defer fin()
	// El sujeto no hace falta para leer: la base solo lo usa al escribir.
	x, err := tablas.AbrirLectura(ctx, dir, "lector")
	if errors.Is(err, tablas.ErrSinMigrar) {
		return almacen.Leer(dir)
	}
	if err != nil {
		return nil, err
	}
	defer x.Close()
	// Lo que enseña el Hub de Bases (contenido.go): las bases, sus tablas, sus campos y
	// sus registros.
	_, filas, err := x.Vivas(ctx, "base", "table", "field", "record")
	out := make([]almacen.Fila, 0, len(filas))
	for _, f := range filas {
		out = append(out, almacen.Fila{Entidad: f.Kind, ID: f.ID, JSON: f.JSON})
	}
	return out, err
}
