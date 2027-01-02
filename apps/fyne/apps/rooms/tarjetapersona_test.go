// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	_ "time/tzdata" // las zonas, también donde el sistema no las trae

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// La hora es la de SU zona en el formato de quien mira; sin zona, o con una que no vale, no
// se enseña ninguna antes que inventarla.
func TestLaHoraLocalDeLaPersona(t *testing.T) {
	ahora := time.Date(2026, 12, 27, 11, 5, 0, 0, time.UTC)
	for zona, quiero := range map[string]string{
		"Europe/Madrid": "12:05", "Atlantic/Canary": "11:05", "Asia/Tokyo": "20:05",
		"": "", "Local": "", "Marte/Olimpo": "",
	} {
		if h := HoraLocalDe("es", zona, ahora); h != quiero {
			t.Errorf("en %q son las %q y eran %q", zona, h, quiero)
		}
	}
}

// Pulsar el nombre del autor abre su ficha con lo que ya se sabe y pide su presencia y el
// directorio, que se pide UNA vez para todas —y otra si falló—. «Mensaje» la cierra y abre su
// directo; «Llamar», además, llama en él.
func TestPulsarAlAutorAbreSuFicha(t *testing.T) {
	sa, s, _, _ := salaConVigia(t, nil)
	agendas := 0
	falla := errors.New("caído")
	sa.Directorio = func(context.Context) ([]api.Miembro, error) {
		agendas++
		if agendas == 1 {
			return nil, falla
		}
		return []api.Miembro{{ID: "beto", Email: "beto@acme.eu", Puesto: "Compras"}}, nil
	}
	var pedidas []string
	sa.Presencias = func(_ context.Context, subs ...string) ([]api.Presencia, error) {
		pedidas = append(pedidas, subs...)
		return []api.Presencia{{Subject: subs[0], Estado: api.Ausente, Mensaje: "Comiendo", Zona: "Europe/Madrid"}}, nil
	}
	fila := func(id string) *FilaMensaje {
		t.Helper()
		m := sa.mensajeDe(s.mensajes["c1"][slices.IndexFunc(s.mensajes["c1"], func(m api.RoomsMessage) bool { return m.ID == id })])
		f := NuevaFilaMensaje(sa.P.T, sa.P.Locale, m, false, nil)
		f.Extras = sa.extras
		w := test.NewTempWindow(t, f)
		w.Resize(MedidaFilaMensaje(f, 600))
		return f
	}

	f := fila("m4")
	if f.sobreAvatar == nil || f.sobreNombre == nil {
		t.Fatal("ni el avatar ni el nombre del autor se pulsan")
	}
	if f.sobreNombre.Size().Width <= 0 || f.sobreAvatar.Size() != ui.MedidaAvatar(ui.AvatarSM) {
		t.Errorf("las dianas miden %v y %v", f.sobreNombre.Size(), f.sobreAvatar.Size())
	}
	if n := f.sobreNombre.AccessibilityLabel(); n != "Ver el perfil de Beto" {
		t.Errorf("se anuncia %q", n)
	}
	test.Tap(f.sobreNombre)
	p := sa.persona
	if p == nil || p.Persona.ID != "beto" || p.Propia || !slices.Contains(pedidas, "beto") {
		t.Fatalf("la ficha es %+v y se pide la presencia de %v", p, pedidas)
	}
	if p.Presencia.Mensaje != "Comiendo" || p.Correo != "" {
		t.Errorf("con el directorio caído lleva %+v y el correo %q", p.Presencia, p.Correo)
	}
	test.Tap(f.sobreAvatar)
	p = sa.persona
	if p.Correo != "beto@acme.eu" || p.Puesto != "Compras" {
		t.Errorf("con el directorio lleva %q, %q", p.Correo, p.Puesto)
	}
	test.Tap(f.sobreAvatar)
	if agendas != 2 {
		t.Errorf("el directorio se pide %d veces", agendas)
	}

	sa.persona.AlMensaje()
	if sa.abierto != "dm-beto" || !s.pidio("OpenDirect("+sa.equipo+",beto)") || s.pidio("CallChannel(dm-beto,Beto)") {
		t.Errorf("«Mensaje» abre %q: %v", sa.abierto, s.llamadas)
	}
	test.Tap(f.sobreNombre)
	if sa.persona.AlLlamar == nil {
		t.Fatal("la ficha no ofrece llamar")
	}
	sa.persona.AlLlamar()
	if sa.ventanaLlamada == nil {
		t.Error("«Llamar» no abre la llamada")
	}
}

