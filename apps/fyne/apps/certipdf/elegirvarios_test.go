// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// hayElegirVarios es el botón de seguir eligiendo, si lo enseña lo elegido en esa hoja.
func hayElegirVarios(h *Hoja) (b *Accion) {
	if h.marco == nil {
		return nil
	}
	todos(h.marco.opciones, func(o fyne.CanvasObject) {
		if x, ok := o.(*Accion); ok && x.Texto == "Elegir varios" {
			b = x
		}
	})
	return b
}

// caben dice si todo lo que se le puede hacer a lo elegido se ve en un móvil.
func caben(t *testing.T, p *Pantalla, w fyne.Window, elegir func()) {
	t.Helper()
	w.Resize(fyne.NewSize(390, 780))
	p.Recomponer()
	elegir()
	if ancho := p.hojas[0].marco.opciones.Size().Width; ancho > 390 {
		t.Errorf("lo que se le puede hacer mide %v, y la pantalla, 390", ancho)
	}
}

func TestElegirVariosObjetosConElDedo(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	x.con("celda")
	if hayElegirVarios(x.h()) != nil {
		t.Error("con ratón se ve el botón: para eso está Mayúsculas")
	}
	defer ui.TactilDePrueba(true)()
	x.con("foto")
	b := hayElegirVarios(x.h())
	if b == nil || b.Nombre != "Elegir varios" || b.Fondo != "" || b.MinSize().Height < ui.SueloTactilBarra {
		t.Fatalf("el botón es %+v", b)
	}
	b.Tapped(nil)
	if b.Nombre != "Elegir varios: Marcado" || b.Fondo != "selected" {
		t.Errorf("puesto, se anuncia %q con fondo %q", b.Nombre, b.Fondo)
	}
	for _, y := range []struct {
		que    string
		x, y   float32
		quedan []string
	}{
		{"otro", 45, 85, []string{"foto", "celda"}},
		{"lo vacío", 250, 330, []string{"foto", "celda", "fondo"}},
		{"el mismo", 250, 330, []string{"foto", "celda"}},
	} {
		if got := x.pulsar(y.x, y.y); !slices.Equal(got, y.quedan) {
			t.Fatalf("al tocar %s quedan %q", y.que, got)
		}
	}
	if b := hayElegirVarios(x.h()); b == nil || b.Fondo != "selected" {
		t.Error("el botón ya no se ve puesto")
	}
	x.con("foto")
	if got := x.llevar(130, 205, 10, 290); !slices.Equal(got, []string{"foto", "degradado", "fija"}) {
		t.Errorf("en el recuadro se suman %q", got)
	}
	// Al soltarlo todo se apaga.
	x.con()
	if got := x.pulsar(45, 85); !slices.Equal(got, []string{"celda"}) {
		t.Errorf("queda %q", got)
	}
	if got := x.pulsar(160, 260); !slices.Equal(got, []string{"foto"}) {
		t.Errorf("sigue sumando: %q", got)
	}
	// Puesto, lo elegido se sigue moviendo.
	hayElegirVarios(x.h()).Tapped(nil)
	x.pulsar(45, 85)
	x.llevar(45, 85, 55, 80)
	x.esCambio(`{"rect":[40,125,190,335]}`, "foto", "celda")
}

func TestElegirVariosCamposConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, w, _, _ := conHerramientaDeCampos(t)
	var suyos []campoElegido
	for _, x := range p.Contenido.Campos {
		if x.Sitios[0].Pagina == 0 && len(suyos) < 3 {
			suyos = append(suyos, campoElegido{x.Nombre, 0})
		}
	}
	h := p.hojas[0]
	tocar := func(k int) {
		c, _ := p.campoPuestoDe(suyos[k])
		q := centroDe(h, c.s)
		if m := h.marco; m != nil {
			en := fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom)).Subtract(m.Position())
			if en.X > 0 && en.Y > 0 && en.X < m.Size().Width && en.Y < m.Size().Height {
				m.Tapped(&fyne.PointEvent{Position: en})
				return
			}
		}
		h.AlGesto(h, Gesto{Desde: q, Hasta: q}, true)
	}
	tocar(0)
	hayElegirVarios(h).Tapped(nil)
	for i, y := range []struct {
		toca   int
		quedan []campoElegido
	}{{1, suyos[:2]}, {2, suyos}, {0, suyos[1:]}, {1, suyos[2:]}} {
		tocar(y.toca)
		if !slices.Equal(p.campos, y.quedan) {
			t.Fatalf("al %d.º toque quedan %v", i+1, p.campos)
		}
	}
	// Su botón, para el que va con el teclado o con un lector.
	for _, o := range h.puestos {
		if z := o.(*campoPuesto); z.cual == suyos[0] {
			z.Tapped(nil)
		}
	}
	if !slices.Equal(p.campos, []campoElegido{suyos[2], suyos[0]}) {
		t.Errorf("quedan %v", p.campos)
	}
	tocar(0)
	tocar(2)
	if p.elegirVarios || h.marco != nil {
		t.Error("al quitar el último sigue puesto")
	}
	caben(t, p, w, func() { p.elegirCampos(suyos[:1]) })
}

func TestElegirVariosComentariosConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	antes := p.Contenido
	rojo := [3]float64{1, 0, 0}
	p.comentar([]AnotacionNueva{
		{Pagina: 0, Tipo: "nota", Rect: &Rect{100, 600, 120, 620}, Texto: "una", Color: rojo},
		{Pagina: 0, Tipo: "nota", Rect: &Rect{300, 500, 320, 520}, Texto: "dos", Color: rojo},
		{Pagina: 0, Tipo: "rectangulo", Rect: &Rect{100, 300, 200, 400}, Color: rojo, Grosor: 2},
	})
	hasta(t, func() bool { return !p.Trabajando && p.Contenido != antes })
	h := p.hojas[0]
	tocar := func(k int) { h.comentables[k].(*enlaceHoja).Tapped(nil) }
	tocar(0)
	tocar(1)
	if !slices.Equal(p.comentarios, []int{1}) {
		t.Fatalf("sin el botón quedan %v", p.comentarios)
	}
	hayElegirVarios(h).Tapped(nil)
	tocar(0)
	if !slices.Equal(p.comentarios, []int{1, 0}) {
		t.Fatalf("quedan %v", p.comentarios)
	}
	// El marco de los dos los tapa: tocar uno lo quita.
	q := enHoja(p, 310, 510)
	h.marco.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom)).Subtract(h.marco.Position())})
	if !slices.Equal(p.comentarios, []int{0}) {
		t.Errorf("quedan %v", p.comentarios)
	}
	caben(t, p, w, func() { p.elegirComentarios([]int{2}) })
}

func TestElegirVariasImagenesConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, _, _, _ := conHerramientaDeImagenes(t)
	h, ims := p.hojas[0], p.puestas.de[0]
	centro := func(k int) [2]float64 { return centroDe(h, SitioDeCampo{Rect: ims[k].Rect}) }
	h.AlGesto(h, Gesto{Desde: centro(1), Hasta: centro(1)}, true)
	hayElegirVarios(h).Tapped(nil)
	h.AlGesto(h, Gesto{Desde: centro(2), Hasta: centro(2)}, true)
	if got := p.puestas.elegidas.ids; !slices.Equal(got, []string{ims[1].ID, ims[2].ID}) {
		t.Fatalf("elegidas %q", got)
	}
	q := centro(1)
	h.marco.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom)).Subtract(h.marco.Position())})
	if got := p.puestas.elegidas.ids; !slices.Equal(got, []string{ims[2].ID}) {
		t.Fatalf("elegidas %q", got)
	}
}
