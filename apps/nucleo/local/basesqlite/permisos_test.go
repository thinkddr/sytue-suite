// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package basesqlite_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almanaque"
	"git.sytue.eu/sytue/one/apps/nucleo/local/correo"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/local/fototeca"
	"git.sytue.eu/sytue/one/apps/nucleo/local/libreta"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// cerrarCon cierra lo que se cierra con un Cerrar en vez de un Close.
type cerrarCon func()

func (c cerrarCon) Close() { c() }

// Las bases de la edición, abiertas como las abre su app, dejan la base, su diario
// (-wal) y su índice (-shm) solo para la persona.
// VISTO EN ROJO (2026-12-06): con la fototeca de antes, «fototeca.sqlite es -rw-r--r--»,
// y lo mismo sus -wal y -shm; sin PrepararFichero, las cinco igual («libreta.sqlite es
// -rw-r--r--»…); con el ERP y el índice de Mail de antes, «erp.sqlite es -rw-r--r--» e
// «indice.sqlite es -rw-r--r--», y lo mismo sus -wal y -shm.
func TestLasBasesDeLaEdicionSonSoloDeLaPersona(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sin permisos de Unix")
	}
	const sujeto = "instalacion-prueba"
	type cerrable interface{ Close() }
	bases := []struct {
		fichero string
		abrir   func(context.Context, string) (cerrable, error)
	}{
		{libreta.Fichero, func(ctx context.Context, dir string) (cerrable, error) { return libreta.Abrir(ctx, dir, sujeto) }},
		{almanaque.Fichero, func(ctx context.Context, dir string) (cerrable, error) { return almanaque.Abrir(ctx, dir, sujeto) }},
		{cuadernos.Fichero, func(ctx context.Context, dir string) (cerrable, error) { return cuadernos.Abrir(ctx, dir, sujeto) }},
		{tablas.Fichero, func(ctx context.Context, dir string) (cerrable, error) { return tablas.Abrir(ctx, dir, sujeto) }},
		{fototeca.Fichero, func(ctx context.Context, dir string) (cerrable, error) {
			return fototeca.Abrir(ctx, dir, sujeto, fototeca.Opciones{})
		}},
		{erp.Fichero, func(_ context.Context, dir string) (cerrable, error) {
			cat, _, err := erp.Cargar()
			if err != nil {
				return nil, err
			}
			a, err := erp.Abrir(dir, cat)
			if err != nil {
				return nil, err
			}
			return cerrarCon(func() { _ = a.Cerrar() }), nil
		}},
		{correo.FicheroIndice, func(_ context.Context, dir string) (cerrable, error) {
			b, err := correo.Abrir(dir, nil, correo.Red{})
			if err != nil {
				return nil, err
			}
			return cerrarCon(b.Cerrar), nil
		}},
	}
	for _, b := range bases {
		t.Run(b.fichero, func(t *testing.T) {
			dir := t.TempDir()
			x, err := b.abrir(t.Context(), dir)
			if err != nil {
				t.Fatal(err)
			}
			defer x.Close()
			ruta := filepath.Join(dir, b.fichero)
			for _, f := range []string{ruta, ruta + "-wal", ruta + "-shm"} {
				fi, err := os.Stat(f)
				if err != nil {
					t.Fatal(err)
				}
				if fi.Mode().Perm() != 0o600 {
					t.Errorf("%s es %v", filepath.Base(f), fi.Mode().Perm())
				}
			}
		})
	}
}