// La ficha propia no lleva botones, un bot no tiene ficha, eligiendo mensajes las dianas se
// esconden y sin quien reparta presencia no se dice «Sin conexión».
func TestQuienNoTieneFicha(t *testing.T) {
	sa, _ := salaDePrueba(t, servicioConDos())
	sa.Arrancar(context.Background())
	bloques := func(p *TarjetaPersona) int {
		p.T, p.Locale, p.AlMensaje = sa.P.T, "es", func() {}
		p.Cuerpo()
		return len(p.cuerpo.Objects)
	}
	otra, yo := bloques(&TarjetaPersona{Persona: Autor{ID: "ana", Nombre: "Ana"}}), bloques(&TarjetaPersona{Persona: Autor{ID: "yo", Nombre: "Yo"}, Propia: true})
	if otra != 2 || yo != 1 {
		t.Errorf("la de otra persona lleva %d bloques y la propia %d", otra, yo)
	}
	lineas := func(conEstado bool) int {
		p := &TarjetaPersona{T: sa.P.T, Locale: "es", Persona: Autor{ID: "ana", Nombre: "Ana"}, ConEstado: conEstado}
		return len(p.cabecera(tema.Claro).(*fyne.Container).Objects[1].(*fyne.Container).Objects)
	}
	if con, sin := lineas(true), lineas(false); con != 2 || sin != 1 {
		t.Errorf("con presencia hay %d líneas y sin ella %d", con, sin)
	}

	fila := func(a Autor, eligiendo bool) *FilaMensaje {
		f := NuevaFilaMensaje(sa.P.T, sa.P.Locale, Mensaje{ID: "x", Autor: a, Cuerpo: "hola"}, false, nil)
		f.Extras = &ExtrasFila{AlPersona: sa.AbrirPersona, AlElegir: func(Mensaje) {}, Eligiendo: eligiendo}
		w := test.NewTempWindow(t, f)
		w.Resize(MedidaFilaMensaje(f, 600))
		return f
	}
	if f := fila(Autor{ID: "gancho", Nombre: "Jira", Bot: true}, false); f.sobreNombre != nil {
		t.Error("un bot tiene ficha")
	}
	if f := fila(Autor{ID: "ana", Nombre: "Ana"}, true); f.sobreNombre.Visible() || f.sobreAvatar.Visible() {
		t.Error("eligiendo mensajes, el nombre abre la ficha en vez de marcar la casilla")
	}
}

// En el panel de miembros la abre el avatar, también el de quien no administra; el de una
// invitación sin aceptar, no.
func TestElAvatarDelPanelDeMiembrosAbreLaFicha(t *testing.T) {
	s := servicioConDos()
	s.roster = []api.RoomsMember{{Subject: "ana", Name: "Ana Ruiz"}, {Subject: "fuera", Name: "Fuera", Pending: true}}
	sa, _ := salaDePrueba(t, s)
	sa.Arrancar(context.Background())
	sa.AbrirPanel(PanelMiembros)
	filas := map[string]*FilaMiembro{}
	for _, m := range sa.miembros.Roster {
		f := sa.miembros.fila(m).(*FilaMiembro)
		w := test.NewTempWindow(t, f)
		w.Resize(fyne.NewSize(320, MedidaFilaMiembro().Height))
		filas[m.ID] = f
	}
	if f := filas["fuera"]; f == nil || f.sobreAvatar != nil {
		t.Error("una invitación sin aceptar abre una ficha")
	}
	f := filas["ana"]
	if f == nil || f.sobreAvatar == nil {
		t.Fatal("el avatar del panel no se pulsa")
	}
	test.Tap(f.sobreAvatar)
	if sa.persona == nil || sa.persona.Persona.ID != "ana" || sa.persona.Propia {
		t.Errorf("abre %+v", sa.persona)
	}
}
