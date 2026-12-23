// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// flechasDe son los objetos pulsables de la tira que NO son sus botones, visibles, con
// su caja: las flechas que la corren con el ratón.
func flechasDe(tira *TiraDeslizable) (izq, der fyne.Tappable) {
	for _, o := range test.WidgetRenderer(tira).Objects() {
		p, es := o.(fyne.Tappable)
		if !es || !o.Visible() || slices.Contains(tira.Objetos, o) {
			continue
		}
		if o.Position().X < tira.Size().Width/2 {
			izq = p
		} else {
			der = p
		}
	}
	return izq, der
}

// TestLaTiraQueNoCabeSeCorreConFlechasConPuntero: con ratón no hay gesto de lado que
// valga —la rueda baja la página—, y una tira de pestañas cortada bajo el difuminado
// («F…» en el panel de CertiPDF) no decía cómo llegar a lo de detrás. Con puntero, cada
// lado con algo escondido lleva su flecha, que corre la tira casi un ancho; al llegar al
// final se va. Con el dedo no hay flechas: se desliza.
func TestLaTiraQueNoCabeSeCorreConFlechasConPuntero(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	bs := make([]fyne.CanvasObject, 0, 24)
	for range 24 {
		bs = append(bs, NuevoBoton("Pestaña", nil).Con(Fantasma, TallaSM))
	}
	tira := NuevaTiraDeslizable(32, 4, bs...)
	tira.Difuminar = "surface"
	test.WidgetRenderer(tira)
	tira.Resize(fyne.NewSize(300, 32))
	if tira.AnchoContenido() <= 600 {
		t.Fatalf("la prueba quiere una tira que no quepa: %g", tira.AnchoContenido())
	}
	izq, der := flechasDe(tira)
	if izq != nil || der == nil {
		t.Fatalf("al principio: flecha izquierda %v, derecha %v", izq != nil, der != nil)
	}
	der.Tapped(&fyne.PointEvent{})
	if d := tira.Desplazamiento(); d < 300-2*AnchoDifuminado-1 || d > 300 {
		t.Fatalf("la flecha corre la tira %g; quiero casi un ancho", d)
	}
	if izq, _ = flechasDe(tira); izq == nil {
		t.Fatal("corrida, no hay flecha para volver")
	}
	for range 10 {
		if _, der = flechasDe(tira); der == nil {
			break
		}
		der.Tapped(&fyne.PointEvent{})
	}
	if _, der = flechasDe(tira); der != nil || tira.Desplazamiento() != tira.AnchoContenido()-300 {
		t.Fatalf("al final sigue la flecha derecha (%v) o no se llega (%g)", der != nil, tira.Desplazamiento())
	}

	TactilDePrueba(true)
	tira.Refresh()
	if izq, der = flechasDe(tira); izq != nil || der != nil {
		t.Fatal("con el dedo la tira lleva flechas")
	}
}

// TestElDifuminadoNoAcabaEnElCantoDeUnaPieza: la tira que acaba justo en el canto de una
// pieza —o en el hueco de después— la dejaba leerse entera bajo el difuminado, y la fila
// parecía acabar ahí (la cinta de CertiPDF a 390: 282 px de tira, «Organizar» de 206 a
// 283,5). El difuminado se alarga hasta la mitad de esa pieza; la que ya asoma cortada
// lo deja como está.
func TestElDifuminadoNoAcabaEnElCantoDeUnaPieza(t *testing.T) {
	cinta := [][2]float32{{0, 55.2}, {57.2, 118.4}, {120.4, 204.4}, {206.4, 283.5}, {285.5, 345.8}}
	if a := anchoFundidoFin(cinta, 282); a < 282-(206.4+283.5)/2-0.01 {
		t.Errorf("en el canto de «Organizar», el difuminado mide %g y no llega a su mitad", a)
	}
	if a := anchoFundidoFin(cinta, 210); a != AnchoDifuminado {
		t.Errorf("con «Organizar» bien cortada, el difuminado mide %g; quiero %g", a, AnchoDifuminado)
	}
	if a := anchoFundidoFin(cinta, 286); a < AnchoDifuminado || a > 2*AnchoDifuminado {
		t.Errorf("en el hueco tras «Organizar», el difuminado mide %g", a)
	}
	if a := anchoFundidoFin([][2]float32{{0, 500}}, 282); a != AnchoDifuminado {
		t.Errorf("una pieza que sigue de largo no cambia el difuminado: %g", a)
	}
}
