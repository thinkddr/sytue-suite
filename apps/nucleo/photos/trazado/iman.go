// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"
)

// # A lo que se pegan los nudos y sus asas

// ImanDeNudos dice a qué.
type ImanDeNudos struct {
	// Nudos los pone a la altura de otro, o debajo de otro.
	Nudos bool `json:"nudos"`
	// Trazo los lleva a otro nudo, o encima de una curva.
	Trazo bool `json:"trazo"`
	// Todos mira todos los elegidos, y no solo el que se arrastra, que es Nudo.
	Todos bool `json:"todos"`
	// Asas pega también las asas, a lo mismo que los nudos.
	Asas bool `json:"asas"`
	// Obra las pone en los ángulos con los que se construye: hacia el nudo de al lado, en ángulo recto, como
	// en un espejo, o a la par de la suya.
	Obra bool `json:"obra"`
	// Cerca es desde dónde se pega, en píxeles del marco.
	Cerca float64 `json:"cerca"`
	// Fuera es lo mismo que se pide, pegado ya a lo demás que hay en la foto: vale en lo que esto no pegue.
	Fuera *Punto `json:"fuera"`
}

// Guia es lo que se enseña al pegarse: de dónde a dónde, y a qué.
type Guia struct {
	De    Punto  `json:"de"`
	A     Punto  `json:"a"`
	Clase string `json:"clase"`
}

// Las clases de guía.
const (
	GuiaAncho = "ancho" // a la misma altura
	GuiaAlto  = "alto"  // en la misma vertical
	GuiaTrazo = "trazo" // encima de una curva o de un nudo
	GuiaObra  = "obra"  // un asa, en un ángulo de los de construir
	GuiaIgual = "igual" // y tan larga como otra
)

// quietos son los nudos a los que se puede pegar algo, y los tramos por los que puede ir.
func (b *banco) quietos() (nudos []Punto, tramos []Tramo) {
	mira := func(c Curva) {
		suyos := c.Tramos()
		for i, n := range c.Nudos {
			if n.elegido {
				continue
			}
			nudos = append(nudos, n.P)
			if i < len(suyos) && !c.Nudos[(i+1)%len(c.Nudos)].elegido {
				tramos = append(tramos, suyos[i])
			}
		}
	}
	for _, c := range b.curvas {
		mira(c.Curva)
	}
	for _, c := range b.otras {
		mira(c)
	}
	return nudos, tramos
}

// pegado es lo que hay que mover los elegidos para que el que se lleva, o cualquiera, quede pegado.
func (b *banco) pegado(va Punto, o Orden) Punto {
	var llevan []Punto
	if x := b.nudo(o.Nudo); x != nil && x.elegido && !o.Iman.Todos {
		llevan = []Punto{x.P}
	} else {
		llevan = b.elegidos()
	}
	for i := range llevan {
		llevan[i] = mas(llevan[i], va)
	}
	nudos, tramos := b.quietos()
	return mas(va, b.tiron(llevan, nudos, tramos, va, *o.Iman))
}

// alCabo es lo que hay que mover un cabo que va solo para que caiga justo encima de otro, si está cerca.
func (b *banco) alCabo(va Punto, o Orden) (Punto, bool) {
	c, i, hay := b.donde(o.Nudo)
	if !hay || o.Cose <= 0 || len(b.elegidos()) != 1 || !b.curvas[c].Nudos[i].elegido || !b.curvas[c].esCabo(i) {
		return va, false
	}
	var otros []Punto
	for _, k := range b.curvas {
		for j, n := range k.Nudos {
			if k.esCabo(j) && !n.elegido {
				otros = append(otros, n.P)
			}
		}
	}
	p := b.curvas[c].Nudos[i].P
	a, hay := masCerca(mas(p, va), otros)
	if !hay || largoDe(menos(a, mas(p, va))) > o.Cose {
		return va, false
	}
	return menos(a, p), true
}

func (c *Curva) esCabo(i int) bool { return !c.Cerrada && (i == 0 || i == len(c.Nudos)-1) }

// puntoPegado es dónde cae un punto que aún no es de nadie.
func (b *banco) puntoPegado(o Orden) Punto {
	if o.Iman == nil {
		return o.En
	}
	m := *o.Iman
	if m.Fuera == nil {
		m.Fuera = &o.En
	}
	nudos, tramos := b.quietos()
	return mas(o.En, b.tiron([]Punto{o.En}, nudos, tramos, o.En, m))
}

// tiron es lo que le falta a uno de esos puntos para quedar pegado.
func (b *banco) tiron(llevan, nudos []Punto, tramos []Tramo, va Punto, m ImanDeNudos) Punto {
	if m.Trazo {
		if d, hay := b.alTrazo(llevan, nudos, tramos, m.Cerca); hay {
			return d
		}
	}
	var sale Punto
	for eje := range 2 {
		mejor, en, a := m.Cerca, Punto{}, Punto{}
		hay := false
		for _, p := range llevan {
			for _, q := range nudos {
				if d := math.Abs(q[eje] - p[eje]); m.Nudos && d <= mejor && (!hay || d < mejor) {
					mejor, en, a, hay = d, p, q, true
				}
			}
		}
		if !hay {
			if m.Fuera != nil {
				sale[eje] = m.Fuera[eje] - va[eje]
			}
			continue
		}
		sale[eje] = a[eje] - en[eje]
		en[eje] = a[eje]
		b.guias = append(b.guias, Guia{a, en, [2]string{GuiaAlto, GuiaAncho}[eje]})
	}
	// Donde acaba la línea, una vez pegado también por el otro lado.
	for i := range b.guias {
		otro := 1
		if b.guias[i].Clase == GuiaAncho {
			otro = 0
		}
		b.guias[i].A[otro] += sale[otro]
	}
	return sale
}

