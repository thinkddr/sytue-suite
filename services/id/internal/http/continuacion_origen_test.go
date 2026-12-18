// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// El paso del segundo factor prueba el segundo factor; no vuelve a identificar a
// nadie. La sesión que abre el código conserva el `auth_time` y el primer factor de
// la sesión sobre la que se pidió (mig 0132): sobre un SSO de hace tres días, el
// código daba una sesión «de ahora» con `pwd`+`mfa`, y con ella se soltaba una
// fuente, se vaciaba la bóveda o se borraba la cuenta sin haber vuelto a entrar, y
// el `amr` decía contraseña a quien nunca la había dado. El login con contraseña
// sí es una entrada nueva: su continuación no lleva `auth_time` y la sesión toma el
// de ahora (createSessionDesde).
//
// VISTO EN ROJO (2026-12-13): con sesionTrasElCodigo devolviendo lo de antes
// (`pwd`+`mfa` y auth_time a cero, la hora del código), el SSO de hace tres días
// salía con [pwd mfa] y sin su auth_time; sin slices.Clone, «la sesión escribió en
// el amr de la continuación: [pwd]».
func TestElCodigoNoFabricaUnaIdentificacionReciente(t *testing.T) {
	hace3dias := time.Now().Add(-72 * time.Hour).UTC()
	casos := []struct {
		nombre   string
		cont     domain.MFAContinuation
		amr      []string
		authTime time.Time
	}{
		{"SSO de hace tres días", domain.MFAContinuation{AMR: []string{"federated"}, AuthTime: hace3dias}, []string{"federated", "mfa"}, hace3dias},
		{"SAML de hace tres días", domain.MFAContinuation{AMR: []string{"saml"}, AuthTime: hace3dias}, []string{"saml", "mfa"}, hace3dias},
		{"contraseña recién dada en el login", domain.MFAContinuation{AMR: []string{"pwd"}}, []string{"pwd", "mfa"}, time.Time{}},
		{"continuación de antes de la 0132", domain.MFAContinuation{}, []string{"mfa"}, time.Time{}},
	}
	for _, c := range casos {
		amr, authTime := sesionTrasElCodigo(c.cont)
		if !slices.Equal(amr, c.amr) || !authTime.Equal(c.authTime) {
			t.Errorf("%s: amr %v y auth_time %v, quiero %v y %v", c.nombre, amr, authTime, c.amr, c.authTime)
		}
	}

	// El amr de la sesión no comparte memoria con el de la continuación.
	cont := domain.MFAContinuation{AMR: make([]string, 1, 4)}
	cont.AMR[0] = "federated"
	amr, _ := sesionTrasElCodigo(cont)
	amr[0] = "pwd"
	if cont.AMR[0] != "federated" {
		t.Fatalf("la sesión escribió en el amr de la continuación: %v", cont.AMR)
	}
}

// La marca de reidentificación sin `max_age` es la vuelta de un login recién hecho
// y llega con una sesión de segundos. Con una sesión de hace días —una vuelta que
// quedó en el historial, o la marca puesta a mano— ya no basta con el paso del
// segundo factor, que conserva el auth_time viejo: el código saldría con una
// identificación que el servicio rechaza otra vez. Se manda a entrar. Y sin la
// marca, una autorización corriente con sesión vieja sigue su camino.
//
// VISTO EN ROJO (2026-12-13): con la regla de antes (sin `max_age`, nunca se pide
// entrar), «la marca con una sesión de hace tres días no manda a /login/».
func TestLaMarcaConUnaSesionViejaMandaAEntrar(t *testing.T) {
	ahora := time.Now()
	const base = "/oauth2/authorize?client_id=sytue-drive&redirect_uri=https%3A%2F%2Fdrive.example%2Fauth%2Fcallback&response_type=code&scope=openid&state=s"
	conMarca := parseAuthz(httptest.NewRequest(http.MethodGet, base+"&"+paramReidentificar+"=1", http.NoBody))
	sinMarca := parseAuthz(httptest.NewRequest(http.MethodGet, base, http.NoBody))
	vieja := domain.Session{AuthTime: ahora.Add(-72 * time.Hour)}
	recien := domain.Session{AuthTime: ahora.Add(-2 * time.Second)}

	if !pideIdentificarseOtraVez(conMarca, vieja, ahora) {
		t.Error("la marca con una sesión de hace tres días no manda a /login/")
	}
	if pideIdentificarseOtraVez(conMarca, recien, ahora) {
		t.Error("la marca con la sesión recién abierta manda otra vez a /login/: bucle sin salida")
	}
	if pideIdentificarseOtraVez(sinMarca, vieja, ahora) {
		t.Error("una autorización sin marca ni max_age pide entrar por tener una sesión vieja")
	}
}

// Un cliente que admite una identificación de hasta un día (`max_age=86400`) y
// una sesión SSO de hace tres horas: falta solo el segundo factor, y tras el
// código, que conserva las tres horas, la vuelta tiene que emitirlo. Si la vuelta
// cambiara ese `max_age` por la marca, que mira cinco minutos, mandaría a entrar
// otra vez y a dar el código dos veces. La marca solo sustituye a los `max_age`
// más cortos que su ventana, que son los que hacían el bucle (0, o el minuto del
// bloqueo de la app de escritorio).
//
// VISTO EN ROJO (2026-12-13): quitando siempre `max_age` de la vuelta, como antes,
// «max_age=86400: tras el código, la vuelta
// "/oauth2/authorize?client_id=tercero&redirect_uri=…&sytue_reauth=1" manda a
// entrar otra vez».
func TestUnMaxAgeLargoNoObligaAEntrarTrasElCodigo(t *testing.T) {
	ahora := time.Now()
	const base = "/oauth2/authorize?client_id=tercero&redirect_uri=https%3A%2F%2Ftercero.example%2Fcb&response_type=code&scope=openid&state=s"
	hace3h := domain.Session{AuthTime: ahora.Add(-3 * time.Hour)}
	r := httptest.NewRequest(http.MethodGet, base+"&max_age=86400", http.NoBody)
	if pideIdentificarseOtraVez(parseAuthz(r), hace3h, ahora) {
		t.Fatal("max_age=86400 no admite una sesión de hace tres horas")
	}
	vuelta := httptest.NewRequest(http.MethodGet, vueltaTrasIdentificarse(r), http.NoBody)
	if pideIdentificarseOtraVez(parseAuthz(vuelta), hace3h, ahora.Add(4*time.Minute)) {
		t.Errorf("max_age=86400: tras el código, la vuelta %q manda a entrar otra vez", vuelta.URL.RequestURI())
	}
	if !pideReidentificarse(parseAuthz(vuelta)) {
		t.Errorf("max_age=86400: la vuelta %q ya no pide el segundo factor", vuelta.URL.RequestURI())
	}

	// Los cortos siguen cambiándose por la marca: con ellos la sesión recién abierta
	// ya no cumplía (TestReidentificarseConMaxAgeCeroNoEsUnBucle).
	for _, corto := range []string{"0", "60", "299"} {
		vuelta := httptest.NewRequest(http.MethodGet, vueltaTrasIdentificarse(httptest.NewRequest(http.MethodGet, base+"&max_age="+corto, http.NoBody)), http.NoBody)
		if q := vuelta.URL.Query(); q.Has("max_age") || q.Get(paramReidentificar) != "1" {
			t.Errorf("max_age=%s: la vuelta %q no cambia max_age por la marca", corto, vuelta.URL.RequestURI())
		}
	}
}
