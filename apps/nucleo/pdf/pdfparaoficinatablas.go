// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// Las tablas que se llevan a Word o a Excel: además de lo que dice cada celda, los anchos de las
// columnas, los bordes, el color de fondo y cómo va alineado el texto dentro.

// celdaPuesta es una con su sitio en la rejilla.
type celdaPuesta struct {
	z    *piezaDePagina
	f, c int
	caja [4]float64
}

// repartirEnCeldas mete en las suyas los renglones que un mismo texto pinta a través de varias, como
// las cifras seguidas de una fila.
func (o *lectorDeOficina) repartirEnCeldas() {
	l := o.l
	for _, t := range l.piezas {
		if t.tipo != etTabla {
			continue
		}
		var partes []parteDeCelda
		for _, f := range t.hijos {
			for _, x := range f.hijos {
				partes = append(partes, sacarLoQueCruza(t, x, x.caja)...)
			}
		}
		l.piezas = slices.DeleteFunc(slices.Clone(l.piezas), func(z *piezaDePagina) bool {
			if z == t || len(z.renglones) == 0 || len(z.hijos) > 0 || !centradaEn(t.caja, z.caja) {
				return false
			}
			var suyas []parteDeCelda
			for _, r := range z.renglones {
				ps := partirEnCeldas(t, r)
				if ps == nil {
					return false
				}
				suyas = append(suyas, ps...)
			}
			partes = append(partes, suyas...)
			return true
		})
		for _, p := range partes {
			x := p.celda
			if len(x.hijos) > 0 {
				x.hijos = append(slices.Clip(x.hijos), l.parrafo([]*renglonDeTexto{p.renglon}, -1))
			} else {
				x.renglones = append(slices.Clip(x.renglones), p.renglon)
			}
			slices.SortStableFunc(x.renglones, porDondeSeLeen)
			slices.SortStableFunc(x.hijos, func(a, b *piezaDePagina) int {
				if len(a.renglones) > 0 && len(b.renglones) > 0 {
					return porDondeSeLeen(a.renglones[0], b.renglones[0])
				}
				return cmp.Compare(b.caja[3], a.caja[3])
			})
		}
	}
}

func porDondeSeLeen(a, b *renglonDeTexto) int {
	if math.Abs(a.b-b.b) > 0.3*min(a.em, b.em) {
		return cmp.Compare(b.b, a.b)
	}
	return cmp.Compare(a.a, b.a)
}

// sacarLoQueCruza parte los renglones de una celda que empiezan o que siguen en la de al lado, y da
// los trozos.
func sacarLoQueCruza(t, x *piezaDePagina, celda [4]float64) []parteDeCelda {
	var out []parteDeCelda
	var quedan []*renglonDeTexto
	for _, r := range x.renglones {
		if ps := partirEnCeldas(t, r); (r.a < celda[0]-0.2*r.em || r.hasta > celda[2]+0.2*r.em) && len(ps) > 1 {
			out = append(out, ps...)
			continue
		}
		quedan = append(quedan, r)
	}
	if len(quedan) < len(x.renglones) {
		x.renglones, x.suyo = quedan, nil
		if x.tipo != etCelda && x.tipo != etCabecera && len(quedan) > 0 {
			x.caja = [4]float64{x.caja[0], quedan[len(quedan)-1].b, x.caja[2], x.caja[3]}
		}
	}
	for _, h := range x.hijos {
		if h.tipo == etParrafo {
			out = append(out, sacarLoQueCruza(t, h, celda)...)
		}
	}
	x.hijos = slices.DeleteFunc(slices.Clone(x.hijos), func(h *piezaDePagina) bool {
		return h.tipo == etParrafo && len(h.renglones) == 0 && len(h.hijos) == 0
	})
	return out
}

type parteDeCelda struct {
	celda   *piezaDePagina
	renglon *renglonDeTexto
}

