// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"math"
)

// # Dividir la ventana (`sheets/division.ts`)
//
// Hasta cuatro paneles de la misma hoja, y cada uno por donde se quiera. Los de una misma
// columna corren juntos a lo ancho y los de una misma fila, a lo alto. Se guarda por dónde se
// parte y qué celda abre los segundos; por dónde va cada uno es de quien mira. Dividir e
// inmovilizar no van a la vez, como en Excel. Los casos comunes, en `testdata/division.json`.

// PanelMin es lo menos que ocupa un panel, en px de maqueta y sin contar sus cabeceras.
const (
	PanelMin = 24
	panelMax = 10_000
)

// Division es el `split` de una hoja: X e Y, lo que miden de celdas los primeros paneles (0: ese
// eje no se parte), y Col y Row, la columna y la fila que abren los segundos.
type Division struct {
	X   int `json:"x,omitempty"`
	Col int `json:"col,omitempty"`
	Y   int `json:"y,omitempty"`
	Row int `json:"row,omitempty"`
}

// Hay dice si parte algo.
func (d *Division) Hay() bool { return d != nil && (d.X > 0 || d.Y > 0) }

// UnmarshalJSON lee lo que haya, ya saneado.
func (d *Division) UnmarshalJSON(b []byte) error {
	var crudo any
	if err := json.Unmarshal(b, &crudo); err != nil {
		return err
	}
	*d = Division{}
	if s := SanearDivision(crudo); s != nil {
		*d = *s
	}
	return nil
}

// SanearDivision lee el `split` de un documento, con cualquier cosa dentro.
func SanearDivision(crudo any) *Division {
	m, ok := crudo.(map[string]any)
	if !ok {
		return nil
	}
	eje := func(corte, abre string, tope int) (int, int) {
		v, esta := m[corte]
		n, ok := numeroJS(v)
		n = math.Floor(n + 0.5)
		if !esta || !ok || n <= 0 {
			return 0, 0
		}
		i, _ := numeroJS(m[abre])
		return int(min(max(n, PanelMin), panelMax)), int(min(max(i, 0), float64(tope-1)))
	}
	var d Division
	d.X, d.Col = eje("x", "col", maxColumnaHoja)
	d.Y, d.Row = eje("y", "row", maxFilaHoja)
	if !d.Hay() {
		return nil
	}
	return &d
}

// EjeVisto es lo que se ve de un eje: las columnas (o filas) desde la primera que asoma, lo que
// mide cada una, dónde empieza esa primera respecto al borde (0 o menos) y lo que cabe.
type EjeVisto struct {
	Desde   float64   `json:"desde"`
	Indices []int     `json:"indices"`
	Medidas []float64 `json:"medidas"`
	Visto   float64   `json:"visto"`
}

// corte es por dónde se parte: delante de la primera que cumple `vale`, si deja sitio a los dos
// lados.
func (e EjeVisto) corte(vale func(i int, px float64) bool) (px float64, abre int) {
	px = e.Desde
	for k, i := range e.Indices {
		if px > e.Visto-PanelMin {
			break
		}
		if px >= PanelMin && vale(i, px) {
			return px, i
		}
		px += e.Medidas[k]
	}
	return 0, 0
}

// DivisionEn es dónde divide «Dividir»: por encima y a la izquierda de la celda activa. Si está
// en la primera columna o en la primera fila que se ven, solo por la otra; y si es la primera de
// las dos, o no se ve, por la mitad.
func DivisionEn(col, fila int, cols, filas EjeVisto) *Division {
	en := func(e EjeVisto, i int) (float64, int) {
		return e.corte(func(j int, _ float64) bool { return j == i })
	}
	mitad := func(e EjeVisto) (float64, int) {
		return e.corte(func(_ int, px float64) bool { return px >= e.Visto/2 })
	}
	x, c := en(cols, col)
	y, f := en(filas, fila)
	if x == 0 && y == 0 {
		x, c = mitad(cols)
		y, f = mitad(filas)
	}
	return SanearDivision(map[string]any{"x": x, "col": float64(c), "y": y, "row": float64(f)})
}
