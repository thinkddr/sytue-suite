// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"slices"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// RELLENO RÁPIDO: la gemela de `packages/office/src/editor/sheets/rapido.ts`, con los mismos
// vectores (testdata/rapido.json). Allí está explicado; los nombres son los mismos.

// FilaRapida es una fila de la tabla: lo que hay al lado y lo ya escrito ("" = por rellenar).
type FilaRapida struct {
	Origen  []string
	Ejemplo string
}

// ZonaDeDatos es la zona en la que está una celda: crece mientras haya algo pegado a ella.
func ZonaDeDatos(hay func(c, f int) bool, c, f int) formula.Rect {
	z := formula.Rect{C1: c, R1: f, C2: c, R2: f}
	enFila := func(f int) bool {
		for i := max(0, z.C1-1); f >= 0 && i <= z.C2+1; i++ {
			if hay(i, f) {
				return true
			}
		}
		return false
	}
	enColumna := func(c int) bool {
		for i := max(0, z.R1-1); c >= 0 && i <= z.R2+1; i++ {
			if hay(c, i) {
				return true
			}
		}
		return false
	}
	for antes := (formula.Rect{C1: -1}); antes != z; {
		antes = z
		for enColumna(z.C1 - 1) {
			z.C1--
		}
		for enColumna(z.C2 + 1) {
			z.C2++
		}
		for enFila(z.R1 - 1) {
			z.R1--
		}
		for enFila(z.R2 + 1) {
			z.R2++
		}
	}
	return z
}

// ColumnasDeOrigen son las de la zona de las que se saca el patrón: las más cercanas a col.
func ColumnasDeOrigen(z formula.Rect, col int) []int {
	var out []int
	for c := z.C1; c <= z.C2; c++ {
		if c != col {
			out = append(out, c)
		}
	}
	lejos := func(c int) int { return max(c-col, col-c) }
	slices.SortStableFunc(out, func(a, b int) int { return lejos(a) - lejos(b) })
	out = out[:min(len(out), maxColumnasRapidas)]
	slices.Sort(out)
	return out
}

const (
	maxEjemplosRapidos = 8
	maxColumnasRapidas = 12
	maxLargoRapido     = 200
	maxCorte           = 8
	maxDesde           = 16
)

const separadoresRapidos = ",;:@-/._|("

// trozo es una pieza sacada de una columna; con `fijo`, un texto que se repite.
type trozo struct {
	fijo                             string
	col, modo, n, desde, largo, caja int
}

const (
	modosRapidos = 5 + len(separadoresRapidos)
	cajasRapidas = 5
)

var (
	costeModo = [modosRapidos]int{100, 105, 110, 130, 140, 120, 120, 120, 120, 120, 120, 120, 120, 120, 120}
	costeCaja = [cajasRapidas]int{0, 20, 25, 25, 35}
)

func esAlfanumerico(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

func partirRapido(texto string, modo int) []string {
	t := strings.TrimSpace(texto)
	if t == "" {
		return nil
	}
	// tramos son los trozos seguidos de letras que cumplen `es`.
	tramos := func(es func(rune) bool) []string {
		return strings.FieldsFunc(t, func(r rune) bool { return !es(r) })
	}
	switch modo {
	case 0:
		return []string{t}
	case 1:
		return strings.Fields(t)
	case 2:
		return tramos(func(r rune) bool { return esAlfanumerico(r) || unicode.IsMark(r) })
	case 3:
		return tramos(func(r rune) bool { return r >= '0' && r <= '9' })
	case 4:
		return tramos(func(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) })
	}
	sep := separadoresRapidos[modo-5 : modo-4]
	if !strings.Contains(t, sep) {
		return nil
	}
	if sep == "(" {
		t = strings.ReplaceAll(t, ")", "(")
	}
	out := strings.Split(t, sep)
	for i, x := range out {
		out[i] = strings.TrimSpace(x)
	}
	return out
}

func enCaja(t string, caja int) string {
	switch caja {
	case 1:
		r := []rune(strings.ToLower(t))
		if len(r) == 0 {
			return ""
		}
		return strings.ToUpper(string(r[:1])) + string(r[1:])
	case 2:
		return strings.ToUpper(t)
	case 3:
		return strings.ToLower(t)
	case 4:
		return buscar.Plegar(t)
	}
	return t
}

