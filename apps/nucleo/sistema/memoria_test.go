// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"runtime"
	"sync"
	"testing"
)

// TestSoltarMemoriaVaciaTambienLasReservas: lo que dejó de usarse vuelve al sistema, incluido lo
// que guardaba un sync.Pool.
//
// VISTO EN ROJO con una sola vuelta (la reserva sigue ahí) y sin ninguna.
func TestSoltarMemoriaVaciaTambienLasReservas(t *testing.T) {
	const megas = 64
	reserva := sync.Pool{}
	func() {
		foto := make([]byte, megas<<20)
		for i := 0; i < len(foto); i += 4096 {
			foto[i] = 1
		}
		runtime.GC() // la que lanza una reserva tan grande acaba aquí, y no cuenta como una de las dos
		reserva.Put(&foto)
	}()

	// Y lo que guarda una caché que se apuntó. VISTO EN ROJO sin llamar a los soltadores.
	vaciada := false
	t.Cleanup(func() { soltadores = soltadores[:len(soltadores)-1] })
	AlSoltarMemoria(func() { vaciada = true })

	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	soltarMemoria()
	runtime.ReadMemStats(&despues)
	if baja := int64(antes.HeapInuse) - int64(despues.HeapInuse); baja < megas<<19 {
		t.Errorf("la memoria en uso baja %d MB, y la foto eran %d", baja>>20, megas)
	}
	if sube := int64(despues.HeapReleased) - int64(antes.HeapReleased); sube < megas<<19 {
		t.Errorf("al sistema vuelven %d MB, y la foto eran %d", sube>>20, megas)
	}
	if !vaciada {
		t.Error("la caché apuntada no se vacía")
	}
	runtime.KeepAlive(&reserva)
}
