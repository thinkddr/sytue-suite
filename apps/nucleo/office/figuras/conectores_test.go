// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"math"
	"testing"
)

// TestElConectorSaleDelBordeQueMira: un recto entre dos cajas en fila sale por el
// borde derecho de la primera y entra por el izquierdo de la segunda.
func TestElConectorSaleDelBordeQueMira(t *testing.T) {
	a := Rect{0, 0, 100, 50}
	b := Rect{300, 0, 100, 50}
	r := rutaConector(extremoC{rect: &a}, extremoC{rect: &b}, "straight")
	if r.D != "M 100 25 L 300 25" {
		t.Errorf("ruta = %q", r.D)
	}
	if r.Final.Ang != 0 || math.Abs(r.Inicio.Ang-math.Pi) > 1e-9 {
		t.Errorf("ángulos de las puntas: inicio %v, final %v", r.Inicio.Ang, r.Final.Ang)
	}
}