func (p trozo) valor(partes []string) string {
	i := p.n
	if i < 0 {
		i += len(partes)
	}
	if i < 0 || i >= len(partes) {
		return ""
	}
	t := partes[i]
	if p.largo > 0 {
		letras := []rune(t)
		d := p.desde
		if d < 0 {
			d += len(letras)
		}
		if d < 0 || d+p.largo > len(letras) {
			return ""
		}
		t = string(letras[d : d+p.largo])
	}
	return enCaja(t, p.caja)
}

func (p trozo) coste() int {
	if p.fijo != "" {
		n := len([]rune(p.fijo))
		if strings.ContainsFunc(p.fijo, esAlfanumerico) {
			return 200 + 100*n
		}
		return 40 + 10*n
	}
	c := costeModo[p.modo] + costeCaja[p.caja] + 3*p.col
	if p.n < 0 {
		c += 5 - 10*p.n
	} else {
		c += 10 * p.n
	}
	switch {
	case p.largo == 0:
	case p.desde == 0 && p.largo == 1:
		c += 60
	case p.desde == 0:
		c += 90 + 5*p.largo
	case p.desde < 0:
		c += 100 + 5*p.largo
	default:
		c += 130 + 5*p.largo + 2*p.desde
	}
	return c
}

// candidatoRapido es un trozo con lo que da en cada ejemplo.
type candidatoRapido struct {
	pieza   trozo
	valores []string
	coste   int
}

// candidatosRapidos son los trozos que salen en todos los ejemplos; de los que dan lo mismo,
// el más barato.
func candidatosRapidos(ejemplos []FilaRapida) []candidatoRapido {
	var out []candidatoRapido
	vistos := map[string]int{}
	probar := func(p trozo, partes [][]string) {
		valores := make([]string, len(ejemplos))
		for i, e := range ejemplos {
			v := p.valor(partes[i])
			if v == "" || !strings.Contains(e.Ejemplo, v) {
				return
			}
			valores[i] = v
		}
		clave := strings.Join(valores, "\x01")
		c := candidatoRapido{p, valores, p.coste()}
		if i, hay := vistos[clave]; !hay {
			vistos[clave] = len(out)
			out = append(out, c)
		} else if c.coste < out[i].coste {
			out[i] = c
		}
	}
	for col := range min(len(ejemplos[0].Origen), maxColumnasRapidas) {
		for modo := range modosRapidos {
			partes := make([][]string, len(ejemplos))
			for i, e := range ejemplos {
				if col < len(e.Origen) {
					partes[i] = partirRapido(e.Origen[col], modo)
				}
			}
			cuantos := len(partes[0])
			for i := range min(cuantos*2, 40) {
				n := i
				if i >= cuantos {
					n = cuantos - i - 1
				}
				trozosDe(trozo{col: col, modo: modo, n: n}, func(p trozo) { probar(p, partes) })
			}
		}
	}
	return out
}

// trozosDe son el trozo entero y sus cortes, en cada caja.
func trozosDe(p trozo, probar func(trozo)) {
	for caja := range cajasRapidas {
		p.caja, p.desde, p.largo = caja, 0, 0
		probar(p)
		if p.modo > 3 {
			continue
		}
		hasta := 1
		if caja == 0 { // el medio de una palabra, solo tal cual: son muchos
			hasta = maxDesde
		}
		for largo := 1; largo <= maxCorte; largo++ {
			p.largo, p.desde = largo, -largo
			probar(p)
			for p.desde = 0; p.desde < hasta; p.desde++ {
				probar(p)
			}
		}
	}
}

// estadoRapido es hasta dónde se ha escrito cada ejemplo, y cómo se llegó.
type estadoRapido struct {
	pos   []int
	coste int
	de    *estadoRapido
	pieza trozo
	hecho bool
}

