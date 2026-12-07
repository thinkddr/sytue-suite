// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package indice_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/indice"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// basesDeLaApp son las dos maneras en que Bases deja sus bases en dir, abiertas
// escribiendo (la app está en marcha): su base SQLite y el almacén de antes.
var basesDeLaApp = map[string]func(t *testing.T, dir string) *bases.Repository{
	"en SQLite": func(t *testing.T, dir string) *bases.Repository {
		t.Helper()
		repo, err := tablas.AbrirRepositorio(t.Context(), dir, "instalacion", tablas.Opciones{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(repo.Close)
		return repo
	},
	"en el almacén de antes": func(t *testing.T, dir string) *bases.Repository {
		t.Helper()
		rec, err := almacen.Abrir(t.Context(), dir, "bases", "instalacion")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(rec.Cerrar)
		repo, err := bases.New(rec.Config)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(repo.Close)
		if err := almacen.Preparar(t.Context(), repo); err != nil {
			t.Fatal(err)
		}
		return repo
	},
}

// El Hub encuentra las bases, sus tablas y sus registros (no lo borrado) en la base
// SQLite de Bases y, mientras Bases no la haya estrenado, en el almacén de antes; y
// leer la base no escribe en ella.
// VISTO EN ROJO (2026-12-06): leyendo solo el almacén, como antes, con Bases en SQLite
// «lo de la base = map[]»; y sin leer el almacén cuando no hay base SQLite, lo mismo en
// el almacén de antes.
func TestElHubLeeLasBases(t *testing.T) {
	for donde, abrir := range basesDeLaApp {
		t.Run(donde, func(t *testing.T) {
			ctx := t.Context()
			datos := t.TempDir()
			dir := filepath.Join(datos, "Datos", "bases")
			repo := abrir(t, dir)
			base, err := repo.CreateBase(ctx, "Obras")
			if err != nil {
				t.Fatal(err)
			}
			tabla, err := repo.CreateTable(ctx, base.ID, "Gremios")
			if err != nil {
				t.Fatal(err)
			}
			nombre, err := repo.CreateField(ctx, tabla.ID, api.BasesNewField{Name: "Nombre", Kind: "text"})
			if err != nil {
				t.Fatal(err)
			}
			r, err := repo.CreateRecord(ctx, tabla.ID, map[string]any{nombre.ID: "Electricista Sur"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			borrada, err := repo.CreateBase(ctx, "Obras tiradas")
			if err != nil {
				t.Fatal(err)
			}
			if err := repo.DeleteBase(ctx, borrada.ID); err != nil {
				t.Fatal(err)
			}
			if donde == "en SQLite" {
				// Bases vacía su diario poco después de escribir: eso es de Bases, no
				// del Hub, y se espera a que pase antes de mirar.
				esperarAlDiario(t, filepath.Join(dir, tablas.Fichero+"-wal"))
			}
			antes := fechasEn(t, dir)

			s := indice.Leer(datos)
			if s.Fallos["bases"] != nil {
				t.Fatal(s.Fallos)
			}
			// «obras» está en el nombre de la base y en el detalle de su tabla y de su
			// registro; la base borrada no sale.
			porClase := map[string]indice.Elemento{}
			for _, e := range s.Buscar("obras", 10) {
				porClase[e.Clase] = e
			}
			if len(porClase) != 3 || porClase[indice.Base].ID != base.ID || porClase[indice.Tabla].ID != base.ID+"/"+tabla.ID ||
				porClase[indice.Registro].ID != base.ID+"/"+tabla.ID+"/"+r.ID || porClase[indice.Registro].Titulo != "Electricista Sur" {
				t.Fatalf("lo de la base = %+v", porClase)
			}
			if got := s.Buscar("tiradas", 5); len(got) != 0 {
				t.Fatalf("encuentra una base borrada: %+v", got)
			}
			if despues := fechasEn(t, dir); despues != antes {
				t.Fatalf("leer ha cambiado la carpeta de Bases:\n%s\n%s", antes, despues)
			}
		})
	}
}

// fechasEn son las entradas de dir con su fecha y su modo, menos el `-shm` de la base,
// que escribe todo lector (TestElHubNoEscribeEnLasCarpetasDeOtrasApps).
func fechasEn(t *testing.T, dir string) string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || strings.HasSuffix(ruta, "-shm") {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, ruta+" "+info.ModTime().String()+" "+info.Mode().String())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(out, "\n")
}
