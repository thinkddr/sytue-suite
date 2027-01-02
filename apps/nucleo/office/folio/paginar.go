// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package folio reparte un documento en páginas: en qué hoja cae cada renglón. Es PURO: recibe lo
// que mide el documento de corrido, sin cortes, y dice qué renglones empiezan página, cuánto bajan y
// dónde queda cada hoja. Quien lo llama mide y pinta. En la web es `canvas/paginar.ts`, con los
// mismos vectores (`packages/office/test/vectores/paginado.json`).
//
// Las reglas son las de Word: un párrafo no deja un renglón suelto ni al pie ni en cabeza, un título
// va con lo que titula, una fila cambia de página entera si cabe en una, y las notas al pie van en la
// página de su llamada, donde por eso cabe menos texto. Lo que no se puede partir y no cabe en una
// hoja, la alarga.
package folio

import (
	"math"
	"slices"
)

// Salto es dónde empieza lo que abre página.
type Salto string

// En la que toque, o en la siguiente impar o par.
const (
	EnPagina Salto = "pagina"
	EnImpar  Salto = "impar"
	EnPar    Salto = "par"
)

// Margenes son los de arriba y abajo de una página.
type Margenes struct{ Arriba, Abajo float64 }

// Hoja es el papel de una sección: su alto y sus márgenes.
type Hoja struct {
	Margenes
	Alto float64
	// Primera y Par son los de su primera página y los de las pares, si su encabezado o su pie
	// abultan otra cosa.
	Primera, Par *Margenes
	// Desde es el número con el que empieza; nil, sigue la cuenta de la anterior.
	Desde *int
}

// Renglon es uno de un tramo, con las notas al pie que se citan en él (por su índice).
type Renglon struct {
	Y, Y2 float64
	Notas []int
}

// Tramo es lo que se reparte, de arriba abajo: un párrafo, un título, una imagen o una fila.
type Tramo struct {
	Y, Y2 float64
	Notas []int // las que se citan en él
	// Renglones son los suyos; sin ellos no se parte. Se piden solo si no cabe entero.
	Renglones func() []Renglon
	// Celdas son las de una fila, cada una con sus tramos: se parte si no cabe en una página.
	Celdas [][]Tramo
	// Salto, si no es "", dice que empieza página.
	Salto Salto
	// Hoja es la sección que empieza (índice en las hojas); 0, ninguna. Va con un salto.
	Hoja int
	// Unido dice que no se queda al pie sin lo que le sigue: un título.
	Unido bool
	// Sueltas dice que, si se parte, puede dejar un renglón solo al pie o en cabeza.
	Sueltas bool
	// Cabecera es lo que ocupan las filas de título que se repiten encima, si empieza página.
	Cabecera float64
}

// Corte es un renglón que empieza página.
type Corte struct {
	// Ruta es el tramo; dentro de una fila partida, la fila, la celda y el tramo.
	Ruta    []int
	Renglon int
	// Baja es lo que baja, y con él todo lo que va detrás.
	Baja float64
	// Pagina es la que empieza; la primera es la 0.
	Pagina int
}

// Pagina es una hoja ya colocada.
type Pagina struct {
	Margenes
	Y, Alto float64
	Hoja    int
	Numero  int // el que le toca
	// Primera dice que lo es de su sección, y Blanca, que se salta para que la siguiente sea impar
	// o par: no lleva nada.
	Primera, Blanca bool
	// Notas son las suyas al pie, y YNotas, dónde empieza la primera.
	Notas  []int
	YNotas float64
}

// Fila es una partida, por su ruta, y lo que crece al partirse.
type Fila struct {
	Ruta  []int
	Crece float64
}

// Paginado es el reparto.
type Paginado struct {
	Cortes  []Corte
	Paginas []Pagina
	Filas   []Fila
}

// RayaDeNotas es lo que ocupa la que separa las notas del texto, con su aire.
const RayaDeNotas = 17

// holgura es lo que puede asomar un renglón sin que cuente: los redondeos de quien mide.
const holgura = 0.5

// hilo es por dónde va un hilo de texto: el del documento o el de una celda.
type hilo struct {
	pagina int
	baja   float64 // lo que ha bajado hasta aquí
	// algo dice si en la página ya hay algo suyo: lo que no cabe solo cambia de página si lo hay.
	algo bool
}

type reparto struct {
	Paginado
	hojas      []Hoja
	altoDeNota []float64
	hueco      float64
}

