// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"fmt"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// # Lo que se pinta sin parar
//
// Fyne vuelve a colocar un widget en cuanto le ve un objeto que no conocía. Si colocarlo da otra
// vez objetos nuevos y además pide un fotograma, el siguiente encuentra lo mismo, y la ventana se
// pinta sesenta veces por segundo sin que cambie nada en ella. Docus estuvo así con cualquier
// documento abierto: una captura no lo enseña, y una prueba que mire la pantalla, tampoco. Solo se
// nota en la batería.

// vueltasSinParar son las veces que tiene que repetirse: a la primera y a la segunda es normal que
// algo se mueva todavía, como el contenido al que le acaba de salir una barra.
const vueltasSinParar = 4

// SinParar vuelve a colocar cada widget que se ve, sin haber tocado nada, y devuelve los que, por
// más veces que se haga, dan objetos nuevos y piden otro fotograma.
func SinParar(c fyne.Canvas) []string {
	e := &espia{App: fyne.CurrentApp()}
	fyne.SetCurrentApp(e)
	defer fyne.SetCurrentApp(e.App)

	veces := map[fyne.Widget]int{}
	var out []string
	for vuelta := range vueltasSinParar {
		e.puestos = map[fyne.CanvasObject]bool{}
		out = nil
		hayCandidato := false
		for _, w := range widgetsALaVista(c, e.puestos) {
			r := test.WidgetRenderer(w)
			e.quien = nil
			r.Layout(w.Size())
			if e.quien == nil || !slices.ContainsFunc(r.Objects(), func(h fyne.CanvasObject) bool {
				return !e.puestos[h] && !h.MinSize().IsZero()
			}) {
				continue
			}
			veces[w]++
			if veces[w] == vuelta+1 {
				hayCandidato = true
			}
			if veces[w] == vueltasSinParar {
				out = append(out, fmt.Sprintf("%T, por %T", w, e.quien))
			}
		}
		if !hayCandidato {
			return nil
		}
	}
	return out
}

// widgetsALaVista son los widgets visibles, de fuera adentro; en `puestos` apunta todo lo que hay,
// también lo escondido.
func widgetsALaVista(c fyne.Canvas, puestos map[fyne.CanvasObject]bool) (out []fyne.Widget) {
	var ir func(fyne.CanvasObject)
	ir = func(o fyne.CanvasObject) {
		if o == nil {
			return
		}
		puestos[o] = true
		if !o.Visible() {
			return
		}
		if w, es := o.(fyne.Widget); es {
			out = append(out, w)
		}
		for _, h := range hijos(o) {
			ir(h)
		}
	}
	ir(c.Content())
	for _, o := range c.Overlays().List() {
		ir(o)
	}
	return out
}

// espia es la app de siempre, que apunta quién pide un fotograma de lo que ya estaba puesto. Lo
// recién creado no cuenta: en una ventana de verdad aún no tiene lienzo al que pedírselo.
type espia struct {
	fyne.App
	puestos map[fyne.CanvasObject]bool
	quien   fyne.CanvasObject
}

func (e *espia) Driver() fyne.Driver { return driverEspia{e.App.Driver(), e} }

type driverEspia struct {
	fyne.Driver
	e *espia
}

func (d driverEspia) CanvasForObject(o fyne.CanvasObject) fyne.Canvas {
	c := d.Driver.CanvasForObject(o)
	if c == nil {
		return nil
	}
	return lienzoEspia{c, o, d.e}
}

type lienzoEspia struct {
	fyne.Canvas
	de fyne.CanvasObject
	e  *espia
}

func (l lienzoEspia) SetDirty()                 { l.pide() }
func (l lienzoEspia) Refresh(fyne.CanvasObject) { l.pide() }

func (l lienzoEspia) pide() {
	if l.e.puestos[l.de] {
		l.e.quien = l.de
	}
}
