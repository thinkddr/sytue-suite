// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// Una llave sin PIN da `webauthn` sin `mfa`: la consola la acepta, pero borrar la
// cuenta pide una identificación que verifique. Si la cuenta tampoco tiene código,
// el paso del segundo factor solo puede ofrecer esa misma llave, que vuelve a dar
// `webauthn` y otra vuelta al paso, sin fin. pasoSinSalida es lo que hace a
// /account/delete explicar qué falta en vez de mandar al paso. Con código, el paso
// sí lo arregla; y cualquier otra sesión (contraseña, SSO, una passkey con PIN)
// sigue el camino de siempre.
//
// VISTO EN ROJO (2026-12-13): con pasoSinSalida devolviendo siempre false (el
// comportamiento de antes), «llave sin PIN y sin código: el paso se repetiría sin
// fin».
func TestUnaLlaveSinPINYSinCodigoNoVaAlPaso(t *testing.T) {
	sinCodigo := func() bool { return false }
	conCodigo := func() bool { return true }
	if !pasoSinSalida([]string{"webauthn"}, sinCodigo) {
		t.Error("llave sin PIN y sin código: el paso se repetiría sin fin")
	}
	for nombre, c := range map[string]struct {
		amr    []string
		codigo func() bool
	}{
		"llave sin PIN y con código": {[]string{"webauthn"}, conCodigo},
		"passkey con PIN":            {[]string{"webauthn", "mfa"}, sinCodigo},
		"SSO":                        {[]string{"federated"}, sinCodigo},
		"contraseña sola":            {[]string{"pwd"}, sinCodigo},
	} {
		if pasoSinSalida(c.amr, c.codigo) {
			t.Errorf("%s: se le niega el paso del segundo factor", nombre)
		}
	}

	// El código solo se consulta cuando hace falta: es una lectura de la base.
	consultas := 0
	pasoSinSalida([]string{"federated"}, func() bool { consultas++; return false })
	if consultas != 0 {
		t.Errorf("con un SSO se consultó el código %d veces", consultas)
	}
}

// Lo de arriba es el predicado; esto es el cableado, que es lo que evita el bucle:
// con una llave sin PIN y sin código, «Volver a entrar» (la marca) no manda al paso
// del segundo factor sino que deja pintar la página, y la página explica qué falta
// (delete.reauth_verify) en vez del «vuelve a entrar» de siempre. Con código, el
// paso sí lo arregla: la marca lleva a él y la página dice lo de siempre.
//
// Sin base de datos: llevarAReidentificarse recibe la cuenta ya leída, y el paso del
// segundo factor, que la necesita, se ve porque toca el almacén (nil aquí).
//
// VISTO EN ROJO (2026-12-13): sin la rama de pasoSinSalida en
// cuerpoIdentificacionBorrar, «la página no explica qué falta» (pintaba
// delete.reauth); y sin la guarda en llevarAReidentificarse, «la marca manda al
// paso del segundo factor, que daría vueltas sin fin».
func TestBorrarLaCuentaConLlaveSinPINExplicaQueFaltaYNoVaAlPaso(t *testing.T) {
	ahora := time.Now()
	sess := domain.Session{UserID: "u1", AuthTime: ahora.Add(-time.Minute), AMR: []string{"webauthn"}}
	u := domain.User{ID: "u1", Email: "ana@acme.example", MFAEnabled: true}
	verify := html.EscapeString(i18n.T("es", "delete.reauth_verify"))
	reauth := html.EscapeString(i18n.T("es", "delete.reauth"))
	alPaso := func(conCodigo bool) (contesto, paso bool) {
		s := &Server{}
		r := httptest.NewRequest(http.MethodGet, conReidentificar(rutaBorrarCuenta), http.NoBody)
		defer func() {
			if recover() != nil {
				paso = true
			}
		}()
		return s.llevarAReidentificarse(httptest.NewRecorder(), r, sess, u, rutaBorrarCuenta, func() bool { return conCodigo }), false
	}

	cuerpo := cuerpoIdentificacionBorrar("es", sess, u, ahora, func() bool { return false }, u.Email)
	if !strings.Contains(cuerpo, verify) || strings.Contains(cuerpo, "<form") {
		t.Errorf("la página no explica qué falta: %s", cuerpo)
	}
	if contesto, paso := alPaso(false); contesto || paso {
		t.Errorf("la marca manda al paso del segundo factor, que daría vueltas sin fin (contestó: %v, paso: %v)", contesto, paso)
	}

	cuerpo = cuerpoIdentificacionBorrar("es", sess, u, ahora, func() bool { return true }, u.Email)
	if !strings.Contains(cuerpo, reauth) || strings.Contains(cuerpo, verify) {
		t.Errorf("con código, la página no dice lo de siempre: %s", cuerpo)
	}
	if _, paso := alPaso(true); !paso {
		t.Error("con código, la marca no lleva al paso del segundo factor")
	}
}