// Paginar reparte los tramos en páginas. Las hojas son una por sección (al menos una), altoDeNota lo
// que mide cada nota al pie y hueco lo que separa dos hojas.
func Paginar(tramos []Tramo, hojas []Hoja, altoDeNota []float64, hueco float64) Paginado {
	r := &reparto{hojas: hojas, altoDeNota: altoDeNota, hueco: hueco}
	r.Paginas = []Pagina{r.vestir(nil, 0, 0)}
	r.fluir(tramos, &hilo{}, nil)
	for i := range r.Paginas {
		p := &r.Paginas[i]
		p.YNotas = r.fondo(p, nil)
		if len(p.Notas) > 0 {
			p.YNotas += RayaDeNotas
		}
	}
	return r.Paginado
}

func (r *reparto) vestir(antes *Pagina, hoja int, y float64) Pagina {
	h := &r.hojas[hoja]
	// Detrás de una en blanco que ya era de la suya (el documento empieza en par), también.
	p := Pagina{Y: y, Alto: h.Alto, Hoja: hoja, Numero: 1, Margenes: h.Margenes}
	p.Primera = antes == nil || antes.Hoja != hoja || (antes.Blanca && antes.Primera)
	if antes != nil {
		p.Numero = antes.Numero + 1
	}
	if p.Primera && h.Desde != nil {
		p.Numero = *h.Desde
	}
	switch {
	case p.Primera && h.Primera != nil:
		p.Margenes = *h.Primera
	case p.Numero%2 == 0 && h.Par != nil:
		p.Margenes = *h.Par
	}
	return p
}

func (r *reparto) suma(notas, mas []int) float64 {
	if len(notas)+len(mas) == 0 {
		return 0
	}
	s := float64(RayaDeNotas)
	for _, lista := range [2][]int{notas, mas} {
		for _, n := range lista {
			if n >= 0 && n < len(r.altoDeNota) {
				s += r.altoDeNota[n]
			}
		}
	}
	return s
}

// fondo es hasta dónde llega el texto de una página que además llevara esas notas.
func (r *reparto) fondo(p *Pagina, mas []int) float64 {
	return p.Y + p.Alto - p.Abajo - r.suma(p.Notas, mas)
}

func (r *reparto) cabe(h *hilo, y2 float64, notas []int) bool {
	return y2+h.baja <= r.fondo(&r.Paginas[h.pagina], notas)+holgura
}

func (r *reparto) pasar(h *hilo, hoja int) {
	h.pagina++
	h.algo = false
	if h.pagina < len(r.Paginas) {
		return // la abrió otra celda de la misma fila
	}
	p := &r.Paginas[h.pagina-1]
	r.Paginas = append(r.Paginas, r.vestir(p, hoja, p.Y+p.Alto+r.hueco))
}

// saltar empieza página, en la sección que toque; si hace falta, se salta una.
func (r *reparto) saltar(h *hilo, salto Salto, hoja int) {
	var antes *Pagina
	if h.algo {
		p := r.Paginas[h.pagina]
		antes = &p
		r.pasar(h, hoja)
	} else {
		if h.pagina > 0 {
			p := r.Paginas[h.pagina-1]
			antes = &p
		}
		r.Paginas[h.pagina] = r.vestir(antes, hoja, r.Paginas[h.pagina].Y)
	}
	if salto == EnPagina {
		return
	}
	p := r.Paginas[h.pagina]
	// Una sección que vuelve a contar elige su número: lo que manda es la cara de la hoja.
	par := p.Numero%2 == 0
	if r.hojas[hoja].Desde != nil {
		par = h.pagina%2 == 1
	}
	if par == (salto == EnPar) {
		return
	}
	suya := hoja
	if antes != nil {
		suya = antes.Hoja
	}
	r.Paginas[h.pagina] = r.vestir(antes, suya, p.Y)
	r.Paginas[h.pagina].Blanca = true
	r.pasar(h, hoja)
}

func (r *reparto) poner(h *hilo, y2 float64, notas []int) {
	p := &r.Paginas[h.pagina]
	falta := y2 + h.baja - r.fondo(p, notas)
	p.Notas = append(p.Notas, notas...)
	h.algo = true
	if falta > holgura && h.pagina == len(r.Paginas)-1 {
		p.Alto += falta
	}
}

// cortar lleva el renglón a la cabeza de la página del hilo.
func (r *reparto) cortar(h *hilo, ruta []int, renglon int, y, cabecera float64) {
	p := &r.Paginas[h.pagina]
	baja := p.Y + p.Arriba + cabecera - y - h.baja
	if math.Abs(baja) < 0.01 {
		return
	}
	r.Cortes = append(r.Cortes, Corte{Ruta: ruta, Renglon: renglon, Baja: baja, Pagina: h.pagina})
	h.baja += baja
}

