// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"slices"
	"strings"
)

// Lo que se decide en Linux al seguir los ajustes del escritorio, sin D-Bus.

// ajusteSeguido dice si ese ajuste del portal cambia algo de lo que se pregunta aquí:
// contraste, movimiento o tamaño de texto.
func ajusteSeguido(espacio, clave string) bool {
	switch espacio + " " + clave {
	case "org.freedesktop.appearance contrast", "org.freedesktop.appearance reduced-motion",
		"org.gnome.desktop.a11y.interface high-contrast", "org.gnome.desktop.a11y.interface reduced-motion",
		"org.gnome.desktop.interface enable-animations", "org.gnome.desktop.interface text-scaling-factor":
		return true
	}
	return false
}

// textoYaEscalado dice si el tamaño de texto del escritorio le llega a Fyne por otro lado, y
// aplicarlo otra vez lo multiplicaría. Pasa en XWayland, con la app de X11 en una sesión de
// Wayland: GNOME lo mete en `Xft.dpi`, y Fyne saca de ahí la escala. En una sesión de X11
// Fyne la saca de las medidas del monitor, que no lo llevan.
//
// Fyne va por XWayland donde el compositor no decora las ventanas (`forcePlatform` del fork),
// y eso solo se sabe conectándose a él: aquí se da por hecho en todos menos Plasma, que es
// donde se sabe que no. Un texto sin agrandar se puede agrandar en los ajustes de la app; uno
// agrandado dos veces no cabe en la ventana.
func textoYaEscalado(plataforma, wayland, display, escritorio string) bool {
	switch {
	case wayland == "", display == "", plataforma == "wayland":
		return false
	case plataforma == "x11":
		return true
	}
	return !slices.Contains(strings.Split(escritorio, ":"), "KDE")
}
