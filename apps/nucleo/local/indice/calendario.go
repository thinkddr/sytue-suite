// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package indice

import (
	"context"
	"encoding/json"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/model"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almanaque"
)

// filasDeCalendario son las filas de los calendarios de la carpeta dir de Calendar: las
// del almanaque SQLite (`local/almanaque`), abierto en solo lectura, o, mientras Calendar
// no lo haya estrenado (y pasado a él su almacén de antes), las de los agregados de su
// diario `registros.jsonl`. Las dos dan las mismas filas: la migración las copia tal cual.
// Sin ningún cerrojo y sin escribir nada.
func filasDeCalendario(dir string) ([]model.Row, error) {
	ctx, fin := context.WithTimeout(context.Background(), PlazoCorreo)
	defer fin()
	// El sujeto no hace falta para leer: la base solo lo usa al escribir.
	x, err := almanaque.AbrirLectura(ctx, dir, "lector")
	if errors.Is(err, almanaque.ErrSinMigrar) {
		return filasDelAlmacen(dir)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = x.Cerrar() }()
	c, err := x.Leer(ctx)
	return c.Filas, err
}

// filasDelAlmacen son las filas de los agregados del diario de Calendar en dir (lo que
// se lea aunque falle a medias, con el fallo).
func filasDelAlmacen(dir string) ([]model.Row, error) {
	fs, err := almacen.Leer(dir)
	var out []model.Row
	for _, f := range fs {
		var a agregado
		if json.Unmarshal(f.JSON, &a) != nil {
			continue
		}
		for _, r := range a.Rows {
			out = append(out, model.Row{Kind: r.Kind, ID: r.ID, JSON: r.JSON})
		}
	}
	return out, err
}
