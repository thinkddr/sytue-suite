// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

import (
	"math"
	"testing"
)

// TestReleerCuentaElCambioUnaVez: cambiar un ajuste del sistema se nota al releer, una
// sola vez, y lo que fijan las pruebas sigue mandando. VISTO EN ROJO sin guardar la
// respuesta nueva en `releer` (repintaba con cada aviso) y sin mirar `fijada`.
func TestReleerCuentaElCambioUnaVez(t *testing.T) {
	si, preguntas := false, 0
	r := respuesta[bool]{preguntar: func() bool { preguntas++; return si }}
	if r.releer() || preguntas != 0 {
		t.Fatal("releer pregunta por algo que nadie ha pintado aún")
	}
	r.leer()
	if r.leer() || preguntas != 1 {
		t.Fatalf("leer pregunta %d veces", preguntas)
	}
	if r.releer() {
		t.Fatal("dice que ha cambiado y no ha cambiado nada")
	}
	si = true
	if !r.releer() || !r.leer() {
		t.Fatal("el ajuste ha cambiado y no se ha notado")
	}
	if r.releer() {
		t.Fatal("el mismo cambio se cuenta dos veces")
	}
	restaurar := r.fijar(false)
	if r.releer() || r.leer() {
		t.Fatal("releer pisa lo que ha fijado una prueba")
	}
	restaurar()
	if !r.leer() {
		t.Error("restaurar no devuelve lo de antes")
	}
}

// TestLaEscalaDeTextoNoRompeLaVentana: ni achica ni pasa del doble, venga lo que venga.
func TestLaEscalaDeTextoNoRompeLaVentana(t *testing.T) {
	for v, quiere := range map[float32]float32{0: 1, 0.8: 1, 1: 1, 1.25: 1.25, 2: 2, 9: 2, -3: 1} {
		if got := acotarEscala(v); got != quiere {
			t.Errorf("acotarEscala(%v) = %v, y se esperaba %v", v, got, quiere)
		}
	}
	if got := acotarEscala(float32(math.NaN())); got != 1 {
		t.Errorf("acotarEscala(NaN) = %v", got)
	}
}
