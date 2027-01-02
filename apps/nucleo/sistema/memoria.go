// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"runtime"
	"runtime/debug"
)

// soltadores vacían cada uno su caché. Se apuntan en los init, así que no hace falta cerrojo.
var soltadores []func()

// AlSoltarMemoria apunta una caché que se puede vaciar al dejar la app en un móvil. Solo desde un
// init: es de las que duran lo que la app.
func AlSoltarMemoria(vaciar func()) { soltadores = append(soltadores, vaciar) }

// SoltarMemoria vacía las cachés y devuelve al sistema la memoria que la app ya no usa. Se llama al
// dejar el primer plano: poco después iOS suspende la app y Android la congela, y desde entonces el
// recolector no vuelve a correr. Lo que se quedara —las fotos de la última nota, el último PDF—
// seguiría ocupando, y es por lo que el sistema elige a quién cierra para dar sitio a otra.
//
// En escritorio no hace nada: «dejar el primer plano» es solo que la ventana pierde el foco.
func SoltarMemoria() {
	if runtime.GOOS == "ios" || runtime.GOOS == "android" {
		soltarMemoria()
	}
}

func soltarMemoria() {
	for _, vaciar := range soltadores {
		vaciar()
	}
	// Dos vueltas: un sync.Pool se vacía en la segunda, y FreeOSMemory hace la suya.
	runtime.GC()
	debug.FreeOSMemory()
}
