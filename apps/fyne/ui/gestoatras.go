// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"slices"
	"sync"
	"weak"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/mobile"
)

// # Volver con el dedo
//
// En el teléfono, arrastrar desde el borde izquierdo hacia la derecha PULSA el botón
// «atrás» que haya en pantalla. No hay otra definición de «volver»: sin botón a la vista,
// el borde sigue abriendo el menú.

// botonAtras es un botón que vuelve a la pantalla anterior.
type botonAtras interface {
	fyne.CanvasObject
	fyne.Tappable
}

// botonesAtras son los marcados con EsAtras, del más antiguo al más nuevo. Con punteros
// débiles: las pantallas se rehacen y nadie avisa de que su botón ya no está.
var botonesAtras struct {
	sync.Mutex
	lista []func() botonAtras
}

// EsAtras marca el botón VISIBLE que vuelve a la pantalla anterior, para que el gesto del
// borde haga lo mismo. Lo devuelve. No es para el «Atrás» de los pasos de un asistente.
func EsAtras[T any, P interface {
	*T
	botonAtras
}](boton P) P {
	w := weak.Make((*T)(boton))
	botonesAtras.Lock()
	defer botonesAtras.Unlock()
	botonesAtras.lista = append(slices.DeleteFunc(botonesAtras.lista, func(f func() botonAtras) bool { return f() == nil }),
		func() botonAtras {
			if b := w.Value(); b != nil {
				return P(b)
			}
			return nil
		})
	return boton
}

// vuelta es el botón que pulsaría el gesto.
type vuelta struct {
	boton fyne.CanvasObject
	// vigente dice si sigue en pantalla y se puede pulsar.
	vigente func() bool
	ir      func()
}

// atrasVisible es la vuelta de lo que se ve en el lienzo, o nil. Manda el último en
// crearse: con dos a la vista, el de más adentro.
func atrasVisible(c fyne.Canvas) *vuelta {
	if c == nil || c.Content() == nil || cajonDe(c) != nil { // con el menú abierto queda detrás
		return nil
	}
	botonesAtras.Lock()
	lista := slices.Clone(botonesAtras.lista)
	botonesAtras.Unlock()
	for _, f := range slices.Backward(lista) {
		b := f()
		if b == nil {
			continue
		}
		vigente := func() bool { return enElArbol(b, c) && sePuedePulsar(b) }
		if vigente() {
			return &vuelta{boton: b, vigente: vigente, ir: func() { b.Tapped(&fyne.PointEvent{}) }}
		}
	}
	a := armazonEn(c.Content())
	if a == nil || !a.atrasALaVista() {
		return nil
	}
	return &vuelta{boton: a.barraMovil(), vigente: a.atrasALaVista, ir: func() { a.volverAlPanel() }}
}

func sePuedePulsar(o fyne.CanvasObject) bool {
	p, es := o.(interface{ pulsacionDisponible() bool })
	return !es || p.pulsacionDisponible()
}

// enElArbol dice si `o` está puesto en `c` con todo lo que lo contiene visible, aunque el
// desplazamiento lo haya sacado de la ventana. El driver devuelve el origen cuando no lo
// encuentra, y ahí no hay botones: es la barra de estado.
func enElArbol(o fyne.CanvasObject, c fyne.Canvas) bool {
	if !o.Visible() || lienzoDe(o) != c {
		return false
	}
	margen, _ := c.InteractiveArea()
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o).Add(margen) != fyne.Position{}
}

// atrasALaVista dice si la barra móvil enseña «volver a la lista».
func (a *Armazon) atrasALaVista() bool {
	b, es := a.barraMovil().(*BarraMovil)
	return es && b.Visible() && b.EnDetalle && !b.listaVisible && b.AlVolver != nil && a.Size().Width < Estrecho
}

// ZonaSinAtras la implementa lo que se arrastra de lado con un sentido propio (un
// deslizador, un lienzo en el que se dibuja): mientras devuelva true, un arrastre que
// empieza encima es suyo aunque salga del borde.
type ZonaSinAtras interface{ SinAtras() bool }

func quiereElBorde(o fyne.CanvasObject) bool {
	z, es := o.(ZonaSinAtras)
	return es && z.SinAtras()
}

// buscarAtras apunta la vuelta si el dedo se apoya en el borde izquierdo.
func (g *gestosMoviles) buscarAtras(e mobile.FilterEvent, left float32) {
	if e.Position.X < left || e.Position.X > left+bordeMenuMovil || slices.ContainsFunc(e.Path, quiereElBorde) {
		return
	}
	g.atras = atrasVisible(g.canvas)
}

// soltarAtras pulsa el botón si el dedo ha llegado lo bastante lejos.
func (g *gestosMoviles) soltarAtras(a *vuelta, dx, x, y float32) {
	if a == nil || dx < abrirMenuMovil || x < dominioGesto*y || !a.vigente() {
		return
	}
	// Como al pulsarlo: perder el foco confirma el campo antes de cambiar de pantalla.
	g.canvas.Unfocus()
	a.ir()
}

// VolverDePrueba pasa por el filtro de toques del teléfono un dedo que se apoya en el borde
// izquierdo, a la altura `y`, y corre hacia la derecha. Dice si el gesto ha vuelto. Solo
// pruebas, para los guardianes de OTROS paquetes, como TirarDePrueba.
func VolverDePrueba(c fyne.Canvas, y float32) bool {
	g := &gestosMoviles{canvas: c}
	x := bordeIzquierdoLienzo(c) + bordeMenuMovil/2
	ev := func(f mobile.FilterPhase, dx float32) mobile.FilterEvent {
		return mobile.FilterEvent{Phase: f, ID: 1, Position: fyne.NewPos(x+dx, y)}
	}
	if g.filtrar(ev(mobile.FilterBegin, 0)) != mobile.FilterDefer {
		return false
	}
	g.filtrar(ev(mobile.FilterMove, abrirMenuMovil))
	vuelve := g.clase == gestoAtras
	g.filtrar(ev(mobile.FilterEnd, abrirMenuMovil+1))
	return vuelve
}
