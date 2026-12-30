// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import "slices"

// En qué páginas sale una hoja: sus medidas, los títulos que se repiten, los saltos puestos a mano
// y el tamaño. Lo usan el papel y la vista de saltos de página; el gemelo de la web es
// `sheets/paginas.ts`, atado por los vectores de `calcus-paginas.json`.

// Eje es una fila o una columna: su número en la hoja, lo que mide en puntos y dónde empieza,
// contado desde la esquina de la hoja (solo hace falta para lo que flota sobre ella).
type Eje struct {
	N      int
	Medida float64
	Ini    float64
}

// PaginaEje son las unidades de una página; las primeras Fijas son títulos repetidos.
type PaginaEje struct {
	Ejes  []Eje
	Fijas int
}

// AreaImpresa son las filas y columnas que se ven de un área, con su medida al 100 %.
type AreaImpresa struct{ Filas, Cols []Eje }

// Partir reparte las unidades en páginas de `util` puntos, y corta antes de cada salto. Las fijas
// van delante cuando la página empieza más allá de ellas, y si no dejan sitio no se repiten. Una
// unidad más larga que la página se corta.
func Partir(ejes, fijas []Eje, util float64, saltos []int) []PaginaEje {
	titulos := 0.0
	for _, f := range fijas {
		titulos += f.Medida
	}
	corta := func(i int) bool { // entre la anterior y esta; el salto puede ser de una oculta
		return slices.ContainsFunc(saltos, func(n int) bool { return n > ejes[i-1].N && n <= ejes[i].N })
	}
	var out []PaginaEje
	for i := 0; i < len(ejes); {
		var pag PaginaEje
		usado := 0.0
		if len(fijas) > 0 && ejes[i].N > fijas[len(fijas)-1].N && titulos < float64(util*0.8) {
			pag, usado = PaginaEje{slices.Clone(fijas), len(fijas)}, titulos
		}
		for ini := i; i < len(ejes) && (i == ini || usado+ejes[i].Medida <= util+0.01 && !corta(i)); i++ {
			e := ejes[i]
			e.Medida = min(e.Medida, util-usado)
			pag.Ejes, usado = append(pag.Ejes, e), usado+e.Medida
		}
		out = append(out, pag)
	}
	return out
}

// MedidasPapel son las de cada papel en mm, en vertical.
var MedidasPapel = map[string][2]float64{
	"": {210, 297}, "A3": {297, 420}, "A5": {148, 210}, "letter": {215.9, 279.4}, "legal": {215.9, 355.6},
}

// PuntosPorMm es un milímetro en puntos.
const PuntosPorMm = 72 / 25.4

// Papel es el que se imprime, en mm y ya girado, y sus márgenes. Unos que no dejan sitio son los
// de serie.
func (p *Impresion) Papel() (ancho, alto float64, margenes [4]float64) {
	t := MedidasPapel[p.Paper]
	if p.Landscape {
		t[0], t[1] = t[1], t[0]
	}
	m := p.Margenes()
	if t[0]-m[1]-m[3] < 40 || t[1]-m[0]-m[2] < 40 {
		m = MargenesDeSerie
	}
	return t[0], t[1], m
}

// util es lo que queda de la página entre los márgenes, en puntos.
func (p *Impresion) util() (ancho, alto float64) {
	w, h, m := p.Papel()
	return (w - m[1] - m[3]) * PuntosPorMm, (h - m[0] - m[2]) * PuntosPorMm
}

// AEscala son esos ejes a escala k.
func AEscala(ejes []Eje, k float64) []Eje {
	out := slices.Clone(ejes)
	for i := range out {
		out[i].Medida *= k
		out[i].Ini *= k
	}
	return out
}

// Escala es la que se pide o la mayor (sin pasar del 100 %) con la que todas las áreas caben en
// las páginas pedidas.
func (p *Impresion) Escala(areas []AreaImpresa, filasFijas, colsFijas []Eje) float64 {
	if p.Scale > 0 {
		return float64(p.Scale) / 100
	}
	ancho, alto := p.util()
	fitW, fitH := p.Ajuste()
	k := 1.0
	for _, a := range areas {
		k = encajar(k, a.Cols, colsFijas, ancho, fitW, p.ColBreaks)
		k = encajar(k, a.Filas, filasFijas, alto, fitH, p.RowBreaks)
	}
	return k
}

// encajar baja la escala hasta que el eje quepa en n páginas (0 = las que hagan falta), que como
// poco son las que hacen los saltos puestos a mano.
func encajar(k float64, ejes, fijas []Eje, util float64, n int, saltos []int) float64 {
	const minima = MinEscalaImpresion / 100.0
	if n <= 0 || len(ejes) == 0 {
		return k
	}
	for _, s := range saltos {
		if s > ejes[0].N && s <= ejes[len(ejes)-1].N {
			n++
		}
	}
	total := 0.0
	for _, e := range ejes {
		total += e.Medida
	}
	k = min(k, util*float64(n)/total)
	for k > minima && len(Partir(AEscala(ejes, k), AEscala(fijas, k), util, saltos)) > n {
		k *= 0.98
	}
	return max(k, minima)
}

// Paginas es cómo queda repartida una hoja: la escala y, por área, la primera y la última fila y
// columna de cada página, sin los títulos que se repiten.
type Paginas struct {
	Escala float64         `json:"escala"`
	Areas  []AreaEnPaginas `json:"areas"`
}

// AreaEnPaginas son los tramos de un área.
type AreaEnPaginas struct {
	Filas [][2]int `json:"filas"`
	Cols  [][2]int `json:"cols"`
}

// Paginar reparte las áreas en páginas.
func (p *Impresion) Paginar(areas []AreaImpresa, filasFijas, colsFijas []Eje) Paginas {
	k := p.Escala(areas, filasFijas, colsFijas)
	ancho, alto := p.util()
	tramos := func(ejes, fijas []Eje, util float64, saltos []int) (out [][2]int) {
		for _, x := range Partir(AEscala(ejes, k), AEscala(fijas, k), util, saltos) {
			out = append(out, [2]int{x.Ejes[x.Fijas].N, x.Ejes[len(x.Ejes)-1].N})
		}
		return out
	}
	out := Paginas{Escala: k}
	for _, a := range areas {
		out.Areas = append(out.Areas, AreaEnPaginas{tramos(a.Filas, filasFijas, alto, p.RowBreaks), tramos(a.Cols, colsFijas, ancho, p.ColBreaks)})
	}
	return out
}
