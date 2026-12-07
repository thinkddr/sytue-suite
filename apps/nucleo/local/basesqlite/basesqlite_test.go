// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package basesqlite

import (
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const esquemaDePrueba = `CREATE TABLE IF NOT EXISTS t (x TEXT)`

// soloDeLaPersona falla si la base de ruta, su diario o su índice no están, o si no son
// 0600.
func soloDeLaPersona(t *testing.T, ruta string) {
	t.Helper()
	for _, f := range []string{ruta, ruta + "-wal", ruta + "-shm"} {
		fi, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("%s es %v", filepath.Base(f), fi.Mode().Perm())
		}
	}
}

// La base, su diario (-wal) y su índice (-shm) son solo de la persona: la nueva y la que
// ya estaba con los permisos de antes.
// VISTO EN ROJO (2026-12-06): sin PrepararFichero, «nueva.sqlite es -rw-r--r--», y lo
// mismo sus -wal y -shm y los tres de vieja.sqlite; sin el Chmod, «vieja.sqlite es
// -rw-r--r--» y lo mismo sus -wal y -shm.
func TestLaBaseYSuDiarioSonSoloDeLaPersona(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sin permisos de Unix")
	}
	nueva := filepath.Join(t.TempDir(), "datos", "nueva.sqlite")
	vieja := filepath.Join(t.TempDir(), "vieja.sqlite")
	if err := os.WriteFile(vieja, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(vieja, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, ruta := range []string{nueva, vieja} {
		escribir, leer, err := Abrir(t.Context(), ruta, esquemaDePrueba)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := escribir.ExecContext(t.Context(), `INSERT INTO t VALUES ('hola')`); err != nil {
			t.Fatal(err)
		}
		soloDeLaPersona(t, ruta)
		_ = leer.Close()
		_ = escribir.Close()
	}
	if fi, err := os.Stat(filepath.Dir(nueva)); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("la carpeta de la base: %v %v", fi.Mode().Perm(), err)
	}
}

// Ni el lector de la app que escribe la base ni el de otra app pueden escribir en ella; y
// el de otra app, sin base, falla antes de abrir nada.
// VISTO EN ROJO (2026-12-06): sin `_query_only` en el lector ni `mode=ro` en Lectura,
// «el lector de la app ha escrito» y «el de otra app ha escrito»; sin mirar antes si
// está el fichero, «sin base: <nil>».
func TestLosLectoresNoEscriben(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "base.sqlite")
	escribir, leer, err := Abrir(t.Context(), ruta, esquemaDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer escribir.Close()
	defer leer.Close()
	if _, err := escribir.ExecContext(t.Context(), `INSERT INTO t VALUES ('del escritor')`); err != nil {
		t.Fatal(err)
	}
	otra, err := Lectura(ruta, time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer otra.Close()
	lectores := []struct {
		nombre string
		db     *sql.DB
	}{{"el lector de la app", leer}, {"el de otra app", otra}}
	for _, l := range lectores {
		var x string
		if err := l.db.QueryRowContext(t.Context(), `SELECT x FROM t WHERE x = 'del escritor'`).Scan(&x); err != nil {
			t.Fatalf("%s no lee lo confirmado: %v", l.nombre, err)
		}
		if _, err := l.db.ExecContext(t.Context(), `INSERT INTO t VALUES (?)`, l.nombre); err == nil {
			t.Errorf("%s ha escrito", l.nombre)
		}
	}
	if _, err := Lectura(filepath.Join(t.TempDir(), "no.sqlite"), time.Second, 1); !errors.Is(err, ErrSinBase) || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("sin base: %v", err)
	}
}

// En Windows la ruta empieza por la unidad, y SQLite tiene que tomarla por una ruta, no
// por la autoridad de la dirección. La prueba corre en cualquier sistema: SQLite lee la
// dirección igual en todos. (Las cinco bases se abrían antes sin la barra de delante.)
// VISTO EN ROJO (2026-12-06): sin la barra de delante, «la dirección es
// file://C:/Users/ana/Sytue%20Office/Datos/photos/fototeca.sqlite?mode=ro» y «SQLite no
// la toma por una ruta: invalid uri authority: C:».
func TestLaUnidadDeWindowsNoEsUnaAutoridad(t *testing.T) {
	d := direccion("C:/Users/ana/Sytue Office/Datos/photos/fototeca.sqlite", "mode=ro")
	if d != "file:///C:/Users/ana/Sytue%20Office/Datos/photos/fototeca.sqlite?mode=ro" {
		t.Errorf("la dirección es %s", d)
	}
	db, err := sql.Open("sqlite3", d)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.PingContext(t.Context()); err == nil || strings.Contains(err.Error(), "authority") {
		t.Errorf("SQLite no la toma por una ruta: %v", err)
	}
}

// La carpeta de datos la elige la persona: una base dentro de «Fotos #1 al 100% ¿?» se
// crea ahí, no en lo que quede de la ruta antes de la almohadilla o la interrogación.
// VISTO EN ROJO (2026-12-06): con la dirección sin escapar («file:» + ruta), «la base no
// está donde se pidió: su fichero está vacío» y «ha creado "Fotos " al lado».
func TestUnaCarpetaConCualquierNombre(t *testing.T) {
	raiz := t.TempDir()
	ruta := filepath.Join(raiz, "Fotos #1 al 100% ¿?", "base.sqlite")
	db, err := Escritor(t.Context(), ruta, esquemaDePrueba, Escritura{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO t VALUES ('aquí')`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	fi, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() == 0 {
		t.Error("la base no está donde se pidió: su fichero está vacío")
	}
	es, err := os.ReadDir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		if e.Name() != filepath.Base(filepath.Dir(ruta)) {
			t.Errorf("ha creado %q al lado", e.Name())
		}
	}
}