func con(ruta []int, i int) []int { return append(slices.Clone(ruta), i) }

func (r *reparto) fluir(lista []Tramo, h *hilo, ruta []int) {
	primero := 0 // el tramo con el que empieza la página
	for i := 0; i < len(lista); i++ {
		t := &lista[i]
		if t.Salto != "" {
			hoja := t.Hoja
			if hoja == 0 {
				hoja = r.Paginas[h.pagina].Hoja
			}
			r.saltar(h, t.Salto, hoja)
			r.cortar(h, con(ruta, i), 0, t.Y, 0)
			primero = i
		}
		if r.cabe(h, t.Y2, t.Notas) {
			r.poner(h, t.Y2, t.Notas)
			continue
		}
		actual := &r.Paginas[h.pagina]
		util := r.hojas[actual.Hoja].Alto - actual.Arriba - actual.Abajo - t.Cabecera
		if t.Celdas != nil && t.Y2-t.Y > util {
			r.partirFila(t, h, con(ruta, i))
			primero = i
			continue
		}
		var rs []Renglon
		if t.Renglones != nil {
			rs = t.Renglones()
		}
		minimo := t.minimo()
		n := r.quedan(rs, 0, minimo, h)
		if n < minimo {
			// Entero a la página siguiente, con los títulos que lo encabezan; si ya la empieza, se queda.
			j := i
			for j-1 > primero && lista[j-1].Unido {
				j--
			}
			if h.algo && (j != i || primero != i) {
				r.devolver(h, lista[j:i])
				r.pasar(h, r.Paginas[h.pagina].Hoja)
				r.cortar(h, con(ruta, j), 0, lista[j].Y, lista[j].Cabecera)
				primero = j
				i = j - 1
				continue
			}
			n = max(1, n)
		}
		if len(rs) == 0 {
			r.poner(h, t.Y2, t.Notas)
			continue
		}
		if r.partir(rs, n, minimo, h, con(ruta, i)) {
			primero = i
		}
	}
}

// devolver quita de la página las notas de los tramos que se van a la siguiente.
func (r *reparto) devolver(h *hilo, lista []Tramo) {
	n := 0
	for _, t := range lista {
		n += len(t.Notas)
	}
	p := &r.Paginas[h.pagina]
	p.Notas = p.Notas[:max(len(p.Notas)-n, 0)]
}

// partir reparte los renglones de un párrafo, los n primeros en esta página, y dice si ha cortado.
func (r *reparto) partir(rs []Renglon, n, minimo int, h *hilo, ruta []int) bool {
	for de := 0; ; {
		for _, x := range rs[de : de+n] {
			r.poner(h, x.Y2, x.Notas)
		}
		de += n
		if de >= len(rs) {
			return de > n
		}
		r.pasar(h, r.Paginas[h.pagina].Hoja)
		r.cortar(h, ruta, de, rs[de].Y, 0)
		n = max(1, r.quedan(rs, de, minimo, h))
	}
}

// minimo son los renglones que un párrafo deja juntos a cada lado de un corte.
func (t *Tramo) minimo() int {
	if t.Sueltas {
		return 1
	}
	return 2
}

// quedan son cuántos renglones desde `de` se quedan en la página, con al menos minimo para la que sigue.
func (r *reparto) quedan(rs []Renglon, de, minimo int, h *hilo) int {
	var notas []int
	k := de
	for ; k < len(rs); k++ {
		notas = append(notas, rs[k].Notas...)
		if !r.cabe(h, rs[k].Y2, notas) {
			break
		}
	}
	if k == len(rs) {
		return k - de
	}
	return min(k, len(rs)-minimo) - de
}

// partirFila parte una fila que no cabe en ninguna página: cada celda sigue por su cuenta, y crece la
// más larga.
func (r *reparto) partirFila(t *Tramo, h *hilo, ruta []int) {
	pie := func(c []Tramo) float64 {
		if len(c) == 0 {
			return t.Y
		}
		return c[len(c)-1].Y2
	}
	abajo := math.Inf(-1)
	for _, c := range t.Celdas {
		abajo = max(abajo, pie(c))
	}
	relleno := t.Y2 - abajo
	y2, pagina := t.Y2+h.baja, h.pagina
	for j, c := range t.Celdas {
		suyo := *h
		r.fluir(c, &suyo, con(ruta, j))
		y2 = max(y2, pie(c)+suyo.baja+relleno)
		pagina = max(pagina, suyo.pagina)
	}
	r.Filas = append(r.Filas, Fila{Ruta: ruta, Crece: y2 - t.Y2 - h.baja})
	*h = hilo{pagina: pagina, baja: y2 - t.Y2, algo: true}
}
