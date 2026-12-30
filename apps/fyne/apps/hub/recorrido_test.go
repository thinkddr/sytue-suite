// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada modal que se abre (ver `ui/recorrido`).
func TestRecorridoConSesion(t *testing.T) {
	// cmd/hub también monta la portada dentro de un desplazador vertical.
	l := lanzadorDePrueba(t)
	l.AlOrdenar = func(OrdenDeApps) { l.Refresh() } // como la Vista
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		hoy := time.Date(2026, 9, 21, 0, 0, 0, 0, time.UTC)
		l.Agenda = Agenda{
			Estado: Listo,
			Eventos: []EventoDeHoy{
				{ID: "ev1", Resumen: "Reunión semanal de producto", Inicio: hoy.Add(9*time.Hour + 30*time.Minute), Fin: hoy.Add(10*time.Hour + 30*time.Minute), Lugar: "Sala Atlántico"},
				{ID: "ev2", Resumen: "Revisión de diseño Q4", Inicio: hoy.Add(12 * time.Hour), Fin: hoy.Add(13 * time.Hour), Reunion: "https://rooms.sytue.eu/diseno"},
				{ID: "ev3", Resumen: "Presentación con clientes", Inicio: hoy.Add(16 * time.Hour), Fin: hoy.Add(17 * time.Hour), Lugar: "Sala Norte"},
			},
			Total:     4,
			HayCorreo: true,
			SinLeer:   4,
			Ultimos: []CorreoDeHoy{
				{Hilo: "h1", Remitente: "Elena Ruiz", Asunto: "Propuesta de reforma de la oficina"},
				{Hilo: "h2", Remitente: "Carlos Mendoza", Asunto: "Presupuesto Q4 aprobado"},
			},
		}
		haceUnaHora := hoy.Add(11 * time.Hour)
		ayer := hoy.Add(-14 * time.Hour)
		l.Reciente = Reciente{
			Estado: Listo,
			Items: []api.HubHit{
				{Source: "drive", ID: "f1", Title: "Propuesta de reforma.odt", Snippet: "184 KiB", URL: "https://drive.sytue.eu/", Timestamp: &haceUnaHora},
				{Source: "drive", ID: "f2", Title: "Presupuesto Q4 2026.ods", Snippet: "96 KiB", URL: "https://drive.sytue.eu/", Timestamp: &haceUnaHora},
				{Source: "drive", ID: "f3", Title: "Hoja de ruta v4.5.odp", Snippet: "2,4 MiB", URL: "https://drive.sytue.eu/", Timestamp: &ayer},
				{Source: "drive", ID: "f4", Title: "Contrato marco europeo.pdf", Snippet: "1,1 MiB", URL: "https://drive.sytue.eu/", Timestamp: &ayer},
				{Source: "drive", ID: "f5", Title: "Calendario editorial.odt", Snippet: "74 KiB", URL: "https://drive.sytue.eu/", Timestamp: &ayer},
				{Source: "drive", ID: "f6", Title: "Acta comité de producto.md", Snippet: "18 KiB", URL: "https://drive.sytue.eu/", Timestamp: &ayer},
			},
		}
		var portada fyne.CanvasObject = container.NewVScroll(l)
		w := test.NewTempWindow(t, portada)
		recorrido.AMedida(w)
		l.Refresh()
		recorrido.GuardarEscena(t, w, dir, "901-portada")
		return
	}
	var portada fyne.CanvasObject = container.NewVScroll(l)
	w := test.NewTempWindow(t, portada)
	w.Resize(fyne.NewSize(1280, 800))
	montaje.ComprobarRotacion(t, w, "hub", iconos.One, true)
	recorrido.Comprobar(t, w, 400)
}
