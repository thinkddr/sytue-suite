// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"bytes"
	"strings"
	"testing"
)

func ejes(medidas ...float64) []Eje {
	out := make([]Eje, len(medidas))
	for i, m := range medidas {
		out[i] = Eje{N: i + 1, Medida: m}
	}
	return out
}

// TestRejillaEsUnaSolaTabla: en varias páginas, con una combinada partida entre dos y el título
// repetido como artefacto. Cada página tiene su papel.
func TestRejillaEsUnaSolaTabla(t *testing.T) {
	d := Nuevo(Opciones{Titulo: "Hoja", Idioma: "es"})
	pedidas := map[[2]int]bool{}
	d.Rejilla(Rejilla{
		Folio: Folio{Ancho: 300, Alto: 200, Arriba: 50, Derecha: 50, Abajo: 50, Izquierda: 50},
		Filas: ejes(20, 40, 40, 40), FilasFijas: ejes(20), Cols: ejes(100, 100),
		Combinadas: [][4]int{{3, 1, 4, 2}}, Cuadricula: true, Pie: "Hoja",
		Celda: func(f, c int) CeldaRejilla {
			pedidas[[2]int{f, c}] = true
			return CeldaRejilla{Fragmento: Fragmento{Texto: "x"}, Tam: 9, Fondo: "EEEEEE"}
		},
	})
	out, err := d.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	for sub, n := range map[string]int{
		"/S /Table": 1, "/S /TR": 4, "/S /TH": 2, "/S /TD": 3, "/RowSpan 2": 1, "/ColSpan 2": 1, "/MediaBox [0 0 300.00 200.00]": 2,
	} {
		if got := bytes.Count(out, []byte(sub)); got != n {
			t.Errorf("%s sale %d veces, quiero %d", sub, got, n)
		}
	}
	if pedidas[[2]int{4, 1}] || !pedidas[[2]int{3, 1}] {
		t.Errorf("de una combinada solo se pide la primera: %v", pedidas)
	}
	if strings.Contains(string(out), "NaN") {
		t.Error("hay medidas sin número")
	}
}
