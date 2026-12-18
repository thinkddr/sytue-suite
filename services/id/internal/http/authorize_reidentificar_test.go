// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Reidentificarse para soltar una fuente o vaciar la bóveda pide `max_age=0`: la
// web con `reauth=1` (packages/auth, bff.ts) y las apps nativas con
// PeticionLogin.Reautenticar (apps/nucleo/auth, que añade `prompt=login`). Se
// recorre la vuelta entera sin almacén: la sesión de hace una hora no basta, se
// manda a /login/ con una vuelta, y esa vuelta, con la sesión recién abierta (que
// ya tiene unos milisegundos), tiene que seguir hacia el código y no mandar otra
// vez a /login/. Si no, la persona teclea su contraseña una y otra vez sin salir
// nunca, y la salida de lo que quedó fuera de legacy («soltar la fuente») no se
// alcanza.
//
// VISTO EN ROJO (2026-12-06): «web: tras identificarse, la vuelta
// "/oauth2/authorize?client_id=sytue-drive&max_age=0&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s"
// vuelve a pedir el login: bucle sin salida».
func TestReidentificarseConMaxAgeCeroNoEsUnBucle(t *testing.T) {
	ahora := time.Now()
	vieja := domain.Session{AuthTime: ahora.Add(-time.Hour)}
	recien := domain.Session{AuthTime: ahora.Add(-50 * time.Millisecond)}
	for nombre, pedida := range map[string]string{
		"web":    "/oauth2/authorize?client_id=sytue-drive&max_age=0&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s",
		"nativa": "/oauth2/authorize?client_id=sytue-fyne&max_age=0&prompt=login&redirect_uri=http%3A%2F%2F127.0.0.1%3A8921%2Fauth%2Fcallback&response_type=code&scope=openid&state=s",
	} {
		r := httptest.NewRequest(http.MethodGet, pedida, http.NoBody)
		if !pideIdentificarseOtraVez(parseAuthz(r), vieja, ahora) {
			t.Fatalf("%s: una sesión de hace una hora ha valido para max_age=0", nombre)
		}
		vuelta := httptest.NewRequest(http.MethodGet, vueltaTrasIdentificarse(r), http.NoBody)
		if pidePromptLogin(vuelta) || pideIdentificarseOtraVez(parseAuthz(vuelta), recien, ahora) {
			t.Errorf("%s: tras identificarse, la vuelta %q vuelve a pedir el login: bucle sin salida", nombre, vuelta.URL.RequestURI())
		}
		// Lo demás de la petición viaja entero: sin ello, la vuelta sería otra
		// autorización (otro cliente, otro destino, otro state).
		original, devuelta := r.URL.Query(), vuelta.URL.Query()
		for _, clave := range []string{"client_id", "redirect_uri", "response_type", "scope", "state"} {
			if devuelta.Get(clave) != original.Get(clave) {
				t.Errorf("%s: la vuelta cambió %s: %q, quiero %q", nombre, clave, devuelta.Get(clave), original.Get(clave))
			}
		}
	}
}
