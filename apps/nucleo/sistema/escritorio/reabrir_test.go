// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"testing"
	"time"
)

func TestAlReabrirDisparaElReceptor(t *testing.T) {
	hecho := make(chan struct{}, 1)
	AlReabrir(func() { hecho <- struct{}{} })
	t.Cleanup(func() { AlReabrir(nil) })
	notificarReabrir()
	select {
	case <-hecho:
	case <-time.After(2 * time.Second):
		t.Fatal("notificarReabrir no llamó al receptor registrado")
	}
}
