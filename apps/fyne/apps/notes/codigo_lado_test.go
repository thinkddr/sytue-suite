// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// LOS GUARDIANES DEL DESPLAZAMIENTO DE LADO DEL CÓDIGO (codigo.go): sin él, una línea de
// código larga sin ajuste se partía siempre, que no es lo que guarda ni lo que pinta la
// web.

// ladoEn es el desplazador del bloque de código que pinta `o` (la zona o la prosa).
func ladoEn(t *testing.T, o fyne.Widget) *ui.DesplazaLado {
	t.Helper()
	for _, x := range test.WidgetRenderer(o).Objects() {
		if d, ok := x.(*ui.DesplazaLado); ok {
			return d
		}
	}
	t.Fatal("el bloque de código no va en un desplazador")
	return nil
}

// tintasEn son los colores distintos de la captura en el rectángulo r.
func tintasEn(img image.Image, r image.Rectangle) int {
	vistos := map[[4]uint32]bool{}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c, g, b, a := img.At(x, y).RGBA()
			vistos[[4]uint32{c, g, b, a}] = true
		}
	}
	return len(vistos)
}

// ruedaApuntada es la página: apunta la rueda que le llega.
type ruedaApuntada struct{ dy []float32 }

func (r *ruedaApuntada) Scrolled(e *fyne.ScrollEvent) { r.dy = append(r.dy, e.Scrolled.DY) }

