// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// Las páginas de Sytue ID salen en el idioma de quien las ve (i18n.From), pero un
// texto escrito en el código sale en castellano para todo el mundo. Así estaban los
// avisos y los errores de la sección «Seguridad» de /account: la tarjeta en el idioma
// de la persona y el resultado de lo que acababa de hacer, en castellano. Y así
// estaban las pantallas a las que se llega por un enlace (verificar el correo,
// aceptar una invitación, «olvidé mi contraseña», el perfil de Apple), las del acceso
// federado y SAML y la del cierre de sesión.
//
// Esto cuenta los literales con letras que llegan a lo que pinta la página: el mensaje
// de httpFailHTML, alertHTML, okMsgHTML, resetFail, inviteFail y federatedError, el
// del cierre ssoFail del formulario de inicio de sesión único, el título de loginPage
// y de logoutPage, el título y la introducción de writeRecoveryCodesPage, y lo que
// devuelven passwordErrMsg (acaba en resetFail e inviteFail) y federatedRefusalMessage
// (acaba en federatedError). Lo que pasa por el catálogo es una llamada (i18n.T) y no
// cuenta. Un texto que pase por un cierre con otro nombre no lo ve: si aparece uno,
// que entre aquí por su nombre, como ssoFail.
//
// No ve el texto metido dentro del HTML de un literal (`<p>Texto</p>`): eso lo
// vigila paginas_idioma_test.go pintando las pantallas en inglés.
//
// La deuda se compara por IGUALDAD y está a cero: un fichero que vuelva a escribir un
// texto fijo no pasa.
//
// VISTO EN ROJO (2026-12-14): antes de pasar «Seguridad» al catálogo, «account_security.go:
// 12 textos fijos en lo que pinta la página, y la deuda apuntada es 0»; y con un número
// de más en la deuda, «email_verification.go: 7 textos fijos […] y la deuda apuntada
// es 8». Al empezar a mirar resetFail, inviteFail y passwordErrMsg con la deuda de
// antes: «forgot_password.go: 6 […] es 5», «invitations.go: 9 […] es 8» y
// «me_security.go: 2 […] es 0».
// Con la deuda a cero, devolviendo a mano un texto fijo a cada sitio nuevo que
// mira: «federated.go:365:10: federatedRefusalMessage devuelve texto fijo»,
// «federated.go:421:11: ssoFail con texto fijo», «logout.go:211:25: logoutPage con
// texto fijo», «saml_idp.go:175:47: federatedError con texto fijo» y
// «forgot_password.go: 1 textos fijos en lo que pinta la página, y la deuda apuntada
// es 0».
func TestLasPaginasNoEscribenTextosFijos(t *testing.T) {
	deuda := map[string]int{}
	// Qué argumentos de cada función son texto que se ve.
	mensajes := map[string][]int{
		"httpFailHTML":           {3},
		"alertHTML":              {0},
		"okMsgHTML":              {0},
		"loginPage":              {1},
		"logoutPage":             {1},
		"writeRecoveryCodesPage": {2, 3},
		"resetFail":              {3},
		"inviteFail":             {3},
		"federatedError":         {3},
		"ssoFail":                {0},
	}
	// Funciones cuyo resultado se pinta tal cual: cuentan sus `return` con texto.
	devuelven := map[string]bool{"passwordErrMsg": true, "federatedRefusalMessage": true}
	ficheros, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	hay := map[string]int{}
	for _, f := range ficheros {
		nombre := f.Name()
		if !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		arbol, err := parser.ParseFile(fset, nombre, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(arbol, func(n ast.Node) bool {
			if fn, ok := n.(*ast.FuncDecl); ok && devuelven[fn.Name.Name] && fn.Body != nil {
				ast.Inspect(fn.Body, func(m ast.Node) bool {
					if ret, ok := m.(*ast.ReturnStmt); ok {
						for _, res := range ret.Results {
							if tieneTextoFijo(res) {
								hay[nombre]++
								t.Logf("%s: %s devuelve texto fijo", fset.Position(res.Pos()), fn.Name.Name)
							}
						}
					}
					return true
				})
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			var funcion string
			switch fn := call.Fun.(type) {
			case *ast.Ident:
				funcion = fn.Name
			case *ast.SelectorExpr:
				funcion = fn.Sel.Name
			}
			for _, i := range mensajes[funcion] {
				if i < len(call.Args) && tieneTextoFijo(call.Args[i]) {
					hay[nombre]++
					t.Logf("%s: %s con texto fijo", fset.Position(call.Args[i].Pos()), funcion)
				}
			}
			return true
		})
	}
	if !maps.Equal(hay, deuda) {
		todos := slices.Sorted(maps.Keys(hay))
		for f := range deuda {
			if _, ok := hay[f]; !ok {
				todos = append(todos, f)
			}
		}
		for _, f := range todos {
			if hay[f] != deuda[f] {
				t.Errorf("%s: %d textos fijos en lo que pinta la página, y la deuda apuntada es %d", f, hay[f], deuda[f])
			}
		}
	}
}

// tieneTextoFijo dice si una expresión lleva un literal con letras fuera de una
// llamada: "No se pudo…" o "No se pudo " + algo, pero no i18n.T(loc, "clave").
func tieneTextoFijo(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return false
		}
		s, err := strconv.Unquote(x.Value)
		return err == nil && strings.IndexFunc(s, unicode.IsLetter) >= 0
	case *ast.BinaryExpr:
		return tieneTextoFijo(x.X) || tieneTextoFijo(x.Y)
	case *ast.ParenExpr:
		return tieneTextoFijo(x.X)
	}
	return false
}

