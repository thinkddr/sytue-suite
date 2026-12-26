// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// EnCaja es el `fyne.Layout` de una caja con algo dentro —el `rounded-* border p-*` de la
// web—: la Caja a todo el tamaño del contenedor y el ÚLTIMO objeto encima, con el Margen
// por cada lado. Detrás de la caja puede ir su Sombra.
//
// La caja se coloca con Redimensionar y no objeto a objeto: son dos rectángulos (o el
// filete y el relleno, con ConTrazo) y el de dentro va un borde más adentro. Puestos los
// dos a tamaño completo, el relleno tapaba el borde entero: la caja del error de carga de
// «Compartir» salió así sin filete. Estaba escrito una vez por app, con márgenes que
// se iban separando: `margen` en compartir, `cajaConMargen` en Drive, `enRecuadro` en
// Bases, `enCaja` en Notes, Contacts, Mail, Rooms y el ERP, `conSombra`, `soloCaja` y
// `cajaConTexto` en el ERP, `conCaja` en el editor y en CertiPDF, `conCajaArriba` y la
// pila de los recordatorios del cajón (que tapaba el borde) en Calendar, `recuadroFino`
// y `recuadroLayout` en Cast, `recuadroLayout` en Photos y Calcus, `cajaCon` y
// `cajaLayout` en Calcus y `TarjetaComentario` en el editor.
//
// El Margen se cuenta desde el CANTO de la caja: con `border`, el `p-*` de la web empieza
// dentro del borde, así que `border p-3` es un margen de tema.Borde + 12 por lado.
//
// Sin nada dentro —solo la caja, o la caja y su sombra— el mínimo es el margen.
type EnCaja struct {
	Caja *Caja
	// Fondo es lo que va detrás cuando no es una Caja —una Tarjeta entera, con su sombra—:
	// se estira a todo el tamaño. Con Caja no se usa.
	Fondo  fyne.CanvasObject
	Margen Margen
	// Sombra, si la lleva, es el primer objeto del contenedor y se coloca con la caja,
	// con las capas de la variante V.
	Sombra *Sombra
	V      tema.Variante
}

var _ fyne.Layout = (*EnCaja)(nil)

// DentroDeCaja monta la caja y, encima, `dentro` con ese margen. `dentro` puede ser nil:
// entonces es la caja sola, a todo el tamaño que le den.
func DentroDeCaja(c *Caja, m Margen, dentro fyne.CanvasObject) *fyne.Container {
	return (&EnCaja{Caja: c, Margen: m}).Contenedor(dentro)
}

// MargenXY es el `px-* py-*` de la web: `x` a izquierda y derecha, `y` arriba y abajo.
// Un `p-*` es MargenXY(n, n).
func MargenXY(x, y float32) Margen { return Margen{Izq: x, Arr: y, Der: x, Abj: y} }

// Contenedor monta los objetos en el orden en que se pintan —la sombra, la caja y lo de
// dentro— con este layout. `dentro` puede ser nil.
func (e *EnCaja) Contenedor(dentro fyne.CanvasObject) *fyne.Container {
	objs := make([]fyne.CanvasObject, 0, 6)
	if e.Sombra != nil {
		objs = append(objs, e.Sombra.Objeto())
	}
	objs = append(objs, e.fondo()...)
	if dentro != nil {
		objs = append(objs, dentro)
	}
	return container.New(e, objs...)
}

// conFondo dice si la caja tapa lo que tiene detrás: un Fondo, o una Caja con relleno
// opaco. Lo que va dentro se pinta sobre ella (ver PonerSobre).
func (e *EnCaja) conFondo() bool {
	return e.Fondo != nil || e.Caja != nil && e.Caja.relleno.A == 0xff
}

// fondo son los objetos de la caja o el Fondo.
func (e *EnCaja) fondo() []fyne.CanvasObject {
	switch {
	case e.Caja != nil:
		return e.Caja.Objetos()
	case e.Fondo != nil:
		return []fyne.CanvasObject{e.Fondo}
	}
	return nil
}

// dentro es lo que va encima de la caja: el último objeto, si hay más que los de la caja
// y su sombra.
func (e *EnCaja) dentro(objs []fyne.CanvasObject) fyne.CanvasObject {
	fondo := len(e.fondo())
	if e.Sombra != nil {
		fondo++
	}
	if len(objs) <= fondo {
		return nil
	}
	return objs[len(objs)-1]
}

// MinSize es lo que pide lo de dentro más el margen.
func (e *EnCaja) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var m fyne.Size
	if d := e.dentro(objs); d != nil {
		m = d.MinSize()
	}
	return fyne.NewSize(m.Width+e.Margen.Izq+e.Margen.Der, m.Height+e.Margen.Arr+e.Margen.Abj)
}

// AltoCon es el alto de lo de dentro al ancho que le deja el margen, más el margen: un
// párrafo dentro de la caja se reparte en las líneas que le toquen.
func (e *EnCaja) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	var alto float32
	if d := e.dentro(objs); d != nil {
		alto = AltoA(d, max(ancho-e.Margen.Izq-e.Margen.Der, 0))
	}
	return alto + e.Margen.Arr + e.Margen.Abj
}

// Layout pone la sombra y la caja (o el Fondo) a todo el tamaño y lo de dentro, con el
// margen.
func (e *EnCaja) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if e.Sombra != nil {
		e.Sombra.Ajustar(fyne.Position{}, t, e.V)
	}
	switch {
	case e.Caja != nil:
		e.Caja.Redimensionar(t)
	case e.Fondo != nil:
		e.Fondo.Move(fyne.Position{})
		e.Fondo.Resize(t)
	}
	if d := e.dentro(objs); d != nil {
		m := e.Margen
		d.Move(fyne.NewPos(m.Izq, m.Arr))
		d.Resize(fyne.NewSize(max(t.Width-m.Izq-m.Der, 0), max(t.Height-m.Arr-m.Abj, 0)))
	}
}

// AltoFijo es el `h-*` de la web: pide ese alto y el ancho que le den, y pone todo lo que
// lleva a tamaño completo (una rueda centrada en una caja de carga, una lista con
// scroll…).
type AltoFijo float32

var _ fyne.Layout = AltoFijo(0)

// MinSize es el alto fijo, sin ancho propio.
func (a AltoFijo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, float32(a)) }

// AltoCon es el fijo, sea cual sea el ancho.
func (a AltoFijo) AltoCon([]fyne.CanvasObject, float32) float32 { return float32(a) }

// Layout pone cada objeto a tamaño completo.
func (a AltoFijo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
}
