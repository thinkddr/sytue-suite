// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hubhttp

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/hub/internal/notify"
)

// La señal de cambios (`datos`) entra por la puerta de estado solo con un producto de
// la lista cerrada, y sale con {"producto"} y NADA más: lo que el emisor añadiera iría
// por el flujo a todas las pantallas de la persona. Visto en rojo dejando pasar
// `req.Data` tal cual (salía el título) y sin `datos` en eventosDeEstado (400).
func TestLaSenalDeCambiosSoloLlevaElProducto(t *testing.T) {
	n := &fakeNotifier{}
	h := newHandlers(nil, n, nil, nil, nil)
	mandar := func(cuerpo string) int {
		rec := httptest.NewRecorder()
		h.CreateInternalEvent(rec, request(t, http.MethodPost, "/internal/events", nil, cuerpo))
		return rec.Code
	}
	if c := mandar(`{"tenant":"acme","subject":"ana","event":"datos","data":{"producto":"calendar","title":"Cena con Luis"}}`); c != http.StatusAccepted {
		t.Fatalf("datos de calendar: HTTP %d, quiero 202", c)
	}
	if n.evento != "datos" || n.datos != `{"producto":"calendar"}` {
		t.Fatalf("sale %s %s, quiero datos {\"producto\":\"calendar\"}", n.evento, n.datos)
	}
	for _, cuerpo := range []string{
		`{"tenant":"acme","subject":"ana","event":"datos","data":{"producto":"avatar"}}`,
		`{"tenant":"acme","subject":"ana","event":"datos","data":{}}`,
		`{"tenant":"acme","subject":"ana","event":"datos"}`,
		`{"tenant":"acme","subject":"ana","event":"datos","data":["mail"]}`,
	} {
		n.evento = ""
		if c := mandar(cuerpo); c != http.StatusBadRequest || n.evento != "" {
			t.Errorf("%s: HTTP %d (publicado %q), quiero 400 sin publicar", cuerpo, c, n.evento)
		}
	}
}

// El destinatario de todas sus organizaciones (hubnotify.ALaPersona) solo entra con la
// señal: un avatar o cualquier otro evento de estado es de la organización en la que
// ocurrió. Y un `persona:` vacío no es nadie.
//
// VISTO EN ROJO (2026-12-05) sin la comprobación de CreateInternalEvent: el avatar a
// `persona:ana` y el `persona:` vacío salieron con 202 y se publicaron.
func TestALaPersonaSoloConLaSenal(t *testing.T) {
	n := &fakeNotifier{}
	h := newHandlers(nil, n, nil, nil, nil)
	mandar := func(cuerpo string) int {
		rec := httptest.NewRecorder()
		h.CreateInternalEvent(rec, request(t, http.MethodPost, "/internal/events", nil, cuerpo))
		return rec.Code
	}
	if c := mandar(`{"tenant":"acme","subject":"persona:ana","event":"datos","data":{"producto":"pdf"}}`); c != http.StatusAccepted || n.evento != "datos" {
		t.Fatalf("la señal a la persona: HTTP %d (publicado %q), quiero 202", c, n.evento)
	}
	for _, cuerpo := range []string{
		`{"tenant":"acme","subject":"persona:ana","event":"avatar","data":{}}`,
		`{"tenant":"acme","subject":"persona:","event":"datos","data":{"producto":"pdf"}}`,
	} {
		n.evento = ""
		if c := mandar(cuerpo); c != http.StatusBadRequest || n.evento != "" {
			t.Errorf("%s: HTTP %d (publicado %q), quiero 400 sin publicar", cuerpo, c, n.evento)
		}
	}
}

