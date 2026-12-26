// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"testing"
)

// El CMYK de dispositivo se ve como en Foxit: con la conversión de PDFium, que
// imita la de Acrobat con el perfil SWOP, y no con los colores de neón de la
// fórmula llana. Los valores son los que pinta PDFium con un PDF de muestras:
// en la rejilla de la tabla, exactos; fuera de ella (con un 0,1, un 0,02 o un
// 0,36), a dos niveles como mucho. Con las esquinas de Poppler interpoladas en
// línea recta, un 50 % de cian salía (128, 214, 247) y no (107, 207, 246).
func TestCMYKComoPDFium(t *testing.T) {
	casos := []struct {
		cmyk [4]float64
		rgb  [3]float64
	}{
		{[4]float64{0, 0, 0, 0}, [3]float64{255, 255, 255}},
		{[4]float64{1, 0, 0, 0}, [3]float64{0, 174, 239}},
		{[4]float64{0, 1, 0, 0}, [3]float64{237, 2, 140}},
		{[4]float64{0, 0, 1, 0}, [3]float64{255, 241, 1}},
		{[4]float64{0, 0, 0, 1}, [3]float64{35, 31, 32}},
		{[4]float64{0, 1, 1, 0}, [3]float64{238, 29, 35}},
		{[4]float64{1, 1, 1, 1}, [3]float64{0, 0, 0}},
		{[4]float64{0.5, 0, 0, 0}, [3]float64{107, 207, 246}},
		{[4]float64{0.75, 0, 0, 0}, [3]float64{1, 189, 242}},
		{[4]float64{0.5, 0.5, 0, 0}, [3]float64{135, 129, 189}},
		{[4]float64{0.5, 0.5, 0.5, 0.5}, [3]float64{82, 74, 71}},
		{[4]float64{0.25, 0.75, 0.5, 0.1}, [3]float64{175, 87, 98}},
		{[4]float64{0.2, 0.4, 0.6, 0.5}, [3]float64{119, 91, 65}},
		{[4]float64{0.3, 0.15, 0.05, 0.02}, [3]float64{171, 192, 217}},
		{[4]float64{0.6, 0.05, 0.9, 0.3}, [3]float64{82, 139, 60}},
		{[4]float64{0.5, 0.1, 0.36, 0}, [3]float64{129, 186, 172}},
		// Fuera de rango se acota, no se extrapola, y lo que no es un número
		// cuenta como sin tinta.
		{[4]float64{2, -1, 0, 0}, [3]float64{0, 174, 239}},
		{[4]float64{math.NaN(), 0, 0, 0}, [3]float64{255, 255, 255}},
	}
	for _, c := range casos {
		r, g, b := rgbDeCMYK(c.cmyk[0], c.cmyk[1], c.cmyk[2], c.cmyk[3])
		got := [3]float64{r * 255, g * 255, b * 255}
		for i := range 3 {
			if math.Abs(got[i]-c.rgb[i]) > 2 {
				t.Errorf("CMYK %v → %.1f, PDFium pinta %v", c.cmyk, got, c.rgb)
				break
			}
		}
	}
}
