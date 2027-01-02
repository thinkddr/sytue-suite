// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

// TablaFija es una tabla de medidas exactas: una hoja de etiquetas o un sobre. No reparte nada según
// el texto: cada celda va donde dicen los anchos y los altos, desde los márgenes de su papel, y sin
// bordes. Lo que no cabe en una celda no se pinta, que caería en la de al lado.
type TablaFija struct {
	Folio  Folio
	Anchos []float64 // los de las columnas, en puntos
	// Altos son los de las filas de una página; con más filas que esas, la tabla sigue en otra.
	Altos []float64
	// Relleno es el de la celda, en puntos: arriba, derecha, abajo e izquierda.
	Relleno func(fila, col int) [4]float64
	Centrar bool // el texto de cada celda, en el centro a lo alto
	Filas   [][]Celda
}

// TablaFija escribe la tabla en sus propias páginas, sin número de página.
func (d *Doc) TablaFija(t TablaFija) {
	d.listas = nil
	if len(t.Filas) == 0 || len(t.Altos) == 0 || len(t.Anchos) == 0 {
		return
	}
	tabla := d.Abrir("Table")
	defer d.Cerrar()
	y := 0.0
	for i, fila := range t.Filas {
		k := i % len(t.Altos)
		if k == 0 {
			d.abrirFolio(t.Folio, "")
			d.cur.sinPie = true
			y = t.Folio.Alto - t.Folio.Arriba
		}
		tr := d.nuevo("TR", tabla, true)
		x := t.Folio.Izquierda
		for j, c := range fila[:min(len(fila), len(t.Anchos))] {
			d.celdaFija(d.nuevo("TD", tr, true), c, [4]float64{x, y, t.Anchos[j], t.Altos[k]}, t.Relleno(i, j), t.Centrar)
			x += t.Anchos[j]
		}
		y -= t.Altos[k]
	}
	d.y = 0 // lo siguiente, en otra página
}

// celdaFija pinta una celda en su caja: la x de la izquierda, la y de arriba, el ancho y el alto.
func (d *Doc) celdaFija(e *Elem, c Celda, caja, relleno [4]float64, centrar bool) {
	e.colSpan, e.rowSpan = 1, 1
	util := caja[2] - relleno[1] - relleno[3]
	alto := caja[3] - relleno[0] - relleno[2]
	if util <= 0 || alto <= 0 {
		return
	}
	cl := &celdaLay{e: e}
	d.maquetarCelda(cl, c.Bloques, util, alto)
	apretar(cl.items, alto)
	usado, n := 0.0, 0
	for _, it := range cl.items {
		if usado+it.alto > alto+0.5 && n > 0 {
			break // la primera línea va siempre
		}
		usado += it.alto
		n++
	}
	ysup := caja[1] - relleno[0]
	if centrar {
		ysup -= max(0, (alto-usado)/2)
	}
	d.dibujarItems(cl.items[:n], caja[0]+relleno[3], ysup, util)
}

// apretar junta las líneas cuando no caben, hasta el interlineado de un formulario: mejor una
// dirección apretada que sin su última línea.
func apretar(items []item, alto float64) {
	total := 0.0
	for _, it := range items {
		total += it.alto
	}
	if total <= alto {
		return
	}
	for i := range items {
		if it := &items[i]; it.img == nil {
			it.alto = max(it.tam*1.15, it.alto*alto/total)
		}
	}
}
