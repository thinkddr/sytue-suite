// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Las tablas de «Leer en una columna»: el ancho de cada columna sale de lo que llevan sus
// celdas, como en una página web. La que no cabe se desplaza dentro de su caja.

// Lo que se deja alrededor del texto de una celda, y desde qué ancho se parte una palabra, en em.
const (
	aireCeldaX = 0.5
	aireCeldaY = 0.35
	topePartir = 12
)

// celda es una de la tabla, con la fila y la columna en que empieza y cuántas ocupa.
type celda struct {
	b                    *motor.BloqueRefluido
	fila, col            int
	filas, columnas      int
	minimo, entero, alto float32
	piezas               []*pieza
}

// celdasDe reparte las de una tabla. Una que ocupa varias filas quita su sitio a las de abajo.
func celdasDe(filas []*motor.BloqueRefluido) (out []*celda, columnas int) {
	var hasta []int // por columna, la primera fila que tiene libre
	for f, tr := range filas {
		col := 0
		for i := range tr.Bloques {
			b := &tr.Bloques[i]
			for col < len(hasta) && hasta[col] > f {
				col++
			}
			c := &celda{b: b, fila: f, col: col, filas: min(max(b.Filas, 1), len(filas)-f), columnas: min(max(b.Columnas, 1), topeDeColumnas)}
			for k := range c.columnas {
				if col+k == len(hasta) {
					hasta = append(hasta, 0)
				}
				hasta[col+k] = f + c.filas
			}
			out = append(out, c)
		}
	}
	return out, len(hasta)
}

// topeDeColumnas es cuántas puede decir que ocupa una celda: lo dice el documento.
const topeDeColumnas = 100

func (q *maqueta) tabla(b *motor.BloqueRefluido, c contexto) {
	if c.tam == 1 {
		c.tam = letraMenor
	}
	var filas []*motor.BloqueRefluido
	var buscar func(bs []motor.BloqueRefluido)
	buscar = func(bs []motor.BloqueRefluido) {
		for i := range bs {
			switch x := &bs[i]; x.Tipo {
			case "TR":
				filas = append(filas, x)
			case "THead", "TBody", "TFoot":
				buscar(x.Bloques)
			default:
				q.bloque(x, c)
			}
		}
	}
	buscar(b.Bloques)
	celdas, columnas := celdasDe(filas)
	if columnas == 0 {
		return
	}
	for _, x := range celdas {
		x.minimo, x.entero = q.loQuePide(x.b, c)
		x.minimo += 2 * aireCeldaX * q.cuerpo
		x.entero += 2 * aireCeldaX * q.cuerpo
	}
	anchos := repartirColumnas(celdas, columnas, c.ancho-tema.Borde)
	q.signoAlLado()
	piezas, ancho, alto := q.rejilla(celdas, len(filas), anchos, c)
	if ancho > c.ancho+casiCabe {
		q.poner(&pieza{clase: piezaTabla, bloque: b, x: c.x, ancho: c.ancho, alto: alto, dentro: piezas, anchoDentro: ancho})
		return
	}
	q.separar()
	x := c.x
	if q.alReves {
		x += c.ancho - ancho
	}
	for _, z := range piezas {
		z.x += x
		z.y += q.y
	}
	q.piezas = append(q.piezas, piezas...)
	q.y += alto
}

// loQuePide es lo que ocupa una celda como poco, y lo que ocupa sin partir ningún renglón.
func (q *maqueta) loQuePide(b *motor.BloqueRefluido, c contexto) (minimo, entero float32) {
	if b.Tam != 0 {
		c.tam = min(max(b.Tam, tamMinimo), tamMaximo)
	}
	c.letra.titulo = c.letra.titulo || b.Tipo == "TH"
	if len(b.Trozos) > 0 {
		minimo, entero = q.m.anchoDe(leerTrozos(b.Trozos, c.letra, false, b.Tipo == "Code"), float32(c.tam)*q.cuerpo)
		minimo = min(minimo, topePartir*q.cuerpo)
	} else if slices.Contains(conDibujo, b.Tipo) {
		entero = float32(q.deLaHoja(b.Caja).Ancho) * pixelesPorPunto * q.cuerpo / cuerpoColumna
		minimo = min(entero, topePartir*q.cuerpo)
	}
	if b.Tipo == "LI" {
		s := q.sangriaDe([]motor.BloqueRefluido{*b})
		minimo, entero = minimo+s, entero+s
	}
	for i := range b.Bloques {
		m, e := q.loQuePide(&b.Bloques[i], c)
		minimo, entero = max(minimo, m), max(entero, e)
	}
	return minimo, entero
}

