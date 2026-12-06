// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"net/url"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «Escribir a las personas invitadas» en la vista rápida abre
// el redactor de Mail con el organizador y los invitados —sin quien mira— y el título de
// asunto, como la web (`components/escribir-invitados.test.tsx`). Para avisar de que la
// reunión cambia de sala había que copiar las direcciones una a una.

func conInvitados(ev *api.Event) {
	ev.Summary, ev.Organizer = "Comité", "mailto:luis@sytue.test"
	ev.Attendees = []api.Attendee{
		{Email: "mailto:ana@sytue.test", CommonName: "Ana", PartStat: "ACCEPTED"},
		{Email: "marta@sytue.test", CommonName: "Marta", PartStat: "TENTATIVE"},
		{Email: "mailto:LUIS@sytue.test", CommonName: "Luis", PartStat: "ACCEPTED"},
	}
}

func TestLosDestinatariosSonLosDemas(t *testing.T) {
	var ev api.Event
	conInvitados(&ev)
	if got := destinatariosDe(ev, "Ana@sytue.test"); !slices.Equal(got, []string{"luis@sytue.test", "marta@sytue.test"}) {
		t.Errorf("escribiendo como Ana: %v", got)
	}
	if got := destinatariosDe(ev, ""); !slices.Equal(got, []string{"luis@sytue.test", "ana@sytue.test", "marta@sytue.test"}) {
		t.Errorf("sin saber quién soy: %v", got)
	}
	solo := api.Event{Organizer: "mailto:ana@sytue.test"}
	if got := destinatariosDe(solo, "ana@sytue.test"); len(got) != 0 {
		t.Errorf("solo estoy yo y salen %v", got)
	}
}

func TestEscribirALosInvitadosDesdeLaVistaRapida(t *testing.T) {
	a, w := appConVentana(t, &servicioFalso{})
	a.Correo = "ana@sytue.test"
	var rutas []string
	a.AbrirCorreo = func(ruta string) { rutas = append(rutas, ruta) }
	o := ocurrenciaDe(t, a, "e1")
	conInvitados(&o.Event)
	ancla := container.NewWithoutLayout()
	ancla.Move(fyne.NewPos(700, 120))
	ancla.Resize(fyne.NewSize(140, 18))
	a.raiz.Add(container.NewWithoutLayout(ancla))

	a.abrirVistaRapida(o, ancla)
	b := buscarBoton(a.vista, "Escribir a las personas invitadas")
	if b == nil {
		t.Fatal("la vista rápida no ofrece escribir a los invitados")
	}
	guardar(t, w.Canvas().Capture(), "vista-rapida-escribir")
	b.Tapped(nil)
	if len(rutas) != 1 {
		t.Fatalf("se abrió Mail %d veces", len(rutas))
	}
	u, err := url.Parse(rutas[0])
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("action") != "compose" || q.Get("to") != "luis@sytue.test, marta@sytue.test" || q.Get("subject") != "Comité" {
		t.Errorf("se abrió el redactor con %q", rutas[0])
	}
	if a.vista != nil {
		t.Error("la vista rápida sigue abierta con Mail delante")
	}

	// En la hoja del teléfono, también.
	w.Resize(fyne.NewSize(390, 844))
	a.abrirVistaRapida(o, ancla)
	capas := w.Canvas().Overlays().List()
	if len(capas) == 0 {
		t.Fatal("no se abrió la hoja")
	}
	h := buscarBoton(capas[len(capas)-1], "Escribir a las personas invitadas")
	if h == nil {
		t.Fatal("la hoja no ofrece escribir a los invitados")
	}
	guardar(t, w.Canvas().Capture(), "hoja-rapida-escribir")
	h.Tapped(nil)
	if len(rutas) != 2 || rutas[1] != rutas[0] {
		t.Errorf("la hoja abrió %v", rutas)
	}

	// Sin Mail, o sin nadie más que yo, no hay botón.
	w.Resize(fyne.NewSize(ventana, altoUtil))
	a.AbrirCorreo = nil
	a.abrirVistaRapida(o, ancla)
	if buscarBoton(a.vista, "Escribir a las personas invitadas") != nil {
		t.Error("sin Mail se ofrece escribir")
	}
	a.AbrirCorreo = func(string) {}
	o.Event.Organizer, o.Event.Attendees = "mailto:ana@sytue.test", nil
	a.abrirVistaRapida(o, ancla)
	if buscarBoton(a.vista, "Escribir a las personas invitadas") != nil {
		t.Error("solo estoy yo y se ofrece escribir")
	}
}
