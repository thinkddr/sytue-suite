// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package catalogos

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestCadaAppRegistraLosCatalogosQueCarga: lo que traduce el widget sin el `main` de la app
// (Android, en segundo plano) son los mismos catálogos que carga su `cmd`. Sin esto, un
// «Sin título» saldría como la clave en el widget de una app que cambió de catálogo, o de
// una que no se registró. El registro va en un `init` del `cmd` o de su sección, que es lo
// que corre al cargar la biblioteca.
//
// VISTO EN ROJO quitando el `init` de secciones/notes, y registrando ahí catalogos.Mail.
func TestCadaAppRegistraLosCatalogosQueCarga(t *testing.T) {
	tomls, err := filepath.Glob("../cmd/*/FyneApp.toml")
	if err != nil || len(tomls) == 0 {
		t.Fatalf("sin los FyneApp.toml: %v", err)
	}
	esquema := regexp.MustCompile(`(?m)^\s*esquema\s*=\s*"sytue-([a-z-]+)"`)
	vistos := 0
	for _, ruta := range tomls {
		datos, err := os.ReadFile(ruta) //nolint:gosec // G304: ficheros del repo.
		if err != nil {
			t.Fatal(err)
		}
		m := esquema.FindSubmatch(datos)
		if len(m) < 2 || string(m[1]) == "fyne-demo" {
			continue
		}
		app := filepath.Base(filepath.Dir(ruta))
		producto, cmd := string(m[1]), "cmd/"+app
		quiere, hay := catalogo[cmd]
		if !hay {
			t.Errorf("%s no está en la tabla `catalogo`", cmd)
			continue
		}
		got := map[string][]string{}
		registrosDe(t, cmd, got)
		registrosDe(t, "secciones/"+app, got)
		if len(got) != 1 || !slices.Equal(got[producto], quiere) {
			t.Errorf("%s registra %v; carga %v y su producto es %q", cmd, got, quiere, producto)
		}
		vistos++
	}
	if vistos != 15 {
		t.Fatalf("vistas %d apps; son quince", vistos)
	}
}

// registrosDe apunta en `out` los catalogos.Registrar de los `init` de un paquete, con cada
// catálogo por su directorio. Un paquete que no existe no registra nada.
func registrosDe(t *testing.T, paquete string, out map[string][]string) {
	t.Helper()
	ficheros, err := filepath.Glob(filepath.Join("..", filepath.FromSlash(paquete), "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range ficheros {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		arbol, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range arbol.Decls {
			if fn, ok := d.(*ast.FuncDecl); !ok || fn.Recv != nil || fn.Name.Name != "init" {
				continue
			}
			ast.Inspect(d, func(n ast.Node) bool {
				ll, ok := n.(*ast.CallExpr)
				if !ok || nombreDeCatalogos(ll.Fun) != "Registrar" {
					return true
				}
				lit, ok := ll.Args[0].(*ast.BasicLit)
				if !ok {
					t.Fatalf("%s: el producto se escribe tal cual", f)
				}
				producto, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				for _, a := range ll.Args[1:] {
					out[producto] = append(out[producto], directorioDe(nombreDeCatalogos(a)))
				}
				return false
			})
		}
	}
}

// nombreDeCatalogos es X en `catalogos.X`.
func nombreDeCatalogos(e ast.Expr) string {
	if s, ok := e.(*ast.SelectorExpr); ok && esIdent(s.X, "catalogos") {
		return s.Sel.Name
	}
	return ""
}

// directorioDe es el directorio del catálogo que abre la función `nombre` de este paquete.
func directorioDe(nombre string) string {
	for dir, f := range abrirlos {
		if path.Ext(runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()) == "."+nombre {
			return dir
		}
	}
	return "?" + nombre
}

// TestCadaAppLlevaSoloSusCatalogos: un catálogo entra en el binario de toda app que alcance
// su función. Las piezas de la suite (`sesion`, `ui`, `local`…) están en las quince, así que
// una que nombre el de un producto se lo cuelga a todas: por eso solo lo nombran los paquetes
// que la tabla `catalogo` le da. Y en este paquete, ninguna tabla que los junte. Antes de
// esto cada app llevaba los trece: 22 MB en claro, de los que usaba uno o dos.
//
// VISTO EN ROJO con `catalogos.Mail()` en sesion/fondo_sinventana.go y con un
// `var todos = []func() fs.FS{Mail, Rooms}` en catalogos.go.
func TestCadaAppLlevaSoloSusCatalogos(t *testing.T) {
	err := filepath.WalkDir("..", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
			return err
		}
		rel, _ := filepath.Rel("..", ruta)
		rel = filepath.ToSlash(rel)
		arbol, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if path.Dir(rel) == "catalogos" {
			for _, dir := range nombradosEnVariables(arbol) {
				t.Errorf("%s: una variable del paquete nombra el catálogo %q: lo llevarían todas las apps", rel, dir)
			}
			return nil
		}
		suyos := appDe(rel)
		ast.Inspect(arbol, func(n ast.Node) bool {
			e, ok := n.(ast.Expr)
			if !ok {
				return true
			}
			switch nombre := nombreDeCatalogos(e); nombre {
			case "", "Registrar", "DeProducto":
			default:
				if dir := directorioDe(nombre); !slices.Contains(suyos, dir) {
					t.Errorf("%s: nombra catalogos.%s y lo suyo es %v", rel, nombre, suyos)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// nombradosEnVariables son los catálogos cuya función nombra una variable de este paquete.
func nombradosEnVariables(arbol *ast.File) []string {
	var out []string
	for _, d := range arbol.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		ast.Inspect(g, func(n ast.Node) bool {
			if i, ok := n.(*ast.Ident); ok {
				if dir := directorioDe(i.Name); !strings.HasPrefix(dir, "?") {
					out = append(out, dir)
				}
			}
			return true
		})
	}
	return out
}
