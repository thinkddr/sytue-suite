// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Sugerencias es lo que se ofrece bajo un campo mientras se escribe en él (el `<datalist>` de la
// web), con la lista de un [Selector]. Vale su valor cero, y basta una por ventana.
//
// Va en una capa, como aquella, y el teclado es de la capa de arriba. Así que lo recibe ella, se
// queda con lo que mueve la lista y le pasa al campo lo demás: él no se entera de que lo ha soltado.
type Sugerencias struct {
	widget.BaseWidget
	// Titulo encabeza la lista cuando no se ve de dónde sale («Búsquedas recientes»); no se
	// señala ni se pulsa. Accion es una última fila que no se escribe en el campo: se hace
	// (AlAccion). Vacíos, no van.
	Titulo, Accion string
	AlAccion       func()

	// campo es en el que se escribe, y foco, lo suyo que tenía el teclado al abrir la lista: él o su
	// editor.
	campo  *Entrada
	foco   fyne.Focusable
	lienzo fyne.Canvas

	lista *Selector
	panel *panelLista
	capa  *capa // nil con la lista cerrada
	// eligiendo: lo que cambia en el campo lo pone la lista, y no se vuelve a ofrecer nada.
	eligiendo bool
}

var (
	_ fyne.Focusable      = (*Sugerencias)(nil)
	_ fyne.Tabbable       = (*Sugerencias)(nil)
	_ fyne.Shortcutable   = (*Sugerencias)(nil)
	_ fyne.Accessible     = (*Sugerencias)(nil)
	_ desktop.Keyable     = (*Sugerencias)(nil)
	_ mobile.Keyboardable = (*Sugerencias)(nil)
)

// ninguna es que no se ha señalado ninguna.
const ninguna = -1

// Poner enseña esas bajo el campo de la ventana en el que se escribe; sin ninguna, quita la lista.
func (s *Sugerencias) Poner(c fyne.Canvas, opciones []string) {
	if c == nil || s.eligiendo {
		return
	}
	campo := CampoDe(c.Focused())
	if campo == nil || len(opciones) == 0 {
		s.Cerrar()
		return
	}
	s.campo = campo
	filas := slices.Clone(opciones)
	if s.Titulo != "" {
		filas = slices.Insert(filas, 0, s.Titulo)
	}
	if s.Accion != "" {
		filas = append(filas, s.Accion)
	}
	s.lista = NuevoSelector(filas, nil)
	s.lista.titulada, s.lista.conAccion = s.Titulo != "", s.Accion != ""
	s.lista.Ancla, s.lista.Elegida, s.lista.alTocar = campo, ninguna, s.elegir
	s.lista.Ancho = s.lista.masLarga(tema.TextoBase) + 2*(margenXOpcion+tema.Borde+tema.Espacio(1))
	s.panel = s.lista.lista()
	if s.Abiertas() {
		s.capa.Refresh()
		return
	}
	s.lienzo = c
	s.capa = nuevaCapa(nuevoVeloCruzado(s.Cerrar), s, s.colocar)
	s.capa.sombra, s.capa.alDescartar = NuevaSombra(tema.SombraMD, tema.RadioLG), s.Cerrar
	s.foco = mostrar(c, s.capa)
	enfocar(c, s)
}

// Abiertas dice si la lista está a la vista. Se va también con la capa de debajo, si se quita.
func (s *Sugerencias) Abiertas() bool {
	return s.capa != nil && slices.Contains(s.lienzo.Overlays().List(), fyne.CanvasObject(s.capa))
}

// Cerrar quita la lista; se sigue escribiendo en el campo.
func (s *Sugerencias) Cerrar() {
	if s.capa == nil {
		return
	}
	cp := s.capa
	s.capa = nil
	s.lienzo.Overlays().Remove(cp) // y el foco vuelve a ser el de debajo, que no lo ha perdido
	trasQuitarla(s.lienzo)
}

func (s *Sugerencias) elegir(i int) {
	s.Cerrar()
	if s.lista.apagada(i) {
		if i > 0 && s.AlAccion != nil {
			s.AlAccion()
		}
		return
	}
	s.eligiendo = true
	s.campo.PonerTextoAlFinal(s.lista.Opciones[i])
	s.eligiendo = false
}

// colocar la pone bajo el campo, o encima si ahí hay más sitio, sin que la tape el teclado del
// teléfono.
func (s *Sugerencias) colocar(ventana fyne.Size) (fyne.Position, fyne.Size) {
	// En el driver móvil la posición ya es relativa al área interactiva.
	campo := fyne.CurrentApp().Driver().AbsolutePositionForObject(s.campo)
	ventana.Height -= tapadoEnCapa(s.lienzo)
	tam := s.MinSize()
	tam.Width = min(tam.Width, max(ventana.Width-2*MargenVentana, 0))
	pos, tope := encajarMenu(campo, s.campo.Size(), tam, ventana, true, false, tema.Espacio(1))
	return pos, fyne.NewSize(tam.Width, min(tam.Height, tope))
}

