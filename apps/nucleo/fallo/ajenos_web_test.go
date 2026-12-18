// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package fallo

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"testing"
)

// conocidosDeMailWasm son los centinelas que el módulo de Mail de la web nombra
// (cmd/mail-wasm, solo js/wasm), leídos de su código: `fallo.Conocido(paquete.ErrX,
// "nombre")` → {"paquete.ErrX": "nombre"}.
func conocidosDeMailWasm(t *testing.T) map[string]string {
	t.Helper()
	fichero, err := parser.ParseFile(token.NewFileSet(), "../cmd/mail-wasm/main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	nombres := map[string]string{}
	ast.Inspect(fichero, func(n ast.Node) bool {
		llamada, ok := n.(*ast.CallExpr)
		if !ok || len(llamada.Args) != 2 {
			return true
		}
		funcion, ok := llamada.Fun.(*ast.SelectorExpr)
		if !ok || funcion.Sel.Name != "Conocido" {
			return true
		}
		if paquete, ok := funcion.X.(*ast.Ident); !ok || paquete.Name != "fallo" {
			return true
		}
		centinela, ok := llamada.Args[0].(*ast.SelectorExpr)
		if !ok {
			return true
		}
		paquete, ok := centinela.X.(*ast.Ident)
		literal, esLiteral := llamada.Args[1].(*ast.BasicLit)
		if !ok || !esLiteral {
			return true
		}
		if nombre, err := strconv.Unquote(literal.Value); err == nil {
			nombres[paquete.Name+"."+centinela.Sel.Name] = nombre
		}
		return true
	})
	return nombres
}

// Lo que la web cuenta como ajeno a lo guardado cuando lo dice el núcleo de Mail
// (`centinelasAjenos` en @sytue/offline/vault) tiene que ser lo que el núcleo nombra:
// el nativo no ofrece vaciar ante un plazo, una cancelación, el trabajo en pausa, la
// sesión que hay que renovar ni la identidad que cambió (`ajenosALoGuardado` en
// apps/fyne/cifrado), y la web tampoco debe (D16). Sin el nombre en el módulo de Mail,
// el motivo del núcleo no dice nada de la sesión y la web ofrecía vaciar el correo
// por un inicio de sesión caducado; con el nombre en el módulo y no en la web, lo
// mismo.
//
// VISTO EN ROJO (2026-12-07): sin registrarlos en cmd/mail-wasm, «el módulo de Mail no
// nombra autorizacion.ErrLoginRequired» y «el módulo de Mail no nombra
// autorizacion.ErrAuthorizationChanged»; registrados y sin añadirlos a la web, «la web
// no cuenta "sin_sesion" (de autorizacion.ErrLoginRequired) como ajeno a lo guardado»
// y lo mismo con "identidad_cambiada".
func TestLaWebCuentaComoAjenosLosCentinelasQueNombraMail(t *testing.T) {
	fuente, err := os.ReadFile("../../frontend/packages/offline/src/vault/failure-code.ts")
	if err != nil {
		t.Fatal(err)
	}
	lista := regexp.MustCompile(`const centinelasAjenos = new Set\(\[([^\]]*)\]\)`).FindSubmatch(fuente)
	if lista == nil {
		t.Fatal("failure-code.ts ya no declara centinelasAjenos")
	}
	citados := regexp.MustCompile(`'([a-z0-9_]+)'`).FindAllSubmatch(lista[1], -1)
	enLaWeb := make([]string, 0, len(citados))
	for _, citado := range citados {
		enLaWeb = append(enLaWeb, string(citado[1]))
	}
	nombrados := conocidosDeMailWasm(t)
	// Los de fábrica del paquete, que el módulo no registra: los nombra Motivo.
	ajenos := map[string]string{
		"context.Canceled":         Motivo(context.Canceled),
		"context.DeadlineExceeded": Motivo(context.DeadlineExceeded),
	}
	for _, centinela := range []string{"offline.ErrWorkPaused", "autorizacion.ErrLoginRequired", "autorizacion.ErrAuthorizationChanged"} {
		nombre, ok := nombrados[centinela]
		if !ok {
			t.Errorf("el módulo de Mail no nombra %s", centinela)
			continue
		}
		ajenos[centinela] = nombre
	}
	for centinela, nombre := range ajenos {
		if !slices.Contains(enLaWeb, nombre) {
			t.Errorf("la web no cuenta %q (de %s) como ajeno a lo guardado", nombre, centinela)
		}
	}
}
