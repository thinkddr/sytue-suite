// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import "math"

// # Una curva por unos puntos
//
// Es lo de siempre (Schneider, «An algorithm for automatically fitting digitized curves»): se prueba con un
// tramo solo y, si se aparta, se parte por donde más y se prueba con dos.

// ajustada son los tramos que pasan por unos puntos sin apartarse más de `lejos`. `sale` y `llega` son hacia
// dónde va al empezar y al acabar.
func ajustada(p []Punto, sale, llega Punto, lejos float64) []Tramo {
	if len(p) < 2 {
		return nil
	}
	a, d := p[0], p[len(p)-1]
	if len(p) == 2 {
		k := largoDe(menos(d, a)) / 3
		return []Tramo{{a, mas(a, por(sale, k)), menos(d, por(llega, k)), d}}
	}
	partes := andado(p)
	t := deUna(p, partes, sale, llega)
	mal, donde := loQueSeAleja(p, partes, t)
	for range 12 {
		if mal <= lejos || mal > 20*lejos {
			break
		}
		// Cada punto, a la parte de la curva que le toca más cerca.
		for i := range partes {
			partes[i] = acercado(t, p[i], partes[i])
		}
		t = deUna(p, partes, sale, llega)
		mal, donde = loQueSeAleja(p, partes, t)
	}
	if mal <= lejos {
		return []Tramo{t}
	}
	medio := rumbo(menos(p[donde+1], p[donde-1]))
	if medio == (Punto{}) {
		medio = rumbo(menos(p[donde], p[donde-1]))
	}
	return append(ajustada(p[:donde+1], sale, medio, lejos), ajustada(p[donde:], medio, llega, lejos)...)
}

// andado es qué parte del camino se lleva en cada punto.
func andado(p []Punto) []float64 {
	partes := make([]float64, len(p))
	for i := 1; i < len(p); i++ {
		partes[i] = partes[i-1] + largoDe(menos(p[i], p[i-1]))
	}
	for i := range partes {
		partes[i] /= max(1e-12, partes[len(p)-1])
	}
	return partes
}

// deUna es el tramo que menos se aparta de los puntos, con sus asas en esos rumbos.
func deUna(p []Punto, partes []float64, sale, llega Punto) Tramo {
	a, d := p[0], p[len(p)-1]
	punto := func(x, y Punto) float64 { return x[0]*y[0] + x[1]*y[1] }
	var c00, c01, c11, x0, x1 float64
	for i, s := range partes {
		u := 1 - s
		b0, b1, b2, b3 := u*u*u, 3*u*u*s, 3*u*s*s, s*s*s
		v, w := por(sale, b1), por(llega, -b2)
		c00, c01, c11 = c00+punto(v, v), c01+punto(v, w), c11+punto(w, w)
		resto := menos(p[i], mas(por(a, b0+b1), por(d, b2+b3)))
		x0, x1 = x0+punto(v, resto), x1+punto(w, resto)
	}
	largo := largoDe(menos(d, a))
	k, l := largo/3, largo/3
	if det := c00*c11 - c01*c01; math.Abs(det) > 1e-12 {
		if x, y := (x0*c11-x1*c01)/det, (c00*x1-c01*x0)/det; x > 1e-6*largo && y > 1e-6*largo {
			k, l = x, y
		}
	}
	return Tramo{a, mas(a, por(sale, k)), menos(d, por(llega, l)), d}
}

func loQueSeAleja(p []Punto, partes []float64, t Tramo) (float64, int) {
	mal, donde := 0.0, len(p)/2
	for i := 1; i < len(p)-1; i++ {
		if d := largoDe(menos(t.en(partes[i]), p[i])); d > mal {
			mal, donde = d, i
		}
	}
	return mal, donde
}

// acercado afina qué parte de un tramo está más cerca de un punto.
func acercado(t Tramo, p Punto, s float64) float64 {
	d, v := menos(t.en(s), p), t.deriva(s)
	u := 1 - s
	w := mas(por(mas(menos(t.C, por(t.B, 2)), t.A), 6*u), por(mas(menos(t.D, por(t.C, 2)), t.B), 6*s))
	if abajo := v[0]*v[0] + v[1]*v[1] + d[0]*w[0] + d[1]*w[1]; abajo > 0 {
		s -= (d[0]*v[0] + d[1]*v[1]) / abajo
	}
	return min(1, max(0, s))
}

// repartidos son `n`+1 puntos de una curva, a la misma distancia uno de otro. En una cerrada, el último es el
// primero.
func (c Curva) repartidos(n int) []Punto {
	r := puntosDe(c.rectas())
	if len(r) == 0 {
		return nil
	}
	partes, sale := andado(r), make([]Punto, 0, n+1)
	j := 1
	for i := range n {
		k := float64(i) / float64(n)
		for j < len(r)-1 && partes[j] < k {
			j++
		}
		sale = append(sale, entre(r[j-1], r[j], (k-partes[j-1])/max(1e-12, partes[j]-partes[j-1])))
	}
	return append(sale, r[len(r)-1])
}

// Lo que se redondea una curva cada vez que se alisa, y lo que se puede apartar de ahí la que sale: en partes
// de lo que mide.
const (
	loQueSeAlisa   = 0.02
	loQueSeAjusta  = 0.0015
	puntosDeAlisar = 240
)

// alisada es la curva sin esquinas: cada punto pasa a ser la media de los que tiene cerca, y por ellos va una
// curva nueva, con los nudos que hagan falta. Los cabos de una abierta no se mueven.
func (c Curva) alisada() Curva {
	p := c.repartidos(puntosDeAlisar)
	if len(p) == 0 {
		return c
	}
	const n = puntosDeAlisar
	const radio = loQueSeAlisa * n
	suave := make([]Punto, n+1)
	for i := range suave {
		alcance := int(math.Ceil(3 * radio))
		if !c.Cerrada {
			alcance = min(alcance, i, n-i)
		}
		var suma Punto
		var peso float64
		for k := -alcance; k <= alcance; k++ {
			g := math.Exp(-float64(k*k) / (2 * radio * radio))
			suma, peso = mas(suma, por(p[((i+k)%n+n)%n], g)), peso+g
			if !c.Cerrada && i+k == n {
				suma = mas(suma, por(menos(p[n], p[0]), g))
			}
		}
		suave[i] = por(suma, 1/peso)
	}
	sale, llega := rumbo(menos(suave[1], suave[0])), rumbo(menos(suave[n], suave[n-1]))
	if c.Cerrada {
		suave[n] = suave[0]
		sale = rumbo(menos(suave[1], suave[n-1]))
		llega = sale
	}
	var largo float64
	for i := range n {
		largo += largoDe(menos(suave[i+1], suave[i]))
	}
	return deTramos(ajustada(suave, sale, llega, loQueSeAjusta*largo), c.Cerrada)
}

// deTramos hace una curva con unos tramos seguidos.
func deTramos(tramos []Tramo, cerrada bool) Curva {
	l := lapiz{}
	l.empezar(tramos[0].A)
	for _, t := range tramos {
		l.curva(t.B, t.C, t.D)
	}
	if len(tramos) == 1 {
		cerrada = false
	}
	l.acabar(cerrada)
	return l.hecho[0]
}
