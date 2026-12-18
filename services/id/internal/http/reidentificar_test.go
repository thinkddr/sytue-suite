// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// lecturaDeCuenta es el cuentaConMFA de faltaSegundoFactor con la cuenta dada, y
// cuenta las veces que se lee: la lectura es una consulta a la base.
func lecturaDeCuenta(conMFA bool, lecturas *int) func(context.Context) (bool, error) {
	return func(context.Context) (bool, error) {
		*lecturas++
		return conMFA, nil
	}
}

// Reidentificarse con una cuenta que entra por el SSO de su organización y tiene
// segundo factor (hallazgo 26). Se recorre el viaje entero sin almacén, como lo
// recorre /authorize: la sesión vieja manda a /login/; la vuelta, con la sesión SSO
// recién abierta (`amr` federated o saml), pide el segundo factor; y la vuelta de
// ese paso, con la sesión que abre el código correcto, emite el código sin volver
// a /login/ ni al paso. Ese token es el que el servicio acepta como identificación
// reciente; el de antes, con el SSO solo, no lo aceptaba nunca.
//
// VISTO EN ROJO (2026-12-06): sin la marca en vueltaTrasIdentificarse, «web
// federated: tras el SSO, la vuelta "/oauth2/authorize?client_id=sytue-drive&…"
// emite el código sin pedir el segundo factor: el servicio lo rechazará siempre»;
// con vueltaTrasIdentificarse conservando `max_age`, «nativa federated: tras el
// SSO, la vuelta "…max_age=0…&sytue_reauth=1" vuelve a pedir el login»; y con
// faltaSegundoFactor sin mirar el `amr`, «nativa federated: tras el segundo factor,
// la vuelta "…&sytue_reauth=1" vuelve a pedir el segundo factor: bucle sin salida».
func TestSSOConMFAPideElSegundoFactorAlReidentificarse(t *testing.T) {
	ahora := time.Now()
	conMFA := true
	peticiones := map[string]string{
		"web":    "/oauth2/authorize?client_id=sytue-drive&max_age=0&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s",
		"nativa": "/oauth2/authorize?client_id=sytue-fyne&max_age=0&prompt=login&redirect_uri=http%3A%2F%2F127.0.0.1%3A8921%2Fauth%2Fcallback&response_type=code&scope=openid&state=s",
	}
	for nombre, pedida := range peticiones {
		for _, metodo := range []string{"federated", "saml"} {
			caso := nombre + " " + metodo
			r := httptest.NewRequest(http.MethodGet, pedida, http.NoBody)
			vieja := domain.Session{AuthTime: ahora.Add(-time.Hour), AMR: []string{metodo}}
			if !pideIdentificarseOtraVez(parseAuthz(r), vieja, ahora) {
				t.Fatalf("%s: una sesión SSO de hace una hora ha valido para max_age=0", caso)
			}

			// Vuelve del IdP de la organización con una sesión SSO recién abierta.
			vuelta := httptest.NewRequest(http.MethodGet, vueltaTrasIdentificarse(r), http.NoBody)
			sso := domain.Session{AuthTime: ahora.Add(-50 * time.Millisecond), AMR: []string{metodo}}
			req := parseAuthz(vuelta)
			if pidePromptLogin(vuelta) || pideIdentificarseOtraVez(req, sso, ahora) {
				t.Fatalf("%s: tras el SSO, la vuelta %q vuelve a pedir el login", caso, vuelta.URL.RequestURI())
			}
			lecturas := 0
			if falta, err := faltaSegundoFactor(t.Context(), req, sso, lecturaDeCuenta(conMFA, &lecturas)); err != nil || !falta {
				t.Fatalf("%s: tras el SSO, la vuelta %q emite el código sin pedir el segundo factor: el servicio lo rechazará siempre", caso, vuelta.URL.RequestURI())
			}

			// El paso del segundo factor vuelve a `volver`, que en /authorize es la
			// misma vuelta del login, con la sesión que abre el código correcto.
			trasPaso := httptest.NewRequest(http.MethodGet, vueltaTrasIdentificarse(vuelta), http.NoBody)
			elevada := domain.Session{AuthTime: ahora.Add(-50 * time.Millisecond), AMR: []string{"pwd", "mfa"}}
			req = parseAuthz(trasPaso)
			if pidePromptLogin(trasPaso) || pideIdentificarseOtraVez(req, elevada, ahora) {
				t.Errorf("%s: tras el segundo factor, la vuelta %q vuelve a pedir el login: bucle sin salida", caso, trasPaso.URL.RequestURI())
			}
			lecturas = 0
			if falta, err := faltaSegundoFactor(t.Context(), req, elevada, lecturaDeCuenta(conMFA, &lecturas)); err != nil || falta {
				t.Errorf("%s: tras el segundo factor, la vuelta %q vuelve a pedir el segundo factor: bucle sin salida", caso, trasPaso.URL.RequestURI())
			}
			if lecturas != 0 {
				t.Errorf("%s: con el segundo factor ya en la sesión se ha leído la cuenta %d veces", caso, lecturas)
			}

			// El código sale de esa sesión, y el servicio acepta su token.
			claims := authn.Claims{AuthTime: elevada.AuthTime, AMR: elevada.AMR, MFAEnabled: &conMFA}
			if !claims.IdentificacionReciente(ahora) {
				t.Errorf("%s: el token de la sesión tras el segundo factor no vale como identificación reciente", caso)
			}
			// Lo demás de la petición viaja entero.
			original, devuelta := r.URL.Query(), trasPaso.URL.Query()
			for _, clave := range []string{"client_id", "redirect_uri", "response_type", "scope", "state"} {
				if devuelta.Get(clave) != original.Get(clave) {
					t.Errorf("%s: la vuelta cambió %s: %q, quiero %q", caso, clave, devuelta.Get(clave), original.Get(clave))
				}
			}
		}
	}
}

