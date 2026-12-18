// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package paralelo

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Cada i de 0 a n-1 se llama exactamente una vez, también con más trabajo que núcleos y
// con uno o ninguno, y Repartir no vuelve antes de que acaben todas.
//
// VISTO EN ROJO: repartiendo desde 1 en vez de 0 («n=2: i=0 llamado 0 veces»), y
// volviendo sin esperar a los que trabajan («n=2: i=1 llamado 0 veces»).
func TestRepartirLlamaACadaUnoUnaVez(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7, 1000} {
		veces := make([]atomic.Int32, n)
		Repartir(n, func(i int) { veces[i].Add(1) })
		for i := range veces {
			if v := veces[i].Load(); v != 1 {
				t.Fatalf("n=%d: i=%d llamado %d veces", n, i, v)
			}
		}
	}
}

// Lo que espera a la red va a la vez aunque haya un solo núcleo, como en la web: con
// cuatro en vuelo, las cuatro primeras llamadas llegan a estar dentro a la vez. Y
// tampoco pasa de cuatro.
//
// VISTO EN ROJO (2026-12-13), con RepartirEnVuelo hecho con Repartir (uno por núcleo):
// «con GOMAXPROCS=1 nunca hubo más de 1 en vuelo; se pedían 4».
func TestRepartirEnVueloNoDependeDeLosNucleos(t *testing.T) {
	antes := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(antes)
	const enVuelo = 4
	var dentro, maximo atomic.Int32
	llegaron := make(chan struct{}, 16)
	todos := make(chan struct{})
	var una sync.Once
	RepartirEnVuelo(12, enVuelo, func(int) {
		ahora := dentro.Add(1)
		for {
			m := maximo.Load()
			if ahora <= m || maximo.CompareAndSwap(m, ahora) {
				break
			}
		}
		llegaron <- struct{}{}
		if len(llegaron) >= enVuelo {
			una.Do(func() { close(todos) })
		}
		select {
		case <-todos:
		case <-time.After(200 * time.Millisecond):
		}
		dentro.Add(-1)
	})
	if m := maximo.Load(); m != enVuelo {
		t.Fatalf("con GOMAXPROCS=1 nunca hubo más de %d en vuelo; se pedían %d", m, enVuelo)
	}
}
