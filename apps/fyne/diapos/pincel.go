// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import "git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"

// # Copiar formato entre objetos
//
// Es `alternarPincel` y `pintarFormato` de SlidesCanvas.tsx: con un objeto elegido, el botón
// se lleva su aspecto —y el estilo del texto, si lo tiene— y queda armado; el siguiente
// objeto que se elija lo recibe y se desarma. Esc lo suelta. Escribiendo dentro de una caja,
// la brocha es la de Docus (`docus/brocha.go`), que pinta lo que se seleccione.

// pincel es el formato copiado y de qué caja salió.
type pincel struct {
	de    Caja
	texto *rico.EstiloTexto
}

// alternarPincel es el botón. Armado, lo pinta en lo elegido si es otro objeto —el camino del
// teclado— o lo suelta.
func (e *Editor) alternarPincel() {
	if e.ctx.SoloLectura {
		return
	}
	if e.pincel != nil {
		if e.sel == "" || !e.pintarFormato(e.sel) {
			e.soltarPincel()
		}
		return
	}
	p := e.Primaria()
	if p == nil {
		return
	}
	n := &pincel{de: *p}
	if est, ok := rico.EstiloDelTexto(p.HTML); ok {
		n.texto = &est
	}
	e.pincel = n
	e.refrescarCinta()
}

// soltarPincel lo desarma sin pintar nada. Dice si estaba armado.
func (e *Editor) soltarPincel() bool {
	if e.pincel == nil {
		return false
	}
	e.pincel = nil
	e.refrescarCinta()
	return true
}

// pintarFormato pone el formato copiado en la caja `id` y suelta el pincel; false si no hay
// nada que pintar o es la caja de la que salió.
func (e *Editor) pintarFormato(id string) bool {
	p := e.pincel
	c := e.m.caja(e.objetivo(), id)
	if p == nil || p.de.ID == id || c == nil {
		return false
	}
	e.pincel = nil
	e.cambiar(func() {
		*c = ponerAspecto(*c, p.de)
		if p.texto != nil && c.HTML != "" {
			c.HTML, _ = rico.ConEstiloDelTexto(c.HTML, *p.texto)
		}
	}, true)
	return true
}