// partirEnCeldas parte un renglón por las celdas que cruza. Si el corte cae en una palabra, va entero
// en la que más ocupa, como un rótulo que se sale de la suya; nil, si queda algo fuera de todas.
func partirEnCeldas(t *piezaDePagina, r *renglonDeTexto) []parteDeCelda {
	var fila []*piezaDePagina
	alto := r.b + 0.25*r.em
	for _, f := range t.hijos {
		for _, x := range f.hijos {
			if x.caja[1] <= alto && alto < x.caja[3] {
				fila = append(fila, x)
			}
		}
	}
	donde := func(a float64) int {
		return slices.IndexFunc(fila, func(x *piezaDePagina) bool { return x.caja[0] <= a && a < x.caja[2] })
	}
	// De cada letra, dónde empieza y dónde acaba lo que pinta: su avance puede llevar el hueco.
	desde, hasta := make([]float64, len(r.letras)), make([]float64, len(r.letras))
	en := r.a
	for i, l := range r.letras {
		desde[i], hasta[i] = en, en+min(l.ancho, l.mil/1000*r.em)
		en += l.ancho + l.tras
	}
	var out []parteDeCelda
	for i := 0; i < len(r.letras); {
		if r.letras[i].esEspacio() {
			i++
			continue
		}
		c := donde((desde[i] + hasta[i]) / 2)
		if c < 0 {
			return nil
		}
		n, j := i, i+1 // n es la última que se ve
		for ; j < len(r.letras) && (r.letras[j].esEspacio() || donde((desde[j]+hasta[j])/2) == c); j++ {
			if !r.letras[j].esEspacio() {
				n = j
			}
		}
		if j < len(r.letras) && desde[j]-hasta[n] < 0.1*r.em {
			mas := slices.MaxFunc(fila, func(p, q *piezaDePagina) int {
				return cmp.Compare(min(p.caja[2], r.hasta)-max(p.caja[0], r.a), min(q.caja[2], r.hasta)-max(q.caja[0], r.a))
			})
			return []parteDeCelda{{mas, r}}
		}
		x := *r
		x.letras, x.a, x.hasta, x.sigue = slices.Clone(r.letras[i:n+1]), desde[i], hasta[n], saltoDuro
		x.letras[n-i].tras = 0
		x.dominante = estiloDominante(x.letras)
		out = append(out, parteDeCelda{fila[c], &x})
		i = j
	}
	return out
}

func (o *lectorDeOficina) tabla(z *piezaDePagina) []pdfoficina.Pieza {
	z = conSusFilas(z)
	celdas, columnas := enRejilla(z)
	if columnas == 0 {
		return nil
	}
	o.ajustarFilas(z, celdas)
	o.ajustarColumnas(z, celdas, columnas)
	izq, der := bordesDeColumnas(celdas, columnas)
	t := pdfoficina.Pieza{Clase: pdfoficina.Tabla, Caja: o.enHoja(z.caja), Filas: make([]pdfoficina.Fila, len(z.hijos))}
	for c := range columnas {
		hasta := der
		if c+1 < columnas {
			hasta = izq[c+1]
		}
		t.Anchos = append(t.Anchos, aDosCifras(hasta-izq[c]))
	}
	columna := o.columnaDe(z.caja)
	t.Columna = [2]float64{aDosCifras(columna[0] - o.l.ancho[0]), aDosCifras(columna[1] - o.l.ancho[0])}
	for f, fila := range z.hijos {
		t.Filas[f].Titulo = len(fila.hijos) > 0 && !slices.ContainsFunc(fila.hijos, func(x *piezaDePagina) bool { return x.tipo != etCabecera })
	}
	out := []pdfoficina.Pieza{t}
	for i := range celdas {
		x := &celdas[i]
		c := pdfoficina.Celda{Columna: x.c, Filas: max(1, x.z.filas), Columnas: max(1, x.z.columnas), Caja: o.enHoja(x.caja)}
		c.Fondo = o.colorEn(x.caja)
		c.Bordes = o.bordesDeCelda(x.caja)
		// Un texto cruzado, como el de una marca de agua, no es de la celda en la que cae.
		for _, p := range o.textoDeCelda(x, celdas) {
			if p.Cruzada() {
				out = append(out, p)
			} else {
				c.Piezas = append(c.Piezas, p)
			}
		}
		c.Vertical = enVertical(c)
		fila := &t.Filas[x.f]
		fila.Celdas = append(fila.Celdas, c)
		if c.Filas == 1 {
			fila.Alto = max(fila.Alto, c.Caja.Alto())
		}
		out[0].Caja[1], out[0].Caja[3] = min(out[0].Caja[1], c.Caja[1]), max(out[0].Caja[3], c.Caja[3])
	}
	o.usarLasDe(z.caja)
	return out
}

