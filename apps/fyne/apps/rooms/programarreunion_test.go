// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// salaConAgenda es una sala de la suite con el canal «equipo» abierto: Ana y Luis dentro,
// Beto sin aceptar aún, y un directorio que solo conoce a Ana y a Beto.
func salaConAgenda(t *testing.T) (*Sala, *abridorFalso, *int) {
	t.Helper()
	s := servicioConDos()
	s.canales[1].PeerSubs = []string{"ana"}
	s.roster = []api.RoomsMember{
		{Subject: "yo", Name: "Yo"},
		{Subject: "ana", Name: "Ana"},
		{Subject: "luis", Name: "Luis"},
		{Subject: "beto", Name: "Beto", Pending: true},
	}
	sa, _ := salaDePrueba(t, s)
	ab, agendas := &abridorFalso{}, 0
	sa.Abridor, sa.Apex = ab, "acme.test"
	sa.Directorio = func(context.Context) ([]api.Miembro, error) {
		agendas++
		return []api.Miembro{{ID: "ana", Email: " Ana@Acme.eu"}, {ID: "beto", Email: "beto@acme.eu"}, {ID: "yo", Email: "yo@acme.eu"}}, nil
	}
	sa.Arrancar(context.Background())
	return sa, ab, &agendas
}

func eventoPedido(t *testing.T, ab *abridorFalso) url.Values {
	t.Helper()
	if len(ab.urls) != 1 {
		t.Fatalf("se ha abierto %v", ab.urls)
	}
	u, err := url.Parse(ab.urls[0])
	if err != nil || u.Scheme != "sytue-calendar" {
		t.Fatalf("no abre Calendar: %q (%v)", ab.urls[0], err)
	}
	return u.Query()
}

// «Programar reunión» abre Calendar con el evento relleno: el título de la conversación, el
// enlace de vuelta y su gente con correo en el directorio —ni quien mira, ni quien aún no ha
// aceptado, ni quien no tiene correo—. En un directo, con la otra persona.
//
// VISTO EN ROJO (2026-12-27): sin mirar quién está pendiente se le invita, y el directo
// sale con el título de canal.
func TestProgramarReunionAbreCalendarRelleno(t *testing.T) {
	sa, ab, agendas := salaConAgenda(t)
	sa.ProgramarReunion()
	q := eventoPedido(t, ab)
	if q.Get("action") != "create" || q.Get("title") != "Reunión · #equipo" ||
		q.Get("description") != "Conversación: "+sa.enlaceDeCanal("c1") || q.Get("attendees") != "ana@acme.eu" {
		t.Errorf("el evento del canal es %v", q)
	}

	ab.urls = nil
	sa.Elegir(canalDelCarril(t, sa, "d1"))
	sa.ProgramarReunion()
	q = eventoPedido(t, ab)
	if q.Get("title") != "Reunión con Ana Ruiz" || q.Get("attendees") != "ana@acme.eu" {
		t.Errorf("el evento del directo es %v", q)
	}
	if *agendas != 1 {
		t.Errorf("el directorio se pide %d veces y basta con una", *agendas)
	}
}

// Sin directorio la reunión se programa igual, sin invitados: si falla, en el acto; si no
// contesta, al acabar el plazo, y su respuesta tardía no abre otro Calendar.
//
// VISTO EN ROJO (2026-12-27): sin acordarse de que ya se abrió, Calendar se abre dos
// veces; sin el plazo, con el directorio colgado no se abre.
func TestProgramarReunionSinDirectorio(t *testing.T) {
	sa, ab, _ := salaConAgenda(t)
	sa.Directorio = func(context.Context) ([]api.Miembro, error) { return nil, errors.New("caído") }
	sa.ProgramarReunion()
	if q := eventoPedido(t, ab); q.Has("attendees") || q.Get("title") == "" {
		t.Errorf("con el directorio caído, %v", q)
	}

	s := servicioConDos()
	s.roster = []api.RoomsMember{{Subject: "ana", Name: "Ana"}}
	sa, relojes := salaDePrueba(t, s)
	ab = &abridorFalso{}
	sa.Abridor, sa.Apex = ab, "acme.test"
	sa.Directorio = func(context.Context) ([]api.Miembro, error) {
		return []api.Miembro{{ID: "ana", Email: "ana@acme.eu"}}, nil
	}
	sa.Arrancar(context.Background())
	var colgada func()
	sa.Lanzar = func(f func()) { colgada = f }
	sa.ProgramarReunion()
	if len(ab.urls) != 0 || relojes[EsperaDirectorio] == nil {
		t.Fatalf("no espera al directorio: %v", ab.urls)
	}
	relojes[EsperaDirectorio]()
	colgada()
	if q := eventoPedido(t, ab); q.Has("attendees") {
		t.Errorf("con el directorio colgado, %v", q)
	}
}

// Se ofrece en el menú del canal y en el del directo abiertos, y no donde no hay Calendar de
// la suite al que ir (Sytue Office, sin apex) ni en el menú de otra conversación.
//
// VISTO EN ROJO (2026-12-27): sin mirar el dominio de la suite, se ofrece donde no hay
// Calendar.
func TestProgramarReunionEnLosMenus(t *testing.T) {
	sa, _, _ := salaConAgenda(t)
	ofrecer := sa.P.T.T("channel.scheduleMeeting", nil)
	sa.MenuCanal(sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuCanal); !slices.Contains(got, ofrecer) {
		t.Errorf("el canal no lo ofrece: %q", got)
	}
	directo := canalDelCarril(t, sa, "d1")
	sa.MenuFila(directo, sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); slices.Contains(got, ofrecer) {
		t.Errorf("lo ofrece un directo sin abrir: %q", got)
	}
	sa.Elegir(directo)
	sa.MenuCanal(sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); !slices.Contains(got, ofrecer) {
		t.Errorf("el directo abierto no lo ofrece: %q", got)
	}
	sa.Apex = ""
	sa.MenuCanal(sa.P.Canal.Cabecera)
	if got := rotulosMenu(sa.menuFila); slices.Contains(got, ofrecer) {
		t.Errorf("sin la suite se ofrece: %q", got)
	}
}
