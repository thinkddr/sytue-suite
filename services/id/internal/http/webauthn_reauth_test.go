// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

// conToken monta la petición como la deja requireAccessToken: con los claims del
// Bearer en el contexto. Es la vía de la app «Mi cuenta» (su BFF reenvía el token).
func conToken(r *http.Request, authTime time.Time) *http.Request {
	c := tokenClaims{Subject: "persona-1", AMR: []string{"pwd"}, AuthTime: authTime}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyClaims{}, c))
}

// atender llama al handler y dice si llegó al almacén: el Server de la prueba no
// tiene, así que pasar de la verja acaba en pánico. Lo que se vigila es que una
// identificación vieja se pare ANTES de tocar nada.
func atender(h http.HandlerFunc, r *http.Request) (rec *httptest.ResponseRecorder, llegoAlAlmacen bool) {
	rec = httptest.NewRecorder()
	defer func() {
		if recover() != nil {
			llegoAlAlmacen = true
		}
	}()
	h(rec, r)
	return rec, false
}

// Con una sesión vieja robada se podía registrar una passkey propia, entrar con ella
// (sesión fresca, `webauthn`+`mfa`) y desde ahí empezar de cero, vaciar la bóveda o
// borrar la cuenta (hallazgo 41): registrar rodeaba la identificación reciente que ya
// piden esas tres. Y quitar passkeys con la sesión sola retiraba los sobres que abren
// la clave de desbloqueo. Alta (begin y finish) y baja piden ahora haberse
// identificado hace poco, con un código propio para que la interfaz mande a volver a
// entrar en vez de enseñar un error genérico. Un token sin `auth_time` (el de una
// impersonación) no cuenta como reciente.
//
// finish tiene más margen que begin (identificadoParaAcabarElAlta, ver
// TestAcabarElAltaDeUnaPasskeyNoCaducaAMitadDeLaCeremonia): por eso su
// identificación vieja es de hace veinte minutos y no de diez.
// VISTO EN ROJO (2026-12-07): anulando a mano la regla (siempre vale), con la identificación vieja (diez minutos; veinte en finish) o sin auth_time, begin llegaba al almacén, finish contestaba 400 (clientData) y la baja 404: ninguno passkey_reauth.
func TestAltaYBajaDePasskeyPidenIdentificacionReciente(t *testing.T) {
	s := &Server{}
	handlers := []struct {
		nombre string
		h      http.HandlerFunc
		metodo string
		ruta   string
		vieja  time.Duration
	}{
		{"alta (begin)", s.handleWebAuthnRegisterBegin, http.MethodPost, "/api/v1/webauthn/register/begin", 10 * time.Minute},
		{"alta (finish)", s.handleWebAuthnRegisterFinish, http.MethodPost, "/api/v1/webauthn/register/finish", 20 * time.Minute},
		{"baja", s.handleMePasskeyDelete, http.MethodDelete, "/api/v1/webauthn/credentials/00000000-0000-0000-0000-000000000001", 10 * time.Minute},
	}
	for _, h := range handlers {
		for _, vieja := range []struct {
			nombre   string
			authTime time.Time
		}{
			{"vieja", time.Now().Add(-h.vieja)},
			{"sin auth_time", time.Time{}},
		} {
			r := conToken(httptest.NewRequest(h.metodo, h.ruta, strings.NewReader("{}")), vieja.authTime)
			rec, llego := atender(h.h, r)
			if llego {
				t.Errorf("%s, identificación %s: pasó de la verja y llegó al almacén", h.nombre, vieja.nombre)
				continue
			}
			if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"passkey_reauth"`) {
				t.Errorf("%s, identificación %s: %d %s, quiero 403 passkey_reauth", h.nombre, vieja.nombre, rec.Code, rec.Body)
			}
		}
	}
}

// conCredencial pone el `{id}` de la ruta como lo deja chi, para que la baja llegue
// hasta donde de verdad borra.
func conCredencial(r *http.Request, id string) *http.Request {
	rc := chi.NewRouteContext()
	rc.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rc))
}

// La otra mitad, por los handlers y no por la verja suelta: quien acaba de entrar
// pasa, sin que se le pida el segundo factor. Una cuenta con solo contraseña, o solo
// SSO, añade su primera passkey justo después de entrar; y una que solo entra con
// passkey vuelve a entrar con ella y queda fresca. Sin esto la verja de arriba sería
// un muro.
//
// Cubre la vía del Bearer. La de la cookie (fetch de /account/passkeys/… y el
// formulario de baja) necesita la sesión del almacén y la cubre
// TestPasskeysConIdentificacionViejaMandanAVolverAEntrar (integración); las dos
// vías pasan por la misma regla (verjaPasskeys).
// VISTO EN ROJO (2026-12-07): invirtiendo a mano identificadoHacePoco e identificadoParaAcabarElAlta (siempre falso), los tres daban 403 passkey_reauth.
func TestAltaYBajaDePasskeyDejanPasarAQuienAcabaDeEntrar(t *testing.T) {
	s := &Server{}
	const id = "00000000-0000-0000-0000-000000000001"
	hace := time.Now().Add(-time.Minute)

	// begin: pasa y va a leer la cuenta.
	if rec, llego := atender(s.handleWebAuthnRegisterBegin, conToken(httptest.NewRequest(http.MethodPost, "/api/v1/webauthn/register/begin", http.NoBody), hace)); !llego {
		t.Errorf("alta (begin) de hace un minuto: %d %s, quiero que pase de la verja", rec.Code, rec.Body)
	}
	// finish: pasa y se queja del cuerpo vacío, que es lo siguiente que mira.
	if rec, llego := atender(s.handleWebAuthnRegisterFinish, conToken(httptest.NewRequest(http.MethodPost, "/api/v1/webauthn/register/finish", strings.NewReader("{}")), hace)); llego || rec.Code != http.StatusBadRequest {
		t.Errorf("alta (finish) de hace un minuto: %d %s, quiero 400 por el cuerpo", rec.Code, rec.Body)
	}
	// baja: pasa y va a mirar si es la última.
	if rec, llego := atender(s.handleMePasskeyDelete, conCredencial(conToken(httptest.NewRequest(http.MethodDelete, "/api/v1/webauthn/credentials/"+id, http.NoBody), hace), id)); !llego {
		t.Errorf("baja de hace un minuto: %d %s, quiero que pase de la verja", rec.Code, rec.Body)
	}

	// Y sin credencial ninguna, 401 y no el 403 de volver a entrar: no hay a quién
	// mandar a identificarse otra vez.
	if _, err := s.webauthnUserReciente(httptest.NewRequest(http.MethodPost, "/account/passkeys/begin", http.NoBody)); err == nil || !strings.Contains(err.Error(), "unauthorized") {
		t.Fatalf("sin sesión ni token: %v, quiero unauthorized", err)
	}
}

// finish mira la identificación con el margen del alta, no con la ventana de begin.
// Quien pulsa «Añadir» al minuto cuatro tiene la ceremonia entera por delante (el
// reto vive cinco minutos): una llave nueva a la que hay que ponerle PIN, o un
// llavero sincronizado lento, acababan en passkey_reauth DESPUÉS de que el
// autenticador creara la credencial, y quedaba una passkey fantasma en el selector
// del sistema que no abre nada. No abre la puerta a una sesión vieja: el reto solo
// sale de un begin con identificación reciente, y solo lo ve el navegador que lo pidió.
// VISTO EN ROJO (2026-12-07): con la regla de begin en finish, una identificación de hace siete minutos daba 403 passkey_reauth.
func TestAcabarElAltaDeUnaPasskeyNoCaducaAMitadDeLaCeremonia(t *testing.T) {
	s := &Server{}
	r := conToken(httptest.NewRequest(http.MethodPost, "/api/v1/webauthn/register/finish", strings.NewReader("{}")), time.Now().Add(-7*time.Minute))
	if rec, _ := atender(s.handleWebAuthnRegisterFinish, r); rec.Code == http.StatusForbidden {
		t.Fatalf("finish a los siete minutos de entrar: %d %s, quiero que pase de la verja", rec.Code, rec.Body)
	}
}