// Con `max_age` que la sesión SSO cumple (se abrió hace un minuto y el cliente
// admite cinco), no hace falta volver a entrar pero sí el segundo factor; y la
// vuelta de ese paso no lleva `max_age`, que con una sesión nueva de unos
// milisegundos y `max_age=0` habría sido el bucle de /login/.
//
// VISTO EN ROJO (2026-12-06): con faltaSegundoFactor mirando solo req.Reidentificar
// (sin `max_age`), «max_age=300: una sesión SSO de hace un minuto emite el código
// sin el segundo factor».
func TestSSORecienteConMaxAgePideSoloElSegundoFactor(t *testing.T) {
	ahora := time.Now()
	r := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?client_id=sytue-drive&max_age=300&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s", http.NoBody)
	sso := domain.Session{AuthTime: ahora.Add(-time.Minute), AMR: []string{"federated"}}
	req := parseAuthz(r)
	if pideIdentificarseOtraVez(req, sso, ahora) {
		t.Fatal("max_age=300: una sesión de hace un minuto manda a /login/")
	}
	lecturas := 0
	if falta, _ := faltaSegundoFactor(t.Context(), req, sso, lecturaDeCuenta(true, &lecturas)); !falta {
		t.Fatal("max_age=300: una sesión SSO de hace un minuto emite el código sin el segundo factor")
	}
	trasPaso, err := url.Parse(vueltaTrasIdentificarse(r))
	if err != nil {
		t.Fatal(err)
	}
	if q := trasPaso.Query(); q.Has("max_age") || q.Get(paramReidentificar) != "1" {
		t.Errorf("la vuelta del segundo factor %q: quiero sin max_age y con %s=1", trasPaso, paramReidentificar)
	}
}

