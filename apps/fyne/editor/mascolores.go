// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Lo que va debajo de una paleta (`MasColores.tsx`): los últimos colores que se han puesto de
// fuera de ella, uno escrito y el cuentagotas.

const (
	claveColores  = "sytue-docs-colores"
	topeDeColores = ColumnasPaleta // una fila
)

// coloresSueltos son los recientes cuando no hay almacén por persona: viven lo que el proceso.
var coloresSueltos []string

// ColoresRecientes son los últimos de fuera de la paleta, el último delante.
func ColoresRecientes() []string {
	leidos := coloresSueltos
	if Personal != nil {
		leidos = nil
		if json.Unmarshal([]byte(Personal.Leer(claveColores)), &leidos) != nil {
			return nil
		}
	}
	var out []string
	for _, c := range leidos {
		if hex, ok := NormalizarHex(c); ok && len(out) < topeDeColores {
			out = append(out, hex)
		}
	}
	return out
}

func recordarColor(hex string) {
	otros := slices.DeleteFunc(ColoresRecientes(), func(c string) bool { return c == hex })
	coloresSueltos = append([]string{hex}, otros[:min(len(otros), topeDeColores-1)]...)
	if Personal == nil {
		return
	}
	if datos, err := json.Marshal(coloresSueltos); err == nil {
		Personal.Poner(claveColores, string(datos))
	}
}

func (m *MuestraCinta) deLaPaleta(hex string) bool {
	return slices.ContainsFunc(m.Paleta, func(c string) bool { return strings.EqualFold(c, hex) })
}

// masColores es lo de debajo de la paleta; `elegir` recibe el color y la cierra.
func (m *MuestraCinta) masColores(elegir func(string)) []fyne.CanvasObject {
	rotulo := func(clave string) fyne.CanvasObject {
		return ui.NuevoRotulo(m.ctx.Traducir(clave), tema.Texto2XS, ui.Normal, "text-muted")
	}
	var objs []fyne.CanvasObject
	if recientes := slices.DeleteFunc(ColoresRecientes(), m.deLaPaleta); len(recientes) > 0 {
		celdas := make([]fyne.CanvasObject, len(recientes))
		for i, c := range recientes {
			celdas[i] = nuevaCeldaPaleta(c, m.nombreDeColor(c), strings.EqualFold(c, m.Color), func() { elegir(c) })
		}
		m.recientes = &rejillaPaleta{celdas: celdas}
		objs = append(objs, rotulo("palette.recent"), m.recientes)
	}
	campo := m.campoLibre(elegir)
	fila := []fyne.CanvasObject{campo}
	// Con el dedo no hay puntero con el que apuntar a un píxel.
	if !ui.EsTactil() {
		m.gotas = ui.NuevoBotonIcono(iconos.Cuentagotas, m.ctx.Traducir("palette.eyedropper"), func() {
			lienzo := fyne.CurrentApp().Driver().CanvasForObject(m)
			m.emergente.Cerrar()
			mirarColor(lienzo, elegir)
		})
		m.gotas.Lado = ui.LadoIconoSM
		campo.Ancho = MedidaPaleta(len(m.Paleta)).Width - tema.Espacio(1) - ui.LadoIconoSM
		fila = append(fila, m.gotas)
	}
	return append(objs, rotulo("palette.more"), container.New(ui.Fila{Hueco: tema.Espacio(1)}, fila...))
}

// ---- El cuentagotas ----

// mirilla cubre la ventana sin pintar nada hasta que se pulsa: el color es el del píxel que hay
// debajo. Escape, o el botón derecho, la quita sin elegir.
//
// ponytail: solo mira dentro de la ventana y sin lupa. La de la web (`EyeDropper`) mira en toda
// la pantalla porque se la da el navegador; aquí pediría el permiso de grabarla.
type mirilla struct {
	widget.BaseWidget

	lienzo   fyne.Canvas
	previo   fyne.Focusable
	alElegir func(string)
}

var (
	_ fyne.Tappable          = (*mirilla)(nil)
	_ fyne.SecondaryTappable = (*mirilla)(nil)
	_ fyne.Focusable         = (*mirilla)(nil)
	_ desktop.Cursorable     = (*mirilla)(nil)
)

func mirarColor(lienzo fyne.Canvas, alElegir func(string)) {
	if lienzo == nil {
		return
	}
	g := &mirilla{lienzo: lienzo, previo: lienzo.Focused(), alElegir: alElegir}
	g.ExtendBaseWidget(g)
	lienzo.Overlays().Add(g)
	g.Resize(lienzo.Size())
	lienzo.Focus(g)
}

func (g *mirilla) quitar() {
	g.lienzo.Overlays().Remove(g)
	ui.Enfocar(g.lienzo, g.previo)
}

func (g *mirilla) Tapped(e *fyne.PointEvent) {
	x, y := g.lienzo.PixelCoordinateForPosition(e.AbsolutePosition)
	hex := hexDelPixel(g.lienzo.Capture(), x, y)
	g.quitar()
	if hex != "" {
		g.alElegir(hex)
	}
}

func (g *mirilla) TappedSecondary(*fyne.PointEvent) { g.quitar() }
func (g *mirilla) FocusGained()                     {}
func (g *mirilla) FocusLost()                       {}
func (g *mirilla) TypedRune(rune)                   {}
func (g *mirilla) Cursor() desktop.Cursor           { return desktop.CrosshairCursor }

func (g *mirilla) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyEscape {
		g.quitar()
	}
}

// CreateRenderer no pinta nada: lo de debajo se ve tal cual.
func (g *mirilla) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout())
}

// hexDelPixel es el color de un píxel de la captura; "" fuera de ella.
func hexDelPixel(img image.Image, x, y int) string {
	p := image.Pt(x, y)
	if img == nil || !p.Add(img.Bounds().Min).In(img.Bounds()) {
		return ""
	}
	p = p.Add(img.Bounds().Min)
	r, g, b, _ := img.At(p.X, p.Y).RGBA()
	return fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, b>>8)
}