// loginFail no recibe un texto sino una CLAVE del catálogo, y si lo que le llega no
// lo es, lo pinta tal cual (T devuelve la clave cuando no la encuentra). Así salían
// en castellano para todo el mundo los dos avisos del Acceso Condicional en la
// página de inicio de sesión: se le pasaban como constantes con la frase entera.
// La guarda de arriba no lo ve, porque una clave también es un literal con letras.
//
// Esto resuelve lo que se le pasa (un literal o una constante del paquete; una
// variable local no se sigue) y pide que sea una clave del catálogo.
//
// VISTO EN ROJO (2026-12-14): con login.go y access.go de antes, «login.go:564:3:
// loginFail recibe "Tu organización no permite el acceso en estas condiciones.
// Contacta con un administrador.", que no es una clave del catálogo», y lo mismo en
// login.go:571:4 con «Tu organización exige verificación en dos pasos…».
func TestLoginFailRecibeClavesDelCatalogo(t *testing.T) {
	ficheros, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var arboles []*ast.File
	constantes := map[string]string{}
	for _, f := range ficheros {
		nombre := f.Name()
		if !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		arbol, err := parser.ParseFile(fset, nombre, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		arboles = append(arboles, arbol)
		for _, d := range arbol.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, n := range vs.Names {
					if i < len(vs.Values) {
						if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
							if v, err := strconv.Unquote(lit.Value); err == nil {
								constantes[n.Name] = v
							}
						}
					}
				}
			}
		}
	}
	vistas := 0
	for _, arbol := range arboles {
		ast.Inspect(arbol, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 3 {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); !ok || sel.Sel.Name != "loginFail" {
				return true
			}
			var valor string
			switch a := call.Args[2].(type) {
			case *ast.BasicLit:
				valor, _ = strconv.Unquote(a.Value)
			case *ast.Ident:
				v, ok := constantes[a.Name]
				if !ok {
					return true // una variable local: sus valores salen de otras llamadas
				}
				valor = v
			default:
				t.Errorf("%s: loginFail con algo que no es un literal ni una constante", fset.Position(call.Pos()))
				return true
			}
			vistas++
			if i18n.T("en", valor) == valor {
				t.Errorf("%s: loginFail recibe %q, que no es una clave del catálogo", fset.Position(call.Pos()), valor)
			}
			return true
		})
	}
	if vistas == 0 {
		t.Fatal("no se ha visto ninguna llamada a loginFail: la prueba ya no mira nada")
	}
}
