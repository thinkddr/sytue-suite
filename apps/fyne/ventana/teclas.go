// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
)

// HayTeclas dice si las teclas de la ventana las pone la app. En macOS las trae el menú
// (⌘W y ⌃⌘F), y en el móvil no hay ventana.
func HayTeclas() bool {
	a := fyne.CurrentApp()
	return hayTeclas(runtime.GOOS, a != nil && a.Driver().Device().IsMobile())
}

func hayTeclas(so string, movil bool) bool { return so != "darwin" && !movil }

// Teclas pone en `w` lo que hace cualquier programa de Windows y de Linux: F11 pone y quita
// la pantalla completa, y Ctrl+W cierra por el mismo camino que la X —a la bandeja si la
// app es residente, y preguntando si hay algo sin guardar—. Va después de [Recordar].
//
// Se escuchan por debajo de Fyne y no en el lienzo porque ahí llegan primero a lo que tiene
// el foco, y la página de Docus, la rejilla de Calcus o un campo se las tragan. La ventana
// de la llamada de Rooms no la usa: ya tiene su F11.
func Teclas(w fyne.Window) {
	if HayTeclas() {
		alPulsar(w, func(t tecla) bool { return pulsada(w, t) })
	}
}

// tecla es una de las dos de la ventana.
type tecla uint8

const (
	ninguna tecla = iota
	completa
	cierre
)

// pulsacion es una tecla recién apretada, sin nada de GLFW para poder probarla. Nombre es
// lo que escribe con la distribución de la persona; EsF11 y EsW, qué tecla física es.
type pulsacion struct {
	Nombre     string
	EsF11, EsW bool
	// Ctrl es que solo está Ctrl; Suelta, que no hay ningún modificador.
	Ctrl, Suelta bool
}

// cual dice qué tecla de la ventana es. La W es la que ESCRIBE una w: en un teclado francés
// la tecla física W pone una z, y Ctrl+Z tiene que seguir siendo deshacer. Con un alfabeto
// que no la tiene (griego, cirílico), la física.
func (p pulsacion) cual() tecla {
	switch {
	case p.EsF11 && p.Suelta:
		return completa
	case !p.Ctrl:
		return ninguna
	case strings.EqualFold(p.Nombre, "w"):
		return cierre
	case p.EsW && (len(p.Nombre) != 1 || p.Nombre[0] >= 0x80):
		return cierre
	}
	return ninguna
}

// cerrarComoLaX es la puerta, para que una prueba la sustituya: la ventana de pruebas no
// tiene X.
var cerrarComoLaX = func(w fyne.Window) {
	if r := recordadas[w]; r != nil && r.cerrar != nil {
		r.cerrar()
	}
}

// pulsada hace lo que dice la tecla, y dice si era suya.
func pulsada(w fyne.Window, t tecla) bool {
	switch t {
	case completa:
		w.SetFullScreen(!w.FullScreen())
	case cierre:
		cerrarComoLaX(w)
	case ninguna:
		return false
	}
	return true
}
