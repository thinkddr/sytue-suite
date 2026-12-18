// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): el auto-avance llega a la app de Fyne. En la web,
// archivar, tirar, mover, marcar como spam, bloquear o borrar la conversación que se
// está leyendo abre la siguiente (`conversacionTrasQuitar`, modo «la más antigua»); en
// Fyne devolvía a la lista y había que elegir la siguiente a mano, un clic de más por
// cada correo.
//
// Estos guardianes vigilan la regla de la web (la de debajo, saltando las que se van a
// la vez, y a la lista si no queda ninguna debajo), que la siguiente se abre de verdad
// en el lector y se marca leída, que un borrador no abre el redactor solo y que tras
// borrar para siempre la recarga de la lista no la vuelve a cerrar.

func TestSiguienteTrasQuitarEsLaDeLaWeb(t *testing.T) {
	lista := []Conversacion{{HiloID: "a"}, {HiloID: "b"}, {HiloID: "c"}, {HiloID: "d"}}
	fuera := func(ids ...string) map[string]bool {
		m := map[string]bool{}
		for _, id := range ids {
			m[id] = true
		}
		return m
	}
	for _, c := range []struct {
		motivo, abierta string
		quitadas        map[string]bool
		quiero          string
	}{
		{"la abierta se va: la de debajo", "b", fuera("b"), "c"},
		{"se salta lo que se va a la vez", "b", fuera("b", "c"), "d"},
		{"la última no salta a la de arriba", "d", fuera("d"), ""},
		{"la abierta se queda: nada que avanzar", "b", fuera("c"), ""},
		{"sin abierta, nada", "", fuera("a"), ""},
		{"la abierta no está en la lista (otra vista)", "x", fuera("x"), ""},
	} {
		if got := siguienteTrasQuitar(lista, c.abierta, c.quitadas, AvanceMasAntigua); got != c.quiero {
			t.Errorf("%s: abre %q y la web abre %q", c.motivo, got, c.quiero)
		}
	}
}

func TestArchivarLaAbiertaAbreLaSiguiente(t *testing.T) {
	s := servicioConTodas()
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	cs := b.P.Bandeja.Conversaciones
	if len(cs) != 2 || cs[0].HiloID != "h1" || cs[1].HiloID != "h2" {
		t.Fatalf("la lista de partida no es h1, h2: %+v", cs)
	}
	b.Abrir(cs[0])
	s.marcados = nil

	b.P.Acciones.Archivar(b.P.Bandeja.Conversaciones[0])

	if b.hiloID != "h2" || b.P.Bandeja.AbiertaID != "h2" || b.P.Lector.Estado != Listo {
		t.Fatalf("tras archivar la abierta se lee %q (lector en %d); tenía que abrirse h2, la de debajo", b.hiloID, b.P.Lector.Estado)
	}
	if b.P.Lector.Conversacion.HiloID != "h2" {
		t.Errorf("el lector enseña %q", b.P.Lector.Conversacion.HiloID)
	}

	// La última no tiene debajo: a la lista.
	b.P.Acciones.Archivar(b.P.Bandeja.Conversaciones[0])
	if b.hiloID != "" || b.P.Lector.Estado != Vacio {
		t.Errorf("tras archivar la última se lee %q: tenía que volver a la lista", b.hiloID)
	}
}

func TestAvanzarMarcaLeidaLaSiguiente(t *testing.T) {
	s := servicioConTodas()
	s.paginas[""] = []api.MailMessage{
		sobre("m1", "h1", "in", "Calendario", true, 0),
		sobre("m2", "h2", "in", "Encuesta", false, time.Hour),
	}
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	b.Abrir(b.P.Bandeja.Conversaciones[0])

	b.P.Acciones.Papelera(b.P.Bandeja.Conversaciones[0])

	if b.hiloID != "h2" {
		t.Fatalf("tras tirar la abierta se lee %q", b.hiloID)
	}
	if b.P.Bandeja.Conversaciones[0].SinLeer {
		t.Error("la conversación que se ha abierto sola sigue sin leer")
	}
}

func TestAvanzarNoAbreElRedactorConUnBorrador(t *testing.T) {
	s := servicioConTodas()
	s.paginas = map[string][]api.MailMessage{"": {
		sobre("d1", "hd1", "dr", "Uno", true, 0),
		sobre("d2", "hd2", "dr", "Dos", true, time.Hour),
	}}
	s.siguiente = nil
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	b.ElegirCarpeta(Carpeta{ID: "dr", Nombre: "Drafts", Rol: "drafts"})
	// Un borrador no se lee: se abre en el redactor. Para tirarlo desde el lector se
	// fuerza la vista abierta, como si se hubiera llegado por un aviso.
	b.hiloID, b.P.Bandeja.AbiertaID = "hd1", "hd1"
	crudos := s.pidio("Raw")

	b.P.Acciones.Papelera(b.P.Bandeja.Conversaciones[0])

	if b.hiloID != "" {
		t.Errorf("se ha abierto %q tras tirar un borrador", b.hiloID)
	}
	if s.pidio("Raw") != crudos {
		t.Error("el auto-avance ha abierto el siguiente borrador en el redactor sin pedirlo")
	}
}

func TestTrasBorrarParaSiempreSigueAbiertaLaSiguiente(t *testing.T) {
	s := servicioConTodas()
	s.paginas = map[string][]api.MailMessage{"": {
		sobre("t1", "ht1", "tr", "Uno", true, 0),
		sobre("t2", "ht2", "tr", "Dos", true, time.Hour),
	}}
	s.siguiente = nil
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	b.ElegirCarpeta(Carpeta{ID: "tr", Nombre: "Trash", Rol: "trash"})
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	// El servidor ya no lo tiene: la lista que vuelve tras borrar trae solo el otro.
	s.paginas[""] = s.paginas[""][1:]

	b.purgar([]Conversacion{b.P.Bandeja.Conversaciones[0]}, nil, nil)

	if b.hiloID != "ht2" || b.P.Lector.Estado != Listo {
		t.Errorf("tras borrar para siempre se lee %q: la recarga ha cerrado la siguiente", b.hiloID)
	}
}

// La captura del auto-avance: Recibidos tras archivar la primera, con la siguiente ya
// abierta en el lector y el aviso de «Deshacer». Con SYTUE_CAPTURAS escribe el PNG.
func TestLaCapturaDelAutoAvance(t *testing.T) {
	s := servicioConTodas()
	s.siguiente = nil
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	b.P.Acciones.Archivar(b.P.Bandeja.Conversaciones[0])
	if b.hiloID != "h2" {
		t.Fatalf("tras archivar se lee %q", b.hiloID)
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-auto-avance")
}
