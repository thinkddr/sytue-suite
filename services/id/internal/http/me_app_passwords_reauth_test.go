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
)

// conTokenDeOrganizacion es conToken con la organización activa en el token, que
// es de donde sale la organización de una contraseña de aplicación
// (appPasswordOrg): sin ella el handler se para antes del almacén por otro motivo.
func conTokenDeOrganizacion(r *http.Request, authTime time.Time) *http.Request {
	c := tokenClaims{Subject: "persona-1", Tenant: "acme", AMR: []string{"pwd"}, AuthTime: authTime}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyClaims{}, c))
}

// contrasenasDeAplicacion son los tres caminos de la API que dan una contraseña de
// aplicación nueva: crearla, el perfil de Apple (la lleva dentro) y el enlace del
// iPhone (la crea al canjearlo, sin sesión).
func contrasenasDeAplicacion(s *Server) []struct {
	nombre string
	h      http.HandlerFunc
	ruta   string
} {
	return []struct {
		nombre string
		h      http.HandlerFunc
		ruta   string
	}{
		{"crear", s.handleMeAppPasswordCreate, "/api/v1/me/app-passwords"},
		{"perfil de Apple", s.handleMeAppleProfile, "/api/v1/me/apple-profile"},
		{"enlace del perfil", s.handleMeAppleProfileLink, "/api/v1/me/apple-profile/link"},
	}
}

// Una contraseña de aplicación entra sin segundo factor, no caduca y sirve desde
// cualquier sitio (IMAP, SMTP, WebDAV): con una sesión vieja robada bastaba para
// llevarse una y seguir leyendo el correo y los archivos de la persona después de
// cerrarse la sesión. Crearla pide haberse identificado hace poco, como dar de alta
// una passkey, con un código propio para que la interfaz mande a volver a entrar.
// Un token sin `auth_time` (el de una impersonación) no cuenta como reciente.
//
// VISTO EN ROJO (2026-12-13): con verjaContrasenasDeAplicacion dejando pasar
// siempre, los tres caminos, con la identificación de hace diez minutos o sin
// auth_time, pasaban de la verja y llegaban al almacén.
func TestCrearContrasenaDeAplicacionPideIdentificacionReciente(t *testing.T) {
	s := &Server{}
	for _, h := range contrasenasDeAplicacion(s) {
		for nombre, authTime := range map[string]time.Time{
			"de hace diez minutos": time.Now().Add(-10 * time.Minute),
			"sin auth_time":        {},
		} {
			r := conTokenDeOrganizacion(httptest.NewRequest(http.MethodPost, h.ruta, strings.NewReader(`{"label":"Thunderbird"}`)), authTime)
			rec, llego := atender(h.h, r)
			if llego {
				t.Errorf("%s, identificación %s: pasó de la verja y llegó al almacén", h.nombre, nombre)
				continue
			}
			if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"app_password_reauth"`) {
				t.Errorf("%s, identificación %s: %d %s, quiero 403 app_password_reauth", h.nombre, nombre, rec.Code, rec.Body)
			}
		}
	}
}

// La otra mitad: quien acaba de identificarse la crea sin más: quien configura su
// cliente de correo desde «Mi cuenta» nada más entrar con su contraseña o su SSO, o
// la app nativa que vuelve de «Volver a entrar» (`max_age=0`). Sin esto la verja de
// arriba sería un muro. Una app nativa que entra reutilizando una sesión del
// navegador de hace días NO es este caso: su token trae el `auth_time` de entonces
// y recibe app_password_reauth (ver exigirIdentificacionParaContrasenaApp).
//
// VISTO EN ROJO (2026-12-13): con verjaContrasenasDeAplicacion rechazando siempre,
// los tres caminos daban 403 app_password_reauth a una identificación de hace un
// minuto.
func TestCrearContrasenaDeAplicacionDejaPasarAQuienAcabaDeEntrar(t *testing.T) {
	s := &Server{}
	for _, h := range contrasenasDeAplicacion(s) {
		r := conTokenDeOrganizacion(httptest.NewRequest(http.MethodPost, h.ruta, strings.NewReader(`{"label":"Thunderbird"}`)), time.Now().Add(-time.Minute))
		if rec, llego := atender(h.h, r); !llego {
			t.Errorf("%s de hace un minuto: %d %s, quiero que pase de la verja", h.nombre, rec.Code, rec.Body)
		}
	}
}

// El formulario de /account, rechazado por la misma regla, vuelve a la tarjeta con
// el motivo y la salida a volver a entrar, que regresa a esa misma tarjeta.
//
// VISTO EN ROJO (2026-12-13): con la vuelta del aviso en "/account", «el aviso no
// lleva la salida a volver a entrar» (href "/login/?return_to=%2Faccount").
func TestElAvisoDeContrasenasDeAplicacionLlevaLaSalida(t *testing.T) {
	aviso := avisoVolverAEntrarContrasenasApp("es")
	if !strings.Contains(aviso, `href="/login/?return_to=%2Faccount%23app-passwords"`) || !strings.Contains(aviso, `role="alert"`) {
		t.Fatalf("el aviso no lleva la salida a volver a entrar: %s", aviso)
	}
}

// El 403 de la verja no gasta el cubo del login. Las apps nativas ya publicadas no
// conocen app_password_reauth y «Drive en el sistema» repite la creación cada vez
// que la app vuelve al primer plano: si cada 403 gastara del cubo (10 por minuto y
// por IP, el mismo de POST /login/), ese reintento de fondo acababa en 429 justo
// cuando alguien detrás de esa IP intentaba entrar. Lo que pasa de la verja sí lo
// gasta, como siempre.
//
// VISTO EN ROJO (2026-12-13): con la cadena en el orden de antes (el límite y luego
// la verja), «20 respuestas 403 gastaron 20 del cubo del login».
func TestElAvisoDeVolverAEntrarNoGastaElCuboDelLogin(t *testing.T) {
	s := &Server{}
	gastos := 0
	limite := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gastos++
			next.ServeHTTP(w, r)
		})
	}
	llegadas := 0
	h := s.altaDeContrasenaApp(limite).HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		llegadas++
		w.WriteHeader(http.StatusCreated)
	})
	vieja := time.Now().Add(-3 * 24 * time.Hour)
	for range 20 {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, conTokenDeOrganizacion(httptest.NewRequest(http.MethodPost, "/api/v1/me/app-passwords", http.NoBody), vieja))
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"app_password_reauth"`) {
			t.Fatalf("sesión de hace tres días: %d %s, quiero 403 app_password_reauth", rec.Code, rec.Body)
		}
	}
	if gastos != 0 || llegadas != 0 {
		t.Fatalf("20 respuestas 403 gastaron %d del cubo del login (y %d llegaron al handler)", gastos, llegadas)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, conTokenDeOrganizacion(httptest.NewRequest(http.MethodPost, "/api/v1/me/app-passwords", http.NoBody), time.Now().Add(-time.Minute)))
	if gastos != 1 || llegadas != 1 || rec.Code != http.StatusCreated {
		t.Fatalf("identificación de hace un minuto: gastos=%d llegadas=%d código=%d, quiero que gaste uno y llegue", gastos, llegadas, rec.Code)
	}
}