// repartirColumnas da a cada columna lo que piden sus celdas si caben todas; si no, lo que piden
// como poco y, de lo que sobre, su parte.
func repartirColumnas(celdas []*celda, columnas int, cabe float32) []float32 {
	minimos, enteros := make([]float32, columnas), make([]float32, columnas)
	orden := slices.Clone(celdas)
	slices.SortStableFunc(orden, func(a, b *celda) int { return a.columnas - b.columnas })
	for _, x := range orden {
		ensanchar(minimos[x.col:x.col+x.columnas], x.minimo)
		ensanchar(enteros[x.col:x.col+x.columnas], x.entero)
	}
	suma := func(xs []float32) (s float32) {
		for _, x := range xs {
			s += x
		}
		return s
	}
	total, poco := suma(enteros), suma(minimos)
	switch {
	case total <= cabe:
		return enteros
	case poco >= cabe:
		return minimos
	}
	for i := range minimos {
		minimos[i] += (enteros[i] - minimos[i]) * (cabe - poco) / (total - poco)
	}
	return minimos
}

// ensanchar reparte entre esas columnas lo que les falte para medir eso.
func ensanchar(columnas []float32, ancho float32) {
	falta := ancho
	for _, x := range columnas {
		falta -= x
	}
	for i := range columnas {
		columnas[i] += max(falta, 0) / float32(len(columnas))
	}
}

// rejilla coloca las celdas, desde su propia esquina.
func (q *maqueta) rejilla(celdas []*celda, filas int, anchos []float32, c contexto) (out []*pieza, ancho, alto float32) {
	xs := acumular(anchos)
	ancho = xs[len(anchos)]
	aireX, aireY := aireCeldaX*q.cuerpo, aireCeldaY*q.cuerpo
	altos := make([]float32, filas)
	for _, x := range celdas {
		dentro := maqueta{m: q.m, cuerpo: q.cuerpo, alReves: q.alReves, deLaHoja: q.deLaHoja}
		k := c
		k.x, k.ancho = 0, max(xs[x.col+x.columnas]-xs[x.col]-2*aireX, 1)
		if x.b.Tam != 0 {
			k.tam = min(max(x.b.Tam, tamMinimo), tamMaximo)
		}
		k.letra.titulo = k.letra.titulo || x.b.Tipo == "TH"
		dentro.sencillo(x.b, k)
		x.piezas, x.alto = dentro.piezas, dentro.y+2*aireY
	}
	// Primero las de una fila; las que ocupan varias, lo que falte.
	porFilas := slices.Clone(celdas)
	slices.SortStableFunc(porFilas, func(a, b *celda) int { return a.filas - b.filas })
	for _, x := range porFilas {
		ensanchar(altos[x.fila:x.fila+x.filas], x.alto)
	}
	ys := acumular(altos)
	for _, x := range celdas {
		w, h := xs[x.col+x.columnas]-xs[x.col], ys[x.fila+x.filas]-ys[x.fila]
		izq := xs[x.col]
		if q.alReves {
			izq = ancho - izq - w
		}
		clase := piezaCelda
		if x.b.Tipo == "TH" {
			clase = piezaCabecera
		}
		// Un borde de más: el de una celda cae encima del de la de al lado.
		out = append(out, &pieza{clase: clase, x: izq, y: ys[x.fila], ancho: w + tema.Borde, alto: h + tema.Borde})
		for i, z := range x.piezas {
			z.x += izq + aireX
			z.y += ys[x.fila] + aireY
			z.alLado = z.alLado || i == 0 && x.col > 0
			out = append(out, z)
		}
	}
	return out, ancho + tema.Borde, ys[filas] + tema.Borde
}

// acumular son las sumas desde el principio, con el cero delante.
func acumular(xs []float32) []float32 {
	out := make([]float32, len(xs)+1)
	for i, x := range xs {
		out[i+1] = out[i] + x
	}
	return out
}
