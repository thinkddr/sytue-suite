// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// EL CURSOR A LA VISTA. En la web lo hace el navegador: escribir, moverse con las flechas,
// pegar o buscar llevan la página hasta el cursor, y en el teléfono lo dejan por encima del
// teclado. Aquí la nota va en el desplazador de la página (`Pagina`), que no sabe nada de él.
//
// Se sigue al cursor cuando se MUEVE o cambia el texto, no en cada repintado: quien desplaza la
// nota a mano para leer otra parte se queda donde está hasta que vuelve a escribir.

// sitioCursor es de qué dependía el cursor la última vez que se le siguió.
type sitioCursor struct {
	cur     Pos
	cambios int
	teclado float32
	visto   bool
}

func (e *EditorNota) sitioDelCursor() sitioCursor {
	return sitioCursor{cur: e.cur, cambios: e.cambios, teclado: e.tecladoAlto, visto: true}
}

// ponerCursorEn deja el cursor donde se ha pulsado la nota al abrirla —nil, donde estuviera, al
// final—. Abrirla no la desplaza.
func (e *EditorNota) ponerCursorEn(q *Pos) {
	if q != nil {
		e.cur = e.acotar(*q)
		e.ancla = e.cur
	}
	e.seguido = e.sitioDelCursor()
}

// seguirCursor desplaza la página lo justo para que se vea el cursor, con medio renglón de aire.
func (e *EditorNota) seguirCursor() {
	ahora := e.sitioDelCursor()
	if ahora == e.seguido || e.Pagina == nil {
		return
	}
	s, es := e.Pagina().(*container.Scroll)
	if !es || s.Content == nil || s.Size().Height <= 0 {
		return
	}
	drv := fyne.CurrentApp().Driver()
	if drv.CanvasForObject(e.zona) == nil || drv.CanvasForObject(s) == nil {
		return // aún no está colgado: lo seguirá el repintado siguiente
	}
	e.seguido = ahora
	_, arriba, alto := e.zona.cajaCursor()
	y := drv.AbsolutePositionForObject(e.zona).Y + PYZonaEd + arriba
	desde := drv.AbsolutePositionForObject(s).Y
	hasta := e.finVisible(desde + s.Size().Height)
	aire := e.letra.Escalon.Linea / 2
	baja := float32(0)
	switch {
	case y-aire < desde:
		baja = y - aire - desde
	case y+alto+aire > hasta:
		baja = y + alto + aire - hasta
	}
	fondo := max(s.Content.Size().Height-s.Size().Height, 0)
	if off := min(max(s.Offset.Y+baja, 0), fondo); off != s.Offset.Y {
		s.ScrollToOffset(fyne.NewPos(s.Offset.X, off))
		llamar1(s.OnScrolled, s.Offset) // ScrollToOffset no avisa: las tarjetas que entran, a mano
	}
}

// finVisible es hasta qué altura de la ventana se ve la página que acaba en `hasta`: en el
// teléfono, por encima del teclado y de la barra que lleva pegada.
func (e *EditorNota) finVisible(hasta float32) float32 {
	if !ui.EsMovil() {
		return hasta
	}
	drv := fyne.CurrentApp().Driver()
	if e.enTeclado() {
		pc := e.portal.c
		return min(hasta, drv.AbsolutePositionForObject(pc).Y+pc.Size().Height-e.tapadoAbajo())
	}
	if c := drv.CanvasForObject(e.zona); c != nil { // el teclado es de «Buscar en la nota»
		if alto := ui.AltoTeclado(c); alto > 0 {
			return min(hasta, c.Size().Height-alto)
		}
	}
	return hasta
}
