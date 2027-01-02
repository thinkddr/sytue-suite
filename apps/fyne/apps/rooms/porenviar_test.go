// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func ultimoMensaje(sa *Sala) Mensaje {
	ms := sa.P.Canal.Historial.Mensajes
	return ms[len(ms)-1]
}

// Lo que se manda se ve ya con «Enviando…»; si falla, se queda con su aviso, y «Reintentar»
// lo vuelve a mandar entero —adjunto, prioridad y acuse— sin dejarlo dos veces.
//
// VISTO EN ROJO (2026-12-27): quitando el envío al fallar el mensaje desaparece, y
// reintentando sin sus opciones sale sin menciones ni prioridad.
func TestUnEnvioFallidoSeReintentaEntero(t *testing.T) {
	s := servicioConDos()
	sa, _ := salaDePrueba(t, s)
	sa.Arrancar(context.Background())
	var cola []func()
	sa.Lanzar = func(f func()) { cola = append(cola, f) }
	c, h := sa.P.Canal.Compositor, sa.P.Canal.Historial
	antes := len(h.Mensajes)

	s.errPost = errors.New("sin red")
	c.Prioridad, c.Acuse = Urgente, true
	c.Pendientes = []Pendiente{{Subido: &api.RoomsAttachment{FileID: "f1", Name: "acta.pdf"}}}
	sa.Enviar("ahí va")
	m := ultimoMensaje(sa)
	if len(h.Mensajes) != antes+1 || !m.Enviando || !m.Mio || m.Cuerpo != "ahí va" || m.Prioridad != Urgente || len(m.Adjuntos) != 1 {
		t.Fatalf("mientras sale, el canal acaba en %+v", m)
	}
	if f := filaDe(t, h, m.ID); f.editado == nil || f.editado.Text != "Enviando…" || f.barra != nil {
		t.Errorf("la fila no dice que se está enviando, o deja usarlo: %+v", f.editado)
	}

	cola[0]()
	m = ultimoMensaje(sa)
	f := filaDe(t, h, m.ID)
	if m.Enviando || !m.Fallido || len(f.fallo) != 3 {
		t.Fatalf("al fallar, %+v con %d piezas de aviso", m, len(f.fallo))
	}
	con, aviso := MedidaFilaMensaje(f, 600).Height, f.fallo
	f.fallo = nil
	if sin := MedidaFilaMensaje(f, 600).Height; con <= sin {
		t.Errorf("el aviso no tiene sitio en la fila: %v y %v", con, sin)
	}
	f.fallo = aviso

	s.errPost, cola = nil, nil
	test.Tap(f.fallo[1].(*enlaceDeFila)) //nolint:errcheck,forcetypeassert // Se acaba de montar arriba.
	cola[0]()
	if len(h.Mensajes) != antes+1 || ultimoMensaje(sa).ID != "nuevo" || len(sa.envios) != 0 {
		t.Errorf("reintentado, el canal acaba en %+v (%d mensajes)", ultimoMensaje(sa), len(h.Mensajes))
	}
	if o := s.envios[len(s.envios)-1]; o.Priority != "urgent" || !o.RequiresAck || !slices.Equal(o.FileIDs, []string{"f1"}) {
		t.Errorf("reintentar manda %+v", o)
	}
}

// Un envío fallido es de su canal: no sale en otro, sigue ahí al volver y se puede quitar.
//
// VISTO EN ROJO (2026-12-27): sin mirar de qué canal es, el directo enseña el fallido del
// canal.
func TestUnEnvioFallidoSigueEnSuCanal(t *testing.T) {
	s := servicioConDos()
	sa, _ := salaDePrueba(t, s)
	sa.Arrancar(context.Background())
	s.errPost = errors.New("sin red")
	sa.Enviar("no sale")

	sa.Elegir(canalDelCarril(t, sa, "d1"))
	if ms := sa.P.Canal.Historial.Mensajes; len(ms) != 0 {
		t.Errorf("el directo enseña lo de otro canal: %+v", ms)
	}
	sa.Elegir(canalDelCarril(t, sa, "c1"))
	m := ultimoMensaje(sa)
	if !m.Fallido || m.Cuerpo != "no sale" {
		t.Fatalf("al volver, el canal acaba en %+v", m)
	}
	sa.DescartarEnvio(m)
	if m = ultimoMensaje(sa); m.Fallido || m.ID != "m4" {
		t.Errorf("quitado, el canal acaba en %+v", m)
	}
}

// Si la trama del mensaje llega antes que la respuesta, el que se estaba enviando no se ve
// a la vez que el confirmado; uno igual de antes no lo esconde.
//
// VISTO EN ROJO (2026-12-27): sin compararlo con lo que ha llegado, el mensaje sale dos
// veces.
func TestElEnvioNoSaleDosVeces(t *testing.T) {
	s := servicioConDos()
	base := s.mensajes["c1"][3].CreatedAt
	s.mensajes["c1"] = append(s.mensajes["c1"], api.RoomsMessage{ID: "viejo", AuthorSub: "yo", Body: "hola", CreatedAt: base.Add(time.Minute)})
	sa, _ := salaDePrueba(t, s)
	sa.Arrancar(context.Background())
	h := sa.P.Canal.Historial
	antes := len(h.Mensajes)
	var cola []func()
	sa.Lanzar = func(f func()) { cola = append(cola, f) }
	sa.Enviar("hola")
	if len(h.Mensajes) != antes+1 || !ultimoMensaje(sa).Enviando {
		t.Fatalf("el de antes esconde el que se envía: %+v", ultimoMensaje(sa))
	}
	sa.Lanzar = func(f func()) { f() }
	s.mensajes["c1"] = append(s.mensajes["c1"], api.RoomsMessage{ID: "nuevo", ChannelID: "c1", AuthorSub: "yo", Body: "hola", CreatedAt: base.Add(time.Hour)})
	sa.recargarMensajes()
	if len(h.Mensajes) != antes+1 || ultimoMensaje(sa).ID != "nuevo" {
		t.Errorf("con la trama delante, el canal acaba en %+v (%d mensajes)", ultimoMensaje(sa), len(h.Mensajes))
	}
}

// Un 403 en un directo es un bloqueo: se dice, porque reintentar no lo arregla.
//
// VISTO EN ROJO (2026-12-27): sin mirar si es un directo, el 403 de un canal también habla
// de bloqueo.
func TestEnviarAQuienBloqueaDicePorQue(t *testing.T) {
	s := servicioConDos()
	s.errPost = &api.Error{Status: http.StatusForbidden}
	sa, _ := salaDePrueba(t, s)
	sa.Arrancar(context.Background())
	sa.Enviar("al canal")
	if a := ultimoAviso(sa); a != nil {
		t.Errorf("en un canal avisa %q", a.Titulo)
	}
	sa.Elegir(canalDelCarril(t, sa, "d1"))
	sa.Enviar("al directo")
	if a := ultimoAviso(sa); a == nil || a.Titulo != sa.P.T.T("block.cannotSend", nil) {
		t.Errorf("en el directo avisa %+v", a)
	}
}
