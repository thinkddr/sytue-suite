// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"slices"
	"testing"
)

// TestLaPrimeraFilaNombraLasSeriesAunqueSeanAnyos: la rejilla de un gráfico de Docus o
// Diapos dice en su editor «1.ª fila: nombres de serie». Con la heurística de un rango de
// hoja (cabecera solo si es toda texto), «2025» y «2026» eran números: la cabecera se
// pintaba como un grupo de barras de 2000 y las de verdad quedaban a ras del eje. Es
// `extractChartData(..., headerRow=true)` de `slideChartData` y `docChartData`.
//
// Visto en ROJO a mano el 2026-12-22: rótulos [ UE EEE] y series «B» y «C» con los años
// como primer valor.
func TestLaPrimeraFilaNombraLasSeriesAunqueSeanAnyos(t *testing.T) {
	rotulos, series := Datos([][]string{
		{"", "2025", "2026"},
		{"UE", "12", "18"},
		{"EEE", "7,5", "9"},
	})
	if !slices.Equal(rotulos, []string{"UE", "EEE"}) {
		t.Errorf("rótulos %v", rotulos)
	}
	if len(series) != 2 || series[0].Nombre != "2025" || series[1].Nombre != "2026" {
		t.Fatalf("series %+v", series)
	}
	if !slices.Equal(series[0].Valores, []float64{12, 7.5}) {
		t.Errorf("valores de 2025: %v", series[0].Valores)
	}
	// Una cabecera en blanco se queda con la letra de su columna.
	if _, s := Datos([][]string{{"", ""}, {"Ene", "3"}}); len(s) != 1 || s[0].Nombre != "B" {
		t.Errorf("cabecera en blanco: %+v", s)
	}
}
