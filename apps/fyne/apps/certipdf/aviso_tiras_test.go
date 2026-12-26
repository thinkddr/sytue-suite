// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// visibles recorre el árbol pintado sin entrar en lo escondido.
func visibles(o fyne.CanvasObject, f func(fyne.CanvasObject)) {
	if o == nil || !o.Visible() {
		return
	}
	f(o)
	switch x := o.(type) {
	case *fyne.Container:
		for _, c := range x.Objects {
			visibles(c, f)
		}
	case fyne.Widget:
		for _, c := range test.WidgetRenderer(x).Objects() {
			visibles(c, f)
		}
	}
}

// solapa es lo que se cruzan de ancho dos tramos [a, a+an) y [b, b+bn).
func solapa(a, an, b, bn float32) float32 { return min(a+an, b+bn) - max(a, b) }

// TestLasTirasQueSeDeslizanSeCorrenConFlechas: con ratón, la tira que no cabe (las
// pestañas del panel, con «F…» bajo el difuminado) lleva una flecha por el lado que
// esconde algo, que la corre casi un ancho; corrida, se difumina también por la
// izquierda y lleva la flecha de volver.
func TestLasTirasQueSeDeslizanSeCorrenConFlechas(t *testing.T) {
	defer ui.TactilDePrueba(false)()
	relleno := canvas.NewRectangle(color.Black)
	relleno.SetMinSize(fyne.NewSize(500, 28))
	d, s := deslizableCon(relleno)
	caja := conMascara(d, s, "surface")
	w := ventanaSinRelleno(caja)
	defer w.Close()
	w.Resize(fyne.NewSize(200, 28))
	flechas := func() (izq, der fyne.Tappable) {
		visibles(caja, func(o fyne.CanvasObject) {
			if p, es := o.(fyne.Tappable); es && o != fyne.CanvasObject(s) {
				if absoluta(o).X < 100 {
					izq = p
				} else {
					der = p
				}
			}
		})
		return izq, der
	}
	izq, der := flechas()
	if izq != nil || der == nil {
		t.Fatalf("al principio: flecha izquierda %v, derecha %v", izq != nil, der != nil)
	}
	der.Tapped(&fyne.PointEvent{})
	if s.X() < 200-2*ui.AnchoDifuminado-1 || s.X() > 200 {
		t.Fatalf("la flecha corre la tira %g; quiero casi un ancho", s.X())
	}
	if izq, _ = flechas(); izq == nil {
		t.Fatal("corrida, no hay flecha para volver")
	}
	fundidoIzq := false
	visibles(caja, func(o fyne.CanvasObject) {
		if _, es := o.(*canvas.LinearGradient); es && absoluta(o).X < 1 {
			fundidoIzq = true
		}
	})
	if !fundidoIzq {
		t.Error("corrida, la tira no se difumina por la izquierda")
	}
}

// TestLaFilaDePestanasDelTelefonoAvisaDeQueSigue: a 390 la fila de pestañas de la cinta
// («Inicio Anotar Formulario Organizar») acababa a 1,5 px del canto de «Organizar», sin
// difuminado: nada decía que seguían «Firmar» y «Vista». Ahora se difumina, y como la
// tira acaba en el canto de una pestaña, el difuminado se alarga hasta la mitad de esa
// pestaña, que se lee cortada («Organi…») y no entera. Con el dedo, sin flechas.
func TestLaFilaDePestanasDelTelefonoAvisaDeQueSigue(t *testing.T) {
	_, w := documentoDeRecorrido(t)
	defer ui.TactilDePrueba(true)()
	w.Resize(fyne.NewSize(390, 844))
	fyne.DoAndWait(func() {})
	fyne.DoAndWait(func() {})
	var tira *ui.DesplazaLado
	var pestanas []fyne.CanvasObject
	visibles(w.Canvas().Content(), func(o fyne.CanvasObject) {
		if pb, es := o.(*pestanaBarra); es {
			pestanas = append(pestanas, pb)
		}
	})
	visibles(w.Canvas().Content(), func(o fyne.CanvasObject) {
		if d, es := o.(*ui.DesplazaLado); es && tira == nil {
			visibles(d.Contenido, func(h fyne.CanvasObject) {
				if _, es := h.(*pestanaBarra); es {
					tira = d
				}
			})
		}
	})
	if tira == nil || len(pestanas) < 6 {
		t.Fatalf("sin la fila de pestañas (%d pestañas)", len(pestanas))
	}
	if tira.AnchoContenido() <= tira.Size().Width {
		t.Fatalf("a 390 las pestañas caben (%g en %g): la prueba no prueba nada", tira.AnchoContenido(), tira.Size().Width)
	}
	x0 := absoluta(tira).X
	fin := x0 + tira.Size().Width
	var fundido fyne.CanvasObject
	visibles(w.Canvas().Content(), func(o fyne.CanvasObject) {
		y0, y := absoluta(tira).Y, absoluta(o).Y
		enLaFila := solapa(y, o.Size().Height, y0, tira.Size().Height) > 0
		if _, es := o.(*canvas.LinearGradient); es && enLaFila && solapa(absoluta(o).X, o.Size().Width, fin-12, 12) >= 12 {
			fundido = o
		}
		if _, es := o.(fyne.Tappable); es && enLaFila && absoluta(o).X >= fin-ui.AnchoDifuminado && absoluta(o).X < fin {
			if _, pestana := o.(*pestanaBarra); !pestana {
				t.Errorf("con el dedo hay algo pulsable en el difuminado: %T", o)
			}
		}
	})
	if fundido == nil {
		t.Fatal("la fila de pestañas no se difumina por donde sigue")
	}
	fx := absoluta(fundido).X
	cortada := false
	for _, pb := range pestanas {
		a := absoluta(pb).X
		if a < fx && fx <= a+pb.Size().Width/2+0.5 {
			cortada = true
		}
	}
	if !cortada {
		t.Errorf("el difuminado (x=%g, %g de ancho) apenas roza la última pestaña: se lee entera y la fila parece acabar ahí", fx, fundido.Size().Width)
	}
}
