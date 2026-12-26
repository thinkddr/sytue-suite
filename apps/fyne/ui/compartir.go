// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// PuedeCompartir dice si hay un menú Compartir del sistema (macOS). Sin él, «Compartir…»
// (`shell.os.share`) no se ofrece.
var PuedeCompartir = escritorio.PuedeCompartir

// Compartir abre el menú Compartir del sistema colgado de `o`, con esos ficheros del disco y
// ese texto o enlace. `w` puede ser nil si `o` está a la vista. En el hilo de la interfaz.
func Compartir(w fyne.Window, o fyne.CanvasObject, rutas []string, texto string) error {
	if w == nil {
		w = ventanaDe(o)
	}
	return compartir(ventana.Nativa(w), rutas, texto, anclaDe(o))
}

// BotonCompartir es «Compartir…», con el menú colgado de él; `que` da los ficheros y el texto
// al pulsarlo.
func BotonCompartir(rotulo string, talla Talla, que func() (rutas []string, texto string)) *Boton {
	var b *Boton
	b = NuevoBoton(rotulo, func() {
		rutas, texto := que()
		_ = Compartir(nil, b, rutas, texto) // sin nada que compartir no abre nada
	}).Con(Fantasma, talla).ConIcono(iconos.Subir, 16)
	return b
}

// compartir es la puerta al sistema; los guardianes la sustituyen.
var compartir = escritorio.Compartir

// anclaDe es la zona de `o` en su ventana, o el centro si ya no está en ninguna: una fila
// puede haberse ido mientras su fichero bajaba.
func anclaDe(o fyne.CanvasObject) escritorio.Ancla {
	var t fyne.Size
	if c := lienzoDe(o); c != nil {
		t = c.Size()
	}
	p, s := fyne.CurrentApp().Driver().AbsolutePositionForObject(o), o.Size()
	// Fyne recuerda un rato el lienzo de lo que ya no está, y lo sitúa en (0, 0): ahí, en la
	// esquina de la ventana, no hay ningún botón de compartir.
	if t.Width <= 0 || t.Height <= 0 || p.IsZero() {
		return escritorio.Ancla{X: 0.5, Y: 0.5}
	}
	return escritorio.Ancla{X: p.X / t.Width, Y: p.Y / t.Height, Ancho: s.Width / t.Width, Alto: s.Height / t.Height}
}
