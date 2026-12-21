// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"
	temafyne "fyne.io/fyne/v2/theme"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLaBarraDeTituloLlevaElColorDeLaBarra es el pedido del dueño (2026-09-25): la
// barra de título del sistema lleva el color que PINTA la barra de la suite, en claro
// y en oscuro, y lo cambia en caliente cuando cambia el tema.
//
// Compara con el píxel pintado y no con el nombre del token. VISTO EN ROJO pasando
// `tema.Color("topbar-bg", v)` en `pintarTitulo`, y quitando la llamada de `Layout`.
func TestLaBarraDeTituloLlevaElColorDeLaBarra(t *testing.T) {
	type puesto struct {
		c      color.NRGBA
		oscuro bool
	}
	var puestos []puesto
	ventana, colorear := ventanaNativaDe, colorearTitulo
	ventanaNativaDe = func(fyne.CanvasObject) uintptr { return 1 }
	colorearTitulo = func(_ uintptr, c color.NRGBA, oscuro bool) { puestos = append(puestos, puesto{c, oscuro}) }
	t.Cleanup(func() { ventanaNativaDe, colorearTitulo = ventana, colorear; tema.Elegir("") })

	tema.Elegir("claro")
	m, b := cromoPrueba(t, anchoPrueba, 200)
	for _, variante := range []string{"claro", "oscuro"} {
		tema.Elegir(variante)
		b.Refresh() // lo que hace Fyne con cada widget al cambiar el tema
		img := pinta(t, anchoPrueba, 200, m)
		// Fuera de la esquina de marca: la barra de título sigue a la barra, no al carril.
		barra := px(img, int((tema.AnchoLateral+4)*escala), int(AltoBarraSuite()/2*escala))
		if len(puestos) == 0 {
			t.Fatalf("en %s no se le ha pasado ningún color al sistema", variante)
		}
		p := puestos[len(puestos)-1]
		if p.c != barra || p.oscuro != (variante == "oscuro") {
			t.Errorf("en %s la barra de título lleva %v (oscuro=%v) y la barra pinta %v", variante, p.c, p.oscuro, barra)
		}
	}
	// Sin repetirse: una llamada al sistema por color, no una por Layout.
	if len(puestos) != 2 || puestos[0].c == puestos[1].c {
		t.Errorf("se esperaban dos colores distintos, uno por tema, y se pusieron %v", puestos)
	}
}

// TestLaVentanaDiceDeQueAppEs: en X11 GLFW pone como clase de la ventana su TÍTULO, y
// Plasma no la unía a su .desktop (visto en un Plasma 6.7 real: el número de avisos no
// salía en el lanzador hasta ponerle la clase a mano). La barra le dice al sistema el
// identificador de la app una vez por ventana nativa, no en cada Layout. VISTO EN ROJO
// sin la llamada y llamándola en cada pintado.
func TestLaVentanaDiceDeQueAppEs(t *testing.T) {
	var ids []string
	ventana, colorear, ident := ventanaNativaDe, colorearTitulo, identificar
	ventanaNativaDe = func(fyne.CanvasObject) uintptr { return 7 }
	colorearTitulo = func(uintptr, color.NRGBA, bool) {}
	identificar = func(h uintptr, id string) { ids = append(ids, fmt.Sprint(h, " ", id)) }
	t.Cleanup(func() { ventanaNativaDe, colorearTitulo, identificar = ventana, colorear, ident; tema.Elegir("") })

	m, b := cromoPrueba(t, anchoPrueba, 200)
	for _, variante := range []string{"claro", "oscuro"} {
		tema.Elegir(variante)
		b.Refresh()
		pinta(t, anchoPrueba, 200, m)
	}
	quiero := fmt.Sprint(7, " ", fyne.CurrentApp().Metadata().ID)
	if len(ids) != 1 || ids[0] != quiero {
		t.Fatalf("se ha identificado la ventana %q; se esperaba una vez %q", ids, quiero)
	}
}

