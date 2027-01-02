// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLaBarraMovilEsLaDeAppShell: `h-11` (38,5) con el botón de 28 a `px-4`, centrado
// en lo que deja el filete; la hamburguesa con la lista a la vista y «volver» con el
// detalle, que es cuando sale el título.
func TestLaBarraMovilEsLaDeAppShell(t *testing.T) {
	b := NuevaBarraMovil()
	b.Titulo, b.RotuloAbrir, b.RotuloVolver = "Contactos", "Abrir navegación", "Volver a la lista"
	b.AlMenu, b.ConLista = func() {}, true // hay menú y hay lista, como en Contactos
	if got := MedidaBarraMovil().Height; got != 44 {
		t.Errorf("la barra mide %v y `h-11` son 38,5", got)
	}
	b.Resize(fyne.NewSize(390, 44))
	r := test.WidgetRenderer(b).(*barraMovilRenderer)
	if p := r.boton.Position(); p != fyne.NewPos(16, (44.0-1-32)/2) {
		t.Errorf("el botón está en %v y va a `px-4`, centrado", p)
	}
	if r.boton.Icono != iconos.Menu || r.boton.Rotulo != "Abrir navegación" || r.titulo.Text != "" {
		t.Errorf("con la lista: icono %v, rótulo %q, título %q", r.boton.Icono, r.boton.Rotulo, r.titulo.Text)
	}
	b.EnDetalle = true
	b.Refresh()
	if r.boton.Icono != iconos.ChevronIzquierda || r.boton.Rotulo != "Volver a la lista" || r.titulo.Text != "Contactos" {
		t.Errorf("con el detalle: icono %v, rótulo %q, título %q", r.boton.Icono, r.boton.Rotulo, r.titulo.Text)
	}
	if x := r.titulo.Position().X; x != 16+32+6 {
		t.Errorf("el título empieza en %v y va tras el botón y el `gap-1.5` (47,25)", x)
	}
}

func TestLaBarraMovilCambiaElDibujoDeMenuAVolver(t *testing.T) {
	b := NuevaBarraMovil()
	b.AlMenu = func() {}
	b.Resize(fyne.NewSize(390, AltoBarraMovil))
	r := test.WidgetRenderer(b).(*barraMovilRenderer)
	rb := test.WidgetRenderer(r.boton).(*botonIconoRenderer)
	menu := rb.ico.Objeto()
	b.EnDetalle = true
	b.Refresh()
	if rb.ico.Objeto() == menu {
		t.Fatal("la acción es volver pero sigue pintado el icono de menú")
	}
	quiero := NuevoBotonIcono(iconos.ChevronIzquierda, "Volver", nil)
	quiero.Lado, quiero.TamIcono = r.boton.Lado, r.boton.TamIcono
	quiero.Trazo, quiero.TrazoEncima = r.boton.Trazo, r.boton.TrazoEncima
	quiero.Resize(r.boton.Size())
	actual := pinta(t, quiero.Lado, quiero.Lado, rb.ico.Objeto())
	esperado := pinta(t, quiero.Lado, quiero.Lado, test.WidgetRenderer(quiero).(*botonIconoRenderer).ico.Objeto())
	for y := range actual.Bounds().Dy() {
		for x := range actual.Bounds().Dx() {
			if px(actual, x, y) != px(esperado, x, y) {
				t.Fatalf("el botón de volver no pinta el galón de la izquierda en (%d,%d)", x, y)
			}
		}
	}
}