// conSusFilas parte las filas de una tabla que solo separa con rayas unas cuantas: donde una columna
// lleva varias cifras, una debajo de otra, cada una es la de su fila.
func conSusFilas(z *piezaDePagina) *piezaDePagina {
	out := *z
	out.hijos = nil
	tapadas := 0 // las filas que aún ocupa una celda de más arriba
	for _, fila := range z.hijos {
		alta := 1
		for _, x := range fila.hijos {
			alta = max(alta, x.filas)
		}
		var partidas []*piezaDePagina
		if alta == 1 && tapadas == 0 {
			partidas = partirFila(fila)
		}
		if tapadas = max(tapadas-1, alta-1); partidas == nil {
			partidas = []*piezaDePagina{fila}
		}
		out.hijos = append(out.hijos, partidas...)
	}
	return &out
}

func partirFila(fila *piezaDePagina) []*piezaDePagina {
	celdas := make([][]*renglonDeTexto, len(fila.hijos))
	var marcan []*renglonDeTexto // la columna de cifras más larga
	for i, x := range fila.hijos {
		rs, ok := renglonesDeCelda(x)
		if !ok {
			return nil
		}
		celdas[i] = rs
		if len(rs) > max(1, len(marcan)) && !slices.ContainsFunc(rs, func(r *renglonDeTexto) bool { return !soloCifras(r) }) {
			marcan = rs
		}
	}
	if len(marcan) < 2 {
		return nil
	}
	out := make([]*piezaDePagina, len(marcan))
	for n := range out {
		f := *fila
		f.hijos = make([]*piezaDePagina, len(fila.hijos))
		arriba, abajo := math.Inf(1), math.Inf(-1)
		if n > 0 {
			arriba = entreRenglones(marcan[n-1], marcan[n])
		}
		if n+1 < len(marcan) {
			abajo = entreRenglones(marcan[n], marcan[n+1])
		}
		for i, x := range fila.hijos {
			c := *x
			c.hijos, c.renglones, c.suyo = nil, nil, nil
			c.caja[1], c.caja[3] = max(c.caja[1], abajo), min(c.caja[3], arriba)
			for _, r := range celdas[i] {
				if m := r.b + 0.25*r.em; m < arriba && m >= abajo {
					c.renglones = append(c.renglones, r)
				}
			}
			f.hijos[i] = &c
		}
		if n > 0 { // la cabecera es, como mucho, la primera
			for _, c := range f.hijos {
				c.tipo = etCelda
			}
		}
		out[n] = &f
	}
	return out
}

func entreRenglones(a, b *renglonDeTexto) float64 {
	return (a.b - emBajoLaBase*a.em + b.b + emSobreLaBase*b.em) / 2
}

// renglonesDeCelda son los suyos, de arriba abajo, si no lleva más que texto.
func renglonesDeCelda(x *piezaDePagina) ([]*renglonDeTexto, bool) {
	out := slices.Clone(x.renglones)
	for _, h := range x.hijos {
		if h.tipo != etParrafo || len(h.hijos) > 0 || h.conPunto {
			return nil, false
		}
		out = append(out, h.renglones...)
	}
	slices.SortStableFunc(out, func(a, b *renglonDeTexto) int { return cmp.Compare(b.b, a.b) })
	return out, true
}

// enRejilla dice en qué columna empieza cada celda: la primera que dejan libre las de encima.
func enRejilla(z *piezaDePagina) (celdas []celdaPuesta, columnas int) {
	hasta := map[int]int{} // de cada columna, la primera fila que queda libre
	for f, fila := range z.hijos {
		c := 0
		for _, x := range fila.hijos {
			for hasta[c] > f {
				c++
			}
			celdas = append(celdas, celdaPuesta{z: x, f: f, c: c, caja: x.caja})
			for range max(1, x.columnas) {
				hasta[c] = f + max(1, x.filas)
				c++
			}
			columnas = max(columnas, c)
		}
	}
	return celdas, columnas
}