// TestLaBarraDeTituloNoSigueAlSistemaSiLaAppEligioOtraApariencia: en Windows, al cambiar
// el tema del sistema, Fyne vuelve a poner en la ventana el modo oscuro del SISTEMA
// después de repintar los widgets. Con la app en claro y el sistema pasando a oscuro,
// lo último que se le dice al sistema tiene que seguir siendo claro, y dicho DESPUÉS de
// ese repintado.
//
// VISTO EN ROJO con el `tituloPuesto` de antes (ventana y color): el color no cambia,
// no se vuelve a decir nada y la barra se queda con el oscuro que puso Fyne.
func TestLaBarraDeTituloNoSigueAlSistemaSiLaAppEligioOtraApariencia(t *testing.T) {
	var oscuros []bool
	ventana, colorear, sistema := ventanaNativaDe, colorearTitulo, varianteSistema
	ventanaNativaDe = func(fyne.CanvasObject) uintptr { return 1 }
	colorearTitulo = func(_ uintptr, _ color.NRGBA, oscuro bool) { oscuros = append(oscuros, oscuro) }
	variante := temafyne.VariantLight
	varianteSistema = func() fyne.ThemeVariant { return variante }
	t.Cleanup(func() { ventanaNativaDe, colorearTitulo, varianteSistema = ventana, colorear, sistema; tema.Elegir("") })

	tema.Elegir("claro")
	_, b := cromoPrueba(t, anchoPrueba, 200)
	b.Refresh()
	antes := len(oscuros)
	variante = temafyne.VariantDark // el sistema pasa a oscuro; la app sigue en claro
	b.Refresh()
	fyne.DoAndWait(func() {})
	if len(oscuros) < antes+2 {
		t.Fatalf("tras cambiar el sistema se le dijo %d veces el color (quiero la de ahora y otra después de Fyne)", len(oscuros)-antes)
	}
	if oscuros[len(oscuros)-1] {
		t.Error("la barra de título se queda en oscuro con la app en claro")
	}
}

// objetoInteractivoEn reproduce el reparto de clics de Fyne (`processMouseClicked` +
// `FindObjectAtPositionMatching`): gana el último objeto visible e interactivo bajo
// `punto`. Así comprobamos que el doble clic en huecos de la barra llega a ella y que
// sus botones y el buscador conservan sus propios clics.
func objetoInteractivoEn(raiz fyne.CanvasObject, punto fyne.Position) fyne.CanvasObject {
	var hallado fyne.CanvasObject
	var recorrer func(o fyne.CanvasObject, origen fyne.Position)
	recorrer = func(o fyne.CanvasObject, origen fyne.Position) {
		if o == nil || !o.Visible() {
			return
		}
		pos := origen.Add(o.Position())
		tam := o.Size()
		dentro := punto.X >= pos.X && punto.Y >= pos.Y &&
			punto.X < pos.X+tam.Width && punto.Y < pos.Y+tam.Height
		if dentro {
			switch o.(type) {
			case fyne.Tappable, fyne.SecondaryTappable, fyne.DoubleTappable, fyne.Focusable, desktop.Mouseable:
				hallado = o
			}
		}
		switch c := o.(type) {
		case *fyne.Container:
			for _, hijo := range c.Objects {
				recorrer(hijo, pos)
			}
		case fyne.Widget:
			for _, hijo := range test.WidgetRenderer(c).Objects() {
				recorrer(hijo, pos)
			}
		}
	}
	recorrer(raiz, fyne.NewPos(0, 0))
	return hallado
}

