// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): con la vista de semana, el mini-mes del lateral une con una
// banda los días que enseña la rejilla —de lunes a viernes si los fines de semana están
// ocultos—, como en la web (`components/MiniMonth.test.tsx`). Antes solo se marcaba el día
// del cursor, y no se veía qué semana del mes estaba uno mirando.

// miniColocado monta el mini-mes a lo ancho del lateral y devuelve su renderer.
func miniColocado(t *testing.T, m *MiniMes) *miniMesRenderer {
	t.Helper()
	m.ExtendBaseWidget(m)
	r := test.WidgetRenderer(m).(*miniMesRenderer)
	r.Layout(fyne.NewSize(tema.AnchoLateral-2*tema.Rem, MedidaMiniMes().Height))
	return r
}

// diaDeMarzo es la casilla de ese día de marzo.
func diaDeMarzo(t *testing.T, r *miniMesRenderer, n int) *diaMini {
	t.Helper()
	for _, b := range r.dias {
		if b.dia.Month() == time.March && b.dia.Day() == n {
			return b
		}
	}
	t.Fatalf("el mini-mes no tiene el %d de marzo", n)
	return nil
}

func TestElMiniMesUneLaSemanaVisible(t *testing.T) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// Miércoles 11 de marzo de 2026: su semana va del 9 al 15. Lejos de hoy, para que el
	// día de hoy, que lleva su propio fondo, no caiga dentro.
	cursor := time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC)
	nuevo := func(semana, sinFines, superficie bool) *MiniMes {
		return &MiniMes{Cursor: cursor, Zona: time.UTC, Semana: semana, SinFinesDeSemana: sinFines, Superficie: superficie}
	}
	// cubre dice si la banda va del borde izquierdo de un día al derecho del otro, en su fila.
	cubre := func(r *miniMesRenderer, desde, hasta int) bool {
		a, b := diaDeMarzo(t, r, desde), diaDeMarzo(t, r, hasta)
		f := r.franja
		return f.Visible() && f.Position() == a.Position() &&
			f.Size() == fyne.NewSize(b.Position().X+b.Size().Width-a.Position().X, a.Size().Height)
	}

	r := miniColocado(t, nuevo(true, false, false))
	if !cubre(r, 9, 15) {
		t.Errorf("con la vista de semana la banda no va del lunes 9 al domingo 15: %v en %v", r.franja.Size(), r.franja.Position())
	}
	if r.franja.FillColor != color.Color(tema.Color("sidebar-hover-bg", v)) || r.franja.CornerRadius != tema.RadioMD {
		t.Error("la banda no es el fondo del día elegido con su `rounded-md`")
	}
	// Dentro de la banda, ningún día dobla el fondo; ni siquiera el elegido.
	for _, n := range []int{9, 11, 15} {
		if f := test.WidgetRenderer(diaDeMarzo(t, r, n)).(*diaMiniRenderer).fondo.FillColor; f != color.Color(color.NRGBA{}) {
			t.Errorf("el %d, dentro de la banda, pinta su propio fondo %v", n, f)
		}
	}

	if r := miniColocado(t, nuevo(true, true, false)); !cubre(r, 9, 13) {
		t.Errorf("sin fines de semana la banda no va del lunes 9 al viernes 13: %v", r.franja.Size())
	}

	// En la vista de mes, y en el desplegable del formulario, no hay banda: el elegido
	// lleva su fondo, como siempre.
	r = miniColocado(t, nuevo(false, false, false))
	if r.franja.Visible() {
		t.Error("sin la vista de semana se pinta la banda")
	}
	if f := test.WidgetRenderer(diaDeMarzo(t, r, 11)).(*diaMiniRenderer).fondo.FillColor; f != color.Color(tema.Color("sidebar-hover-bg", v)) {
		t.Error("sin la banda el día elegido pierde su fondo")
	}
	if miniColocado(t, nuevo(true, false, true)).franja.Visible() {
		t.Error("sobre la superficie del formulario se pinta la banda")
	}
}

// TestElLateralPasaLaSemanaAlMiniMes: la pantalla enciende la banda solo con la vista de
// semana, y le pasa si se ven los fines de semana.
func TestElLateralPasaLaSemanaAlMiniMes(t *testing.T) {
	mini := func(p *Pantalla) *MiniMes {
		t.Helper()
		var m *MiniMes
		buscarObjeto(pintarVentana(t, p).Content(), func(o fyne.CanvasObject) bool {
			m, _ = o.(*MiniMes)
			return m != nil
		})
		if m == nil {
			t.Fatal("el lateral no tiene mini-mes")
		}
		return m
	}
	p := pantallaDeMuestra(t)
	if mini(p).Semana {
		t.Error("con la vista de mes el mini-mes pinta la banda de la semana")
	}
	p = pantallaDeMuestra(t)
	p.Vista = VistaSemana
	if m := mini(p); !m.Semana || m.SinFinesDeSemana {
		t.Errorf("con la vista de semana: banda %v, sin fines de semana %v", m.Semana, m.SinFinesDeSemana)
	}
	p = pantallaDeMuestra(t)
	p.Vista = VistaSemana
	p.Ajustes = AjustesPorDefecto()
	p.Ajustes.FinesDeSemana = false
	if m := mini(p); !m.SinFinesDeSemana {
		t.Error("con los fines de semana ocultos la banda llega al domingo")
	}
}

// TestCapturaDeLaSemanaEnElMiniMes deja, con SYTUE_CAPTURAS, la vista de semana con su
// banda en el mini-mes, para mirarla al lado de la web.
func TestCapturaDeLaSemanaEnElMiniMes(t *testing.T) {
	p := pantallaDeMuestra(t)
	p.Vista = VistaSemana
	guardar(t, pintar(t, p), "minimes-semana")
}
