// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// La barra de título del SISTEMA lleva el color de la barra de la suite (dueño,
// 2026-09-25: en macOS salía blanca encima de un cromo oscuro). La pone la barra
// porque es la pieza que las trece apps montan y la que se repinta al cambiar el tema,
// así que sigue el cambio en caliente sin que ningún `main` haga nada.
//
// Qué llega en cada sistema lo cuenta `escritorio.ColorearBarraTitulo`.

// Las puertas al sistema, para que un guardián las sustituya: el driver de pruebas no
// tiene ventana nativa.
var (
	ventanaNativaDe   = ventanaNativa
	colorearTitulo    = escritorio.ColorearBarraTitulo
	identificar       = escritorio.IdentificarVentana
	alternarMaximizar = escritorio.AlternarMaximizarVentana
	// varianteSistema es la del SISTEMA, no la de la app (esa es `tema.De`).
	varianteSistema = func() fyne.ThemeVariant { return fyne.CurrentApp().Settings().ThemeVariant() }
)

// tituloPuesto es lo último que se le dijo al sistema, para no repetírselo en cada
// `Layout`.
type tituloPuesto struct {
	ventana uintptr
	color   color.NRGBA
	sistema fyne.ThemeVariant
}

// pintarTitulo le pasa al sistema el fondo de la barra si ha cambiado la ventana o el
// color. Se llama en `Layout` además de en `Refresh`: la ventana nativa no existe hasta
// que se enseña, y el primer `Refresh` llega antes.
func (r *barraSuiteRenderer) pintarTitulo() {
	h := ventanaNativaDe(r.b)
	if h == 0 {
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := tituloPuesto{h, tema.Color(r.tokenFondo(), v), varianteSistema()}
	if p == r.titulo {
		return
	}
	cambiaSistema := r.titulo.ventana == h && p.sistema != r.titulo.sistema
	if r.titulo.ventana != h {
		// Una ventana nativa nueva: se le dice de qué app es (Plasma la une así a su
		// .desktop, y con él al número de avisos del lanzador).
		identificar(h, fyne.CurrentApp().Metadata().ID)
	}
	r.titulo = p
	colorearTitulo(p.ventana, p.color, v == tema.Oscuro)
	if cambiaSistema {
		// Al cambiar el tema del SISTEMA, el driver de Fyne repinta los widgets (y esto
		// corre) y DESPUÉS le pone a cada ventana el modo oscuro del sistema
		// (`applyThemeToWindow` → `setDarkMode` en Windows), que pisa el de la app
		// cuando la persona eligió otra apariencia. Se vuelve a poner cuando acabe.
		fyne.Do(func() { colorearTitulo(p.ventana, p.color, v == tema.Oscuro) })
	}
}

// AlternarMaximizarVentana maximiza la ventana de `o` o la devuelve a su tamaño anterior
// si ya está maximizada. No hace nada en el móvil, en ventanas de tamaño fijo ni a
// pantalla completa.
func AlternarMaximizarVentana(o fyne.CanvasObject) {
	if EsTactil() {
		return
	}
	if w := ventanaDe(o); w != nil && (w.FixedSize() || w.FullScreen()) {
		return
	}
	if h := ventanaNativaDe(o); h != 0 {
		alternarMaximizar(h)
	}
}

// BarraVentana envuelve una barra superior de escritorio (p. ej. la de Sytue Office) para
// que pulsar dos veces sobre su zona libre alterne el maximizado de la ventana, igual que
// en `BarraSuite`. Sus hijos interactivos (botones, buscador) conservan sus clics porque
// Fyne entrega el evento al objeto interactivo más profundo bajo el puntero.
type BarraVentana struct {
	widget.BaseWidget
	contenido fyne.CanvasObject
}

var (
	_ fyne.Widget         = (*BarraVentana)(nil)
	_ fyne.DoubleTappable = (*BarraVentana)(nil)
)

// NuevaBarraVentana envuelve `contenido` para alternar el maximizado de la ventana al
// pulsar dos veces en su zona libre en el escritorio.
func NuevaBarraVentana(contenido fyne.CanvasObject) *BarraVentana {
	b := &BarraVentana{contenido: contenido}
	b.ExtendBaseWidget(b)
	return b
}

// DoubleTapped alterna el maximizado de la ventana en el escritorio.
func (b *BarraVentana) DoubleTapped(*fyne.PointEvent) { AlternarMaximizarVentana(b) }

// CreateRenderer coloca el contenido a todo el tamaño de la barra sin añadir margen.
func (b *BarraVentana) CreateRenderer() fyne.WidgetRenderer {
	return &barraVentanaRenderer{contenido: b.contenido}
}

type barraVentanaRenderer struct {
	contenido fyne.CanvasObject
}

func (r *barraVentanaRenderer) Layout(t fyne.Size) {
	if r.contenido != nil {
		r.contenido.Move(fyne.NewPos(0, 0))
		r.contenido.Resize(t)
	}
}

func (r *barraVentanaRenderer) MinSize() fyne.Size {
	if r.contenido == nil {
		return fyne.Size{}
	}
	return r.contenido.MinSize()
}

func (r *barraVentanaRenderer) Refresh() {
	if r.contenido != nil {
		r.contenido.Refresh()
	}
}

func (r *barraVentanaRenderer) Objects() []fyne.CanvasObject {
	if r.contenido == nil {
		return nil
	}
	return []fyne.CanvasObject{r.contenido}
}

func (r *barraVentanaRenderer) Destroy() {}

// ventanaDe es la ventana de Fyne que contiene a `o`, o nil si aún no está montado.
func ventanaDe(o fyne.CanvasObject) fyne.Window {
	app := fyne.CurrentApp()
	if app == nil || o == nil {
		return nil
	}
	d := app.Driver()
	c := d.CanvasForObject(o)
	if c == nil {
		return nil
	}
	for _, w := range d.AllWindows() {
		if w.Canvas() == c {
			return w
		}
	}
	return nil
}

// ventanaNativa es el identificador nativo de la ventana en la que está `o`, o cero si
// aún no está en ninguna o no se ha enseñado.
func ventanaNativa(o fyne.CanvasObject) (h uintptr) {
	nw, ok := ventanaDe(o).(driver.NativeWindow)
	if !ok {
		return 0
	}
	nw.RunNative(func(ctx any) {
		switch x := ctx.(type) {
		case driver.MacWindowContext:
			h = x.NSWindow
		case driver.WindowsWindowContext:
			h = x.HWND
		case driver.X11WindowContext:
			h = x.WindowHandle
		}
	})
	return h
}