func (b *banco) alTrazo(llevan, nudos []Punto, tramos []Tramo, cerca float64) (Punto, bool) {
	busca := func(en func(Punto) (Punto, bool)) (Punto, bool) {
		mejor, va, donde, hay := cerca, Punto{}, Punto{}, false
		for _, p := range llevan {
			if q, si := en(p); si {
				if d := largoDe(menos(q, p)); d <= mejor {
					mejor, va, donde, hay = d, menos(q, p), q, true
				}
			}
		}
		if hay {
			b.guias = append(b.guias, Guia{donde, donde, GuiaTrazo})
		}
		return va, hay
	}
	// Un nudo tira más que la curva en la que está.
	if va, hay := busca(func(p Punto) (Punto, bool) { return masCerca(p, nudos) }); hay {
		return va, true
	}
	return busca(func(p Punto) (Punto, bool) {
		var suyos []Punto
		for _, t := range tramos {
			if t.caja().lleva(p, cerca) {
				suyos = append(suyos, t.en(t.cerca(p)))
			}
		}
		return masCerca(p, suyos)
	})
}

func masCerca(p Punto, de []Punto) (Punto, bool) {
	mejor, cual := math.Inf(1), -1
	for i, q := range de {
		if d := largoDe(menos(q, p)); d < mejor {
			mejor, cual = d, i
		}
	}
	if cual < 0 {
		return p, false
	}
	return de[cual], true
}

// asaPegada es por dónde sale de verdad un asa que se lleva a un sitio.
func (b *banco) asaPegada(c, i int, va Punto, o Orden) Punto {
	m, k := *o.Iman, b.curvas[c]
	n := k.Nudos[i]
	if m.Asas {
		k.Nudos[i].elegido = true
		nudos, tramos := b.quietos()
		k.Nudos[i].elegido = n.elegido
		m.Fuera = nil
		if o.Iman.Fuera != nil {
			fuera := menos(*o.Iman.Fuera, n.P)
			m.Fuera = &fuera
		}
		if d := b.tiron([]Punto{mas(n.P, va)}, nudos, tramos, va, m); d != (Punto{}) {
			return mas(va, d)
		}
	}
	if !m.Obra {
		return va
	}
	total := len(k.Nudos)
	j, suya := i+1, n.Antes
	if o.Asa == 0 {
		j, suya = i-1, n.Despues
	}
	if (j < 0 || j >= total) && !k.Cerrada {
		return va
	}
	otro := k.Nudos[(j+total)%total]
	enfrente := otro.Antes
	if o.Asa == 0 {
		enfrente = otro.Despues
	}
	return b.enObra(n.P, otro.P, enfrente, menos(suya, n.P), va, m.Cerca)
}

// enObra busca el ángulo de construir más cercano a donde se lleva el asa de `p`. El tramo va hasta `q`, donde
// su asa está en `enfrente`; la otra de `p` es `suya`.
func (b *banco) enObra(p, q, enfrente, suya, va Punto, cerca float64) Punto {
	eje := rumbo(menos(q, p))
	if eje == (Punto{}) {
		return va
	}
	hacia := []Punto{eje, por(eje, -1), deLado(eje), por(deLado(eje), -1)}
	par := menos(enfrente, q)
	if d := rumbo(par); d != (Punto{}) {
		// Como en un espejo puesto a mitad del tramo, a la par de ella y en ángulo recto con ella.
		a, l := d[0]*eje[0]+d[1]*eje[1], d[1]*eje[0]-d[0]*eje[1]
		espejo := mas(por(eje, -a), por(deLado(eje), l))
		hacia = append(hacia, espejo, por(espejo, -1), d, por(d, -1), deLado(d), por(deLado(d), -1))
	}
	mejor, sale, hay := cerca, va, false
	for _, d := range hacia {
		largo := va[0]*d[0] + va[1]*d[1]
		if largo <= 0 {
			continue
		}
		if x := por(d, largo); largoDe(menos(x, va)) < mejor {
			mejor, sale, hay = largoDe(menos(x, va)), x, true
		}
	}
	if !hay {
		return va
	}
	b.guias = append(b.guias, Guia{p, mas(p, sale), GuiaObra})
	// Y tan larga como la de enfrente, como la otra suya o hasta la altura de la de enfrente, si le falta poco.
	d, largo := rumbo(sale), largoDe(sale)
	medidas := []float64{largoDe(par), largoDe(suya)}
	if lado := deLado(eje); math.Abs(d[0]*lado[0]+d[1]*lado[1]) > 1e-6 {
		medidas = append(medidas, (par[0]*lado[0]+par[1]*lado[1])/(d[0]*lado[0]+d[1]*lado[1]))
	}
	for i, m := range medidas {
		if m > 1e-6 && math.Abs(m-largo) <= cerca {
			sale = por(d, m)
			b.guias[len(b.guias)-1].A = mas(p, sale)
			if i != 1 {
				b.guias = append(b.guias, Guia{q, enfrente, GuiaIgual})
			}
			break
		}
	}
	return sale
}