// ajustarFilas lleva el límite entre dos filas que no se tocan —las de una tabla sin rayas solo
// miden lo que su texto— a la raya que hay entre las dos, o a la mitad.
func (o *lectorDeOficina) ajustarFilas(z *piezaDePagina, celdas []celdaPuesta) {
	n := len(z.hijos)
	arriba, abajo := make([]float64, n+1), make([]float64, n+1)
	for i := range arriba {
		arriba[i], abajo[i] = math.Inf(-1), math.Inf(1)
	}
	for _, x := range celdas {
		ult := min(n, x.f+max(1, x.z.filas))
		arriba[x.f], abajo[ult-1] = max(arriba[x.f], x.caja[3]), min(abajo[ult-1], x.caja[1])
	}
	limite := make([]float64, n+1)
	for f := range limite {
		alto, bajo := arriba[0]+rayasCerca*3, arriba[0]
		switch {
		case f == n:
			alto, bajo = abajo[n-1], abajo[n-1]-rayasCerca*3
		case f > 0:
			alto, bajo = abajo[f-1], arriba[f]
		}
		if math.IsInf(alto-bajo, 0) || math.IsNaN(alto-bajo) || alto-bajo < 0.5 {
			limite[f] = math.NaN()
			continue
		}
		limite[f] = (alto + bajo) / 2
		switch f {
		case 0:
			limite[f] = arriba[0]
		case n:
			limite[f] = abajo[n-1]
		}
		medio := (z.caja[0] + z.caja[2]) / 2
		techo, suelo := alto+1, bajo-1
		for _, r := range o.rayas {
			if !r.vertical && r.fijo > suelo && r.fijo < techo && r.desde < medio && r.hasta > medio {
				limite[f] = r.fijo
			}
		}
	}
	for i := range celdas {
		x := &celdas[i]
		if y := limite[x.f]; !math.IsNaN(y) {
			x.caja[3] = y
		}
		if y := limite[min(n, x.f+max(1, x.z.filas))]; !math.IsNaN(y) {
			x.caja[1] = y
		}
	}
}

// aireDeColumna es lo que se deja, como mucho, tras la última de una tabla sin rayas.
const aireDeColumna = 6.0

// ajustarColumnas lleva el límite entre dos columnas que nada separa a la mitad de su hueco, o al
// borde del color que lleve una detrás: si solo miden lo que su texto, con otra letra ya no cabe.
func (o *lectorDeOficina) ajustarColumnas(z *piezaDePagina, celdas []celdaPuesta, columnas int) {
	acaba, empieza := make([]float64, columnas+1), make([]float64, columnas+1)
	for i := range acaba {
		acaba[i], empieza[i] = math.Inf(-1), math.Inf(1)
	}
	for _, x := range celdas {
		if desde, hasta := loQueOcupa(o.l, x.z); desde <= hasta {
			k := min(columnas, x.c+max(1, x.z.columnas))
			empieza[x.c], acaba[k] = min(empieza[x.c], desde), max(acaba[k], hasta)
		}
	}
	izq, der := bordesDeColumnas(celdas, columnas)
	lados := append(slices.Clone(izq), der)
	nuevos, aire := slices.Clone(lados), aireDeColumna
	for k := 1; k <= columnas; k++ {
		a, b := acaba[k], empieza[k]
		if k == columnas {
			b = max(der, min(a+aire, o.l.ancho[2]))
		}
		if math.IsInf(a, 0) || math.IsInf(b, 0) || b-a < 0.5 || o.hayRaya(z, lados[k]) {
			continue
		}
		if k < columnas {
			aire = min(aire, (b-a)/2)
			nuevos[k] = (a + b) / 2
		} else {
			nuevos[k] = b
		}
		lejos := b - a
		for _, r := range o.rellenos {
			for _, x := range [2]float64{r.caja[0], r.caja[2]} {
				if d := math.Abs(x - lados[k]); d < lejos && x >= a && x <= b && r.caja[1] < z.caja[3] && r.caja[3] > z.caja[1] {
					nuevos[k], lejos = x, d
				}
			}
		}
	}
	for i := range celdas {
		x := &celdas[i]
		x.caja[0], x.caja[2] = nuevos[x.c], nuevos[min(columnas, x.c+max(1, x.z.columnas))]
	}
}

