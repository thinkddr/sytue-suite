// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestCapturasDeLasFuncionesNuevas deja en SYTUE_CAPTURAS cada pieza de esta tanda, a 1280
// y a 390, en claro y en oscuro. Sin la variable no hace nada: es la cámara, no un guardián.
func TestCapturasDeLasFuncionesNuevas(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	ahora := utc("2026-09-22T07:40:00Z")
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		for _, m := range []struct {
			nombre string
			tam    fyne.Size
		}{{"1280", fyne.NewSize(1280, 800)}, {"390", fyne.NewSize(390, 844)}} {
			s := &servicioMemoria{
				instancia: strings.Join([]string{
					eventoJSON("e1", "Comité de dirección", "2026-09-22T09:00:00Z", "2026-09-22T10:00:00Z", `,"location":"https://meet.example.org/sala-de-direccion-trimestral","description":"Orden del día en https://docs.example.org/acta y dudas a ana@sytue.eu","conference_url":"https://meet.sytue.eu/abc","attendees":[{"email":"ana@sytue.eu"},{"email":"luis@example.org"}]`),
					eventoJSON("e2", "Clase de alemán", "2026-09-24T17:30:00Z", "2026-09-24T18:30:00Z", `,"rrule":"FREQ=WEEKLY;INTERVAL=2;BYDAY=TH"`),
					eventoJSON("e3", "Dentista", "2026-09-10T08:00:00Z", "2026-09-10T08:45:00Z", `,"color":"#b45309"`),
				}, ","),
				eventos: map[string]string{"e1": `{"id":"e1","conference_url":"https://meet.sytue.eu/abc","reminders":[10]}`},
			}
			a, w := appConAlmacen(t, s, almacenMemoria{
				ClaveConjuntos:  `[{"nombre":"Trabajo","calendarios":["mio","eq"]},{"nombre":"Solo lo mío, sin el equipo ni los festivos","calendarios":["mio"]}]`,
				ClavePlantillas: `[{"nombre":"Entrevista","titulo":"Entrevista","duracion":45,"todoElDia":false,"lugar":"Sala 2","descripcion":"","invitados":[],"recordatorios":[15]}]`,
			})
			p := a.P
			p.Ahora = func() time.Time { return ahora }
			p.Cursor = ahora
			a.AbrirEnlace = func(string) {}
			w.Resize(m.tam)
			a.Recargar()
			foto := func(nombre string) { guardar(t, w.Canvas().Capture(), "funciones-"+nombre+"-"+m.nombre+"-"+modo) }
			cerrar := func() {
				for w.Canvas().Overlays().Top() != nil {
					w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
				}
				a.vista = nil
			}
			ancho := m.tam.Width >= ui.Estrecho

			foto("mes")
			if pdf, err := p.PDFDelPeriodo(); err != nil {
				t.Fatal(err)
			} else if err := os.WriteFile(filepath.Join(os.Getenv("SYTUE_CAPTURAS"), "funciones-impreso.pdf"), pdf, 0o600); err != nil {
				t.Fatal(err)
			}
			if !ancho {
				p.AlConmutarCajon()
				foto("cajon")
				p.AlConmutarCajon()
			}
			a.cambiar(func() { p.Vista = VistaSemana })
			foto("semana")
			if ancho {
				pulsarHueco(t, a, w)
				entradaEncima(t, w).PonerTexto("Llamada con el proveedor")
				foto("creacion-rapida")
				cerrar()
				a.pintarHueco(nil)
			}
			a.abrirVistaRapida(ocurrenciaDe(t, a, "e1"), a.raiz)
			foto("vista-rapida")
			boton(t, w, p.t("popover.duplicateTo", nil)).Tapped(nil)
			foto("vista-rapida-copia")
			boton(t, w, p.t("popover.colour", nil)).Tapped(nil)
			foto("vista-rapida-color")
			cerrar()

			n := p.ajustes()
			n.ZonaExtra, n.FormatoHora, n.DiasVista, n.PrimerDia = "Asia/Tokyo", "12", 4, 0
			a.cambiarAjustes(n)
			a.cambiar(func() { p.Vista = VistaDias })
			foto("cuatro-dias-dos-zonas-12h")
			a.cambiar(func() { p.Vista = VistaSemana })
			foto("semana-dos-zonas-domingo")
			p.AlAbrirAjustes()
			foto("ajustes")
			a.cambiar(func() { p.Vista = VistaMes })
			foto("mes-domingo-12h")

			e := p.EdicionDe(ocurrenciaDe(t, a, "e2"))
			e.Regla = &Recurrencia{Freq: "MONTHLY", Intervalo: 2, Posicion: "4TH"}
			a.abrirFormulario(e)
			foto("formulario-mensual")
			cerrar()
			// Entero, para ver también lo que queda bajo el pliegue.
			w.Resize(fyne.NewSize(m.tam.Width, 1500))
			a.abrirFormulario(e)
			foto("formulario-entero")
			cerrar()
			w.Resize(m.tam)
			a.abrirFormulario(Edicion{Inicio: ahora, Fin: ahora.Add(45 * time.Minute)})
			foto("formulario-plantilla")
			cerrar()

			a.elegirFichero = func(_ []string, listo func(string, []byte, error)) {
				listo("agenda-del-colegio-curso-2026-2027-version-definitiva.ics", []byte(ics(vevent("a", "Uno", ""), vevent("b", "Dos", ""))), nil)
			}
			a.importarICS()
			boton(t, w, p.t("import.choose", nil)).Tapped(nil)
			foto("importar")
			cerrar()
			a.guardarConjunto()
			foto("guardar-conjunto")
			cerrar()

			l := []api.Reminder{
				{ID: "r1", EventID: "e1", Summary: "Comité de dirección con un título que no cabe en su línea", DTStart: utc("2026-09-22T09:00:00Z")},
				{ID: "r2", EventID: "e2", Summary: "Clase de alemán", DTStart: utc("2026-09-22T17:30:00Z")},
			}
			fyne.CurrentApp().Preferences().RemoveValue(preferenciaAnunciados)
			a.buscarReuniones(t.Context(), l)
			a.llegaronRecordatorios(l, nil)
			foto("aviso-unirse")
			if ancho {
				var campana fyne.CanvasObject
				recorrer(a.raiz, func(o fyne.CanvasObject) {
					if b, ok := o.(*botonCampana); ok {
						campana = b
					}
				})
				a.abrirRecordatorios(campana)
				foto("recordatorios")
				cerrar()
			}
		}
	}
}
