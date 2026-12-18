// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// D4: las salidas del candado nativo sin clave. «Añadir una passkey» solo si una
// passkey nueva crearía la clave (sin contraseña y sin huella), y además, si la cuenta
// ya tiene passkeys, que lo diga: con ellas «Iniciar sesión» sigue siendo una salida, y
// la única si la que tiene vive en este autenticador (el alta de otra la rechaza por
// excludeCredentials).
//
// VISTO EN ROJO (2026-12-14): con ConPasskeys sin rellenar (lo que decía GET /me hasta
// ahora, solo passkey_creates_unlock_key), la cuenta SSO con una passkey sin sobre daba
// has_passkeys=false y el candado escondía «Iniciar sesión».
func TestSalidasDelCandado(t *testing.T) {
	sso := domain.User{ID: "u-sso"}
	conContrasena := domain.User{ID: "u-pwd", PasswordHash: "$argon2id$…"}
	casos := []struct {
		nombre   string
		hint     string
		u        domain.User
		passkeys int
		quiero   salidasDelCandado
	}{
		{"SSO sin clave ni passkeys", "", sso, 0, salidasDelCandado{PasskeyCreaLaClave: true}},
		{"SSO sin clave con una passkey sin sobre", "", sso, 1, salidasDelCandado{PasskeyCreaLaClave: true, ConPasskeys: true}},
		{"SSO con clave y passkeys", "huella", sso, 2, salidasDelCandado{ConPasskeys: true}},
		{"con contraseña y sin clave", "", conContrasena, 0, salidasDelCandado{}},
		{"con contraseña y una passkey", "", conContrasena, 1, salidasDelCandado{ConPasskeys: true}},
	}
	for _, c := range casos {
		if got := salidasDe(c.hint, c.u, c.passkeys); got != c.quiero {
			t.Errorf("%s: %+v; quiero %+v", c.nombre, got, c.quiero)
		}
	}
}

// GET /me no lee los sobres de la clave: lo llama el BFF en cada carga de cada app
// web, y lo que necesita el candado nativo va en GET /me/unlock-exits, que solo pide
// él y solo cuando le falta la clave.
//
// VISTO EN ROJO (2026-12-14): con handleMe llamando a s.unlockKDF para rellenar
// passkey_creates_unlock_key, «handleMe llama a unlockKDF».
func TestMeNoLeeLosSobres(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "admin.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var cuerpo *ast.FuncDecl
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "handleMe" {
			cuerpo = fn
		}
	}
	if cuerpo == nil {
		t.Fatal("admin.go ya no tiene handleMe: revisar esta prueba")
	}
	ast.Inspect(cuerpo, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			switch sel.Sel.Name {
			case "unlockKDF", "UnlockEnvelopes", "ListCredentialsForUser":
				t.Errorf("handleMe llama a %s: lo caro del candado va en /me/unlock-exits", sel.Sel.Name)
			}
		}
		return true
	})
}
