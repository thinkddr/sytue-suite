// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package exportar_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/exportar"
	"git.sytue.eu/sytue/one/apps/nucleo/local/tablas"
)

// Mientras Bases no haya estrenado su base SQLite, exportar todo lleva las bases de su
// almacén de antes, sin crear la base (eso es de Bases al abrirse).
// VISTO EN ROJO (2026-12-06): sin la vuelta al almacén, «partes: [{Producto:bases …
// Err:tablas: todavía no hay base SQLite de Bases en esta carpeta}]»; y sin el caso de la
// base SQLite, TestTodoExportaCadaAppEnSuCarpeta da «partes: [calendar contacts docs
// notes photos]» (Bases, ya en SQLite, no se exportaba).
func TestTodoExportaLasBasesDelAlmacenDeAntes(t *testing.T) {
	datos := t.TempDir()
	rutas := espacio.Rutas{Datos: datos}
	rec, err := almacen.Abrir(t.Context(), rutas.Producto("bases"), "bases", sujeto)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := privateBases.New(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.Preparar(t.Context(), repo); err != nil {
		t.Fatal(err)
	}
	base, err := repo.CreateBase(t.Context(), "Tienda")
	if err != nil {
		t.Fatal(err)
	}
	tabla, err := repo.CreateTable(t.Context(), base.ID, "Pedidos")
	if err != nil {
		t.Fatal(err)
	}
	campo, err := repo.CreateField(t.Context(), tabla.ID, api.BasesNewField{Name: "Cliente", Kind: "text"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateRecord(t.Context(), tabla.ID, map[string]any{campo.ID: "Ana Núñez"}, nil); err != nil {
		t.Fatal(err)
	}
	repo.Close()
	rec.Cerrar()
	destino := t.TempDir()
	partes, err := exportar.Todo(t.Context(), exportar.Origen{Datos: datos, Sujeto: sujeto}, destino, func(p string) string { return strings.ToUpper(p[:1]) + p[1:] })
	if err != nil || len(partes) != 1 || partes[0].Producto != "bases" || partes[0].Ficheros != 1 {
		t.Fatalf("partes: %+v (%v)", partes, err)
	}
	if raw, _ := os.ReadFile(filepath.Join(destino, "Bases", "Tienda", "Pedidos.csv")); !strings.Contains(string(raw), "Ana Núñez") {
		t.Fatalf("el CSV no lleva el registro: %s", raw)
	}
	if _, err := os.Stat(filepath.Join(rutas.Producto("bases"), tablas.Fichero)); !os.IsNotExist(err) {
		t.Fatalf("exportar ha creado la base: %v", err)
	}
}