// TestElCodigoSinAjusteSeDesplazaDeLado: en el editor, la línea larga de un bloque de
// código sin ajuste no se parte; lo que no cabe no se pinta fuera de su fondo; la rueda
// de lado corre el bloque y el clic cae en la letra que se ve; la vertical se la lleva la
// página; el bloque sigue al cursor cuando se mueve, pero no lo devuelve a él si la
// persona lo ha desplazado con la rueda; el ratón arrastrando selecciona en vez de
// desplazar; y pulsar en el hueco de los números no cae en el texto corrido que no se ve.
// VISTO EN ROJO partiendo la línea, sin meter lo pintado en el desplazador (el texto
// salía por la derecha), sin correr lo maquetado, sin seguir al cursor, siguiéndolo en
// cada colocación, sin pasarle el ratón a la zona, sin la página y sin acotar el clic a
// la caja.
func TestElCodigoSinAjusteSeDesplazaDeLado(t *testing.T) {
	larga := "x := []string{" + strings.Repeat("\"abcdefghij\", ", 12) + "}"
	ed := NuevoEditorNota(trInterno(t), Leer("<p>antes</p><pre data-lineas=\"\">"+larga+"\nfin</pre><p>después</p>"), "")
	pagina := &ruedaApuntada{}
	ed.Pagina = func() fyne.Scrollable { return pagina }
	const ancho = 400
	w := test.NewTempWindow(t, ed)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ancho, 400))
	z := ed.zona
	w.Canvas().Focus(z)
	ed.moverA(Pos{0, 0})

	m := z.maquetado()
	var lineas []LineaProsa
	for _, l := range m.Lineas {
		if l.Bloque == 1 {
			lineas = append(lineas, l)
		}
	}
	if len(lineas) != 2 || len(m.Lados) != 1 {
		t.Fatalf("el código va en %d líneas y %d bloques que se desplazan", len(lineas), len(m.Lados))
	}
	caja := m.Lados[0]
	lado := ladoEn(t, z)
	if lado.Size() != fyne.NewSize(caja.An, caja.Al) || lado.AnchoContenido() <= caja.An {
		t.Fatalf("el desplazador mide %v y lleva %g para la caja %+v", lado.Size(), lado.AnchoContenido(), caja)
	}
	// Lo que no cabe no sale del fondo: a su derecha, en la altura de la línea larga,
	// solo el color de la zona.
	limpio := func(que string) {
		t.Helper()
		img := w.Canvas().Capture()
		abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(z)
		y0 := int(abs.Y + PYZonaEd + lineas[0].Y)
		franja := image.Rect(int(abs.X+z.pxIzq()+caja.X+caja.An)+1, y0, ancho-1, y0+int(lineas[0].Alto))
		if n := tintasEn(img, franja); n != 1 {
			t.Fatalf("%s: a la derecha del bloque hay %d colores: el código se sale", que, n)
		}
	}
	limpio("al abrir")

	// La rueda de lado lo corre, y el clic cae donde se ve la letra.
	letra := Pos{1, 40}
	antes := puntoDeLetra(t, ed, letra)
	lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-150, 0)})
	if lado.X() != 150 {
		t.Fatalf("la rueda de lado deja el bloque en %g", lado.X())
	}
	limpio("desplazado")
	if p, _ := z.posEn(antes.SubtractXY(150, 0)); p != letra {
		t.Fatalf("pulsar donde se ve la letra %v da %v", letra, p)
	}
	// La vertical, a la página.
	lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -30)})
	if lado.X() != 150 || len(pagina.dy) != 1 {
		t.Fatalf("la rueda vertical deja el bloque en %g y llega %v a la página", lado.X(), pagina.dy)
	}

	// En el hueco de los números no se pulsa el texto corrido que queda debajo: cae en
	// la letra del borde de la caja.
	enHueco, _ := z.posEn(fyne.NewPos(z.pxIzq()+caja.X/2, antes.Y))
	enBorde, _ := z.posEn(fyne.NewPos(z.pxIzq()+caja.X+1, antes.Y))
	if enHueco != enBorde {
		t.Fatalf("pulsar en los números da %v, y en el borde de la caja %v", enHueco, enBorde)
	}

	// El cursor al final de la línea larga: el bloque lo lleva a la vista.
	ed.moverA(Pos{1, len([]rune(larga))})
	if x, _, _ := z.cajaCursor(); lado.X() <= 150 || x < caja.X || x > caja.X+caja.An {
		t.Fatalf("con el cursor al final, el bloque va en %g y el cursor en %g, fuera de la caja %+v", lado.X(), x, caja)
	}
	// Desplazarlo con la rueda no lo devuelve al cursor, que no se ha movido.
	lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(1e4, 0)})
	z.Refresh()
	if lado.X() != 0 {
		t.Fatalf("tras desplazarlo al principio con la rueda, el bloque vuelve a %g", lado.X())
	}

	// El ratón arrastrando por el código selecciona, como en un `<pre>`, y no lo corre.
	desde, hasta := puntoDeLetra(t, ed, Pos{1, 3}), puntoDeLetra(t, ed, Pos{1, 9})
	local := desde.Subtract(lado.Position())
	lado.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: local.Add(hasta.Subtract(desde))}, Dragged: fyne.NewDelta(hasta.X-desde.X, 0)})
	lado.DragEnd()
	if a, b := ed.seleccion(); a != (Pos{1, 3}) || b != (Pos{1, 9}) || lado.X() != 0 {
		t.Fatalf("arrastrar con el ratón selecciona de %v a %v y deja el bloque en %g", a, b, lado.X())
	}
}

// TestLaProsaDesplazaElCodigoDeLado: en lectura, igual: la línea no se parte, no sale de
// su fondo, y la rueda de lado la corre (y lo maquetado con ella).
// VISTO EN ROJO partiendo la línea, sin meter lo pintado en el desplazador y sin correr
// lo maquetado.
func TestLaProsaDesplazaElCodigoDeLado(t *testing.T) {
	test.NewTempApp(t)
	larga := strings.Repeat("palabra_larga ", 30)
	p := NuevaProsa(Leer("<pre>" + larga + "</pre>"))
	// Con margen a la derecha, para mirar que nada pase del fondo.
	w := test.NewTempWindow(t, container.New(ui.Margen{Der: 20}, p))
	w.SetPadded(false)
	const ancho = 300
	w.Resize(fyne.NewSize(ancho, 200))
	if len(p.maq.Lineas) != 1 || len(p.maq.Lados) != 1 {
		t.Fatalf("%d líneas y %d bloques que se desplazan", len(p.maq.Lineas), len(p.maq.Lados))
	}
	lado := ladoEn(t, p)
	x0 := p.maq.Lineas[0].Trozos[0].X
	lado.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-100, 0)})
	if lado.X() != 100 || p.maq.Lineas[0].Trozos[0].X != x0-100 {
		t.Fatalf("la rueda deja el bloque en %g y el texto en %g (antes %g)", lado.X(), p.maq.Lineas[0].Trozos[0].X, x0)
	}
	l, c := p.maq.Lineas[0], p.maq.Lados[0]
	franja := image.Rect(int(c.X+c.An)+1, int(l.Y), ancho-1, int(l.Y+l.Alto))
	if c.X+c.An+2 >= ancho {
		t.Fatalf("el fondo llega al borde (%g): no queda franja que mirar", c.X+c.An)
	}
	if n := tintasEn(w.Canvas().Capture(), franja); n != 1 {
		t.Fatalf("a la derecha del bloque hay %d colores: el código se sale", n)
	}
}

