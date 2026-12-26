// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"math"
	"sync/atomic"
)

// ventanaPrincipal es el asa de la ventana de la app ([FijarVentana]).
var ventanaPrincipal atomic.Uintptr

// FijarVentana dice cuál es la ventana de la app: el HWND de Windows, sin el que no se
// puede dibujar en su botón de la barra de tareas. Se llama cada vez que el sistema crea
// una (al enseñar la de una app que estaba en la bandeja es otra). En los demás sistemas
// el icono es de la app y no de la ventana, y no hace nada.
func FijarVentana(h uintptr) {
	if ventanaPrincipal.Swap(h) != h {
		fijarVentana(h)
	}
}

// Progreso enseña en el icono de la app `id` cuánto lleva un trabajo largo: de 0 a 1, y
// negativo lo quita. Quien junta varios trabajos y no llama en cada paquete de red es
// `apps/fyne/ventana`.
func Progreso(id string, fraccion float64) error {
	if id == "" {
		return nil
	}
	return progreso(id, fraccionValida(fraccion))
}

// fraccionValida deja una fracción entre 0 y 1, o -1 si no hay progreso que enseñar.
func fraccionValida(f float64) float64 {
	if math.IsNaN(f) || f < 0 {
		return -1
	}
	return min(f, 1)
}
