// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package expresiontest comprueba las expresiones perezosas de un módulo.
package expresiontest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Comprobar lee el código que hay debajo de raiz y compila el patrón de cada expresión
// perezosa. Es lo que se pierde al no compilarlas en el arranque: antes una mal escrita
// tiraba cualquier prueba del paquete, y ahora solo quien la llegara a usar.
//
// Lo llama una prueba de cada módulo, y no una sola que lea los dos: `go test` guarda el
// resultado de una prueba mientras no cambien los ficheros que abre, y de los de fuera de
// su módulo no se entera. minimo son las que tiene que encontrar, para que un cambio de
// carpetas no lo deje mirando donde no hay nada.
func Comprobar(t testing.TB, raiz string, minimo int) {
	t.Helper()
	fset := token.NewFileSet()
	porCarpeta, err := leer(fset, raiz)
	if err != nil {
		t.Fatal(err)
	}
	vistas := 0
	for _, ficheros := range porCarpeta {
		constantes := constantesDe(ficheros)
		for _, f := range ficheros {
			for _, arg := range patronesDe(f) {
				vistas++
				patron, ok := valorDe(arg, constantes, 0)
				if !ok {
					t.Errorf("%s: el patrón no se puede leer sin ejecutar el paquete: que sea una suma de constantes, o se queda en regexp.MustCompile", fset.Position(arg.Pos()))
					continue
				}
				if _, err := regexp.Compile(patron); err != nil {
					t.Errorf("%s: %v", fset.Position(arg.Pos()), err)
				}
			}
		}
	}
	if vistas < minimo {
		t.Errorf("solo se han encontrado %d expresiones y se esperaban al menos %d: no se está mirando donde están", vistas, minimo)
	}
}

// leer analiza los ficheros que usan el paquete, por carpeta: casi ninguno lo hace, y
// analizarlos todos son segundos.
func leer(fset *token.FileSet, raiz string) (map[string][]*ast.File, error) {
	dir, err := os.OpenRoot(raiz)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()
	porCarpeta := map[string][]*ast.File{}
	err = fs.WalkDir(dir.FS(), ".", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "testdata" || (strings.HasPrefix(n, ".") && ruta != ".") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
			return nil
		}
		texto, err := dir.ReadFile(ruta)
		if err != nil || !strings.Contains(string(texto), "nucleo/expresion\"") {
			return err
		}
		f, err := parser.ParseFile(fset, filepath.Join(raiz, ruta), texto, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		porCarpeta[path.Dir(ruta)] = append(porCarpeta[path.Dir(ruta)], f)
		return nil
	})
	return porCarpeta, err
}

// patronesDe son los argumentos de cada llamada a Perezosa y Perezosas del fichero.
func patronesDe(f *ast.File) []ast.Expr {
	var out []ast.Expr
	ast.Inspect(f, func(n ast.Node) bool {
		if llamada, ok := n.(*ast.CallExpr); ok && esPerezosa(llamada.Fun) {
			out = append(out, llamada.Args...)
		}
		return true
	})
	return out
}

func esPerezosa(f ast.Expr) bool {
	s, ok := f.(*ast.SelectorExpr)
	if !ok || (s.Sel.Name != "Perezosa" && s.Sel.Name != "Perezosas") {
		return false
	}
	paquete, ok := s.X.(*ast.Ident)
	return ok && paquete.Name == "expresion"
}

// constantesDe son las constantes y variables de paquete de los ficheros, por su nombre.
func constantesDe(ficheros []*ast.File) map[string]ast.Expr {
	out := map[string]ast.Expr{}
	for _, f := range ficheros {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || (g.Tok != token.CONST && g.Tok != token.VAR) {
				continue
			}
			for _, s := range g.Specs {
				v, ok := s.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range v.Names {
					if i < len(v.Values) {
						out[n.Name] = v.Values[i]
					}
				}
			}
		}
	}
	return out
}

// valorDe es el texto de una expresión hecha de literales, sumas y nombres del paquete.
func valorDe(e ast.Expr, constantes map[string]ast.Expr, prof int) (string, bool) {
	if prof > 20 {
		return "", false
	}
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.ParenExpr:
		return valorDe(e.X, constantes, prof+1)
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, ok1 := valorDe(e.X, constantes, prof+1)
		b, ok2 := valorDe(e.Y, constantes, prof+1)
		return a + b, ok1 && ok2
	case *ast.Ident:
		v, ok := constantes[e.Name]
		if !ok {
			return "", false
		}
		return valorDe(v, constantes, prof+1)
	case *ast.CallExpr:
		return valorDeLlamada(e, constantes, prof+1)
	}
	return "", false
}

// valorDeLlamada entiende regexp.QuoteMeta(constante) y strings.Join(lista, constante).
func valorDeLlamada(e *ast.CallExpr, constantes map[string]ast.Expr, prof int) (string, bool) {
	f, ok := e.Fun.(*ast.SelectorExpr)
	switch {
	case ok && f.Sel.Name == "QuoteMeta" && len(e.Args) == 1:
		s, ok := valorDe(e.Args[0], constantes, prof)
		return regexp.QuoteMeta(s), ok
	case ok && f.Sel.Name == "Join" && len(e.Args) == 2:
		lista := e.Args[0]
		if n, ok := lista.(*ast.Ident); ok {
			lista = constantes[n.Name]
		}
		c, ok := lista.(*ast.CompositeLit)
		if !ok {
			return "", false
		}
		entre, ok := valorDe(e.Args[1], constantes, prof)
		partes := make([]string, len(c.Elts))
		for i, x := range c.Elts {
			var bien bool
			partes[i], bien = valorDe(x, constantes, prof)
			ok = ok && bien
		}
		return strings.Join(partes, entre), ok
	}
	return "", false
}