// hayRaya dice si una vertical cruza la tabla por ahí.
func (o *lectorDeOficina) hayRaya(z *piezaDePagina, en float64) bool {
	return slices.ContainsFunc(o.rayas, func(r rayaPintada) bool {
		return r.vertical && math.Abs(r.fijo-en) <= rayasCerca && r.desde < z.caja[3] && r.hasta > z.caja[1]
	})
}

// loQueOcupa es de dónde a dónde va lo que hay en una celda.
func loQueOcupa(l *lecturaDePagina, x *piezaDePagina) (desde, hasta float64) {
	desde, hasta = math.Inf(1), math.Inf(-1)
	for _, r := range x.renglones {
		if op := r.ops[0]; math.Abs(op.cx-l.cx) < 0.01 && math.Abs(op.sy-l.sy) < 0.01 {
			desde, hasta = min(desde, r.a), max(hasta, r.hasta)
		}
	}
	for _, h := range x.hijos {
		a, b := h.caja[0], h.caja[2]
		if len(h.renglones) > 0 {
			a, b = loQueOcupa(l, h)
		}
		desde, hasta = min(desde, a), max(hasta, b)
	}
	return desde, hasta
}

// bordesDeColumnas es dónde empieza cada una, y dónde acaba la última.
func bordesDeColumnas(celdas []celdaPuesta, columnas int) (izq []float64, der float64) {
	izq = make([]float64, columnas)
	der = math.Inf(-1)
	for c := range izq {
		izq[c] = math.Inf(1)
	}
	for _, x := range celdas {
		izq[x.c], der = min(izq[x.c], x.caja[0]), max(der, x.caja[2])
	}
	for c := columnas - 1; c >= 0; c-- { // una en la que no empieza ninguna no mide nada
		hasta := der
		if c+1 < columnas {
			hasta = izq[c+1]
		}
		izq[c] = min(izq[c], hasta)
	}
	return izq, der
}

// bordesDeCelda son los de arriba, la derecha, abajo y la izquierda.
func (o *lectorDeOficina) bordesDeCelda(caja [4]float64) (out [4]pdfoficina.Borde) {
	for i, lado := range [4]struct {
		vertical         bool
		en, desde, medio float64
	}{
		{false, caja[3], caja[0], (caja[0] + caja[2]) / 2},
		{true, caja[2], caja[1], (caja[1] + caja[3]) / 2},
		{false, caja[1], caja[0], (caja[0] + caja[2]) / 2},
		{true, caja[0], caja[1], (caja[1] + caja[3]) / 2},
	} {
		cerca := rayasCerca
		for _, r := range o.rayas {
			if d := math.Abs(r.fijo - lado.en); r.vertical == lado.vertical && d <= cerca && r.desde <= lado.medio && r.hasta >= lado.medio {
				cerca = d
				out[i] = pdfoficina.Borde{Grosor: max(0.25, aDosCifras(r.grosor)), Color: r.color}
			}
		}
	}
	return out
}

// textoDeCelda son sus párrafos, alineados como los demás de su columna.
func (o *lectorDeOficina) textoDeCelda(x *celdaPuesta, todas []celdaPuesta) []pdfoficina.Pieza {
	suyas := x.z.hijos
	if len(x.z.renglones) > 0 {
		z := *x.z
		z.tipo, z.hijos = etParrafo, nil
		z.caja = cajaDeRenglones(o.l, z.renglones)
		suyas = append([]*piezaDePagina{&z}, x.z.hijos...)
	}
	var out []pdfoficina.Pieza
	for _, z := range suyas {
		if z.conPunto && z.tipo == etParrafo {
			out = append(out, o.elemento(z))
			continue
		}
		ps := o.piezas(z, 0)
		if len(z.renglones) == 1 && len(ps) > 0 && ps[0].Giro == 0 {
			ps[0].Alinear = alineacionEnCelda(x, z.caja, todas)
		}
		out = append(out, ps...)
	}
	for i := range out {
		out[i].Columna = [2]float64{aDosCifras(x.caja[0] - o.l.ancho[0]), aDosCifras(x.caja[2] - o.l.ancho[0])}
	}
	return out
}

