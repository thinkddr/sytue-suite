// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !edicionlocal

package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

const eventoPrueba = "0b6a4c8e-1f2d-4e3a-9b5c-7d8e9f0a1b2c"

// Cada aviso lleva los botones que quien lo pinta sabe hacer, y ninguno más: el Hub, que
// avisa por las apps cerradas, no ofrece archivar un correo.
//
// VISTO EN ROJO (24-12-2026) sin mirar conApp: el aviso del Hub traía «Archivar».
func TestLosBotonesDeCadaAviso(t *testing.T) {
	casos := []struct {
		tipo                   string
		conApp, texto, reunion bool
		quiero                 string
	}{
		{"mail.message.received", true, true, false, "archivar leer responder"},
		{"mail.message.received", true, false, false, "archivar leer responder"},
		{"mail.message.received", false, true, false, "leer"},
		{"rooms.message", true, true, false, "responder leer"},
		{"rooms.mention", true, true, false, "responder leer"},
		{"rooms.message", true, false, false, "leer"},
		{"rooms.message", false, true, false, "leer"},
		{"calendar.reminder.due", false, false, false, "posponer"},
		{"calendar.reminder.due", false, false, true, "unirse posponer"},
		{"notes.reminder.due", false, true, false, "leer"},
		{"drive.shared", false, true, false, "leer"},
	}
	for _, c := range casos {
		if got := strings.Join(idsDeAcciones(c.tipo, c.conApp, c.texto, c.reunion), " "); got != c.quiero {
			t.Errorf("%s (app %v, texto %v, reunión %v): %q; quería %q", c.tipo, c.conApp, c.texto, c.reunion, got, c.quiero)
		}
	}
}

// ponerBotones hace de sistema que pinta botones, y vuelve a poner el de verdad.
func ponerBotones(t *testing.T, botones, texto bool) {
	t.Helper()
	accionesDeAviso = func() (bool, bool) { return botones, texto }
	t.Cleanup(func() { accionesDeAviso = escritorio.AccionesDeAviso })
}

// Un sistema sin botones no recibe ninguno, y todos salen con su texto traducido.
func TestLosBotonesLlevanTexto(t *testing.T) {
	a := nuevoAvisosBarra(traductorPrueba(t), nil)
	a.alActuar = map[string]func(api.HubNotification, string, string) bool{
		"rooms.message": func(api.HubNotification, string, string) bool { return true },
		tipoCorreo:      func(api.HubNotification, string, string) bool { return true },
	}
	ponerBotones(t, false, false)
	if r := a.accionesDe(api.HubNotification{Type: tipoCorreo}, false); r != nil {
		t.Errorf("un sistema sin botones recibe %v", r)
	}
	ponerBotones(t, true, true)
	for _, tipo := range []string{tipoCorreo, "rooms.message", tipoRecordatorio} {
		for _, x := range a.accionesDe(api.HubNotification{Type: tipo}, true) {
			if x.Titulo == "" || strings.Contains(x.Titulo, "shell.") {
				t.Errorf("%s: el botón %q dice %q", tipo, x.ID, x.Titulo)
			}
			// Solo un mensaje se contesta en el aviso; un correo, en su redactor.
			if quiero := x.ID == AccionResponder && tipo == "rooms.message"; x.Texto != quiero {
				t.Errorf("%s: el botón %q pide texto: %v", tipo, x.ID, x.Texto)
			}
			// Los que siguen en la ventana la traen delante; los demás se hacen donde se esté.
			if quiero := x.ID == accionUnirse || (x.ID == AccionResponder && tipo == tipoCorreo); x.Abre != quiero {
				t.Errorf("%s: el botón %q trae la ventana: %v", tipo, x.ID, x.Abre)
			}
		}
	}
}

