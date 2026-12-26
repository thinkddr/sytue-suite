// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"sync"
	"time"
)

// SucesoEquipo es algo que le pasa al equipo entero y no a la app.
type SucesoEquipo uint8

const (
	// Suspende: el equipo se va a dormir (se cierra la tapa).
	Suspende SucesoEquipo = iota
	// Reanuda: ha despertado.
	Reanuda
	// Bloquea y Desbloquea: la pantalla de bloqueo.
	Bloquea
	Desbloquea
)

// margenVuelta es lo que puede tardar en desbloquearse un equipo que acaba de despertar
// para que las dos cosas cuenten como una sola vuelta.
const margenVuelta = 3 * time.Second

// AlSuceso llama a `f`, en su propia rutina y de uno en uno, cuando el equipo se suspende,
// despierta, se bloquea o se desbloquea. `parar` deja de escuchar.
//
// Despertar suele llegar DOS veces —reanudar y desbloquear—: si van seguidas, `f` solo se
// entera de la primera, para no rehacer cada conexión dos veces.
func AlSuceso(f func(SucesoEquipo)) (parar func(), err error) {
	return alSuceso(sinRepetir(time.Now, f))
}

// sinRepetir deja pasar una sola vuelta de cada par seguido. Suspenderse entre medias
// empieza la cuenta de nuevo: esa sí es otra vuelta.
func sinRepetir(ahora func() time.Time, f func(SucesoEquipo)) func(SucesoEquipo) {
	var (
		mu     sync.Mutex
		vuelta time.Time
	)
	return func(s SucesoEquipo) {
		mu.Lock()
		defer mu.Unlock()
		switch s {
		case Suspende:
			vuelta = time.Time{}
		case Reanuda, Desbloquea:
			// Sin el reloj monótono: en Linux y macOS se para con el equipo dormido.
			t := ahora().Round(0)
			if d := t.Sub(vuelta); d >= 0 && d < margenVuelta {
				return
			}
			vuelta = t
		case Bloquea:
			// Pasa siempre.
		}
		f(s)
	}
}