// buscarReceta da la receta más barata que escribe todos los ejemplos; nil si no hay ninguna
// de fiar.
func buscarReceta(ejemplos []FilaRapida) []trozo {
	if slices.ContainsFunc(ejemplos, func(e FilaRapida) bool { return len([]rune(e.Ejemplo)) > maxLargoRapido }) {
		return nil
	}
	trozos := candidatosRapidos(ejemplos)
	if len(trozos) == 0 {
		return nil
	}
	estados := []*estadoRapido{{pos: make([]int, len(ejemplos))}}
	llegar := func(de *estadoRapido, p trozo, valores []string) {
		pos := make([]int, len(ejemplos))
		for i, e := range ejemplos {
			v := p.fijo
			if valores != nil {
				v = valores[i]
			}
			if !strings.HasPrefix(e.Ejemplo[de.pos[i]:], v) {
				return
			}
			pos[i] = de.pos[i] + len(v)
		}
		coste := de.coste + p.coste()
		i := slices.IndexFunc(estados, func(x *estadoRapido) bool { return slices.Equal(x.pos, pos) })
		if i < 0 {
			estados = append(estados, &estadoRapido{pos: pos, coste: coste, de: de, pieza: p})
		} else if coste < estados[i].coste {
			estados[i].coste, estados[i].de, estados[i].pieza = coste, de, p
		}
	}
	for {
		var actual *estadoRapido
		for _, x := range estados {
			if !x.hecho && (actual == nil || x.coste < actual.coste) {
				actual = x
			}
		}
		if actual == nil {
			return nil
		}
		actual.hecho = true
		if actual.fin(ejemplos) {
			return actual.receta(len(ejemplos))
		}
		for _, c := range trozos {
			llegar(actual, c.pieza, c.valores)
		}
		resto := ejemplos[0].Ejemplo[actual.pos[0]:]
		for i, r := range resto {
			llegar(actual, trozo{fijo: resto[:i+len(string(r))]}, nil)
		}
	}
}

func (e *estadoRapido) fin(ejemplos []FilaRapida) bool {
	for i, x := range ejemplos {
		if e.pos[i] != len(x.Ejemplo) {
			return false
		}
	}
	return true
}

func (e *estadoRapido) receta(ejemplos int) []trozo {
	var out []trozo
	for x := e; x.de != nil; x = x.de {
		out = append(out, x.pieza)
	}
	slices.Reverse(out)
	if !deFiar(out, ejemplos) {
		return nil
	}
	return out
}

// deFiar: con un solo ejemplo, unas letras fijas pegadas a otras sacadas de una palabra no
// dicen nada.
func deFiar(receta []trozo, ejemplos int) bool {
	if !slices.ContainsFunc(receta, func(p trozo) bool { return p.fijo == "" }) {
		return false
	}
	if ejemplos > 1 {
		return true
	}
	for i, p := range receta {
		if p.fijo != "" || p.largo == 0 {
			continue
		}
		if i > 0 {
			if r := []rune(receta[i-1].fijo); len(r) > 0 && esAlfanumerico(r[len(r)-1]) {
				return false
			}
		}
		if i+1 < len(receta) {
			if r := []rune(receta[i+1].fijo); len(r) > 0 && esAlfanumerico(r[0]) {
				return false
			}
		}
	}
	return true
}

// RellenoRapido es `rellenoRapido`: lo que va en cada fila por rellenar ("" donde ya hay algo
// o donde el patrón no da para esa fila); nil si no se ve un patrón o no queda nada que
// rellenar.
func RellenoRapido(filas []FilaRapida) []string {
	var ejemplos []FilaRapida
	for _, f := range filas {
		if f.Ejemplo != "" && len(ejemplos) < maxEjemplosRapidos {
			ejemplos = append(ejemplos, f)
		}
	}
	if len(ejemplos) == 0 {
		return nil
	}
	receta := buscarReceta(ejemplos)
	if receta == nil && len(ejemplos) > 1 && filas[0].Ejemplo != "" {
		receta = buscarReceta(ejemplos[1:])
	}
	if receta == nil {
		return nil
	}
	out, alguna := make([]string, len(filas)), false
	for i, f := range filas {
		if f.Ejemplo == "" {
			out[i] = aplicarReceta(receta, f.Origen)
			alguna = alguna || out[i] != ""
		}
	}
	if !alguna {
		return nil
	}
	return out
}

func aplicarReceta(receta []trozo, origen []string) string {
	var out strings.Builder
	for _, p := range receta {
		v := p.fijo
		if v == "" && p.col < len(origen) {
			v = p.valor(partirRapido(origen[p.col], p.modo))
		}
		if v == "" {
			return ""
		}
		out.WriteString(v)
	}
	return out.String()
}