// alineacionEnCelda mira con qué coincide el texto en las demás celdas de su columna: dónde empieza,
// dónde acaba o su medio. Si no lo aclaran, el hueco que deja a cada lado.
func alineacionEnCelda(x *celdaPuesta, caja [4]float64, todas []celdaPuesta) pdfoficina.Alineacion {
	const cerca = 1.0
	izq, der, medio, otras := 0, 0, 0, 0
	for i := range todas {
		y := &todas[i]
		if y == x || y.c != x.c || y.z.columnas != x.z.columnas || len(y.z.renglones) == 0 {
			continue
		}
		otras++
		c := cajaDePuntos(nil)
		for _, r := range y.z.renglones {
			c = cajaQueJunta(c, [4]float64{r.a, r.b, r.hasta, r.b + 1})
		}
		if math.Abs(c[0]-caja[0]) <= cerca {
			izq++
		}
		if math.Abs(c[2]-caja[2]) <= cerca {
			der++
		}
		if math.Abs(c[0]+c[2]-caja[0]-caja[2]) <= 2*cerca {
			medio++
		}
	}
	a, b := caja[0]-x.caja[0], x.caja[2]-caja[2]
	porHueco := pdfoficina.Izquierda
	switch {
	case a > 3 && math.Abs(a-b) <= max(1.5, 0.06*(x.caja[2]-x.caja[0])):
		porHueco = pdfoficina.Centro
	case b >= 0 && a > 2.5*b+3:
		porHueco = pdfoficina.Derecha
	}
	mas := max(izq, der, medio)
	switch {
	case mas == 0, mas == 1 && otras > 1, porHueco == pdfoficina.Centro && medio == mas, porHueco == pdfoficina.Derecha && der == mas:
		return porHueco
	case izq == mas:
		return pdfoficina.Izquierda
	case der == mas:
		return pdfoficina.Derecha
	}
	return pdfoficina.Centro
}

// enVertical dice dónde queda el texto en el alto de su celda.
func enVertical(c pdfoficina.Celda) pdfoficina.Alineacion {
	arriba, abajo := math.Inf(1), math.Inf(-1)
	for _, p := range c.Piezas {
		arriba, abajo = min(arriba, p.Caja[1]), max(abajo, p.Caja[3])
	}
	encima, debajo := arriba-c.Caja[1], c.Caja[3]-abajo
	switch sobra := encima + debajo; {
	case math.IsInf(sobra, 0) || sobra < 4:
		return pdfoficina.Izquierda
	case math.Abs(encima-debajo) <= 0.3*sobra:
		return pdfoficina.Centro
	case debajo < encima:
		return pdfoficina.Derecha
	}
	return pdfoficina.Izquierda
}

// usarLasDe marca como puestas las rayas y los fondos de una tabla.
func (o *lectorDeOficina) usarLasDe(caja [4]float64) {
	c := [4]float64{caja[0] - 2*rayasCerca, caja[1] - 2*rayasCerca, caja[2] + 2*rayasCerca, caja[3] + 2*rayasCerca}
	for _, r := range o.rayas {
		en := [4]float64{r.desde, r.fijo, r.hasta, r.fijo}
		if r.vertical {
			en = [4]float64{r.fijo, r.desde, r.fijo, r.hasta}
		}
		if en[0] >= c[0] && en[1] >= c[1] && en[2] <= c[2] && en[3] <= c[3] {
			o.usados[r.id] = true
		}
	}
	for _, r := range o.rellenos {
		if r.caja[0] >= c[0] && r.caja[1] >= c[1] && r.caja[2] <= c[2] && r.caja[3] <= c[3] {
			o.usados[r.id] = true
		}
	}
}