// Los destinatarios colectivos (un grupo, un rol, toda la organización) entran como la
// señal y como nada más, y vacíos no son de nadie. Un aviso a uno de ellos se rechaza:
// se guardaría para un buzón que no lee nadie.
//
// VISTO EN ROJO (2026-12-05) con la comprobación de antes, que solo miraba `persona:`:
// el avatar a `grupo:ventas` y a `organizacion:*` y los `grupo:` y `rol:` vacíos
// salieron con 202; y sin la de CreateInternalNotification, los avisos a
// `organizacion:*`, `grupo:ventas` y `persona:ana` se crearon (201).
func TestLosColectivosSoloConLaSenal(t *testing.T) {
	n := &fakeNotifier{}
	h := newHandlers(nil, n, nil, nil, nil)
	mandar := func(cuerpo string) int {
		rec := httptest.NewRecorder()
		h.CreateInternalEvent(rec, request(t, http.MethodPost, "/internal/events", nil, cuerpo))
		return rec.Code
	}
	for _, sujeto := range []string{"grupo:ventas", "rol:admin", "organizacion:*"} {
		n.evento = ""
		if c := mandar(`{"tenant":"acme","subject":"` + sujeto + `","event":"datos","data":{"producto":"bases"}}`); c != http.StatusAccepted || n.evento != "datos" {
			t.Errorf("la señal a %s: HTTP %d (publicado %q), quiero 202", sujeto, c, n.evento)
		}
	}
	for _, cuerpo := range []string{
		`{"tenant":"acme","subject":"grupo:ventas","event":"avatar","data":{}}`,
		`{"tenant":"acme","subject":"organizacion:*","event":"avatar","data":{}}`,
		`{"tenant":"acme","subject":"grupo:","event":"datos","data":{"producto":"bases"}}`,
		`{"tenant":"acme","subject":"rol:","event":"datos","data":{"producto":"docs"}}`,
	} {
		n.evento = ""
		if c := mandar(cuerpo); c != http.StatusBadRequest || n.evento != "" {
			t.Errorf("%s: HTTP %d (publicado %q), quiero 400 sin publicar", cuerpo, c, n.evento)
		}
	}
	for _, sujeto := range []string{"organizacion:*", "grupo:ventas", "persona:ana"} {
		rec := httptest.NewRecorder()
		h.CreateInternalNotification(rec, request(t, http.MethodPost, "/internal/notifications", nil,
			`{"tenant":"acme","subject":"`+sujeto+`","source":"bases","type":"x","title":"Hola"}`))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("un aviso a %s: HTTP %d, quiero 400", sujeto, rec.Code)
		}
	}
}

// El flujo de una sesión la suscribe a sus grupos, sus roles y su organización: la
// señal a uno de ellos le llega por el SSE.
//
// VISTO EN ROJO (2026-12-05) suscribiendo solo `dest`, como antes: la señal al grupo
// no llegó en los cinco segundos.
func TestElFlujoOyeLaSenalDeSusGruposYSuOrganizacion(t *testing.T) {
	hub := notify.NewHub(8)
	h := newHandlers(nil, &fakeNotifier{}, nil, nil, hub)
	claims := authn.Claims{Subject: "ana", Tenant: "acme", Groups: []string{"ventas"}, Roles: []string{"member"}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := tenancy.Into(authn.Into(r.Context(), claims), tenancy.Tenant{Slug: "acme"})
		h.Stream(w, r.WithContext(ctx))
	}))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lineas := make(chan string, 16)
	go func() {
		s := bufio.NewScanner(resp.Body)
		for s.Scan() {
			lineas <- s.Text()
		}
		close(lineas)
	}()
	esperar := func(quiero string) {
		t.Helper()
		plazo := time.After(5 * time.Second)
		for {
			select {
			case l, ok := <-lineas:
				if !ok {
					t.Fatalf("el flujo se cerró esperando %q", quiero)
				}
				if l == quiero {
					return
				}
			case <-plazo:
				t.Fatalf("no llegó %q", quiero)
			}
		}
	}
	esperar("event: ready")
	for _, sujeto := range []string{hubnotify.AlGrupo("ventas"), hubnotify.AlRol("member"), hubnotify.ATodaLaOrganizacion} {
		hub.Dispatch("acme", sujeto, notify.Evento{Nombre: hubnotify.EventoDatos, Datos: hubnotify.DatosCambio{Producto: "bases"}})
		esperar("event: datos")
	}
}
