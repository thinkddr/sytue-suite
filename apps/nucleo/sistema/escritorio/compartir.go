// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

// Ancla es de qué cuelga un menú del sistema: una zona de la ventana en tanto por uno de su
// contenido, contando desde arriba a la izquierda, como Fyne. En tanto por uno y no en puntos
// porque los de Fyne y los del sistema no miden lo mismo con el texto agrandado.
type Ancla struct{ X, Y, Ancho, Alto float32 }

// desdeAbajo es la misma zona contando desde abajo, que es como lo hace AppKit.
func (a Ancla) desdeAbajo() Ancla {
	a.Y = 1 - a.Y - a.Alto
	return a
}

// PuedeCompartir dice si el sistema tiene un menú Compartir que se le pueda abrir. Sin él, la
// entrada no se enseña.
func PuedeCompartir() bool { return puedeCompartir() }

// Compartir abre el menú Compartir del sistema (AirDrop, Mensajes, Notas…) colgado de `a`,
// con esos ficheros del disco y ese texto o enlace; vacíos, no van. No envía nada: elige la
// persona, y envía la app que elija.
func Compartir(ventana uintptr, rutas []string, texto string, a Ancla) error {
	if ventana == 0 || (len(rutas) == 0 && texto == "") {
		return ErrNoDisponible
	}
	return compartir(ventana, rutas, texto, a)
}
