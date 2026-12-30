// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// marcasBajo son los fondos de lo buscado que se ven bajo `t`.
func marcasBajo(r *filaRenderer, t *canvas.Text) []*canvas.Rectangle {
	var out []*canvas.Rectangle
	for _, m := range r.marcas {
		if m.texto == t && m.r.Visible() {
			out = append(out, m.r)
		}
	}
	return out
}

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): los resultados de una búsqueda marcan lo buscado en el
// remitente, el asunto y el extracto, como la web (`Resaltado` en MessageList.tsx). En
// el escritorio la fila no marcaba nada y había que leerla entera para ver por qué
// había salido.
//
// Vigila: cada línea lleva su fondo, del amarillo de la web, justo bajo lo buscado (sin
// mirar acentos ni mayúsculas); el extracto lo suelta al pasar por encima, cuando se
// aparta; y fuera de la búsqueda no se marca nada. Web: `resaltar-busqueda.test.tsx`.
func TestLoBuscadoSeMarcaEnLosResultados(t *testing.T) {
	s := servicioConTodas()
	m := sobre("b1", "hb1", "in", "Reunión del presupuesto", true, time.Hour)
	m.FromName, m.Preview = "Ana Presupuestos", "Te paso el presupuesto revisado"
	s.buscados = []api.MailMessage{m}
	b, w, pendientes := buzonConVentana(t, s, fyne.NewSize(1280, 800))

	// Como quien lo teclea: la caja con lo escrito y la búsqueda tras la espera.
	test.WidgetRenderer(b.P.Bandeja).(*bandejaRenderer).busqueda.PonerTexto("PRESUPUESTO")
	b.Buscar("PRESUPUESTO")
	(*pendientes)[len(*pendientes)-1]()
	f := primeraFila(t, w.Content())
	r := test.WidgetRenderer(f).(*filaRenderer)
	amarillo := colorResalte(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	for _, l := range []struct {
		nombre, delante, marcado string
		t                        *canvas.Text
		e                        tema.Escalon
		p                        ui.Peso
	}{
		{"el remitente", "Ana ", "Presupuesto", r.nombre, tema.TextoBase, ui.Normal},
		{"el asunto", "Reunión del ", "presupuesto", r.asunto, tema.TextoSM, ui.Normal},
		{"el extracto", "Te paso el ", "presupuesto", r.extracto, escalonExtracto, ui.Normal},
	} {
		ms := marcasBajo(r, l.t)
		if len(ms) != 1 {
			t.Errorf("%s lleva %d marcas y tenía que llevar una", l.nombre, len(ms))
			continue
		}
		x0 := l.t.Position().X
		if got, quiere := ms[0].Position().X-x0, ui.Medir(l.delante, l.e, l.p).Width; got != quiere {
			t.Errorf("%s: la marca empieza a %v del texto y «%s» mide %v", l.nombre, got, l.delante, quiere)
		}
		if got, quiere := ms[0].Size().Width, ui.Medir(l.marcado, l.e, l.p).Width; got != quiere {
			t.Errorf("%s: la marca mide %v y «%s», %v", l.nombre, got, l.marcado, quiere)
		}
		if ms[0].FillColor != amarillo {
			t.Errorf("%s: la marca es %v y no el amarillo de la web", l.nombre, ms[0].FillColor)
		}
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-resaltar-busqueda")

	// Al pasar por encima el extracto sigue ahí —el triaje flota sobre el remitente—, y su
	// marca con él.
	f.MouseIn(nil)
	if len(marcasBajo(r, r.extracto)) != 1 {
		t.Error("al pasar por encima se pierde la marca del extracto")
	}
	f.MouseOut()

	// Fuera de la búsqueda, nada.
	b.Buscar("")
	f = primeraFila(t, w.Content())
	r = test.WidgetRenderer(f).(*filaRenderer)
	if len(r.marcas) != 0 {
		t.Errorf("en la carpeta quedan %d marcas", len(r.marcas))
	}
}