// Sin segundo factor en la cuenta, una sesión SSO se reidentifica como antes: la
// vuelta del login emite el código, sin desvío. Y sin `max_age` ni marca —una
// entrada normal por el SSO de la organización— no se pide nada ni se lee la
// cuenta.
//
// VISTO EN ROJO (2026-12-06): con faltaSegundoFactor sin consultar la cuenta
// (devolviendo true), «sin MFA en la cuenta, la vuelta "…sytue_reauth=1…" pide el
// segundo factor».
func TestSSOSinMFANoCambia(t *testing.T) {
	ahora := time.Now()
	r := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?client_id=sytue-drive&max_age=0&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s", http.NoBody)
	vuelta := httptest.NewRequest(http.MethodGet, vueltaTrasIdentificarse(r), http.NoBody)
	sso := domain.Session{AuthTime: ahora.Add(-50 * time.Millisecond), AMR: []string{"federated"}}
	req := parseAuthz(vuelta)
	lecturas := 0
	if falta, err := faltaSegundoFactor(t.Context(), req, sso, lecturaDeCuenta(false, &lecturas)); err != nil || falta {
		t.Errorf("sin MFA en la cuenta, la vuelta %q pide el segundo factor", vuelta.URL.RequestURI())
	}
	sinMFA := false
	if !(authn.Claims{AuthTime: sso.AuthTime, AMR: sso.AMR, MFAEnabled: &sinMFA}).IdentificacionReciente(ahora) {
		t.Error("sin MFA en la cuenta, el token de la sesión SSO recién abierta no vale como identificación reciente")
	}

	normal := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?client_id=sytue-drive&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s", http.NoBody)
	lecturas = 0
	if falta, _ := faltaSegundoFactor(t.Context(), parseAuthz(normal), sso, lecturaDeCuenta(true, &lecturas)); falta || lecturas != 0 {
		t.Errorf("una entrada normal por SSO pide el segundo factor (%v) o lee la cuenta (%d)", falta, lecturas)
	}
}

// Las páginas de Sytue ID que piden identificación reciente sin pasar por
// /authorize (borrar la cuenta): lo que le falta a la sesión decide la salida, y la
// sesión que deja cada salida pasa a la siguiente sin dar vueltas.
//
// VISTO EN ROJO (2026-12-06): con el segundo factor mirado antes que la frescura,
// «SSO de hace una hora con MFA: falta 2, quiero 1» (se elevaba una sesión de hace
// días sin volver a entrar).
func TestQueFaltaParaReidentificarseEnUnaPagina(t *testing.T) {
	ahora := time.Now()
	conMFA, sinMFA := domain.User{MFAEnabled: true}, domain.User{}
	for _, c := range []struct {
		nombre string
		sess   domain.Session
		u      domain.User
		quiero faltaParaReidentificarse
	}{
		{"SSO de hace una hora con MFA", domain.Session{AuthTime: ahora.Add(-time.Hour), AMR: []string{"federated"}}, conMFA, faltaEntrar},
		{"SSO recién abierto con MFA", domain.Session{AuthTime: ahora.Add(-time.Second), AMR: []string{"federated"}}, conMFA, faltaElSegundoFactor},
		{"SAML recién abierto con MFA", domain.Session{AuthTime: ahora.Add(-time.Second), AMR: []string{"saml"}}, conMFA, faltaElSegundoFactor},
		{"llave sin PIN recién abierta con MFA", domain.Session{AuthTime: ahora.Add(-time.Second), AMR: []string{"webauthn"}}, conMFA, faltaElSegundoFactor},
		{"tras el segundo factor", domain.Session{AuthTime: ahora.Add(-time.Second), AMR: []string{"pwd", "mfa"}}, conMFA, yaReidentificada},
		{"SSO recién abierto sin MFA", domain.Session{AuthTime: ahora.Add(-time.Second), AMR: []string{"federated"}}, sinMFA, yaReidentificada},
		{"con segundo factor pero vieja", domain.Session{AuthTime: ahora.Add(-time.Hour), AMR: []string{"pwd", "otp"}}, conMFA, faltaEntrar},
		{"sin auth_time", domain.Session{AMR: []string{"pwd", "mfa"}}, conMFA, faltaEntrar},
	} {
		if got := queFaltaParaReidentificarse(c.sess, c.u, ahora); got != c.quiero {
			t.Errorf("%s: falta %d, quiero %d", c.nombre, got, c.quiero)
		}
	}
	// La salida de la página lleva la marca, y la marca vuelve a la misma página.
	if got := conReidentificar(rutaBorrarCuenta); got != rutaBorrarCuenta+"?"+paramReidentificar+"=1" {
		t.Errorf("conReidentificar(%q) = %q", rutaBorrarCuenta, got)
	}
}

