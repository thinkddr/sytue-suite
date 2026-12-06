// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): «Expandir todo / Plegar todo» en el lector. En un hilo
// largo solo se abre el último mensaje; leerlo entero era desplegar los demás uno a
// uno, y volver a plegarlos, otros tantos clics. Ahora, arriba a la derecha del hilo,
// un botón los despliega todos y, con todos abiertos, los pliega.
//
// Vigila: el botón solo con más de un mensaje y encima de las tarjetas, pegado a la
// derecha; «Expandir todo» abre todas (y pide sus cuerpos) y pasa a «Plegar todo»;
// «Plegar todo» las cierra; plegar una a mano devuelve «Expandir todo»; y otro hilo
// empieza como siempre. Web: `expandir-todo.test.tsx`.
func TestExpandirTodoYPlegarTodo(t *testing.T) {
	s := servicioConTodas()
	s.crudo["m3"] = "Subject: Calendario\r\n\r\nLa primera parte del hilo.\r\n"
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	tr := traductor(t)
	b.Abrir(b.P.Bandeja.Conversaciones[0]) // h1: m3 y m1
	r := test.WidgetRenderer(b.P.Lector).(*lectorRenderer)
	abiertas := func() []bool {
		ts := r.tarjetas()
		out := make([]bool, 0, len(ts))
		for _, tj := range ts {
			out = append(out, tj.Expandida)
		}
		return out
	}

	if len(r.pila.Objects) == 0 || r.pila.Objects[0] != r.filaPlegar {
		t.Fatal("el botón no va encima de las tarjetas")
	}
	if !slices.Equal(abiertas(), []bool{false, true}) || r.plegar.Texto != tr.T("reader.expandAll", nil) {
		t.Fatalf("de partida: %v y el botón dice %q", abiertas(), r.plegar.Texto)
	}
	// `flex justify-end`: pegado a la derecha de la columna del hilo.
	primera := r.tarjetas()[0]
	finBoton := r.plegar.Position().X + r.plegar.Size().Width + r.filaPlegar.Position().X
	if d := finBoton - (primera.Position().X + primera.Size().Width); d > 0.5 || d < -0.5 {
		t.Errorf("el botón no acaba donde acaban las tarjetas (se pasa %v)", d)
	}

	test.Tap(r.plegar)

	if !slices.Equal(abiertas(), []bool{true, true}) {
		t.Fatalf("«Expandir todo» deja %v", abiertas())
	}
	if !slices.Contains(s.llamadas, "Raw(m3)") {
		t.Error("la tarjeta abierta con «Expandir todo» no pide su cuerpo")
	}
	if r.plegar.Texto != tr.T("reader.collapseAll", nil) {
		t.Errorf("con todas abiertas el botón dice %q", r.plegar.Texto)
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-expandir-todo")

	test.Tap(r.plegar)
	if !slices.Equal(abiertas(), []bool{false, false}) {
		t.Fatalf("«Plegar todo» deja %v", abiertas())
	}

	// A mano: abrir las dos y plegar una devuelve «Expandir todo».
	test.Tap(r.plegar)
	r.tarjetas()[0].Tapped(&fyne.PointEvent{})
	if r.plegar.Texto != tr.T("reader.expandAll", nil) {
		t.Errorf("tras plegar una a mano el botón dice %q", r.plegar.Texto)
	}

	// Con un solo mensaje, no hay botón.
	b.Abrir(b.P.Bandeja.Conversaciones[1])
	if slices.Contains(r.pila.Objects, fyne.CanvasObject(r.filaPlegar)) {
		t.Error("con un solo mensaje sale «Expandir todo»")
	}
}
