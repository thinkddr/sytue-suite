// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

const conUnTexto = `{"slides":[{"id":"s","boxes":[{"id":"t","x":10,"y":10,"w":80,"h":40,"html":"<p>Sea</p>"}]}]}`

// abreEcuacion pulsa «Ecuación» en Insertar.
func abreEcuacion(t *testing.T, e *Editor, ctx *editor.Contexto) {
	t.Helper()
	for _, b := range buscar[*editor.BotonCinta](e.cuerpoInsertar(ctx)) {
		if b.Icono == iconos.EdEcuacion && !b.Inerte {
			b.Tapped(nil)
			return
		}
	}
	t.Fatal("no está «Ecuación» en Insertar")
}

// escribeEcuacion la escribe en el cuadro abierto y la guarda con Intro.
func escribeEcuacion(t *testing.T, w fyne.Window, latex string) {
	t.Helper()
	campo, ok := w.Canvas().Focused().(*ui.Entrada)
	if !ok {
		t.Fatalf("el cuadro no tiene el teclado: %T", w.Canvas().Focused())
	}
	campo.PonerTexto(latex)
	campo.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
}

// TestEcuacionEnUnaCajaNueva: sin caja abierta va sola en una, centrada, en un paso de deshacer.
func TestEcuacionEnUnaCajaNueva(t *testing.T) {
	e, ctx, w := montar(t, conUnTexto)
	abreEcuacion(t, e, ctx)
	escribeEcuacion(t, w, `\frac{a}{2}`)
	cajas := e.m.Diapos[0].Cajas
	if len(cajas) != 2 {
		t.Fatalf("%d cajas, quiero 2", len(cajas))
	}
	if q := `<p style="text-align:center">` + ecuacion.HTML(`\frac{a}{2}`, true, "") + `</p>`; cajas[1].HTML != q {
		t.Errorf("HTML = %s\nquiero %s", cajas[1].HTML, q)
	}
	guarda(t, "ecuacion-caja-nueva.png", w.Canvas().Capture())
	e.Deshacer(false)
	if len(e.m.Diapos[0].Cajas) != 1 {
		t.Error("deshacer no quita la caja")
	}
}

// TestEcuacionEnLaCajaQueSeEscribe: con una caja abierta va en su cursor, y pulsar dos veces en ella la cambia.
func TestEcuacionEnLaCajaQueSeEscribe(t *testing.T) {
	e, ctx, w := montar(t, conUnTexto)
	marcoDe(t, e, "t").DoubleTapped(nil)
	abreEcuacion(t, e, ctx)
	escribeEcuacion(t, w, "x^2")
	if e.Escribiendo() != "t" {
		t.Fatal("al guardarla se sigue escribiendo en la caja")
	}
	abreEcuacion(t, e, ctx) // el cursor queda detrás de ella: la cambia
	escribeEcuacion(t, w, "y^3")
	e.TerminarEscritura()
	if h := e.m.caja(0, "t").HTML; h != "<p>Sea"+ecuacion.HTML("y^3", false, "")+"</p>" || len(e.m.Diapos[0].Cajas) != 1 {
		t.Errorf("HTML = %s", h)
	}
}

// TestLaEcuacionSePinta en la diapositiva, y no como el texto que la lee.
func TestLaEcuacionSePinta(t *testing.T) {
	c := Caja{ID: "t", W: 40, H: 40, HTML: `<p>` + ecuacion.HTML(`\sum_{i=1}^{n} \frac{a_i}{2}`, true, "") + `</p>`}
	objs := docus.PintarCaja(c.HTML, cajaFolio(c, fyne.NewSize(384, 216), 1, hojaCaja(color.NRGBA{A: 255}, "", "")), fyne.NewPos(0, 0))
	imagenes, letras := 0, ""
	for _, o := range objs {
		switch x := o.(type) {
		case *canvas.Image:
			imagenes++
		case *canvas.Text:
			letras += x.Text
		}
	}
	if imagenes != 1 || strings.Contains(letras, "∑") {
		t.Errorf("%d imágenes y el texto %q", imagenes, letras)
	}
}
