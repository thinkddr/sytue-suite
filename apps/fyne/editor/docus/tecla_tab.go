// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

// atiendeTab dice si Tab es del folio y no del recorrido del foco. Tras Escape vuelve a ser del foco: sin
// esa salida, quien va con el teclado se quedaría encerrado en el texto.
func (f *Folio) atiendeTab() bool {
	return f.editable() && f.caja == nil && !f.suelta && f.deTexto(f.cur.b)
}

// teclaTab es Tab —y Mayús+Tab, con atras— como en Word: en una tabla va de celda en celda; en una lista
// cambia de nivel, y en un párrafo pone un tabulador. Gemela de `canvas/teclaTab.ts`, con los vectores de
// `docus-tabulador.json`.
func (f *Folio) teclaTab(atras bool) {
	if f.enRegion() {
		return // el encabezado y el pie son una línea sin tabuladores
	}
	a, b := f.orden()
	bl := f.bloques[a.b]
	switch {
	case bl.Celda != nil:
		f.otraCelda(bl.Celda, a.b, atras)
	case atras || a.b != b.b || a.p == 0 && bl.EnLista():
		f.sangrar(a, b, !atras)
	default:
		f.ponerTabulador()
	}
}

// otraCelda elige la celda siguiente, o la anterior. Detrás de la última nace otra fila.
func (f *Folio) otraCelda(c *rico.Celda, i int, atras bool) {
	d := 1
	if atras {
		d = -1
	}
	enTabla := func(i int) bool {
		return i >= 0 && i < len(f.bloques) && f.bloques[i].Celda != nil && f.bloques[i].Celda.Tabla == c.Tabla
	}
	for enTabla(i) && f.bloques[i].Celda == c {
		i += d
	}
	if !enTabla(i) {
		if atras {
			return
		}
		f.antesDeCambiar(false)
		if l, ok := f.doc.Tabla(c, rico.FilaDebajo); ok {
			f.irA(l, 0)
		}
		f.reestructurado()
		return
	}
	destino, otro := f.bloques[i].Celda, i
	for enTabla(otro+d) && f.bloques[otro+d].Celda == destino {
		otro += d
	}
	f.mover(punto{min(i, otro), 0}, false)
	f.mover(punto{max(i, otro), f.largo(max(i, otro))}, true)
}

// ponerTabulador escribe uno. El párrafo pasa a conservar los blancos, que si no se vería un espacio; sus
// paradas, las que ya tenga el documento: en Word son del documento entero.
func (f *Folio) ponerTabulador() {
	f.antesDeCambiar(false)
	f.borrarSeleccion()
	e := f.edicion(f.cur.b)
	if e.Bloque() == "" { // una línea suelta no tiene dónde decirlo
		e.CambiarTipo("p")
	}
	f.meter("\t")
	if !e.ConservaBlancos() {
		parada := pxTexto(pasoTabulador)
		for _, b := range f.bloques {
			if b.Base.Tabulador > 0 {
				parada = pxTexto(b.Base.Tabulador)
				break
			}
		}
		e.PonerBloque("white-space", "pre-wrap")
		e.PonerBloque("tab-size", parada)
	}
	f.reestructurado()
}

// pasoTabulador es media pulgada, el de las tablas que pasan a texto.
const pasoTabulador float32 = 48
