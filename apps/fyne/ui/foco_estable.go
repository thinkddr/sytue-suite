// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"reflect"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// # El foco sobrevive a que la pantalla se rehaga
//
// Una pantalla que se rehace entera al repintarse —las del Hub, que se repintan todas a
// la vez con cualquier dato que llega— crea widgets nuevos y deja el foco del teclado en
// el VIEJO, que ya no está en la ventana: Tab desde ahí no lleva a ninguna parte y Intro
// pulsa algo que no se ve. En la web no pasa porque Preact conserva el nodo del DOM con
// su `key`. Aquí el equivalente es reconocer el widget nuevo por lo mismo que lo
// reconoce quien usa un lector de pantalla: su tipo, su nombre accesible y cuántos
// iguales van antes. Si ya no hay ninguno con ese nombre —una hora relativa que ha
// pasado de «hace 1 min» a «hace 2 min»—, el del mismo tipo en el mismo puesto. Si es un
// campo, con el cursor donde estaba: lo siguiente que se teclea va detrás de lo anterior.

// MarcaFoco es dónde estaba el foco antes de rehacer una pantalla (RecordarFoco).
type MarcaFoco struct {
	c      fyne.Canvas
	viejo  fyne.Focusable
	clave  claveFoco
	puesto int // entre los de su tipo
	enEsta bool
}

// claveFoco reconoce un widget entre los de una pantalla rehecha.
type claveFoco struct {
	tipo   reflect.Type
	rotulo string
	orden  int
}

// RecordarFoco mira si el foco del lienzo de `dueno` está en uno de `objetos` —o dentro
// de sus contenedores— y apunta cómo reconocerlo. Va justo antes de rehacer los objetos.
func RecordarFoco(dueno fyne.CanvasObject, objetos []fyne.CanvasObject) MarcaFoco {
	d := fyne.CurrentApp().Driver()
	if d == nil {
		return MarcaFoco{}
	}
	c := d.CanvasForObject(dueno)
	if c == nil || c.Focused() == nil {
		return MarcaFoco{}
	}
	m := MarcaFoco{c: c, viejo: c.Focused()}
	m.clave, m.puesto, m.enEsta = claveFocoEn(objetos, m.viejo)
	return m
}

// Devolver lleva el foco al widget de `objetos` (los rehechos) que ocupa el sitio del
// que lo tenía, si ese ya no está entre ellos. Dice si lo ha movido.
func (m MarcaFoco) Devolver(objetos []fyne.CanvasObject) bool {
	if !m.enEsta || m.c.Focused() != m.viejo {
		return false // no era de esta pantalla, o ya lo ha movido otro (devolverFoco)
	}
	var nuevo, enSuPuesto fyne.Focusable
	vistos, porTipo := map[claveFoco]int{}, map[reflect.Type]int{}
	sigue := false
	recorrerFocos(objetos, func(f fyne.Focusable) bool {
		if mismoFoco(f, m.viejo) {
			sigue = true
			return false // sigue en la pantalla: no hay nada que devolver
		}
		k := claveDeFoco(f, vistos)
		if k == m.clave {
			nuevo = f
			return false
		}
		if porTipo[k.tipo] == m.puesto && k.tipo == m.clave.tipo {
			enSuPuesto = f
		}
		porTipo[k.tipo]++
		return true
	})
	if sigue {
		return false
	}
	if nuevo == nil {
		nuevo = enSuPuesto
	}
	if nuevo == nil {
		return false
	}
	m.c.Focus(nuevo)
	if campo := CampoDe(nuevo); campo != nil {
		campo.PonerCursor(CampoDe(m.viejo).PosicionDelCursor())
	}
	return true
}

// mismoFoco dice si son el mismo control: en un campo en el que se ha pulsado, el foco lo tiene su
// editor.
func mismoFoco(a, b fyne.Focusable) bool {
	campo := CampoDe(b)
	return a == b || campo != nil && CampoDe(a) == campo
}

// claveFocoEn es la clave de `buscado` entre los focos de `objetos`, y su puesto entre
// los de su tipo, si está entre ellos.
func claveFocoEn(objetos []fyne.CanvasObject, buscado fyne.Focusable) (claveFoco, int, bool) {
	var (
		clave  claveFoco
		puesto int
		esta   bool
	)
	vistos, porTipo := map[claveFoco]int{}, map[reflect.Type]int{}
	recorrerFocos(objetos, func(f fyne.Focusable) bool {
		k := claveDeFoco(f, vistos)
		if mismoFoco(f, buscado) {
			clave, puesto, esta = k, porTipo[k.tipo], true
			return false
		}
		porTipo[k.tipo]++
		return true
	})
	return clave, puesto, esta
}

// claveDeFoco es el tipo, el nombre accesible y cuántos iguales van antes (lleva la cuenta
// en `vistos`, en el orden del recorrido).
func claveDeFoco(f fyne.Focusable, vistos map[claveFoco]int) claveFoco {
	k := claveFoco{tipo: reflect.TypeOf(f)}
	if a, ok := f.(fyne.Accessible); ok {
		k.rotulo = a.AccessibilityLabel()
	}
	k.orden = vistos[k]
	vistos[claveFoco{tipo: k.tipo, rotulo: k.rotulo}]++
	return k
}

// recorrerFocos visita, en orden, lo que puede tener el foco en `objetos`, bajando por
// los contenedores y por los widgets que dicen sus hijos (conHijos). `seguir` devuelve
// false para parar.
func recorrerFocos(objetos []fyne.CanvasObject, seguir func(fyne.Focusable) bool) bool {
	for _, o := range objetos {
		if o == nil {
			continue
		}
		if f, ok := o.(fyne.Focusable); ok && !seguir(f) {
			return false
		}
		var hijos []fyne.CanvasObject
		switch v := o.(type) {
		case *fyne.Container:
			hijos = v.Objects
		case *container.Scroll:
			hijos = []fyne.CanvasObject{v.Content}
		case *container.ThemeOverride:
			hijos = []fyne.CanvasObject{v.Content}
		case conHijos:
			hijos = v.hijosDeCajon()
		}
		if !recorrerFocos(hijos, seguir) {
			return false
		}
	}
	return true
}
