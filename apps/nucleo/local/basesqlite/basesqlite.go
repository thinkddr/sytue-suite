// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package basesqlite abre las bases SQLite de Sytue Office: la libreta (Contacts), el
// almanaque (Calendar), los cuadernos (Notepads), las tablas (Bases) y la fototeca
// (Photos), y lo que leen de ellas las demás apps (el Hub, «Exportar todo»).
//
// Eran cinco copias del mismo bloque y ya se habían separado por donde nadie miraba: la
// fototeca nacía con los permisos que diera el sistema (0644 con la umask de siempre) y
// sin secure_delete, mientras las otras cuatro nacían 0600 y con él. Lo que hay aquí está
// una sola vez:
//
//   - El fichero se crea 0600 ANTES de abrirlo, y se deja 0600 si ya estaba
//     (PrepararFichero): SQLite crea el diario (-wal) y su índice (-shm) con los permisos
//     de la base, así que es la única forma de que los tres sean solo de la persona
//     (docs/security.md, la tabla de la edición). La carpeta, 0700.
//   - El escritor (Escritor): WAL, para que otra app lea mientras esta escribe; BEGIN
//     IMMEDIATE, una escritura a la vez también entre procesos; synchronous FULL, lo
//     confirmado sobrevive a un corte de luz; y secure_delete, lo que una edición
//     sustituye o borra se sobrescribe con ceros en la base. Lo de antes sigue en el
//     diario hasta que se vacía: Contacts, Calendar, Notepads, Bases y Photos lo vacían
//     poco después de escribir (`almacen.Vaciado`).
//   - El lector de la misma app (Lector, `query_only`) y el de otra app (Lectura,
//     `mode=ro`): ninguno de los dos puede escribir, y el segundo tampoco crea nada si la
//     base no está.
//   - La dirección del fichero (Direccion): escapada, porque la carpeta de datos la elige
//     la persona y puede llamarse «Fotos #1» o «100%»; y en Windows con la unidad detrás
//     de tres barras («file:///C:/…»): con dos, «C:» es la autoridad de la dirección y
//     SQLite no abre la base.
//
// Lo que es de cada base se queda en su paquete: su esquema, sus subcarpetas, cuántas
// conexiones abre (Escritura) y cuánto espera quien la lee desde fuera.
package basesqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3" // el motor de SQLite de las bases de la edición
)

const (
	// escritor son las opciones del escritor (ver el paquete).
	escritor = "_journal_mode=WAL&_busy_timeout=10000&_txlock=immediate&_synchronous=FULL&_secure_delete=true"
	// lector son las del lector de la misma app: en WAL no espera al escritor, y
	// `query_only` hace que SQLite no le deje escribir.
	lector = "_busy_timeout=10000&_query_only=true"
)

// ErrSinBase: en esa ruta no hay una base que leer (Lectura). Es también fs.ErrNotExist.
var ErrSinBase = fmt.Errorf("basesqlite: no hay base: %w", fs.ErrNotExist)

// Direccion es la dirección (URI) con la que SQLite abre el fichero ruta con esas
// opciones, escapada.
func Direccion(ruta, opciones string) string {
	if abs, err := filepath.Abs(ruta); err == nil {
		ruta = abs
	}
	return direccion(filepath.ToSlash(ruta), opciones)
}

// direccion es Direccion de una ruta absoluta ya con barras normales. En Windows empieza
// por la unidad («C:/…»): sin una barra delante, «file://C:/…» tiene «C:» de autoridad y
// SQLite no la abre; «file:///C:/…» es como la escribe SQLite.
func direccion(ruta, opciones string) string {
	if !strings.HasPrefix(ruta, "/") {
		ruta = "/" + ruta
	}
	return (&url.URL{Scheme: "file", Path: ruta, RawQuery: opciones}).String()
}

// PrepararFichero deja el fichero ruta solo para la persona antes de abrirlo como base:
// su carpeta, si falta, 0700; el fichero, si falta, vacío y 0600 (SQLite lo toma por una
// base nueva); y si ya estaba, 0600. Si no se pueden cambiar los permisos de uno que ya
// estaba (no es suyo, el sistema de ficheros no los tiene), se sigue: la base se abre
// igual.
func PrepararFichero(ruta string) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(ruta, os.O_RDWR|os.O_CREATE, 0o600) //nolint:gosec // G304: la carpeta de datos de la edición
	if err != nil {
		return err
	}
	_ = f.Close()
	if err := os.Chmod(ruta, 0o600); err != nil {
		slog.Debug("basesqlite: no se pudieron ajustar los permisos de la base", "ruta", ruta, "error", err)
	}
	return nil
}

// Escritura son las opciones de Escritor.
type Escritura struct {
	// Conexiones es cuántas abre el escritor; con 0, una. Con una, las escrituras del
	// proceso van en fila y se lee aparte (Lector). Photos abre varias y lee y escribe
	// por ellas: sus escrituras las pone en fila el cerrojo de SQLite.
	Conexiones int
}

// Escritor abre (o crea) la base del fichero ruta para escribir en ella (ver el paquete)
// y ejecuta esquema, si no es vacío. Si algo falla no queda nada abierto.
func Escritor(ctx context.Context, ruta, esquema string, e Escritura) (*sql.DB, error) {
	if err := PrepararFichero(ruta); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", Direccion(ruta, escritor))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(max(e.Conexiones, 1))
	if esquema != "" {
		if _, err := db.ExecContext(ctx, esquema); err != nil {
			_ = db.Close()
			return nil, err
		}
	}
	return db, nil
}

// Lector abre para leer, desde la misma app, la base de ruta que esa app escribe con
// Escritor: cuatro conexiones que en WAL no esperan al escritor y no pueden escribir.
func Lector(ruta string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", Direccion(ruta, lector))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	return db, nil
}

// Abrir abre (o crea) la base de ruta para la app que la escribe: su escritor, de una
// conexión, con esquema (Escritor), y su lector (Lector). Si algo falla no queda nada
// abierto.
func Abrir(ctx context.Context, ruta, esquema string) (escribir, leer *sql.DB, err error) {
	escribir, err = Escritor(ctx, ruta, esquema, Escritura{})
	if err != nil {
		return nil, nil, err
	}
	if leer, err = Lector(ruta); err != nil {
		_ = escribir.Close()
		return nil, nil, err
	}
	return escribir, leer, nil
}

// Lectura abre en SOLO LECTURA la base de ruta para otra app que no la escribe (el Hub,
// «Exportar todo»): no crea nada, no escribe nada y, en WAL, lee lo último que confirmó
// la app que la escribe sin esperarla. espera es lo más que aguarda una consulta a una
// base ocupada y conexiones, cuántas abre. ErrSinBase si en ruta no hay un fichero.
func Lectura(ruta string, espera time.Duration, conexiones int) (*sql.DB, error) {
	if fi, err := os.Stat(ruta); err != nil || !fi.Mode().IsRegular() {
		return nil, errors.Join(ErrSinBase, err)
	}
	db, err := sql.Open("sqlite3", Direccion(ruta, fmt.Sprintf("mode=ro&_busy_timeout=%d", espera.Milliseconds())))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(max(conexiones, 1))
	return db, nil
}
