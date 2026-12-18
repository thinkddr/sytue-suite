// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// anfitrionesOcultos son las vistas de registros que montan un producto que no es el
// suyo y por eso no sueltan su fuente: la agenda de One (Calendar) y su actividad
// (Notes, Bases y el ERP), y la libreta de Mail (Contacts). Soltar borra lo escrito en
// Matrix, y esa decisión se toma en la app del producto, donde se ve lo que se pierde.
var anfitrionesOcultos = map[string]int{"hub": 2, "mail": 1}

// TestLasAppsDeRegistrosOfrecenSoltarLaFuente: sin Matrix (ADR 0091), una app de
// registros con la fuente fuera de `legacy` enseña la fuente retenida, y la única
// salida es soltarla. Sin `Soltar`, la vista dice «abre la app a la que pertenecen»:
// es lo que toca en un anfitrión oculto y un callejón sin salida en la app del propio
// producto. Se cuenta, por app, cada `cifrado.AplicacionRegistrosConfig` sin `Soltar`
// de lo que monta (su `cmd` y su sección), y se compara por igualdad con los ocultos.
//
// VISTO EN ROJO (2026-12-06) con la sección de Photos tal como estaba, sin `Soltar`:
// «vistas de registros sin Soltar: map[hub:2 mail:1 photos:1]; solo pueden ser los
// anfitriones ocultos map[hub:2 mail:1]».
func TestLasAppsDeRegistrosOfrecenSoltarLaFuente(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "cmd", "*"))
	if err != nil {
		t.Fatal(err)
	}
	sinSoltar := map[string]int{}
	vistas := 0
	for _, dir := range dirs {
		app := filepath.Base(dir)
		for _, ruta := range ficherosDeApp(t, app) {
			texto, err := os.ReadFile(ruta)
			if err != nil {
				t.Fatal(err)
			}
			f, err := parser.ParseFile(token.NewFileSet(), ruta, texto, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok || !esConfigDeRegistros(lit.Type) {
					return true
				}
				vistas++
				for _, elt := range lit.Elts {
					if campo, ok := elt.(*ast.KeyValueExpr); ok {
						if nombre, ok := campo.Key.(*ast.Ident); ok && nombre.Name == "Soltar" {
							return true
						}
					}
				}
				sinSoltar[app]++
				return true
			})
		}
	}
	// Once apps de registros, más los tres anfitriones ocultos: si salen menos, el
	// recorrido dejó de encontrarlas (otro nombre, otra carpeta) y no vigila nada.
	if vistas < 14 {
		t.Fatalf("solo %d vistas de registros; con las ocultas son catorce", vistas)
	}
	if !maps.Equal(sinSoltar, anfitrionesOcultos) {
		t.Errorf("vistas de registros sin Soltar: %v; solo pueden ser los anfitriones ocultos %v", sinSoltar, anfitrionesOcultos)
	}
}

// esConfigDeRegistros: `cifrado.AplicacionRegistrosConfig[R]`.
func esConfigDeRegistros(tipo ast.Expr) bool {
	indice, ok := tipo.(*ast.IndexExpr)
	return ok && expresion(indice.X) == "cifrado.AplicacionRegistrosConfig"
}
