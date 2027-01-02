// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"fmt"
	"testing"
)

// Un saldo que se arrastra muchas filas se calcula pidiendo la última celda, y un ciclo igual
// de largo es #CIRC!. Bajando por recursión, una hoja de un millón de filas se comía la pila,
// y en Go eso no se puede capturar: cierra la app.
func TestUnaCadenaLargaDeFormulasNoSeComeLaPila(t *testing.T) {
	t.Parallel()
	const n = 60_000
	e := New(Options{})
	e.SetCellAt("Hoja1", 0, 0, "1")
	for r := 1; r < n; r++ {
		e.SetCellAt("Hoja1", 0, r, fmt.Sprintf("=A%d+1", r))
	}
	if v := e.ValueAt("Hoja1", 0, n-1); v != float64(n) {
		t.Errorf("la última de %d: %v", n, v)
	}
	if e.adelantado != 0 || len(e.computing) != 0 {
		t.Errorf("queda a medias: %d adelantadas y %d calculándose", e.adelantado, len(e.computing))
	}
	e.SetCellAt("Hoja1", 0, 0, fmt.Sprintf("=A%d", n))
	if v := e.ValueAt("Hoja1", 0, n-1); v != ErrCirc {
		t.Errorf("el ciclo de %d: %v", n, v)
	}
}

// La celda vacía no sale del motor: quien pregunta ve un texto vacío, y una fórmula que la
// devuelve da 0. El resto de lo que cambia con ella lo comprueban las trazas de
// packages/formula/src/vacias-matrices.test.ts.
func TestLaCeldaVaciaNoSaleDelMotor(t *testing.T) {
	t.Parallel()
	e := New(Options{})
	for a1, raw := range map[string]string{
		"B1": "=A1", "B2": "=IF(TRUE,A1,1)", "C1": "=SORT(A1:A3)", "D1": "=A1&\"\"", "E1": "=LET(x,A1,x)",
		"F1": "=MAP(A1:A2,LAMBDA(x,x))", "G1": "=INDEX(A1:A3,2)", "H1": "=CHOOSE(1,A1:A2)",
	} {
		if err := e.SetCell("Hoja1", a1, raw); err != nil {
			t.Fatal(err)
		}
	}
	for a1, quiero := range map[string]Value{
		"A1": "", "B1": 0.0, "B2": 0.0, "C1": 0.0, "C2": 0.0, "C3": 0.0, "D1": "", "E1": 0.0, "F1": 0.0, "F2": 0.0,
		"G1": 0.0, "H1": 0.0, "H2": 0.0,
	} {
		if v, _ := e.GetValue("Hoja1", a1); v != quiero {
			t.Errorf("%s: %#v y no %#v", a1, v, quiero)
		}
	}
}
