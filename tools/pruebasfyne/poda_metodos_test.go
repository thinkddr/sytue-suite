// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pruebasfyne

import (
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// LA PODA DE MÉTODOS. Go quita de un ejecutable los métodos que nadie usa, salvo que algo de
// lo enlazado llame a uno por su nombre: entonces los deja todos, de todos los tipos. En estas
// apps son unos 10 MB en cada una, y se pierden en silencio con un solo import o una sola
// llamada, sin que falle nada. Las dos pruebas miran las dos puertas que había abiertas.

// podaPlantillas son los paquetes que importan text/template o html/template en cada árbol de
// apps y no estorban: el enlazador tira la plantilla porque ninguna app llega a la función que
// la usa. Quien añada uno mira antes que siga sin estar en el binario, donde los nombres de
// función quedan aunque se recorte: `grep -ac 'text/template\.(\*state)' <app>` da 0.
var podaPlantillas = map[string][]string{
	"cmd": {
		// El ERP sin cuenta (ADR 0116) imprime sus facturas como el de Office, abajo.
		"git.sytue.eu/sytue/one/apps/nucleo/erp/efactura",
		"github.com/livekit/protocol/logger",
		"github.com/nicksnyder/go-i18n/v2/i18n",
		"github.com/nicksnyder/go-i18n/v2/i18n/template",
		"html/template",
	},
	"cmd-local": {
		// El ERP de Office imprime sus facturas con html/template, que escapa lo que escribe el
		// cliente: es el único que sí la lleva, y ahí vale lo que pesa ([podaConFacturas]).
		"git.sytue.eu/sytue/one/apps/nucleo/erp/efactura",
		"github.com/nicksnyder/go-i18n/v2/i18n",
		"github.com/nicksnyder/go-i18n/v2/i18n/template",
		"html/template",
	},
}

// podaConFacturas es la única app de cada árbol que lleva html/template: el ERP.
const podaConFacturas = "erp"

// podaEtiquetas son las etiquetas con las que `empaquetar.sh` compila ese árbol.
func podaEtiquetas(t *testing.T, d empaquetarRutas, arbol string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^ETIQUETAS_BASE=(\S+)$`).FindStringSubmatch(guiontest.Leer(t, d.guion))
	if m == nil {
		t.Fatal("empaquetar.sh ya no fija ETIQUETAS_BASE en una línea suya")
	}
	if arbol == "cmd-local" {
		return m[1] + ",edicionlocal"
	}
	return m[1]
}

// TestNingunaAppLlevaPlantillas: text/template llama a métodos por su nombre, y html/template
// va encima. Fyne la llevaba en sus traducciones hasta la etiqueta `no_text_template` del fork.
//
// VISTO EN ROJO quitando `no_text_template` de ETIQUETAS_BASE, e importando text/template desde
// apps/fyne/ui. Y (2026-12-29) importando erp/efactura desde apps/fyne/secciones/notes.
func TestNingunaAppLlevaPlantillas(t *testing.T) {
	t.Parallel()
	d := empaquetarDirs(t)
	listar := func(t *testing.T, args ...string) []string {
		t.Helper()
		r := guiontest.Ejecutar(t, guiontest.Opciones{Dir: d.fyne, Env: []string{"CGO_ENABLED=1"}}, "go", append([]string{"list"}, args...)...)
		if r.Codigo != 0 {
			t.Fatalf("go list: %d\n%s", r.Codigo, r.Error)
		}
		return strings.Fields(r.Salida)
	}
	for arbol, conocidos := range podaPlantillas {
		t.Run(arbol, func(t *testing.T) {
			t.Parallel()
			etiquetas := podaEtiquetas(t, d, arbol)
			importan := listar(t, "-tags", etiquetas, "-deps", "-f",
				`{{$p := .ImportPath}}{{range .Imports}}{{if or (eq . "text/template") (eq . "html/template")}}{{$p}}{{"\n"}}{{end}}{{end}}`, "./"+arbol+"/...")
			slices.Sort(importan)
			if importan = slices.Compact(importan); !slices.Equal(importan, conocidos) {
				t.Errorf("importan plantillas en %s:\n%s\ny se esperaba:\n%s", arbol, strings.Join(importan, "\n"), strings.Join(conocidos, "\n"))
			}
			con := listar(t, "-tags", etiquetas, "-f",
				`{{$p := .ImportPath}}{{range .Deps}}{{if eq . "html/template"}}{{$p}}{{end}}{{end}}`, "./"+arbol+"/...")
			for i := range con {
				con[i] = path.Base(con[i])
			}
			if !slices.Equal(con, []string{podaConFacturas}) {
				t.Errorf("en %s llevan html/template %q, y solo tiene que llevarla %q", arbol, con, podaConFacturas)
			}
			if motor := listar(t, "-tags", etiquetas, "-f", `{{join .GoFiles " "}}`, "fyne.io/fyne/v2/lang"); !slices.Contains(motor, "engine_fields.go") || slices.Contains(motor, "engine_template.go") {
				t.Errorf("con %q los textos de Fyne se compilan con plantillas: %q", etiquetas, motor)
			}
		})
	}
}

// TestNadieExportaPorReflexion: `Export` y sus hermanas de godbus buscan en el objeto los
// métodos por su nombre. `ExportMethodTable` recibe la tabla ya hecha y hace lo mismo en el bus.
//
// VISTO EN ROJO volviendo a `conn.Export` en apps/nucleo/sistema/escritorio/buscador_linux.go.
func TestNadieExportaPorReflexion(t *testing.T) {
	t.Parallel()
	d := empaquetarDirs(t)
	miran := 0
	for _, raiz := range []string{"apps/fyne", "apps/nucleo"} {
		err := filepath.WalkDir(empaquetarUnir(d.raiz, raiz), func(ruta string, e fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case e.IsDir() && e.Name() == ".deps":
				return filepath.SkipDir
			case e.IsDir() || filepath.Ext(ruta) != ".go" || strings.HasSuffix(ruta, "_test.go"):
				return nil
			}
			codigo := guiontest.Leer(t, ruta)
			if !strings.Contains(codigo, `"github.com/godbus/dbus/v5`) {
				return nil
			}
			miran++
			if l := empaquetarLineas(codigo, `\.(Export|ExportAll|ExportWithMap|ExportSubtree|ExportSubtreeWithMap)\(|dbus/v5/prop"`); len(l) > 0 {
				t.Errorf("%s exporta al D-Bus por reflexión: usa ExportMethodTable\n%s", ruta, strings.Join(l, "\n"))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if miran == 0 {
		t.Error("ningún fichero importa godbus: la prueba ya no mira nada")
	}
}
