// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestLaVentanaDeVerdadEsUnaVentana: Solo le da a la sección la ventana de Fyne tal
// cual, así que la de verdad tiene que ser una Ventana y su lienzo un Lienzo. Si Fyne
// cambia uno de los métodos que el apoderado guarda, esto deja de compilar.
func TestLaVentanaDeVerdadEsUnaVentana(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	defer w.Close()
	var v Ventana = w
	if _, ok := v.Canvas().(Lienzo); !ok {
		t.Fatal("el lienzo de una ventana de Fyne no es un Lienzo")
	}
}

type ventanaDeCierre struct {
	interceptar func()
	cerrada     bool
}

func (w *ventanaDeCierre) SetCloseIntercept(fn func()) { w.interceptar = fn }
func (w *ventanaDeCierre) Close()                      { w.cerrada = true }

// TestElCierreEsperaALaSeccion: con AntesDeCerrar diciendo que aún no, la ventana no
// se cierra y el siguiente gesto vuelve a preguntar; cuando dice que sí, se cierra y
// la intercepción se va (la de Notepads, `cmd/notes`, que pasa a Montada.AntesDeCerrar).
func TestElCierreEsperaALaSeccion(t *testing.T) {
	w := &ventanaDeCierre{}
	listo := false
	intentos := 0
	interceptarCierre(w, func() bool { intentos++; return listo })
	w.interceptar()
	if w.cerrada || w.interceptar == nil || intentos != 1 {
		t.Fatal("la ventana cerró o perdió la opción de reintentar")
	}
	listo = true
	w.interceptar()
	if !w.cerrada || w.interceptar != nil || intentos != 2 {
		t.Fatal("el cierre no continuó cuando la sección dijo que sí")
	}
}

// TestLaSeccionSigueCerrando: la que para el cierre para preguntar algo lo repite con
// Contexto.Cerrar, suelta y en el conjunto.
func TestLaSeccionSigueCerrando(t *testing.T) {
	w, listo := &ventanaDeCierre{}, false
	preparar := func() bool { return listo }
	interceptarCierre(w, preparar)
	c := &Contexto{cerrar: func() { intentarCerrar(w, preparar) }}
	c.Cerrar()
	if w.cerrada {
		t.Fatal("se cierra sin que la sección esté lista")
	}
	listo = true
	c.Cerrar()
	if !w.cerrada || w.interceptar != nil {
		t.Fatal("no sigue cerrando")
	}

	var diario []string
	one, docs := nuevaFalsa("one", &diario), nuevaFalsa("docs", &diario)
	h := armarDePrueba(t, one, docs)
	h.irA("docs")
	diario = nil
	docs.ctx.Cerrar()
	if !slices.Contains(diario, "one:antes") || !slices.Contains(diario, "docs:cerrar") {
		t.Fatalf("en el conjunto: %v", diario)
	}
	(&Contexto{}).Cerrar()
}

// TestConEscenaEnSuOrden: con escena, el cierre se intercepta ANTES de arrancar (un
// gesto de cerrar a mitad de la carga ya pregunta), y AlActivar va después de Arrancar.
// Sin AntesDeCerrar no se toca el cierre de la ventana.
func TestConEscenaEnSuOrden(t *testing.T) {
	w := &ventanaDeCierre{}
	var orden []string
	conEscena(w, &Montada{
		AntesDeCerrar: func() bool { return true },
		Arrancar: func() {
			if w.interceptar == nil {
				t.Error("arranca sin el cierre interceptado")
			}
			orden = append(orden, "arrancar")
		},
		AlActivar: func() { orden = append(orden, "activar") },
	})
	if !slices.Equal(orden, []string{"arrancar", "activar"}) {
		t.Fatalf("orden = %v; quiero arrancar y después activar", orden)
	}
	sin := &ventanaDeCierre{}
	conEscena(sin, &Montada{})
	if sin.interceptar != nil {
		t.Fatal("sin AntesDeCerrar se ha interceptado el cierre")
	}
}

type appConNombre struct {
	fyne.App
	nombre string
}

func (a appConNombre) Metadata() fyne.AppMetadata { return fyne.AppMetadata{Name: a.nombre} }

