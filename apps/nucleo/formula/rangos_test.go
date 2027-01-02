// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// Espejo de packages/formula/src/rangos.test.ts.

func TestUnTotalSeEnteraDeLoQueCambiaPorOtraFormula(t *testing.T) {
	t.Parallel()
	e := New(Options{})
	e.DefineName("Todo", "Hoja1!$A:$A", "Hoja1")
	escribe(t, e, "B1", "1")
	escribe(t, e, "A5", "=B1") // cambia sin que nadie la escriba
	totales := []string{"=SUM(A:A)", "=SUM(5:5)", "=SUM(A1:A200000)", "=SUM(A1:A100)", "=SUM(Todo)"}
	for i, f := range totales {
		escribe(t, e, fmt.Sprintf("D%d", i+10), f)
	}
	mirar := func(que string, quiero ...Value) {
		t.Helper()
		hay := make([]Value, 0, len(totales))
		for i := range totales {
			hay = append(hay, valor(t, e, fmt.Sprintf("D%d", i+10)))
		}
		if !slices.Equal(hay, quiero) {
			t.Errorf("%s: %v, quiero %v", que, hay, quiero)
		}
	}
	mirar("al abrir", 1.0, 1.0, 1.0, 1.0, 1.0)
	escribe(t, e, "B1", "7")
	mirar("tras B1", 7.0, 7.0, 7.0, 7.0, 7.0)
	escribe(t, e, "A9000", "1") // más abajo de lo que había
	mirar("tras A9000", 8.0, 7.0, 8.0, 7.0, 8.0)
}

func TestUnTotalDeColumnaCuentaLoDerramado(t *testing.T) {
	t.Parallel()
	e := New(Options{})
	escribe(t, e, "B1", "=SUM(A:A)")
	valor(t, e, "B1")
	escribe(t, e, "C1", "=COUNT(A4:A99)")
	escribe(t, e, "E1", "=SEQUENCE(2)") // con otra matriz en el libro, una vacía no se recuerda
	if v := valor(t, e, "C1"); v != 0.0 {
		t.Errorf("C1 = %v", v)
	}
	escribe(t, e, "A3", "=SEQUENCE(4)") // acaba en A6, por debajo de lo escrito
	if c, b := valor(t, e, "C1"), valor(t, e, "B1"); c != 3.0 || b != 10.0 {
		t.Errorf("cuenta %v y suma %v, quiero 3 y 10", c, b)
	}
}

func TestTrasCadaEdicionLoMismoQueUnLibroRecienAbierto(t *testing.T) {
	t.Parallel()
	semilla := 7
	azar := func(n int) int {
		semilla = semilla * 48271 % 2147483647
		return semilla % n
	}
	col := func() string { return string("ABCDEF"[azar(6)]) }
	ref := func() string { return fmt.Sprintf("%s%d", col(), azar(40)+1) }
	formulas := []func() string{
		func() string { return fmt.Sprint(azar(50)) },
		func() string { return fmt.Sprint(azar(50)) },
		func() string { return "" },
		func() string { return "=" + ref() + "+1" },
		func() string { return "=IF(" + ref() + ">20," + ref() + "," + ref() + ")" },
		func() string { return "=SUM(" + col() + ":" + col() + ")" },
		func() string { return fmt.Sprintf("=COUNT(%d:%d)", azar(40)+1, azar(40)+1) },
		func() string { return "=SUM(" + ref() + ":" + ref() + ")" },
		func() string { return fmt.Sprintf(`=IFERROR(VLOOKUP(%d,$A$1:$C$40,2,FALSE),"no")`, azar(50)) },
		func() string { return "=IFERROR(SUM($A$1:$C$40),0)" },
		func() string { return "=COUNTBLANK($A$1:$C$40)" },
		func() string { return fmt.Sprintf("=SEQUENCE(%d)", azar(4)+1) },
		func() string { return "=SUBTOTAL(9,$D$1:$F$40)" },
	}
	ver := func(e *Engine, k string) string {
		s, err := e.GetDisplay("Hoja1", k)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for vuelta := range 60 {
		vivo, celdas, orden := New(Options{}), map[string]string{}, []string(nil)
		for paso := range 60 {
			a1, raw := ref(), formulas[azar(len(formulas))]()
			escribe(t, vivo, a1, raw)
			if _, estaba := celdas[a1]; !estaba {
				orden = append(orden, a1)
			}
			celdas[a1] = raw
			nuevo := New(Options{})
			for _, k := range orden {
				escribe(t, nuevo, k, celdas[k])
			}
			for _, k := range orden {
				hay, debe := ver(vivo, k), ver(nuevo, k)
				// En un ciclo, a quién le toca el #CIRC! depende de por dónde se empiece a leer.
				if hay != debe && !strings.Contains(hay+debe, "#CIRC!") {
					t.Fatalf("vuelta %d, paso %d: %s %s da %s y en un libro nuevo %s", vuelta, paso, k, celdas[k], hay, debe)
				}
			}
		}
	}
}

func TestMilesDeBusquedasSobreLaMismaTabla(t *testing.T) {
	t.Parallel()
	const n = 3000
	e := New(Options{})
	for i := range n {
		e.SetCellAt("Hoja1", 0, i, fmt.Sprintf("c%d", i+1))
		e.SetCellAt("Hoja1", 2, i, fmt.Sprint(i+1))
	}
	// Eran 27 millones de apuntes. Ahora, los que hay son uno por fórmula.
	for i := range n {
		e.SetCellAt("Hoja1", 4, i, fmt.Sprintf(`=VLOOKUP("c%d",$A$1:$C$%d,3,FALSE)`, i+1, n))
	}
	if hay := len(e.revDeps); hay > 0 || len(e.rangos.todos) != 1 {
		t.Errorf("%d celdas apuntadas y %d rangos, quiero 0 y 1", hay, len(e.rangos.todos))
	}
	antes := time.Now()
	for i := range n {
		if v := e.ValueAt("Hoja1", 4, i); v != float64(i+1) {
			t.Fatalf("E%d = %v", i+1, v)
		}
	}
	t.Logf("calcular: %v", time.Since(antes))
	escribe(t, e, "C7", "70")
	if v := valor(t, e, "E7"); v != 70.0 {
		t.Errorf("E7 = %v", v)
	}
}