// TestLasTarjetasLeDanLaRuedaVerticalAlLienzo: la prosa de cada tarjeta y el editor que
// se abre en una llevan el desplazador del lienzo, que se lleva la rueda vertical que cae
// en un bloque de código que se desplaza de lado; sin él, esa rueda lo corría de lado y
// el lienzo dejaba de bajar.
// VISTO EN ROJO sin pasárselo a la tarjeta, a la prosa y al editor.
func TestLasTarjetasLeDanLaRuedaVerticalAlLienzo(t *testing.T) {
	p, w := montarCaptura(t, 1280, 800, "columns")
	p.Repintar()
	w.Canvas().Capture()
	prosas := 0
	recorrerInterno(w.Canvas().Content(), func(o fyne.CanvasObject) {
		if x, ok := o.(*Prosa); ok {
			prosas++
			if x.Pagina == nil || x.Pagina() != p.desplazador {
				t.Fatal("la prosa de una tarjeta no lleva el desplazador del lienzo")
			}
		}
	})
	if prosas == 0 || p.desplazador == nil {
		t.Fatalf("%d prosas en el lienzo", prosas)
	}
	n, _ := p.nota("n1")
	p.abrirEditor(n)
	p.Repintar()
	if ed := p.edicion.editor; ed.Pagina == nil || ed.Pagina() != p.desplazador {
		t.Fatal("el editor de la tarjeta no lleva el desplazador del lienzo")
	}
}

// TestElCodigoDeUnaCeldaSeDesplazaEnSuCaja: un bloque de código que no cabe en una celda
// de tabla o en una columna se desplaza dentro de ellas: su caja va dentro de la celda y
// sus líneas apuntan a ella, también detrás de otro que se desplaza antes en la nota.
// VISTO EN ROJO sin llevar los de la tabla al maquetado de la nota, sin los de las
// columnas y sin renumerar los de la celda detrás de los que ya había.
func TestElCodigoDeUnaCeldaSeDesplazaEnSuCaja(t *testing.T) {
	test.NewTempApp(t)
	larga := "<pre>" + strings.Repeat("abcdefghij", 20) + "</pre>"
	for _, c := range []struct{ nombre, html string }{
		{"tabla", `<table><tbody><tr><td><p>a</p></td><td>` + larga + `</td></tr></tbody></table>`},
		{"columnas", `<div data-columnas="2"><div data-columna=""><p>a</p></div><div data-columna="">` + larga + `</div></div>`},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			m := Maquetar(Leer(larga+c.html), 600, tema.Claro)
			if len(m.Lados) != 2 {
				t.Fatalf("%d bloques que se desplazan", len(m.Lados))
			}
			fuera, dentro := m.Lados[0], m.Lados[1]
			if dentro.X <= fuera.X+fuera.An/3 || dentro.X+dentro.An > fuera.X+fuera.An+0.5 || dentro.Y <= fuera.Y+fuera.Al {
				t.Fatalf("la caja de la celda %+v no está en su sitio (la de fuera, %+v)", dentro, fuera)
			}
			for _, l := range m.Lineas {
				if l.Bloque == dentro.Bloque && (l.lado != 2 || l.X0 < dentro.X) {
					t.Fatalf("la línea de la celda apunta a %d y empieza en %g, fuera de %+v", l.lado, l.X0, dentro)
				}
			}
		})
	}
}
