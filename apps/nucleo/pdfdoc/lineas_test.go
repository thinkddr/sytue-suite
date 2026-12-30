// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

const cuerpoNumeros = 9

// numerados son, por página, los renglones que llevan número, contando desde el 0 los del texto.
func numerados(t *testing.T, d *Doc) [][]int {
	t.Helper()
	out := make([][]int, len(d.pages))
	for i := range d.pages {
		var texto, numeros []puesto
		for _, q := range textos(d, i) {
			if q.tam == cuerpoNumeros {
				numeros = append(numeros, q)
			} else {
				texto = append(texto, q)
			}
		}
		for _, n := range numeros {
			k := slices.IndexFunc(texto, func(q puesto) bool { return casi(q.y, n.y) && q.x > n.x && q.x < n.x+200 })
			if k < 0 {
				t.Fatalf("página %d: un número suelto en %v", i, n)
			}
			out[i] = append(out[i], k)
		}
	}
	return out
}

// TestLosNumerosDeLineaDelPDF: van al lado de su renglón, en cada página, y no cuenta lo que no es texto del
// cuerpo.
func TestLosNumerosDeLineaDelPDF(t *testing.T) {
	seguidos, deCinco := numeracion.LeerLineas("seguida 1 1"), numeracion.LeerLineas("pagina 5 1")
	con := func(l numeracion.Lineas, bs ...BloqueFlujo) *Doc {
		f := flujoDePrueba(hojaDePrueba, bs...)
		f.Secciones[0].Lineas = l
		d := nuevoFlujo(t, f)
		conforme(t, d)
		return d
	}
	sin := parrafoFlujo(1)
	sin.SinNumeros = true
	regla := BloqueFlujo{BloqueCuadro: BloqueCuadro{Regla: true}}
	tabla := BloqueFlujo{BloqueCuadro: BloqueCuadro{Tabla: &TablaCuadro{Columnas: []float64{1}, Filas: [][]CeldaCuadro{{{Bloques: []BloqueCuadro{parrafoFlujo(1).BloqueCuadro}}}}}}}
	for nombre, c := range map[string]struct {
		d      *Doc
		quiero [][]int
	}{
		"no los lleva":           {con(numeracion.Lineas{}, parrafoFlujo(2)), [][]int{nil}},
		"dos páginas":            {con(seguidos, parrafoFlujo(10)), [][]int{{0, 1, 2, 3, 4, 5, 6, 7}, {0, 1}}},
		"de cinco en cinco":      {con(deCinco, parrafoFlujo(14)), [][]int{{4}, {4}}},
		"uno sin números":        {con(seguidos, parrafoFlujo(1), sin, parrafoFlujo(1)), [][]int{{0, 2}}},
		"ni la raya ni la tabla": {con(seguidos, parrafoFlujo(1), regla, tabla, parrafoFlujo(1)), [][]int{{0, 2}}},
		"ni un cuadro":           {con(seguidos, parrafoFlujo(1), cajaFlujo(2, SinFlotar), parrafoFlujo(1)), [][]int{{0, 3}}},
	} {
		if hay := numerados(t, c.d); !slices.EqualFunc(hay, c.quiero, slices.Equal) {
			t.Errorf("%s: %v y no %v", nombre, hay, c.quiero)
		}
	}
	// Acaban a un cuarto de pulgada del texto y, en la segunda columna, a la mitad.
	d := con(seguidos, columnasFlujo(2, parrafoFlujo(4)))
	var numeros, texto []puesto
	for _, q := range textos(d, 0) {
		if q.tam == cuerpoNumeros {
			numeros = append(numeros, q)
		} else {
			texto = append(texto, q)
		}
	}
	if len(numeros) != 4 {
		t.Fatalf("en las columnas hay %d números", len(numeros))
	}
	for i, donde := range [4]float64{50 - 18, 50 - 18, 50 + 120 - 9, 50 + 120 - 9} { // la segunda columna empieza a 120
		if ancho := donde - numeros[i].x; ancho < 3 || ancho > 8 || !casi(numeros[i].y, texto[i].y) {
			t.Errorf("el %d.º está en %v, y su texto en %v", i+1, numeros[i], texto[i])
		}
	}
}