// TypedKey: las flechas señalan, Intro y Tab ponen la señalada, Escape cierra y lo demás es del
// campo.
func (s *Sugerencias) TypedKey(k *fyne.KeyEvent) {
	senalada, fijas := s.lista.Elegida, 0
	if s.lista.titulada {
		fijas = 1
	}
	switch {
	case k.Name == fyne.KeyDown:
		s.senalar(fijas + MoverActiva(max(senalada-fijas, ninguna), len(s.lista.Opciones)-fijas, k.Name))
	case k.Name == fyne.KeyUp:
		s.senalar(fijas + MoverActiva(max(senalada-fijas, 0), len(s.lista.Opciones)-fijas, k.Name))
	case EsCierre(k):
		s.Cerrar()
	case k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter && k.Name != fyne.KeyTab:
		s.foco.TypedKey(k)
	case senalada != ninguna:
		s.elegir(senalada)
		s.pasarCon(k)
	default:
		s.Cerrar()
		if !s.pasarCon(k) {
			s.foco.TypedKey(k)
		}
	}
}

// pasarCon pasa al campo de al lado con el tabulador, que se lo queda la lista.
func (s *Sugerencias) pasarCon(k *fyne.KeyEvent) bool {
	switch {
	case k.Name != fyne.KeyTab:
		return false
	case conMayusculas():
		s.lienzo.FocusPrevious()
	default:
		s.lienzo.FocusNext()
	}
	return true
}

func (s *Sugerencias) senalar(i int) {
	s.lista.Elegida = i
	s.panel.revelar(i)
	s.panel.Refresh()
}

// TypedRune sigue escribiendo en el campo.
func (s *Sugerencias) TypedRune(r rune) { s.foco.TypedRune(r) }

// TypedShortcut es del campo; con los que son de la ventana la lista estorba.
func (s *Sugerencias) TypedShortcut(a fyne.Shortcut) {
	if subeAlLienzo(a) {
		s.Cerrar()
	}
	if f, ok := s.foco.(fyne.Shortcutable); ok {
		f.TypedShortcut(a)
	}
}

// KeyDown y KeyUp son del campo: con Mayúsculas se selecciona.
func (s *Sugerencias) KeyDown(k *fyne.KeyEvent) {
	if f, ok := s.foco.(desktop.Keyable); ok {
		f.KeyDown(k)
	}
}

// KeyUp: ver KeyDown.
func (s *Sugerencias) KeyUp(k *fyne.KeyEvent) {
	if f, ok := s.foco.(desktop.Keyable); ok {
		f.KeyUp(k)
	}
}

func (s *Sugerencias) campoPropio() *Entrada { return s.campo }

// AcceptsTab: el tabulador pone la señalada antes de pasar al campo siguiente.
func (s *Sugerencias) AcceptsTab() bool { return true }

// Keyboard hace que en el teléfono siga el teclado en pantalla.
func (s *Sugerencias) Keyboard() mobile.KeyboardType { return s.campo.editor.Keyboard() }

// FocusGained y FocusLost no dicen nada: quien entra y sale es el campo.
func (s *Sugerencias) FocusGained() {}

// FocusLost: ver FocusGained.
func (s *Sugerencias) FocusLost() {}

// AccessibilityLabel es la señalada o, sin ninguna, el nombre del campo.
func (s *Sugerencias) AccessibilityLabel() string {
	if v := s.lista.Valor(); v != "" {
		return v
	}
	if s.Titulo != "" {
		return s.campo.AccessibilityLabel() + ", " + s.Titulo
	}
	return s.campo.AccessibilityLabel()
}

// AccessibilityRole es el del campo.
func (s *Sugerencias) AccessibilityRole() fyne.AccessibleRole { return s.campo.AccessibilityRole() }

// MinSize es el de la lista.
func (s *Sugerencias) MinSize() fyne.Size {
	s.ExtendBaseWidget(s)
	return s.panel.MinSize()
}

// CreateRenderer enseña la lista.
func (s *Sugerencias) CreateRenderer() fyne.WidgetRenderer { return &sugerenciasRenderer{s} }

type sugerenciasRenderer struct{ s *Sugerencias }

func (r *sugerenciasRenderer) MinSize() fyne.Size           { return r.s.MinSize() }
func (r *sugerenciasRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.s.panel} }
func (r *sugerenciasRenderer) Destroy()                     {}
func (r *sugerenciasRenderer) Layout(t fyne.Size)           { r.s.panel.Resize(t) }
func (r *sugerenciasRenderer) Refresh()                     { r.Layout(r.s.Size()) }
