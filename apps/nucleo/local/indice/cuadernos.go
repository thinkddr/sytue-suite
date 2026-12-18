// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package indice

import (
	"context"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
)

// filasDeNotas son las filas vivas de la carpeta dir de Notepads (cuadernos, notas,
// etiquetas, recordatorios…): las de su base SQLite (`local/cuadernos`), abierta en solo
// lectura, o, mientras Notepads no la haya estrenado (y pasado a ella su almacén de
// antes), las de su diario `registros.jsonl`. Las dos dan las mismas filas: la migración
// las copia tal cual. Sin ningún cerrojo y sin escribir nada.
func filasDeNotas(dir string) ([]almacen.Fila, error) {
	ctx, fin := context.WithTimeout(context.Background(), PlazoCorreo)
	defer fin()
	// El sujeto no hace falta para leer: la base solo lo usa al escribir.
	x, err := cuadernos.AbrirLectura(ctx, dir, "lector")
	if errors.Is(err, cuadernos.ErrSinMigrar) {
		return almacen.Leer(dir)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = x.Cerrar() }()
	vivas, err := x.Vivas(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]almacen.Fila, len(vivas))
	for i, f := range vivas {
		out[i] = almacen.Fila{Entidad: f.Kind, ID: f.ID, JSON: f.JSON}
	}
	return out, nil
}
