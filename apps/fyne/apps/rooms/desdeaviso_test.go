// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"errors"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Las pruebas no preguntan al sistema de quien las corre si tiene No molestar puesto.
func init() { noMolestar = func() bool { return false } }

// Contestar desde el aviso manda SOLO lo escrito en el aviso: ni vacía la caja del canal
// abierto ni se lleva lo que tuviera adjunto, y no trae la ventana.
//
// VISTO EN ROJO (24-12-2026) mandándolo con `sa.enviar`: lo que estabas escribiendo en
// c1 desaparecía de la caja.
func TestContestarDesdeElAvisoNoTocaLaCaja(t *testing.T) {
	sa, s, _, _ := salaConVigia(t, nil)
	sa.P.Canal.Compositor.PonerTexto("a medias")
	traida := 0
	traer := func() { traida++ }
	if !sa.DesdeAviso("d1", ui.AccionResponder, " Voy ", traer) {
		t.Fatal("la sala no atiende «Responder»")
	}
	if !slices.Contains(s.llamadas, "Post(d1,Voy)") || !slices.Contains(s.llamadas, "MarkRead(d1)") {
		t.Errorf("no ha contestado y dado por leído: %v", s.llamadas)
	}
	if got := sa.P.Canal.Compositor.Texto(); got != "a medias" || sa.abierto == "d1" || traida != 0 {
		t.Errorf("la caja tiene %q, está abierto %q y la ventana se ha traído %d veces", got, sa.abierto, traida)
	}

	antes := len(s.llamadas)
	sa.DesdeAviso("d1", ui.AccionLeer, "", traer)
	if !slices.Contains(s.llamadas[antes:], "MarkRead(d1)") || traida != 0 {
		t.Errorf("«Marcar como leída»: %v (ventana traída %d veces)", s.llamadas[antes:], traida)
	}
	if sa.DesdeAviso("d1", "borrar", "", traer) || sa.DesdeAviso("", ui.AccionLeer, "", traer) {
		t.Error("la sala dice que ha hecho lo que no sabe hacer")
	}
}

// Lo que no se puede mandar desde el aviso acaba en la caja de su canal, a la vista: ni se
// pierde ni despierta a nadie sin preguntar.
//
// VISTO EN ROJO sin mirar MencionaATodos: «@channel» salía sin confirmación. Y sin
// `aLaCaja` en el error, la respuesta se perdía.
func TestLoQueNoSaleDesdeElAvisoQuedaEnLaCaja(t *testing.T) {
	for nombre, c := range map[string]struct {
		texto string
		falla error
		post  bool
	}{
		"a todo el canal": {texto: "@channel venid"},
		"sin red":         {texto: "Voy", falla: errors.New("sin red"), post: true},
		"sin escribir":    {},
	} {
		t.Run(nombre, func(t *testing.T) {
			sa, s, _, _ := salaConVigia(t, nil)
			s.errPost = c.falla
			traida := 0
			sa.DesdeAviso("d1", ui.AccionResponder, c.texto, func() { traida++ })
			mandado := slices.ContainsFunc(s.llamadas, func(l string) bool { return len(l) > 5 && l[:5] == "Post(" })
			if mandado != c.post {
				t.Errorf("se ha intentado mandar: %v, y debía ser %v", mandado, c.post)
			}
			if sa.abierto != "d1" || traida != 1 || sa.P.Canal.Compositor.Texto() != c.texto {
				t.Errorf("abierto %q con %q en la caja; la ventana se ha traído %d veces", sa.abierto, sa.P.Canal.Compositor.Texto(), traida)
			}
		})
	}
}

// El icono salta por una llamada en los mismos casos en que sale el aviso del sistema, ni
// uno más; y con el sistema en No molestar el timbre se calla, pero la tarjeta se ve.
//
// VISTO EN ROJO llamando la atención fuera del `if` del aviso del sistema: con la ventana
// delante y con los avisos en pausa el icono saltaba igual.
func TestElIconoLlamaLaAtencionSoloSiHaceFalta(t *testing.T) {
	casos := map[string]struct {
		canal                  string
		fondo, pausa, silencio bool
		veces                  int
		suena                  bool
	}{
		"un directo con la ventana detrás": {canal: "d1", fondo: true, veces: 1, suena: true},
		"con la ventana delante":           {canal: "d1", suena: true},
		"con los avisos en pausa":          {canal: "d1", fondo: true, pausa: true, suena: true},
		"una llamada de canal":             {canal: "c2", fondo: true},
		"con el sistema en No molestar":    {canal: "d1", fondo: true, silencio: true, veces: 1},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			sa, _, _, _ := salaConVigia(t, nil)
			tb := &timbreDePrueba{}
			sa.Timbre, sa.AvisarSistema = tb.sonar, func(string, string) {}
			veces := 0
			sa.LlamarAtencion = func() { veces++ }
			noMolestar = func() bool { return c.silencio }
			t.Cleanup(func() { noMolestar = func() bool { return false } })
			if c.pausa {
				sa.pausa.Store(sa.ahora().Add(time.Hour).UnixNano())
			}
			if c.fondo {
				sa.EnSegundoPlano()
			}
			sa.alLlegar(api.RoomsEvent{Type: "call_started", ChannelID: c.canal})
			if veces != c.veces || tb.sonando() != c.suena {
				t.Errorf("llama la atención %d veces y suena %v; quería %d y %v", veces, tb.sonando(), c.veces, c.suena)
			}
			if c.canal == "d1" && !sa.P.Entrante.Visible() {
				t.Error("la tarjeta de la llamada no se ve")
			}
		})
	}
}

// Mientras hay una ventana de llamada, la pantalla no se apaga; al cerrarla —como sea—, sí.
//
// VISTO EN ROJO sin soltarla en SetOnClosed: el equipo no volvía a dormirse en todo el día.
func TestLaLlamadaMantieneLaPantallaEncendida(t *testing.T) {
	sa, _, _, _ := salaConVigia(t, nil)
	sa.LlamarEnCanal()
	if sa.ventanaLlamada == nil || !ventanas.LaPide("llamada") {
		t.Fatal("en una llamada la pantalla se puede apagar")
	}
	sa.ventanaLlamada.Close()
	if ventanas.LaPide("llamada") {
		t.Error("colgada la llamada, la pantalla sigue sin poder apagarse")
	}
}
