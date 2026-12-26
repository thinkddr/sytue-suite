// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// EL MODO CONCENTRACIÓN: solo la nota abierta, o las del cuaderno, sin carril, panel ni barra.
// No se recuerda, y no toca el editor: es el mismo, colgado en otro sitio.

// puedeConcentrarse dice si se ofrece: en un cuaderno abierto que no esté cerrado con clave.
func (p *Pantalla) puedeConcentrarse() bool {
	return p.vista == VistaCuaderno && p.activo.ID != "" && !p.bloqueado && !p.eligiendo()
}

// alternarConcentracion entra o sale. Con una nota abierta, se queda sola.
func (p *Pantalla) alternarConcentracion() {
	if !p.concentrado && !p.puedeConcentrarse() {
		return
	}
	p.concentrado, p.cajon = !p.concentrado, false
	p.notaConcentrada = ""
	if p.concentrado {
		p.notaConcentrada = p.lienzo.Seleccionada
	}
	p.Repintar()
	if p.edicion != nil {
		p.enfocar(p.edicion.editor.Zona())
	}
}

// solaConcentrada es la nota que se ve sola en el modo concentración.
func (p *Pantalla) solaConcentrada() (Nota, bool) {
	if !p.concentrado {
		return Nota{}, false
	}
	if p.activo.Vista == VistaArbol {
		return p.notaAbierta()
	}
	return p.nota(p.notaConcentrada)
}

// salidaConcentracion es la fila de encima, con su botón a la derecha.
func (p *Pantalla) salidaConcentracion() fyne.CanvasObject {
	b := botonDiario(p.tr.T("note.focusExit", nil), ui.TallaSM, false, p.alternarConcentracion)
	b.Icono, b.TamIcono = iconos.Cerrar, GlifoBarra
	return container.New(ui.Margen{Izq: MargenBarra, Der: MargenBarra, Arr: tema.Espacio(2), Abj: tema.Espacio(1)},
		container.New(&filaElastica{hueco: HuecoBarra}, ui.Espaciador(0), b))
}

// armarConcentrado deja el armazón en una columna. La barra del teléfono no se ve, pero sigue
// puesta: es quien atiende el «atrás» del aparato.
func (p *Pantalla) armarConcentrado(a *ui.Armazon) {
	a.Menu, a.Panel, a.DetalleAbierto, a.CajonAbierto = nil, nil, false, false
	b := ui.NuevaBarraMovil()
	b.EnDetalle, b.AlVolver = true, p.alternarConcentracion
	a.BarraMovil = b
}
