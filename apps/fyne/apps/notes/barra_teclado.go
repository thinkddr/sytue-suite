// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// LA BARRA PEGADA AL TECLADO DEL TELÉFONO. Escribiendo en el teléfono, la barra de
// formato se va de encima de la nota (donde queda fuera de la vista en cuanto se baja un
// poco) y se pone justo encima del teclado en pantalla, como la de Confluence o la de
// Notas: lo que se usa mientras se escribe, donde está el pulgar. Se va con el teclado o
// con el foco, y vuelve arriba. Las barras de tabla y de código siguen encima del cuerpo:
// son del bloque, no de la escritura.
//
// El alto del teclado lo dice el sistema (`ui.AltoTeclado`); se mira cada décima de
// segundo mientras el cuerpo tiene el foco, que es lo que tarda en salir y en cambiar de
// alto (la fila de sugerencias, otro idioma). La barra va en el portal de la pantalla
// (flotante.go), encima de todo, a lo ancho.

// intervaloTeclado es cada cuánto se mira el teclado mientras se escribe.
const intervaloTeclado = 100 * time.Millisecond

// enTeclado dice si la barra de formato va pegada al teclado: en el teléfono, con el
// cuerpo enfocado (o durante el instante entre tapDownAt y tapUp sobre la propia barra),
// el teclado fuera y un portal donde ponerla.
func (e *EditorNota) enTeclado() bool {
	return e.tecladoAlto > 0 && (e.zona.enfocado || e.zona.esperandoSalida) && e.portal != nil && ui.EsMovil()
}

// vigilarTeclado empieza a mirar el teclado (al enfocar el cuerpo en el teléfono).
func (z *zonaEdicion) vigilarTeclado() {
	if !ui.EsMovil() || z.e.portal == nil || z.pararTeclado != nil {
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(z)
	if c == nil {
		return
	}
	parar := make(chan struct{})
	z.pararTeclado = parar
	medir := ui.AltoTeclado // se lee aquí, en el hilo de la interfaz
	go func() {
		reloj := time.NewTicker(intervaloTeclado)
		defer reloj.Stop()
		ultimo := float32(-1)
		for {
			select {
			case <-parar:
				return
			case <-reloj.C:
			}
			alto := medir(c)
			if alto == ultimo {
				continue // sin cambios no se despierta al hilo de la interfaz, diez veces por segundo
			}
			ultimo = alto
			fyne.Do(func() {
				if z.pararTeclado == parar { // si no, ha llegado tarde: ya no se escribe
					z.e.ponerTeclado(alto)
				}
			})
		}
	}()
}

// dejarTeclado deja de mirarlo (al perder el foco) y devuelve la barra arriba.
func (z *zonaEdicion) dejarTeclado() {
	if z.pararTeclado != nil {
		close(z.pararTeclado)
		z.pararTeclado = nil
	}
	z.e.ponerTeclado(0)
}

// ponerTeclado apunta el alto del teclado y, si ha cambiado, recoloca la barra.
func (e *EditorNota) ponerTeclado(alto float32) {
	if e.tecladoAlto == alto {
		return
	}
	e.tecladoAlto = alto
	e.Refresh()
	llamar0(e.AlCrecer)
	if alto > 0 {
		e.seguirCursor() // que no se quede debajo del teclado
	}
}

// tapaTeclado es lo que el teclado pisa del portal: su alto menos lo que queda de
// pantalla por debajo del portal (en iOS la zona de la app ya acaba en el teclado, y
// entonces no pisa nada). `ok` es falso si el editor aún no está en una ventana.
func (e *EditorNota) tapaTeclado() (tapa float32, ok bool) {
	c := fyne.CurrentApp().Driver().CanvasForObject(e)
	if c == nil {
		return 0, false
	}
	pc := e.portal.c
	abs := fyne.CurrentApp().Driver().AbsolutePositionForObject(pc)
	debajo := max(c.Size().Height-abs.Y-pc.Size().Height, 0)
	return max(e.tecladoAlto-debajo, 0), true
}

// colocarEnTeclado pone la barra de formato encima del teclado, a lo ancho del portal.
func (e *EditorNota) colocarEnTeclado() {
	tapa, ok := e.tapaTeclado()
	if !ok {
		return
	}
	pc := e.portal.c
	ancho := pc.Size().Width
	h := altoDe(e.barra, ancho)
	e.barra.Move(fyne.NewPos(0, max(pc.Size().Height-tapa-h, 0)))
	e.barra.Resize(fyne.NewSize(ancho, h))
}

// tapadoAbajo es lo que tapan por abajo la barra pegada al teclado y el teclado mientras
// se escribe en el teléfono, y cero si no. El editor lo deja libre al final, debajo del
// pie: si no, el pie con las cuentas se pintaba debajo de la barra, justo donde cae, y lo
// último de una nota larga no se podía subir por encima de ella.
func (e *EditorNota) tapadoAbajo() float32 {
	if !e.enTeclado() {
		return 0
	}
	tapa, ok := e.tapaTeclado()
	if !ok {
		return 0
	}
	return tapa + altoDe(e.barra, e.portal.c.Size().Width)
}
