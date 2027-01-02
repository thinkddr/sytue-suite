// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

const eventoDeAviso = "6f1c2a9e-3b4d-4e5f-8a9b-0c1d2e3f4a5b"

// Lo que se lee en una pantalla bloqueada: con la cuenta en Matrix, o la sesión con Touch ID,
// ni el título, ni el lugar, ni la hora.
func TestUnRecordatorioReservadoNoDiceNada(t *testing.T) {
	inicio := time.Date(2026, 12, 9, 8, 30, 0, 0, time.UTC)
	l := []api.Reminder{{
		EventID: eventoDeAviso, Summary: "Oncología", Location: "Hospital Clínico",
		DTStart: inicio, TriggerAt: inicio.Add(-10 * time.Minute),
	}}
	claro, reservado := AvisosDelSistema(traductor(t), l, false)[0], AvisosDelSistema(traductor(t), l, true)[0]
	if claro.Titulo != "Oncología" || !strings.HasSuffix(claro.Cuerpo, " · Hospital Clínico") {
		t.Errorf("sin reservar dice %q, %q", claro.Titulo, claro.Cuerpo)
	}
	if reservado.Titulo != traductor(t).T("reminders.fallbackTitle", nil) || reservado.Cuerpo != "" {
		t.Errorf("reservado dice %q, %q", reservado.Titulo, reservado.Cuerpo)
	}
	if claro.ID != reservado.ID || !claro.Cuando.Equal(l[0].TriggerAt) {
		t.Errorf("clave %q y %q, suena %v", claro.ID, reservado.ID, claro.Cuando)
	}
}

// Pulsar el recordatorio de una serie abre ESA repetición, no el evento del que salió.
func TestElAvisoAbreSuRepeticion(t *testing.T) {
	test.NewTempApp(t)
	a := appDePrueba(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/events/" + eventoDeAviso:
			_, _ = io.WriteString(w, `{"id":"`+eventoDeAviso+`","calendar_id":"mio","summary":"Diario","rrule":"FREQ=DAILY","dtstart":"2026-09-01T07:00:00Z","dtend":"2026-09-01T07:30:00Z"}`)
		case "/api/v1/calendars":
			_, _ = io.WriteString(w, `{"calendars":[{"id":"mio","display_name":"Personal","color":"#1e50a8"}]}`)
		default:
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	w := test.NewTempWindow(t, a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	a.Arrancar()
	l := AvisosDelSistema(traductor(t), []api.Reminder{{EventID: eventoDeAviso, DTStart: time.Date(2026, 12, 9, 7, 0, 0, 0, time.UTC)}}, true)
	u, err := url.Parse(l[0].Enlace)
	if err != nil {
		t.Fatal(err)
	}
	a.AtenderEnlace(u)
	if a.P.Vista != VistaDia || a.P.Cursor.Format(time.DateOnly) != "2026-12-09" {
		t.Errorf("vista %v del %v", a.P.Vista, a.P.Cursor)
	}
	if len(a.dialogos) != 1 {
		t.Errorf("hay %d hojas abiertas, quiero la del evento", len(a.dialogos))
	}
	o := a.P.ocurrenciaDe(enRepeticion(api.Event{CalendarID: "mio", DTStart: time.Unix(0, 0), DTEnd: time.Unix(1800, 0)}, time.Unix(86400, 0)))
	if o.SoloLectura || o.Color != colorDe("#1e50a8") || o.End.Sub(o.Start) != 30*time.Minute {
		t.Errorf("la repetición queda %+v", o)
	}
}
