// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"sync"
	"testing"
	"time"
)

type cicloFalso struct {
	fondo, volver []func()
}

func (c *cicloFalso) AlFondo(f func())  { c.fondo = append(c.fondo, f) }
func (c *cicloFalso) AlVolver(f func()) { c.volver = append(c.volver, f) }

func TestEnIOSElDispositivoSeSueltaAlFondoUnaVezPorSuite(t *testing.T) {
	var mu sync.Mutex
	var marcas []bool
	aplicadas := make(chan bool, 4)
	fondo := func(enFondo bool) func(context.Context) {
		mu.Lock()
		marcas = append(marcas, enFondo)
		mu.Unlock()
		return func(context.Context) { aplicadas <- enFondo }
	}
	terminada := make(chan struct{})
	seguir := func(string) func() { return func() { close(terminada) } }

	escritorio := &cicloFalso{}
	suspenderEnFondoSi(escritorio, false, fondo, seguir)
	if len(escritorio.fondo)+len(escritorio.volver) != 0 {
		t.Fatal("fuera de iOS no se suelta nada al perder el foco")
	}

	suite := &cicloFalso{}
	suspenderEnFondoSi(suite, true, fondo, seguir)
	suspenderEnFondoSi(suite, true, fondo, seguir)
	if len(suite.fondo) != 1 || len(suite.volver) != 1 {
		t.Fatalf("apuntada %d/%d veces, una por Suite", len(suite.fondo), len(suite.volver))
	}

	suite.fondo[0]()
	mu.Lock()
	anotada := len(marcas) == 1 && marcas[0]
	mu.Unlock()
	if !anotada {
		t.Fatal("el fondo se anota en el hilo de la interfaz, antes de soltar nada")
	}
	if got := <-aplicadas; !got {
		t.Fatal("al fondo se suspende")
	}
	select {
	case <-terminada:
	case <-time.After(5 * time.Second):
		t.Fatal("la tarea de fondo de iOS no se cierra")
	}
	suite.volver[0]()
	if got := <-aplicadas; got {
		t.Fatal("al volver se reanuda")
	}
}
