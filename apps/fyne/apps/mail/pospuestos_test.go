// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaCarpetaDePospuestosEsLaDeLaWeb: el buzón de rol `snoozed` (D-MAIL-07) se
// pinta como en la web aunque Fyne aún no pospone: justo debajo de Recibidos, con el
// reloj y sin contador, y no es destino de «Mover a…» ni de una regla, porque lo que
// entra ahí sin posponerlo no tiene fecha de vuelta.
func TestLaCarpetaDePospuestosEsLaDeLaWeb(t *testing.T) {
	cs := ordenarCarpetas("es", []api.Mailbox{
		{ID: "ar", Name: "Archive", Role: "archive"},
		{ID: "pr", Name: "Proyectos"},
		{ID: "sn", Name: "Snoozed", Role: "snoozed"},
		{ID: "dr", Name: "Drafts", Role: "drafts"},
		{ID: "in", Name: "Inbox", Role: "inbox"},
	})
	orden := make([]string, 0, len(cs))
	for _, c := range cs {
		orden = append(orden, c.ID)
	}
	if want := []string{"in", "sn", "dr", "ar", "pr"}; !slices.Equal(orden, want) {
		t.Errorf("orden %v, quería %v", orden, want)
	}
	if GlifoCarpeta("snoozed") != RelojD {
		t.Error("«Pospuestos» no lleva el reloj de la web")
	}

	m := &Menu{T: traductor(t), Locale: "es", EstadoCarpetas: Listo, AlElegirCarpeta: func(Carpeta) {}}
	if f := m.filaCarpeta(Carpeta{ID: "sn", Nombre: "Snoozed", Rol: "snoozed", SinLeer: 3}, tema.Claro); f.Contador != "" {
		t.Errorf("«Pospuestos» enseña el contador %q", f.Contador)
	}

	s := servicioConTodas()
	s.carpetas = append(s.carpetas, api.Mailbox{ID: "sn", Name: "Snoozed", Role: "snoozed"})
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	for _, d := range b.P.Acciones.Destinos {
		if d.Rol == "snoozed" {
			t.Error("«Mover a…» ofrece «Pospuestos»")
		}
	}
	g := &gestorReglas{b: b}
	roles, otras := g.destinos()
	if _, hay := roles["snoozed"]; hay || slices.ContainsFunc(otras, func(m api.Mailbox) bool { return m.Role == "snoozed" }) {
		t.Error("una regla puede mandar el correo a «Pospuestos»")
	}
}

// TestRelojDeVueltaUsaTintaDeFecha: el reloj de una conversación que ya volvió de
// «Pospuestos» sigue la tinta de su fecha (`text` si está sin leer, `text-subtle` si
// está leída); solo lleva `primary-text` mientras sigue pospuesta (`MessageList.tsx:1314-1337`).
func TestRelojDeVueltaUsaTintaDeFecha(t *testing.T) {
	test.NewTempApp(t)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	tr := traductor(t)
	f := NuevaFilaConversacion()
	f.T = tr
	r := test.TempWidgetRenderer(t, f).(*filaRenderer)

	f.Pospuesta, f.Vuelta, f.Conv.SinLeer = true, false, false
	r.Refresh()
	if got, want := r.reloj.Tinta(), tema.Color("primary-text", v); got != want {
		t.Errorf("pospuesta: tinta %v, quería %v", got, want)
	}

	f.Pospuesta, f.Vuelta, f.Conv.SinLeer = false, true, true
	r.Refresh()
	if got, want := r.reloj.Tinta(), tema.Color("text", v); got != want {
		t.Errorf("vuelta sin leer: tinta %v, quería %v", got, want)
	}

	f.Pospuesta, f.Vuelta, f.Conv.SinLeer = false, true, false
	r.Refresh()
	if got, want := r.reloj.Tinta(), tema.Color("text-subtle", v); got != want {
		t.Errorf("vuelta leída: tinta %v, quería %v", got, want)
	}
}
