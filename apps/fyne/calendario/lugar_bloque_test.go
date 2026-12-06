// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): en la semana y en el día, el bloque de un evento de una hora
// o más enseña su lugar en una tercera línea, bajo la franja horaria, como en la web
// (`components/lugar-bloque.test.tsx`). Antes, para saber ADÓNDE había que ir, había que
// abrir el evento.

// bloqueCon monta el bloque de un evento con ese lugar, a ese alto, y devuelve su renderer.
func bloqueCon(t *testing.T, lugar string, alto float32) *bloqueRenderer {
	t.Helper()
	p := pantallaDeMuestra(t)
	ini := time.Date(2026, 9, 21, 10, 0, 0, 0, time.UTC)
	o := Ocurrencia{
		Instance: api.Instance{
			Event: api.Event{ID: "r", Summary: "Revisión", DTStart: ini, Location: lugar},
			Start: ini, End: ini.Add(time.Hour),
		},
		Color: AcentoPorDefecto,
	}
	b := nuevoBloqueHorario(p, Bloque[Ocurrencia]{Item: o, Intervalo: Intervalo{Desde: 600, Hasta: 660}}, 0, "(sin título)")
	r := test.WidgetRenderer(b).(*bloqueRenderer)
	b.Resize(fyne.NewSize(140, alto))
	r.Layout(fyne.NewSize(140, alto))
	return r
}

func TestElBloqueEnseñaSuLugar(t *testing.T) {
	r := bloqueCon(t, "Sala Azul, planta 2", AltoConLugar)
	if !r.lugar.Visible() || r.lugar.Text != "Sala Azul, planta 2" {
		t.Fatalf("el bloque de una hora no enseña su lugar: %q visible %v", r.lugar.Text, r.lugar.Visible())
	}
	// Va debajo de la franja horaria, con su misma letra y su mismo color, y cabe en el
	// bloque.
	if r.lugar.Position().Y <= r.rango.Position().Y || r.lugar.Position().X != r.rango.Position().X {
		t.Errorf("el lugar no va bajo la franja: %v y %v", r.lugar.Position(), r.rango.Position())
	}
	if r.lugar.TextSize != r.rango.TextSize || r.lugar.Color != r.rango.Color {
		t.Error("el lugar no lleva la letra y el color de la franja")
	}
	if fondo := r.lugar.Position().Y + escalonTight(tema.Texto2XS).Linea; fondo > AltoConLugar-tema.Borde {
		t.Errorf("el lugar se sale del bloque de una hora: acaba en %v", fondo)
	}

	// Estrecho, se corta con puntos suspensivos y no se sale de la columna.
	if r := bloqueCon(t, "Oficina central del cliente, edificio B, tercera planta", 60); r.lugar.Text == "Oficina central del cliente, edificio B, tercera planta" {
		t.Error("el lugar largo no se trunca al ancho del bloque")
	}

	// Por debajo de una hora no cabe; y sin lugar, nada.
	if r := bloqueCon(t, "Sala Azul", AltoConLugar-1); r.lugar.Visible() {
		t.Error("un bloque de menos de una hora enseña el lugar y se come la franja")
	}
	if r := bloqueCon(t, "  ", 120); r.lugar.Visible() {
		t.Error("un evento sin lugar pinta una línea vacía")
	}
}

// TestCapturaDelLugarEnLaSemana deja, con SYTUE_CAPTURAS, la semana con bloques con lugar,
// para mirarla al lado de la web.
func TestCapturaDelLugarEnLaSemana(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Vista = VistaSemana
	p.Cursor = time.Date(2026, 9, 9, 12, 0, 0, 0, time.UTC)
	lugares := []string{"Sala Azul, planta 2", "", "Oficina del cliente", "Sala Norte"}
	for i := range p.Eventos {
		p.Eventos[i].Event.Location = lugares[i]
	}
	guardar(t, pintar(t, p), "lugar-semana")
}