// Las apps nativas ya publicadas no saben volver a entrar para crear una contraseña
// de aplicación: su token trae el `auth_time` de la sesión del navegador, a menudo de
// hace días, y «cerrar sesión y entrar» en la app devuelve el mismo. Con la verja,
// Drive en el sistema, los clientes de un clic del Hub y el perfil de Apple dejaban
// de funcionar en esas versiones. Sus tokens (`sytue-desktop` y `sytue-mobile`)
// pasan; los de las webs siguen con la verja.
//
// VISTO EN ROJO (2026-12-13): con verjaDelToken mirando solo el auth_time, los tres
// caminos daban 403 app_password_reauth al token de sytue-desktop y de sytue-mobile
// con la identificación de hace tres días.
func TestLasAppsNativasPublicadasCreanContrasenasSinVolverAEntrar(t *testing.T) {
	s := &Server{}
	vieja := time.Now().Add(-3 * 24 * time.Hour)
	conCliente := func(r *http.Request, cliente string) *http.Request {
		c := tokenClaims{Subject: "persona-1", Tenant: "acme", AMR: []string{"pwd"}, AuthTime: vieja, ClientID: cliente}
		return r.WithContext(context.WithValue(r.Context(), ctxKeyClaims{}, c))
	}
	for _, h := range contrasenasDeAplicacion(s) {
		for _, cliente := range []string{"sytue-desktop", "sytue-mobile"} {
			r := conCliente(httptest.NewRequest(http.MethodPost, h.ruta, strings.NewReader(`{"label":"Este equipo"}`)), cliente)
			if rec, llego := atender(h.h, r); !llego {
				t.Errorf("%s con %s y sesión de hace tres días: %d %s, quiero que pase de la verja", h.nombre, cliente, rec.Code, rec.Body)
			}
		}
		// Una web (el BFF de Mi cuenta) con la misma sesión vieja sigue parada.
		r := conCliente(httptest.NewRequest(http.MethodPost, h.ruta, strings.NewReader(`{"label":"Thunderbird"}`)), "sytue-account")
		if rec, llego := atender(h.h, r); llego || rec.Code != http.StatusForbidden {
			t.Errorf("%s con sytue-account y sesión de hace tres días: %d, quiero 403 app_password_reauth", h.nombre, rec.Code)
		}
	}
	// Y el middleware que va delante del cubo del login, igual.
	llegadas := 0
	h := s.altaDeContrasenaApp(func(next http.Handler) http.Handler { return next }).HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		llegadas++
		w.WriteHeader(http.StatusCreated)
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, conCliente(httptest.NewRequest(http.MethodPost, "/api/v1/me/app-passwords", http.NoBody), "sytue-mobile"))
	if llegadas != 1 || rec.Code != http.StatusCreated {
		t.Fatalf("middleware con sytue-mobile: %d (llegadas %d), quiero que pase", rec.Code, llegadas)
	}
}
