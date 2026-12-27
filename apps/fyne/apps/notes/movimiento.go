// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
)

// MOVERSE CON MODIFICADOR por el cuerpo de una nota: por palabras, a los extremos del renglón o
// del texto, y borrar palabras. En la web lo hace el `contenteditable` con las teclas de cada
// sistema; aquí el driver entrega esas combinaciones como atajos, no como teclas. Con Mayús, las
// de mover seleccionan.

type movimiento uint8

const (
	sinMovimiento movimiento = iota
	porPalabra
	alExtremoDelRenglon
	alExtremoDelTexto
	borrarPalabra
	borrarRenglon
)

type combinacion struct {
	k fyne.KeyName
	m fyne.KeyModifier
}

// Las de Linux y Windows, y las del Mac. Con Mayús son las mismas.
var (
	movimientosPC = map[combinacion]movimiento{
		{fyne.KeyLeft, fyne.KeyModifierControl}:      porPalabra,
		{fyne.KeyRight, fyne.KeyModifierControl}:     porPalabra,
		{fyne.KeyHome, fyne.KeyModifierControl}:      alExtremoDelTexto,
		{fyne.KeyEnd, fyne.KeyModifierControl}:       alExtremoDelTexto,
		{fyne.KeyBackspace, fyne.KeyModifierControl}: borrarPalabra,
		{fyne.KeyDelete, fyne.KeyModifierControl}:    borrarPalabra,
	}
	movimientosMac = map[combinacion]movimiento{
		{fyne.KeyLeft, fyne.KeyModifierAlt}:        porPalabra,
		{fyne.KeyRight, fyne.KeyModifierAlt}:       porPalabra,
		{fyne.KeyLeft, fyne.KeyModifierSuper}:      alExtremoDelRenglon,
		{fyne.KeyRight, fyne.KeyModifierSuper}:     alExtremoDelRenglon,
		{fyne.KeyUp, fyne.KeyModifierSuper}:        alExtremoDelTexto,
		{fyne.KeyDown, fyne.KeyModifierSuper}:      alExtremoDelTexto,
		{fyne.KeyBackspace, fyne.KeyModifierAlt}:   borrarPalabra,
		{fyne.KeyDelete, fyne.KeyModifierAlt}:      borrarPalabra,
		{fyne.KeyBackspace, fyne.KeyModifierSuper}: borrarRenglon,
	}
)

// movimientoDe traduce una combinación a lo que hace en ese sistema, y si es hacia delante.
func movimientoDe(goos string, k fyne.KeyName, m fyne.KeyModifier) (mov movimiento, adelante bool) {
	de := movimientosPC
	if goos == "darwin" {
		de = movimientosMac
	}
	return de[combinacion{k, m &^ fyne.KeyModifierShift}],
		k == fyne.KeyRight || k == fyne.KeyDown || k == fyne.KeyEnd || k == fyne.KeyDelete
}

// moverConModificador atiende esas combinaciones. Dice si era una.
func (e *EditorNota) moverConModificador(x *desktop.CustomShortcut) bool {
	mov, adelante := movimientoDe(runtime.GOOS, x.KeyName, x.Modifier)
	if mov == sinMovimiento || len(e.doc.Bloques) == 0 {
		return mov != sinMovimiento
	}
	antes := e.shift
	e.shift = x.Modifier&fyne.KeyModifierShift != 0
	defer func() { e.shift = antes }()
	switch mov {
	case porPalabra:
		if p := e.otraPalabra(adelante, runtime.GOOS); p != e.cur {
			e.moverA(p)
		} else {
			e.moverHorizontal(adelante) // al extremo del bloque: al de al lado
		}
	case alExtremoDelRenglon:
		e.moverExtremo(adelante)
	case alExtremoDelTexto:
		p := e.acotar(Pos{})
		if adelante {
			p = e.fin()
		}
		e.moverA(p)
	case borrarPalabra:
		e.borrarHasta(e.otraPalabra(adelante, runtime.GOOS), x.KeyName)
	case borrarRenglon:
		e.borrarHasta(e.extremo(false), x.KeyName)
	default:
	}
	return true
}

// borrarHasta borra del cursor a `p`. Con algo seleccionado, o sin nada que borrar en el
// bloque, hace lo que la tecla sola.
func (e *EditorNota) borrarHasta(p Pos, k fyne.KeyName) {
	if e.haySeleccion() || p == e.cur {
		e.tecla(k)
		return
	}
	a, b := ordenar(p, e.cur)
	e.hacer(func() {
		e.cur = e.doc.Borrar(a, b)
		e.ancla = e.cur
	})
}

// otraPalabra es el extremo de la palabra siguiente o el principio de la anterior, sin salir
// del bloque. En Windows, hacia delante, es el principio de la siguiente.
func (e *EditorNota) otraPalabra(adelante bool, goos string) Pos {
	bl := e.bloqueActual()
	r, desde := []rune(bl.Texto()), inicioEditable(bl)
	o := min(max(e.cur.O, desde), len(r))
	paso, tope, mira := -1, desde, -1 // la letra de detrás del cursor
	if adelante {
		paso, tope, mira = 1, len(r), 0
	}
	blancos := func() {
		for o != tope && claseEn(r, o+mira, desde) == deBlanco {
			o += paso
		}
	}
	palabra := func() {
		if o == tope {
			return
		}
		c, primera := claseEn(r, o+mira, desde), r[o+mira]
		o += paso
		for primera != Objeto && primera != '\n' && o != tope &&
			claseEn(r, o+mira, desde) == c && r[o+mira] != Objeto && r[o+mira] != '\n' {
			o += paso
		}
	}
	if adelante && goos == "windows" {
		palabra()
		blancos()
	} else {
		blancos()
		palabra()
	}
	return Pos{e.cur.B, o}
}

// moverPagina es RePág y AvPág: lo que se ve de una vez, menos un renglón.
func (e *EditorNota) moverPagina(abajo bool) {
	m := e.zona.maquetado()
	i := e.lineaDe(m, e.cur)
	if i < 0 {
		return
	}
	l := m.Lineas[i]
	if !e.hayX {
		e.xDeseada, e.hayX = l.XDe(e.cur.O), true
	}
	x := e.xDeseada
	alto := e.altoPagina() - l.Alto
	if !abajo {
		alto = -alto
	}
	if p, ok := m.posEn(x, l.Y+l.Alto/2+alto); ok {
		e.moverA(e.acotar(p))
	}
	e.xDeseada, e.hayX = x, true
}

// altoPagina es lo que se ve del cuerpo de una vez: la página que lo desplaza o, donde no se
// sabe, media ventana.
func (e *EditorNota) altoPagina() float32 {
	if e.Pagina != nil {
		if s, ok := e.Pagina().(*container.Scroll); ok && s.Size().Height > 0 {
			return s.Size().Height
		}
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(e.zona); c != nil {
		return c.Size().Height / 2
	}
	return 0
}
