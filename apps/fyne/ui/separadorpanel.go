// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Separador es la barra entre dos partes de la pantalla: se arrastra, se mueve con las flechas y
// el doble clic la devuelve a su sitio (ResizablePanel.tsx y el `Separador` de VistaDividida.tsx).
type Separador struct {
	pulsable
	// Tumbado es el que va entre dos partes una encima de la otra.
	Tumbado bool
	// Donde es dónde está, Poner lo que lo mueve —acota él— y Paso, lo que lo mueve una flecha.
	Donde func() float32
	Poner func(float32)
	Paso  float32
	// AlSoltar llega cuando se deja, y Restablecer, con el doble clic.
	AlSoltar, Restablecer func()

	linea *canvas.Rectangle
	fondo *canvas.Rectangle

	arrastrando bool
}

var (
	_ fyne.Widget         = (*Separador)(nil)
	_ fyne.Draggable      = (*Separador)(nil)
	_ fyne.DoubleTappable = (*Separador)(nil)
	_ desktop.Cursorable  = (*Separador)(nil)
)

// NuevoSeparador lo monta con su nombre accesible.
func NuevoSeparador(nombre string, donde func() float32, poner func(float32)) *Separador {
	s := &Separador{Donde: donde, Poner: poner, Paso: 24}
	s.Nombre = nombre
	s.ExtendBaseWidget(s)
	return s
}

func nuevoSeparadorPanel(a *Armazon) *Separador {
	s := NuevoSeparador("Separador de panel", a.anchoPanelActual, a.fijarAnchoPanel)
	s.AlSoltar, s.Restablecer = a.guardarAnchoPreferencia, a.restablecerAnchoPanel
	return s
}

// Arrastrando dice si lo lleva el puntero, y no las flechas.
func (s *Separador) Arrastrando() bool { return s.arrastrando }

// Cursor es el de llevarlo de un lado a otro.
func (s *Separador) Cursor() desktop.Cursor {
	if s.Tumbado {
		return desktop.VResizeCursor
	}
	return desktop.HResizeCursor
}

// Dragged lo lleva con el puntero.
func (s *Separador) Dragged(e *fyne.DragEvent) {
	s.arrastrando = true
	d := e.Dragged.DX
	if s.Tumbado {
		d = e.Dragged.DY
	}
	s.Poner(s.Donde() + d)
	s.Refresh()
}

// DragEnd lo deja ahí.
func (s *Separador) DragEnd() {
	s.arrastrando = false
	s.soltado()
}

func (s *Separador) soltado() {
	if s.AlSoltar != nil {
		s.AlSoltar()
	}
	s.Refresh()
}

// DoubleTapped lo devuelve a su sitio.
func (s *Separador) DoubleTapped(*fyne.PointEvent) {
	if s.Restablecer != nil {
		s.Restablecer()
	}
	s.Refresh()
}

// TypedKey lo mueve con las flechas; Inicio y Fin, hasta el tope; y Supr, lo del doble clic.
func (s *Separador) TypedKey(e *fyne.KeyEvent) {
	menos, mas := fyne.KeyLeft, fyne.KeyRight
	if s.Tumbado {
		menos, mas = fyne.KeyUp, fyne.KeyDown
	}
	switch e.Name {
	case menos:
		s.Poner(s.Donde() - s.Paso)
	case mas:
		s.Poner(s.Donde() + s.Paso)
	case fyne.KeyHome:
		s.Poner(0)
	case fyne.KeyEnd:
		s.Poner(math.MaxFloat32)
	case fyne.KeyDelete, fyne.KeyBackspace:
		s.DoubleTapped(nil)
		return
	default:
		s.pulsable.TypedKey(e)
		return
	}
	s.soltado()
}

func (s *Separador) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	s.fondo = canvas.NewRectangle(color.Transparent)
	s.linea = canvas.NewRectangle(tema.Color("border", v))
	r := &separadorRenderizador{
		s:     s,
		fondo: s.fondo,
		linea: s.linea,
	}
	r.Refresh()
	return r
}

type separadorRenderizador struct {
	s     *Separador
	fondo *canvas.Rectangle
	linea *canvas.Rectangle
}

func (r *separadorRenderizador) MinSize() fyne.Size {
	if r.s.Tumbado {
		return fyne.NewSize(0, AnchoSeparadorPanel)
	}
	return fyne.NewSize(AnchoSeparadorPanel, 0)
}

func (r *separadorRenderizador) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.linea}
}

func (r *separadorRenderizador) Destroy() {}

// Layout las pone en medio: con el dedo se coge desde más lejos de lo que se ve.
func (r *separadorRenderizador) Layout(t fyne.Size) {
	for o, grueso := range map[*canvas.Rectangle]float32{r.fondo: AnchoSeparadorPanel, r.linea: 1} {
		if r.s.Tumbado {
			o.Move(fyne.NewPos(0, (t.Height-grueso)/2))
			o.Resize(fyne.NewSize(t.Width, grueso))
			continue
		}
		o.Move(fyne.NewPos((t.Width-grueso)/2, 0))
		o.Resize(fyne.NewSize(grueso, t.Height))
	}
}

func (r *separadorRenderizador) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	activo := r.s.Encima() || r.s.Enfocado() || r.s.arrastrando
	if activo {
		r.linea.FillColor = tema.Color("primary", v)
		r.fondo.FillColor = conAlfa(tema.Color("primary", v), 0.15)
	} else {
		r.linea.FillColor = tema.Color("border", v)
		r.fondo.FillColor = color.Transparent
	}
	r.linea.Refresh()
	r.fondo.Refresh()
}

func conAlfa(c color.NRGBA, f float32) color.NRGBA {
	c.A = uint8(float32(c.A) * f)
	return c
}