// Lo que la app hace se da por leído; lo que dice que no ha podido hacer abre el destino,
// que es donde la persona lo puede terminar.
//
// VISTO EN ROJO sin el `default` de actuar: «Archivar» con la bandeja sin montar no hacía
// nada, y quien lo pulsó lo daba por archivado.
func TestUnBotonQueNoSePuedeHacerAbreElDestino(t *testing.T) {
	hub := &hubDeMentira{enviar: make(chan string, 4), conexion: make(chan struct{}, 4)}
	srv := httptest.NewServer(hub)
	t.Cleanup(srv.Close)
	s := suiteConSesion(t)
	s.Hub = api.NewHub(srv.URL, sesionDePrueba{}, nil)
	a := nuevoAvisosBarra(traductorPrueba(t), s)
	a.hub = s.Hub
	var idos []string
	a.irA = func(_, direccion string) { idos = append(idos, direccion) }
	hecho := true
	var pedido []string
	a.alActuar = map[string]func(api.HubNotification, string, string) bool{
		tipoCorreo: func(n api.HubNotification, id, _ string) bool { pedido = append(pedido, n.ID+" "+id); return hecho },
	}
	leidos := func() (r []string) { hub.leer(func() { r = slices.Clone(hub.leidos) }); return r }
	n := api.HubNotification{ID: "n1", Source: "mail", Type: tipoCorreo, URL: "https://mail.sytue.eu/mail/acme/?thread=" + eventoPrueba}

	a.actuar(n, AccionArchivar, "", "")
	esperar(t, func() bool { return slices.Contains(leidos(), "n1") })
	if len(idos) != 0 || !slices.Equal(pedido, []string{"n1 archivar"}) {
		t.Errorf("hecho en la app, abre %v (pedido %v)", idos, pedido)
	}
	hecho, n.ID = false, "n2"
	a.actuar(n, AccionArchivar, "", "")
	if !slices.Equal(idos, []string{n.URL}) {
		t.Errorf("lo que no se ha podido hacer no abre el correo: %v", idos)
	}
	// «Marcar como leída» lo sabe hacer cualquiera, sin la app.
	n.ID, idos = "n3", nil
	a.actuar(n, AccionLeer, "", "")
	esperar(t, func() bool { return slices.Contains(leidos(), "n3") })
	if len(idos) != 0 {
		t.Errorf("marcar como leída abre %v", idos)
	}
	// Una reunión de Rooms, en su app y no en el navegador.
	reunion := "https://rooms." + a.apex() + "/rooms/?rooms=" + eventoPrueba
	a.actuar(api.HubNotification{ID: "n4", Type: tipoRecordatorio}, accionUnirse, "", reunion)
	if !slices.Equal(idos, []string{reunion}) {
		t.Errorf("«Unirse» abre %v", idos)
	}
}

// «Posponer» busca el recordatorio del evento del aviso, el de esa hora, y lo pospone diez
// minutos; si ya no está pendiente lo dice, para que el botón abra el evento.
//
// VISTO EN ROJO sin comparar la hora: en un evento que se repite se posponía también el de
// la semana pasada.
func TestPosponerDesdeElAviso(t *testing.T) {
	var pospuestos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			pospuestos = append(pospuestos, r.URL.Path)
			_, _ = fmt.Fprint(w, `{"trigger_at":"2026-12-24T10:10:00Z"}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"reminders":[
			{"id":"r1","event_id":%[1]q,"dtstart":"2026-12-24T10:00:00Z"},
			{"id":"r2","event_id":%[1]q,"dtstart":"2026-12-17T10:00:00Z"},
			{"id":"r3","event_id":"otro","dtstart":"2026-12-24T10:00:00Z"}]}`, eventoPrueba)
	}))
	t.Cleanup(srv.Close)
	a := nuevoAvisosBarra(traductorPrueba(t), suiteConSesion(t))
	a.calendario = func() *api.Calendars { return api.NewCalendars(srv.URL, sesionDePrueba{}, nil) }
	n := api.HubNotification{
		Type: tipoRecordatorio, URL: "https://calendar.sytue.eu/calendar/acme/events/" + eventoPrueba,
		Params: map[string]string{"start": "2026-12-24T10:00:00Z"},
	}
	if err := a.posponer(n); err != nil {
		t.Fatal(err)
	}
	if len(pospuestos) != 1 || !strings.Contains(pospuestos[0], "r1") {
		t.Errorf("se pospone %v; quería solo r1", pospuestos)
	}
	n.Params["start"] = "2027-01-01T10:00:00Z"
	if err := a.posponer(n); err == nil {
		t.Error("un recordatorio que ya no está pendiente se da por pospuesto")
	}
}
