// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// entradaExtra es una entrada que una app pone en el menú de la cuenta.
type entradaExtra struct {
	texto string
	icono iconos.Icono
	hacer func()
}

var extrasDeCuenta = struct {
	sync.Mutex
	de map[string]*entradaExtra
}{de: map[string]*entradaExtra{}}

// PonerEnMenuDeCuenta añade una entrada al menú de la cuenta mientras producto es la app que
// se ve: en una ventana con varias, cada una tiene la suya. Otra del mismo producto la
// sustituye. Lo que devuelve la quita, y no toca la que la haya sustituido; las dos cosas se
// pueden hacer desde cualquier rutina.
func PonerEnMenuDeCuenta(producto, texto string, icono iconos.Icono, hacer func()) (quitar func()) {
	e := &entradaExtra{texto: texto, icono: icono, hacer: hacer}
	extrasDeCuenta.Lock()
	extrasDeCuenta.de[producto] = e
	extrasDeCuenta.Unlock()
	return func() {
		extrasDeCuenta.Lock()
		defer extrasDeCuenta.Unlock()
		if extrasDeCuenta.de[producto] == e {
			delete(extrasDeCuenta.de, producto)
		}
	}
}

// elementoExtra es la entrada de producto, o nil si no tiene.
func elementoExtra(producto string) *ElementoMenu {
	extrasDeCuenta.Lock()
	x := extrasDeCuenta.de[producto]
	extrasDeCuenta.Unlock()
	if x == nil {
		return nil
	}
	e := NuevoElementoMenu(x.texto, x.icono, x.hacer)
	e.TamIcono = 18
	return e
}

// AccionEnMenuDeCuenta es lo que hace la entrada de producto, o nil si no tiene.
func AccionEnMenuDeCuenta(producto string) func() {
	extrasDeCuenta.Lock()
	defer extrasDeCuenta.Unlock()
	if x := extrasDeCuenta.de[producto]; x != nil {
		return x.hacer
	}
	return nil
}
