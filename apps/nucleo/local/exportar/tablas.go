// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package exportar

import (
	"context"
	"errors"
	"os"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// exportarBases exporta en dir las bases que Bases tiene en carpeta con el mismo
// repositorio y la misma fachada que la app: las de su base SQLite (`local/tablas`),
// abierta en solo lectura, o, mientras Bases no la haya estrenado, las de su almacén de
// registros de antes, sin crear la base. hecho es falso si no hay ni lo uno ni lo otro.
func exportarBases(ctx context.Context, o Origen, carpeta, dir string) (hecho bool, err error) {
	x, err := tablas.AbrirLectura(ctx, carpeta, o.Sujeto)
	if errors.Is(err, tablas.ErrSinMigrar) {
		return exportarBasesDeAntes(ctx, o, carpeta, dir)
	}
	if err != nil {
		return true, err
	}
	repo, err := privateBases.NewSobre(x.Scope(), x)
	if err != nil {
		x.Close()
		return true, err
	}
	defer repo.Close() //nolint:contextcheck // cerrar no depende de ctx: se cierra también si ya se canceló
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return true, err
	}
	return true, basesDe(ctx, repo, dir)
}

// exportarBasesDeAntes exporta en dir las bases del almacén de registros de antes de
// carpeta. hecho es falso si no lo hay: no se crea uno vacío para exportarlo.
func exportarBasesDeAntes(ctx context.Context, o Origen, carpeta, dir string) (hecho bool, err error) {
	if !almacen.EsAlmacen(carpeta) {
		return false, nil
	}
	rec, err := almacen.Abrir(ctx, carpeta, "bases", o.Sujeto)
	if err != nil {
		return true, err
	}
	defer rec.Cerrar() //nolint:contextcheck // cerrar (y compactar) lleva su propio plazo: se cierra también si ctx ya se canceló
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return true, err
	}
	return true, conRepositorio(ctx, rec.Config, privateBases.New, func(repo *privateBases.Repository) error {
		return basesDe(ctx, repo, dir)
	})
}

// basesDe exporta en dir las bases de repo por la fachada de la app (Bases).
func basesDe(ctx context.Context, repo *privateBases.Repository, dir string) error {
	fachada, err := api.NewBases(sinRed, nil, nil).WithPrivateData(repo)
	if err != nil {
		return err
	}
	return Bases(ctx, fachada, dir)
}
