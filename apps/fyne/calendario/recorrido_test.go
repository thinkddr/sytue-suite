// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"io"
	"net/http"
	"os"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada modal que se abre (ver `ui/recorrido`).
func TestRecorridoConSesion(t *testing.T) {
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		capturarEscenasTiendaCalendar(t, dir)
		return
	}
	_, w := appConVentana(t, &servicioFalso{})
	montaje.ComprobarRotacion(t, w, "calendar", iconos.Calendar, true)
	recorrido.Comprobar(t, w, 400)
}

type servicioTiendaCalendar struct{}

func (servicioTiendaCalendar) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/v1/calendars":
		_, _ = io.WriteString(w, `{"calendars":[`+
			`{"id":"trabajo","display_name":"Trabajo","color":"#0f766e","is_default":true},`+
			`{"id":"producto","display_name":"Producto","color":"#2563eb"},`+
			`{"id":"personal","display_name":"Personal","color":"#d97706"}`+
			`]}`)
	case "/api/v1/calendars/shared-with-me":
		_, _ = io.WriteString(w, `{"calendars":[{"id":"equipo","display_name":"Equipo","color":"#7c3aed","permission":"writer","shared_by":"elena@sytue.eu"}]}`)
	case "/api/v1/calendars/trabajo/instances":
		_, _ = io.WriteString(w, `{"instances":[`+
			`{"event":{"id":"t1","summary":"Revisión de diseño","color":"#0f766e"},"start":"2026-09-21T09:30:00Z","end":"2026-09-21T10:30:00Z"},`+
			`{"event":{"id":"t2","summary":"Demo con clientes","color":"#0f766e"},"start":"2026-09-22T11:00:00Z","end":"2026-09-22T12:15:00Z"},`+
			`{"event":{"id":"t3","summary":"Comité semanal","color":"#0f766e"},"start":"2026-09-24T10:00:00Z","end":"2026-09-24T11:00:00Z"},`+
			`{"event":{"id":"t4","summary":"Cierre de trimestre","color":"#0f766e"},"start":"2026-09-29T16:00:00Z","end":"2026-09-29T17:30:00Z"},`+
			`{"event":{"id":"t5","summary":"Planificación Q4","color":"#0f766e"},"start":"2026-09-07T09:00:00Z","end":"2026-09-07T10:30:00Z"},`+
			`{"event":{"id":"t6","summary":"Seguimiento proveedores","color":"#0f766e"},"start":"2026-09-14T11:00:00Z","end":"2026-09-14T12:00:00Z"}`+
			`]}`)
	case "/api/v1/calendars/producto/instances":
		_, _ = io.WriteString(w, `{"instances":[`+
			`{"event":{"id":"p1","summary":"Daily producto","color":"#2563eb"},"start":"2026-09-21T12:00:00Z","end":"2026-09-21T12:45:00Z"},`+
			`{"event":{"id":"p2","summary":"Taller arquitectura","color":"#2563eb"},"start":"2026-09-23T09:30:00Z","end":"2026-09-23T11:30:00Z"},`+
			`{"event":{"id":"p3","summary":"Pruebas lanzamiento v4.5","color":"#2563eb"},"start":"2026-09-25T10:00:00Z","end":"2026-09-25T11:30:00Z"},`+
			`{"event":{"id":"p4","summary":"Retrospectiva sprint","color":"#2563eb"},"start":"2026-09-18T16:00:00Z","end":"2026-09-18T17:00:00Z"},`+
			`{"event":{"id":"p5","summary":"Revisión accesibilidad","color":"#2563eb"},"start":"2026-09-10T15:00:00Z","end":"2026-09-10T16:30:00Z"}`+
			`]}`)
	case "/api/v1/calendars/personal/instances":
		_, _ = io.WriteString(w, `{"instances":[`+
			`{"event":{"id":"pe1","summary":"Almuerzo de equipo","color":"#d97706"},"start":"2026-09-21T14:00:00Z","end":"2026-09-21T15:15:00Z"},`+
			`{"event":{"id":"pe2","summary":"Entrenamiento","color":"#d97706"},"start":"2026-09-23T18:30:00Z","end":"2026-09-23T19:30:00Z"},`+
			`{"event":{"id":"pe3","summary":"Viaje a Lisboa","color":"#d97706"},"start":"2026-09-26T09:00:00Z","end":"2026-09-26T18:00:00Z"},`+
			`{"event":{"id":"pe4","summary":"Cena con amigos","color":"#d97706"},"start":"2026-09-12T21:00:00Z","end":"2026-09-12T23:00:00Z"}`+
			`]}`)
	case "/api/v1/calendars/equipo/instances":
		_, _ = io.WriteString(w, `{"instances":[`+
			`{"event":{"id":"eq1","summary":"Presentación general","color":"#7c3aed"},"start":"2026-09-21T16:00:00Z","end":"2026-09-21T17:00:00Z"},`+
			`{"event":{"id":"eq2","summary":"Sesión de soporte UE","color":"#7c3aed"},"start":"2026-09-24T15:00:00Z","end":"2026-09-24T16:00:00Z"},`+
			`{"event":{"id":"eq3","summary":"Bienvenida nuevo equipo","color":"#7c3aed"},"start":"2026-09-16T10:30:00Z","end":"2026-09-16T11:30:00Z"}`+
			`]}`)
	case "/api/v1/invitations":
		_, _ = io.WriteString(w, `{"invitations":[{"id":"i1","uid":"u1","status":"pending"}]}`)
	default:
		http.NotFound(w, r)
	}
}

func capturarEscenasTiendaCalendar(t *testing.T, dir string) {
	t.Helper()
	a, w := appConVentana(t, servicioTiendaCalendar{})
	recorrido.AMedida(w)
	a.P.AlCambiarVista(VistaMes)
	recorrido.GuardarEscena(t, w, dir, "901-mes")

	a.P.AlCambiarVista(VistaSemana)
	recorrido.GuardarEscena(t, w, dir, "902-semana")

	a.P.AlCambiarVista(VistaDia)
	recorrido.GuardarEscena(t, w, dir, "903-dia")

	a.P.AlCambiarVista(VistaAgenda)
	recorrido.GuardarEscena(t, w, dir, "904-agenda")
}
