// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// TestSeEscribeEnUnaForma: doble toque sobre una forma, y se escribe dentro, centrado; la forma se
// sigue viendo debajo. Si no se escribe nada no se guarda nada, y en una línea no se escribe.
func TestSeEscribeEnUnaForma(t *testing.T) {
	e, _, w := montar(t, `{"slides":[{"id":"s","boxes":[`+
		`{"id":"f","kind":"shape","shape":"rect","x":10,"y":10,"w":40,"h":30,"html":""},`+
		`{"id":"l","kind":"shape","shape":"line","x":10,"y":60,"w":40,"h":4,"html":""}]}]}`)
	antes := e.Serializar()
	f := marcoDe(t, e, "f")
	if f.AccessibilityLabel() != e.t("slides.shape.rect") {
		t.Errorf("una forma sin texto se llama como su forma: %q", f.AccessibilityLabel())
	}
	f.DoubleTapped(nil)
	if e.Escribiendo() != "f" {
		t.Fatal("el doble toque no abre la forma para escribir")
	}
	enfocado(t, w).TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if e.Escribiendo() != "" || e.Serializar() != antes {
		t.Fatalf("sin escribir nada no cambia nada: %s", e.Serializar())
	}
	e.SeleccionarSolo("f")
	e.capa.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	test.Type(enfocado(t, w), "Paso 1")
	enfocado(t, w).TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	h := e.m.caja(0, "f").HTML
	if !strings.Contains(h, "Paso 1") || !strings.Contains(strings.ReplaceAll(h, " ", ""), "text-align:center") {
		t.Errorf("HTML = %q", h)
	}
	if l := marcoDe(t, e, "f").AccessibilityLabel(); l != "Paso 1" {
		t.Errorf("con texto se llama por él: %q", l)
	}
	marcoDe(t, e, "l").DoubleTapped(nil)
	if e.Escribiendo() != "" {
		t.Error("en una línea no se escribe")
	}
}

// TestElTextoDeUnaFormaSePinta: blanco sobre el relleno de serie, que es oscuro, y con la tinta de
// la diapositiva sobre uno claro; y a la altura de la mitad de la forma.
func TestElTextoDeUnaFormaSePinta(t *testing.T) {
	e, _, w := montar(t, `{"slides":[{"id":"s","boxes":[`+
		`{"id":"a","kind":"shape","shape":"rect","x":5,"y":10,"w":40,"h":40,"html":"<p style=\"text-align:center\">Oscuro</p>"},`+
		`{"id":"b","kind":"shape","shape":"ellipse","fill":"#FED7AA","x":55,"y":10,"w":40,"h":40,"html":"<p>Claro</p>"},`+
		`{"id":"c","kind":"shape","shape":"rect","x":5,"y":60,"w":40,"h":30,"rot":20,"html":"<p style=\"text-align:center\">Girada con <b>texto</b></p>"},`+
		`{"id":"d","kind":"shape","shape":"arrow-right","x":55,"y":60,"w":40,"h":30,"fill":"transparent","stroke":"#2563EB","html":"<h3 style=\"text-align:center\">Sin relleno</h3>"}]}]}`)
	l := e.escenario
	v := l.M.Visuales(0)
	for _, c := range []struct {
		i     int
		tinta string
	}{{0, "#FFFFFF"}, {1, hexDe(v.Tinta)}, {3, hexDe(v.Tinta)}} {
		if got := hexDe(tintaDe(l.M.Diapos[0].Cajas[c.i], v.Tinta)); got != c.tinta {
			t.Errorf("caja %d: tinta %s, quiero %s", c.i, got, c.tinta)
		}
	}
	tam := fyne.NewSize(400, 200)
	objs := l.textoDeForma(l.M.Diapos[0].Cajas[0], fyne.NewPos(0, 0), tam, 1, v)
	var y float32 = -1
	for _, o := range test.LaidOutObjects(objs[0]) {
		if x, ok := o.(*canvas.Text); ok && strings.Contains(x.Text, "Oscuro") {
			y = x.Position().Y + x.Size().Height/2
		}
	}
	if y < 85 || y > 115 {
		t.Errorf("el texto no va a media altura: %v de 200", y)
	}
	guarda(t, "diapos-texto-forma.png", w.Canvas().Capture())
}
