// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package tablas

import (
	"context"
	"database/sql"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
)

// # Borrar lo de antes de la migración
//
// Pasado Bases a la base, el almacén de registros de antes se queda en la carpeta, sin
// tocar (migrar.go), hasta que la persona lo borre desde Ajustes → Datos de Sytue Office.
// Desde la marca nadie lo lee ni lo escribe (Bases y el Hub leen la base), así que se
// borra lo suyo (`almacen.Restos`: su diario, el diario transitorio del motor, el
// origen…) y, de `objetos/` —que es de los dos—, SOLO los ficheros que no cita Bases: lo
// que solo citaba el almacén de antes (los contenidos grandes del motor, los adjuntos ya
// borrados) y lo que un corte dejó sin citar. La base, sus ficheros y la actividad de
// cada base (`actividad.jsonl`), nunca.
//
// Solo con la migración hecha y comprobada (la marca, con la huella de las filas que se
// comprobó), con nadie usando el almacén (su cerrojo exclusivo) y, en `objetos/`, con el
// cerrojo de escritura de la base: qué se borra se decide y se borra dentro de una
// transacción de escritura, así que Bases abierto no puede estar citando a la vez un
// fichero que se borra. Es lo mismo que en la fototeca de Photos.

// ErrEnUso: alguien tiene abierto el almacén de antes (una copia de Bases de antes); no
// se borra nada.
var ErrEnUso = errors.New("tablas: el almacén de antes está abierto en otra app")

// MedirAntes dice si las tablas de dir se pasaron del almacén de antes (y se comprobó) y
// cuánto ocupa lo que queda de él: lo que BorrarAntes quitaría. Sin migración, Migrada
// es falso y no se mide nada. Solo lee.
func MedirAntes(ctx context.Context, dir string) (almacen.Antes, error) {
	x, ok, err := migradaDeRegistros(ctx, dir)
	if err != nil || !ok {
		return almacen.Antes{}, err
	}
	defer x.Close()
	a := almacen.Antes{Migrada: true}
	rutas, err := almacen.Restos(dir)
	if err != nil {
		return a, err
	}
	if a.Ficheros, a.Bytes, err = almacen.Medir(rutas...); err != nil {
		return a, err
	}
	vivos, err := citados(ctx, x.leer, false)
	if err != nil {
		return a, err
	}
	deAntes, err := conjunto(ctx, x.leer, sqlDeAntes)
	if err != nil {
		return a, err
	}
	n, b, err := x.barrerCarpeta(ctx, vivos, deAntes, false)
	a.Ficheros += n
	a.Bytes += b
	return a, err
}

// BorrarAntes borra de la carpeta dir lo que queda del almacén de antes (ver arriba) y
// dice cuánto se fue. Sin la migración comprobada, ErrSinMigrar; con el almacén abierto
// en otra app, ErrEnUso; y en los dos casos no toca nada. Si algo no se puede borrar
// sigue con lo demás y lo dice; lo que quede se puede borrar otra vez.
func BorrarAntes(ctx context.Context, dir string) (almacen.Antes, error) {
	lectura, ok, err := migradaDeRegistros(ctx, dir)
	if err != nil {
		return almacen.Antes{}, err
	}
	if !ok {
		return almacen.Antes{}, ErrSinMigrar
	}
	lectura.Close()
	hecho := almacen.Antes{Migrada: true}
	rutas, err := almacen.Restos(dir)
	if err != nil {
		return hecho, err
	}
	if len(rutas) > 0 {
		soltar, err := almacen.CerrojoExclusivo(dir)
		if err != nil {
			return hecho, ErrEnUso
		}
		hecho.Ficheros, hecho.Bytes, err = almacen.Borrar(rutas...)
		soltar()
		almacen.QuitarCerrojo(dir)
		if err != nil {
			// Lo que queda del almacén aún puede citar sus ficheros: se dejan.
			return hecho, err
		}
	}
	// De objetos/, lo que no cita Bases, con el cerrojo de escritura de la base. La base
	// ya existe y está migrada: abrirla no crea ni migra nada.
	x, err := abrirBase(ctx, dir, Alcance("lector"))
	if err != nil {
		return hecho, err
	}
	defer x.Close()
	err = x.tx(ctx, func(tx *sql.Tx) error {
		deAntes, err := conjunto(ctx, tx, sqlDeAntes)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM de_antes`); err != nil {
			return err
		}
		vivos, err := citados(ctx, tx, false)
		if err != nil {
			return err
		}
		n, b, err := x.barrerCarpeta(ctx, vivos, deAntes, true)
		hecho.Ficheros += n
		hecho.Bytes += b
		return err
	})
	return hecho, err
}

// migradaDeRegistros abre en solo lectura las tablas de dir y dice si tienen la marca de
// haber pasado a ellas un almacén de registros, con la huella de lo que se comprobó. Con
// ok, quien llama las cierra.
func migradaDeRegistros(ctx context.Context, dir string) (*Tablas, bool, error) {
	x, err := AbrirLectura(ctx, dir, "lector")
	if errors.Is(err, ErrSinMigrar) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	inf, ok, err := x.Migracion(ctx)
	if err != nil || !ok || inf.Origen != "registros" || inf.Huella == "" {
		x.Close()
		return nil, false, err
	}
	return x, true, nil
}
