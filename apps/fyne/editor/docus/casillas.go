// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

// Las listas de casillas del folio (`canvas/casillas.ts`): el botón, el clic en la casilla y
// Ctrl+Alt+Intro. Las pinta [pintarCasilla].

// listaDeCasillas es la orden `listCheck`: de casillas a párrafos; de viñetas a casillas, la
// lista entera, y lo demás se hace lista de casillas.
func (f *Folio) listaDeCasillas(a, b punto) {
	quitar := false
	if f.deTexto(a.b) {
		c, ok := f.bloques[a.b].Editar().ClaseDeLista()
		quitar = ok && c == rico.Casillas
	}
	if !quitar {
		f.listas(a, b, func(e *rico.Edicion) (rico.Lugar, bool) { return e.HacerLista(rico.Casillas) })
		return
	}
	primero := true
	f.listas(a, b, func(e *rico.Edicion) (rico.Lugar, bool) {
		if primero { // lo que se queda en la lista sigue de viñetas
			primero = false
			e.HacerLista(rico.Vinetas)
		}
		return e.AlternarLista(false)
	})
}

// puedeMarcar dice si las casillas responden: editando y sin control de cambios.
func (f *Folio) puedeMarcar() bool { return f.editable() && !f.rastreando() && f.caja == nil }

// marcarCasillas es Ctrl+Alt+Intro: marca las que toca la selección, o las desmarca si todas
// estaban hechas. Dice si había alguna.
func (f *Folio) marcarCasillas(mod fyne.KeyModifier) bool {
	if mod != fyne.KeyModifierAlt|fyne.KeyModifierShortcutDefault && mod != fyne.KeyModifierAlt|fyne.KeyModifierControl || !f.puedeMarcar() {
		return false
	}
	a, b := f.orden()
	var tocadas []rico.Lugar
	hechas := true
	for _, l := range f.lugaresSeleccion(a, b) {
		if es, hecha := l.Casilla(); es {
			tocadas, hechas = append(tocadas, l), hechas && hecha
		}
	}
	if len(tocadas) == 0 {
		return false
	}
	f.fijarCasillas(tocadas, !hechas)
	return true
}

func (f *Folio) fijarCasillas(ls []rico.Lugar, hecha bool) {
	f.antesDeCambiar(false)
	for _, l := range ls {
		l.MarcarCasilla(hecha)
	}
	f.bloques = f.doc.Bloques()
	f.reestructurado()
}

// casillaEn es el bloque cuya casilla está bajo pos, o -1. Cuenta el margen entero de su primera
// línea, que ahí no hay otra cosa y la casilla es pequeña para un dedo.
func (f *Folio) casillaEn(pos fyne.Position) int {
	z := f.escala()
	ox, oy := f.pag.origen()
	x, y := (pos.X-ox)/z, (pos.Y-oy)/z
	for i, c := range f.cajas {
		if !rico.EsMarcaDeCasilla(c.b.Marca) || len(c.lineas) == 0 {
			continue
		}
		arriba, der := c.y+c.arribaTexto, c.izqCaja()
		if x >= der-1.75*c.marcaEstilo.Tamano && x < der && y >= arriba && y < arriba+c.lineas[0].alto {
			return i
		}
	}
	return -1
}

// pulsarCasilla la marca o la desmarca si el clic cae en ella; el cursor no se mueve.
func (f *Folio) pulsarCasilla(pos fyne.Position) bool {
	i := -1
	if f.puedeMarcar() {
		i = f.casillaEn(pos)
	}
	if i < 0 {
		return false
	}
	l := f.bloques[i].Lugar
	_, hecha := l.Casilla()
	f.fijarCasillas([]rico.Lugar{l}, !hecha)
	return true
}