// TestElNombreDeLaVentanaEsElDelFyneAppToml: suelta, la ventana se llama como dice su
// `FyneApp.toml`; sin él (`go run`), como su marca.
func TestElNombreDeLaVentanaEsElDelFyneAppToml(t *testing.T) {
	a := test.NewTempApp(t)
	sec := Seccion{Producto: "bases", Marca: iconos.Bases}
	if got := nombreDe(appConNombre{a, "Sytue Bases (pruebas)"}, sec); got != "Sytue Bases (pruebas)" {
		t.Errorf("con FyneApp.toml, %q", got)
	}
	if got := nombreDe(appConNombre{a, ""}, sec); got != "Sytue Dashboards" {
		t.Errorf("sin FyneApp.toml, %q; quiero el de la marca", got)
	}
}

// TestLaActivaSueltaEsSiempre: en Solo no hay otra sección, así que la suya está
// siempre al frente.
func TestLaActivaSueltaEsSiempre(t *testing.T) {
	if !(&Contexto{}).Activa() {
		t.Fatal("una sección suelta no está activa")
	}
	activa := false
	c := &Contexto{activa: func() bool { return activa }}
	if c.Activa() {
		t.Fatal("el anfitrión dice que no y Activa dice que sí")
	}
}

// esquemaDeToml es `[Development] esquema` de un FyneApp.toml.
var esquemaDeToml = regexp.MustCompile(`(?m)^\s*esquema\s*=\s*"([^"]+)"`)

// TestCadaSeccionEsLaDeSuCmd ata `secciones/<app>` a `cmd/<app>`, que es lo que deja
// a cada `main` en una línea sin perder quién es:
//
//   - cada sección declara su conjunto.Seccion con un Producto que es el esquema de su
//     `cmd/<app>/FyneApp.toml` (`sytue-<Producto>`): es lo que la sesión le reparte;
//   - su `cmd/<app>/main.go` la importa y la ejecuta con conjunto.Solo o SoloCon;
//   - y un `main` que llama a conjunto.Solo tiene su sección al lado.
//
// Lee el código, no lo importa: una sección nueva no tiene que apuntarse en ninguna
// lista para que esto la mire.
func TestCadaSeccionEsLaDeSuCmd(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join("..", "secciones", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no encuentro ninguna sección: %v", err)
	}
	conSeccion := map[string]bool{}
	for _, dir := range dirs {
		app := filepath.Base(dir)
		conSeccion[app] = true
		producto := productoDeLaSeccion(t, dir)
		if producto == "" {
			t.Errorf("secciones/%s no declara un conjunto.Seccion con su Producto", app)
			continue
		}
		toml, err := os.ReadFile(filepath.Join("..", "cmd", app, "FyneApp.toml"))
		if err != nil {
			t.Errorf("secciones/%s no tiene `cmd/%s`: %v", app, app, err)
			continue
		}
		if m := esquemaDeToml.FindSubmatch(toml); len(m) < 2 || string(m[1]) != "sytue-"+producto {
			t.Errorf("secciones/%s es %q y su cmd/%s/FyneApp.toml dice otro esquema (%q)", app, producto, app, m)
		}
		principal, err := os.ReadFile(filepath.Join("..", "cmd", app, "main.go"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(principal), `"git.sytue.eu/sytue/one/apps/fyne/secciones/`+app+`"`) || !llamaASolo(string(principal)) {
			t.Errorf("cmd/%s/main.go no ejecuta su sección con conjunto.Solo", app)
		}
	}
	mains, err := filepath.Glob(filepath.Join("..", "cmd", "*", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, ruta := range mains {
		texto, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		if app := filepath.Base(filepath.Dir(ruta)); llamaASolo(string(texto)) && !conSeccion[app] {
			t.Errorf("cmd/%s llama a conjunto.Solo y no tiene `secciones/%s`", app, app)
		}
	}
}

func llamaASolo(principal string) bool {
	return strings.Contains(principal, "conjunto.Solo(") || strings.Contains(principal, "conjunto.SoloCon(")
}

// productoDeLaSeccion es el Producto del `conjunto.Seccion{…}` que declara el paquete.
func productoDeLaSeccion(t *testing.T, dir string) string {
	t.Helper()
	ficheros, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	producto := ""
	for _, ruta := range ficheros {
		if strings.HasSuffix(ruta, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || !esTipo(lit.Type, "conjunto", "Seccion") {
				return true
			}
			for _, e := range lit.Elts {
				kv, ok := e.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				clave, ok := kv.Key.(*ast.Ident)
				valor, esTexto := kv.Value.(*ast.BasicLit)
				if ok && clave.Name == "Producto" && esTexto && valor.Kind == token.STRING {
					producto, _ = strconv.Unquote(valor.Value)
				}
			}
			return false
		})
	}
	return producto
}

func esTipo(e ast.Expr, paquete, nombre string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != nombre {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == paquete
}