func TestLaBarraMovilLlevaSuPapelYElSueloTactil(t *testing.T) {
	b := NuevaBarraMovil()
	b.Titulo = "Bandeja"
	b.AlMenu = func() {}
	b.Resize(fyne.NewSize(390, AltoBarraMovil))
	r := test.WidgetRenderer(b).(*barraMovilRenderer)

	b.Refresh()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if !r.titulo.Visible() || r.titulo.Text != "Bandeja" {
		t.Fatal("el título desapareció de la barra móvil")
	}
	if !r.fondo.Visible() || r.filete.Hidden || r.fondo.FillColor != tema.Color("surface", v) {
		t.Fatalf("la barra móvil es `surface` con su filete: fondo visible=%v (%v), filete oculto=%v", r.fondo.Visible(), r.fondo.FillColor, r.filete.Hidden)
	}
	if r.boton.Trazo != "primary-text" {
		t.Fatalf("trazo del botón=%q, quiero `primary-text`", r.boton.Trazo)
	}

	restaurar := TactilDePrueba(true)
	defer restaurar()
	b.Refresh()
	if r.boton.Size() != fyne.NewSize(44, 44) || r.boton.Position().Y < 0 {
		t.Fatalf("en táctil el botón mide %v en %v; quiero 44×44 sin Y negativa", r.boton.Size(), r.boton.Position())
	}
	if r.boton.Position().X != canalonBarraMovil {
		t.Fatalf("en táctil el botón empieza en x=%g; BarraMovil.tsx (`px-4`) pide %g", r.boton.Position().X, canalonBarraMovil)
	}
}

func TestLaBarraMovilConListaNoMuestraRespaldoYAdmiteTituloPulsable(t *testing.T) {
	b := NuevaBarraMovil()
	b.Titulo, b.Respaldo = "Contactos", "Contactos"
	b.ConLista, b.EnDetalle = true, false
	b.AlMenu = func() {}
	b.Resize(fyne.NewSize(390, AltoBarraMovil))
	r := test.WidgetRenderer(b).(*barraMovilRenderer)
	if r.titulo.Text != "" {
		t.Fatalf("con lista y sin barra única se pintó %q; AppShell.tsx no pinta título", r.titulo.Text)
	}

	pulsado := 0
	b.ConLista = false
	b.Titulo = "general"
	b.RotuloTitulo = "Menú del canal general"
	b.AlTitulo = func() { pulsado++ }
	b.Acciones = []fyne.CanvasObject{
		NuevoBotonBarraMovil(iconos.Buscar, "Buscar", nil),
		NuevoBotonBarraMovil(iconos.Video, "Llamar", nil),
	}
	b.Refresh()
	if !r.galonTitulo.Objeto().Visible() || !r.botonTitulo.Visible() {
		t.Fatal("con AlTitulo el título no enseña el galón ni su disparador")
	}
	if r.botonTitulo.AccessibilityLabel() != "Menú del canal general" {
		t.Fatalf("rótulo accesible=%q", r.botonTitulo.AccessibilityLabel())
	}
	if b.DisparadorTitulo() != r.botonTitulo {
		t.Fatal("DisparadorTitulo no devuelve el botón del título")
	}
	test.Tap(r.botonTitulo)
	if pulsado != 1 {
		t.Fatalf("pulsar el título disparó %d veces; quiero 1", pulsado)
	}
}

// TestElDiscoDelMenuCreceConElDedo: `claseBotonCircular` es de 40 y, con el dedo, de 44
// (`pointer-coarse:min-w-[44px]`), así que el título empieza en 72. VISTO EN ROJO en 68.
func TestElDiscoDelMenuCreceConElDedo(t *testing.T) {
	for _, c := range []struct {
		dedo         bool
		disco, texto float32
	}{{false, 40, 68}, {true, 44, 72}} {
		func() {
			defer TactilDePrueba(c.dedo)()
			b := NuevaBarraMovil()
			b.EstiloCircular, b.Titulo, b.AlMenu = true, "Recibidos", func() {}
			b.Resize(fyne.NewSize(390, 56))
			r := test.WidgetRenderer(b).(*barraMovilRenderer)
			b.Refresh()
			if w, x := r.circuloBoton.Size().Width, r.titulo.Position().X; w != c.disco || x != c.texto {
				t.Errorf("dedo=%v: el disco mide %v y el título empieza en %v; tocaban %v y %v", c.dedo, w, x, c.disco, c.texto)
			}
		}()
	}
}
