// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import "sync/atomic"

// En iOS, la app que se suspende con un cerrojo de fichero tomado en el App Group
// muere (0xdead10cc). Los de la sesión se sostienen a veces durante una renovación por
// la red: si la app pasa al fondo a medias, una tarea de fondo (sistema.SeguirEnFondo)
// le deja acabar y soltarlo antes de que iOS la suspenda.
var sostener atomic.Pointer[func(string) func()]

// AlSostenerCerrojo apunta qué pedir al sistema mientras se tiene un cerrojo de la
// suite: devuelve con qué avisar de que se ha soltado. Lo apunta sistema en iOS; en
// los demás no hay nada que pedir.
func AlSostenerCerrojo(f func(nombre string) (terminar func())) {
	if f == nil {
		sostener.Store(nil)
		return
	}
	sostener.Store(&f)
}

// sostenerCerrojo envuelve el soltar de un cerrojo recién tomado.
func sostenerCerrojo(nombre string, soltar func()) func() {
	p := sostener.Load()
	if p == nil {
		return soltar
	}
	terminar := (*p)(nombre)
	return func() {
		soltar()
		terminar()
	}
}
