// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import "sync/atomic"

// antesDeSalir es lo que hay que hacer antes de que la app se cierre por decisión suya.
var antesDeSalir atomic.Pointer[func(seguir func())]

// AntesDeSalir apunta lo que hay que hacer antes de que la app se cierre ella sola —para
// volver a abrirse con cuenta o sin ella (ui/modo.go)—, que es lo mismo que hace al cerrar
// la persona su ventana: guardar lo que haya a medias. `f` llama a seguir cuando ya se
// puede; si no se puede, no la llama y la app sigue abierta. Vale la última; nil la quita.
func AntesDeSalir(f func(seguir func())) { antesDeSalir.Store(&f) }

// Saliendo es lo que se apuntó en AntesDeSalir: pasa por ello y sigue. Sin nada apuntado,
// solo sigue.
func Saliendo() func(seguir func()) {
	if f := antesDeSalir.Load(); f != nil && *f != nil {
		return *f
	}
	return func(seguir func()) { seguir() }
}