// TestDobleClicEnLaBarraSuperiorAlternaElMaximizado comprueba que pulsar dos veces sobre
// la zona libre de BarraSuite en escritorio alterna el maximizado de la ventana nativa,
// sin interceptar clics sobre el buscador, avisos o cuenta, ni actuar en móvil, ventanas
// fijas o pantalla completa.
func TestDobleClicEnLaBarraSuperiorAlternaElMaximizado(t *testing.T) {
	var llamadas []uintptr
	ventana, colorear, ident, maximizar := ventanaNativaDe, colorearTitulo, identificar, alternarMaximizar
	ventanaNativaDe = func(fyne.CanvasObject) uintptr { return 42 }
	colorearTitulo = func(uintptr, color.NRGBA, bool) {}
	identificar = func(uintptr, string) {}
	alternarMaximizar = func(h uintptr) { llamadas = append(llamadas, h) }
	t.Cleanup(func() {
		ventanaNativaDe, colorearTitulo, identificar, alternarMaximizar = ventana, colorear, ident, maximizar
		tema.Elegir("")
	})

	m, b := cromoPrueba(t, anchoPrueba, 200)
	if _, ok := any(b).(fyne.Tappable); ok {
		t.Fatal("BarraSuite no debe implementar fyne.Tappable para no retrasar ni robar clics sueltos")
	}
	w := test.NewTempWindow(t, m)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(anchoPrueba, 200))

	// Zona libre entre la marca y el buscador, y sobre la marca no clicable en escritorio.
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject
	posMarca, posBuscador := abs(b.marca), abs(b.buscador.campo)
	yMedio := abs(b).Y + AltoBarraSuite()/2
	huecoIzq := fyne.NewPos((posMarca.X+b.marca.Size().Width+posBuscador.X)/2, yMedio)
	sobreMarca := fyne.NewPos(posMarca.X+b.marca.Size().Width/2, yMedio)
	for _, p := range []fyne.Position{huecoIzq, sobreMarca} {
		if got := objetoInteractivoEn(w.Content(), p); got != b {
			t.Fatalf("en %v el blanco interactivo es %T; se esperaba *BarraSuite", p, got)
		}
	}

	// Los controles de la barra siguen ganando sobre ella.
	controles := []fyne.CanvasObject{b.buscador.campo, b.avisos.boton, b.cuenta.boton}
	for _, c := range controles {
		centro := abs(c).AddXY(c.Size().Width/2, c.Size().Height/2)
		if got := objetoInteractivoEn(w.Content(), centro); got == nil || got == b {
			t.Errorf("en %v (%T) el clic cayó en %T en vez del control", centro, c, got)
		}
	}

	test.DoubleTap(b)
	test.DoubleTap(b)
	if !slices.Equal(llamadas, []uintptr{42, 42}) {
		t.Fatalf("se esperaban dos alternancias sobre la ventana 42; llegaron %v", llamadas)
	}

	// En móvil, ventana fija o pantalla completa no se intenta maximizar.
	restaurar := TactilDePrueba(true)
	test.DoubleTap(b)
	restaurar()
	w.SetFixedSize(true)
	test.DoubleTap(b)
	w.SetFixedSize(false)
	w.SetFullScreen(true)
	test.DoubleTap(b)
	if len(llamadas) != 2 {
		t.Fatalf("en móvil, tamaño fijo o pantalla completa no debe maximizar; llamadas=%v", llamadas)
	}
}

// TestBarraVentanaAlternaElMaximizadoSinRobarClics comprueba la envoltura compartida que
// usan las barras de Sytue Office: alterna el maximizado en su zona libre y deja intactos
// los clics de sus botones.
func TestBarraVentanaAlternaElMaximizadoSinRobarClics(t *testing.T) {
	var llamadas []uintptr
	ventana, maximizar := ventanaNativaDe, alternarMaximizar
	ventanaNativaDe = func(fyne.CanvasObject) uintptr { return 99 }
	alternarMaximizar = func(h uintptr) { llamadas = append(llamadas, h) }
	t.Cleanup(func() { ventanaNativaDe, alternarMaximizar = ventana, maximizar })

	pulsado := false
	btn := NuevoBoton("Ajustes", func() { pulsado = true }).Con(Fantasma, TallaSM)
	bv := NuevaBarraVentana(container.NewPadded(container.NewHBox(layout.NewSpacer(), btn)))
	if _, ok := any(bv).(fyne.Tappable); ok {
		t.Fatal("BarraVentana no debe implementar fyne.Tappable")
	}
	w := test.NewTempWindow(t, container.NewBorder(bv, nil, nil, nil, layout.NewSpacer()))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(800, 200))

	if got := objetoInteractivoEn(w.Content(), fyne.NewPos(40, bv.Size().Height/2)); got != bv {
		t.Fatalf("en la zona libre el blanco fue %T; quiero *BarraVentana", got)
	}
	posBtn := fyne.CurrentApp().Driver().AbsolutePositionForObject(btn)
	centroBtn := posBtn.AddXY(btn.Size().Width/2, btn.Size().Height/2)
	if got := objetoInteractivoEn(w.Content(), centroBtn); got != btn {
		t.Fatalf("sobre el botón el blanco fue %T; quiero *Boton", got)
	}

	test.Tap(btn)
	if !pulsado || len(llamadas) != 0 {
		t.Fatalf("pulsar el botón: pulsado=%v llamadas=%v", pulsado, llamadas)
	}
	test.DoubleTap(bv)
	if !slices.Equal(llamadas, []uintptr{99}) {
		t.Fatalf("doble clic en BarraVentana: llamadas=%v; quiero [99]", llamadas)
	}
}
