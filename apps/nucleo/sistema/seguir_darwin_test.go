// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios && cgo

package sistema

import (
	"testing"
	"time"
)

// TestMacOSAvisaDeQueCambiaUnAjuste: con el aviso que da NSWorkspace, y nada después de
// parar. VISTO EN ROJO apuntándose al centro de avisos por defecto y sin borrar al parar.
func TestMacOSAvisaDeQueCambiaUnAjuste(t *testing.T) {
	c := make(chan struct{}, 4)
	parar, err := AlCambiarAjustes(func() { c <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}
	fingirAjustes()
	select {
	case <-c:
	case <-time.After(5 * time.Second):
		t.Fatal("ha cambiado un ajuste y no se ha enterado nadie")
	}
	parar()
	parar()
	fingirAjustes()
	select {
	case <-c:
		t.Error("después de parar sigue avisando")
	case <-time.After(200 * time.Millisecond):
	}
	// Contestar no puede fallar ni tumbar nada, sea cual sea el ajuste de este Mac.
	t.Logf("más contraste: %v; menos movimiento: %v; bajo consumo: %v", masContraste(), menosMovimiento(), ahorroDeEnergia())
}