// «Volver a iniciar sesión» del relevo, cuando empezar de cero falta por la
// identificación, obliga a entrar y, a la vuelta, pide el segundo factor a una
// sesión SSO de una cuenta que lo tiene. Sin eso, la vuelta daba otra sesión SSO,
// el relevo volvía a rechazar empezar de cero y la persona no salía nunca.
//
// VISTO EN ROJO (2026-12-06): con uriVolverAEntrar devolviendo uriTecleada a
// secas, «la vuelta de "volver a entrar" "/oauth2/authorize?client_id=sytue-drive&…"
// emite el código a una sesión SSO sin pedir el segundo factor».
func TestVolverAEntrarDelRelevoPideElSegundoFactor(t *testing.T) {
	ahora := time.Now()
	r := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?client_id=sytue-drive&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s&sytue_unlock=1", http.NoBody)
	reentrar := httptest.NewRequest(http.MethodGet, uriVolverAEntrar(r), http.NoBody)
	if !pidePromptLogin(reentrar) {
		t.Fatalf("«volver a entrar» %q no obliga a entrar", reentrar.URL.RequestURI())
	}
	vuelta := httptest.NewRequest(http.MethodGet, vueltaTrasIdentificarse(reentrar), http.NoBody)
	sso := domain.Session{AuthTime: ahora.Add(-50 * time.Millisecond), AMR: []string{"saml"}}
	lecturas := 0
	if pidePromptLogin(vuelta) {
		t.Fatalf("la vuelta de «volver a entrar» %q vuelve a obligar a entrar: bucle", vuelta.URL.RequestURI())
	}
	if falta, _ := faltaSegundoFactor(t.Context(), parseAuthz(vuelta), sso, lecturaDeCuenta(true, &lecturas)); !falta {
		t.Errorf("la vuelta de \"volver a entrar\" %q emite el código a una sesión SSO sin pedir el segundo factor", vuelta.URL.RequestURI())
	}
}

// En /authorize el paso se pide como mucho una vez por viaje: lo que sale de él es
// una sesión con `mfa` (el código) o con `webauthn` (la passkey del mismo
// formulario), y las dos pasan. Una llave sin PIN da `webauthn` a secas; pedirle
// otra vez el paso daría la misma llave y otra vuelta al formulario, sin salida,
// también para entrar en la consola, que sí la acepta (requireStepUp).
//
// VISTO EN ROJO (2026-12-06): con faltaSegundoFactor usando authn.SegundoFactor en
// vez de hasMFA, «una sesión con [webauthn] vuelve al paso del segundo factor:
// otra vuelta sin salida».
func TestElPasoDelSegundoFactorSePideUnaVez(t *testing.T) {
	ahora := time.Now()
	r := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?client_id=sytue-console&max_age=300&redirect_uri=https%3A%2F%2Fconsole.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s&"+paramReidentificar+"=1", http.NoBody)
	req := parseAuthz(r)
	for _, amr := range [][]string{{"webauthn"}, {"webauthn", "mfa"}, {"pwd", "mfa"}, {"pwd", "otp"}} {
		lecturas := 0
		sess := domain.Session{AuthTime: ahora.Add(-time.Second), AMR: amr}
		if falta, _ := faltaSegundoFactor(t.Context(), req, sess, lecturaDeCuenta(true, &lecturas)); falta || lecturas != 0 {
			t.Errorf("una sesión con %v vuelve al paso del segundo factor: otra vuelta sin salida", amr)
		}
	}
}
