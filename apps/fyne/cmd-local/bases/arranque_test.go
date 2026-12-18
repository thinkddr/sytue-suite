// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build edicionlocal

package main

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/local/prueba"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// TestRecienInstaladaNoAbreNingunaConexion monta este `main`, recién instalado, en el
// driver de pruebas de Fyne: pinta su pantalla inicial sin intentar ni una conexión de
// red y sin tocar las carpetas de la edición conectada (R-RED, R-CONVIVE; ver
// `local/prueba.Arrancar`). Con la etiqueta de la edición: sin ella `local.Abrir` no
// arranca (D-02).
func TestRecienInstaladaNoAbreNingunaConexion(t *testing.T) {
	prueba.Arrancar(t, "bases", main)
}

// basesDeAntes deja en dir las bases como las dejaban las versiones de antes de la base
// SQLite (el almacén de registros): una base con una tabla y un registro.
func basesDeAntes(t *testing.T, dir, sujeto string) {
	t.Helper()
	ctx := t.Context()
	rec, err := almacen.Abrir(ctx, dir, "bases", sujeto)
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Cerrar()
	repo, err := privateBases.New(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if err := almacen.Preparar(ctx, repo); err != nil {
		t.Fatal(err)
	}
	b, err := repo.CreateBase(ctx, "Tienda")
	if err != nil {
		t.Fatal(err)
	}
	tabla, err := repo.CreateTable(ctx, b.ID, "Clientes")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateRecord(ctx, tabla.ID, nil, nil); err != nil {
		t.Fatal(err)
	}
}

// TestAbreLasBasesDeAntes: con las bases de una versión de antes en su carpeta, el `main`
// de verdad las pasa a la base SQLite (enseñando cómo va) y las abre, sin red y pintando
// su pantalla como recién instalada; el almacén de antes se queda donde estaba.
// VISTO EN ROJO (2026-12-06): con el `main` de antes (sobre `l.Almacen`), «la app no ha
// pasado las bases a la base SQLite: tablas: todavía no hay base SQLite de Bases en esta
// carpeta».
func TestAbreLasBasesDeAntes(t *testing.T) {
	var dir string
	prueba.Arrancar(t, "bases", func() {
		e, err := espacio.Abrir("")
		if err != nil {
			t.Fatal(err)
		}
		dir = e.Rutas.Producto("bases")
		basesDeAntes(t, dir, e.ID)
		main()
	})
	x, err := tablas.AbrirLectura(t.Context(), dir, "lector")
	if err != nil {
		t.Fatal("la app no ha pasado las bases a la base SQLite:", err)
	}
	defer x.Close()
	inf, ok, err := x.Migracion(t.Context())
	if err != nil || !ok || inf.Origen != "registros" || inf.Filas["base"] != 1 || inf.Filas["record"] != 1 {
		t.Fatalf("la marca de la migración: %+v %v %v", inf, ok, err)
	}
	if !almacen.EsAlmacen(dir) {
		t.Error("la migración se ha llevado el almacén de antes")
	}
}
