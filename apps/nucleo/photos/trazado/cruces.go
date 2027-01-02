// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"
	"slices"
)

// # Por dónde pasa un tramo

// trozo es lo que va de una parte a otra de él. Al revés, si `a` es menor que `de`.
func (t Tramo) trozo(de, a float64) Tramo {
	if de > a {
		return t.trozo(a, de).alReves()
	}
	if a < 1 {
		t, _ = t.partir(a)
	}
	if de > 0 {
		_, t = t.partir(de / a)
	}
	return t
}

func (t Tramo) alReves() Tramo { return Tramo{t.D, t.C, t.B, t.A} }

// deriva es hacia dónde va, y lo deprisa que va, en ese sitio.
func (t Tramo) deriva(s float64) Punto {
	u := 1 - s
	a, b, c := por(menos(t.B, t.A), 3*u*u), por(menos(t.C, t.B), 6*u*s), por(menos(t.D, t.C), 3*s*s)
	return mas(a, mas(b, c))
}

// vueltas son los sitios donde deja de ir a un lado y empieza a ir al otro, a lo ancho (0) o a lo alto (1).
func (t Tramo) vueltas(eje int) []float64 {
	a, b, c := t.B[eje]-t.A[eje], t.C[eje]-t.B[eje], t.D[eje]-t.C[eje]
	// a·(1−s)² + 2b·(1−s)s + c·s² = 0
	p, q, r := a-2*b+c, 2*(b-a), a
	var sale []float64
	pon := func(s float64) {
		if s > 1e-9 && s < 1-1e-9 {
			sale = append(sale, s)
		}
	}
	if math.Abs(p) < 1e-12*(math.Abs(a)+math.Abs(b)+math.Abs(c)) || p == 0 {
		if q != 0 {
			pon(-r / q)
		}
		return sale
	}
	d := q*q - 4*p*r
	if d <= 0 {
		return nil
	}
	// Sin restar dos números casi iguales.
	k := -0.5 * (q + math.Copysign(math.Sqrt(d), q))
	pon(k / p)
	if k != 0 {
		pon(r / k)
	}
	slices.Sort(sale)
	return sale
}

// caja es lo que ocupa: la esquina de arriba a la izquierda y la de abajo a la derecha.
type caja struct{ Min, Max Punto }

func cajaDe(p ...Punto) caja {
	c := caja{p[0], p[0]}
	for _, q := range p[1:] {
		c = c.con(q)
	}
	return c
}

func (c caja) con(p Punto) caja {
	return caja{Punto{min(c.Min[0], p[0]), min(c.Min[1], p[1])}, Punto{max(c.Max[0], p[0]), max(c.Max[1], p[1])}}
}

func (c caja) y(d caja) caja { return c.con(d.Min).con(d.Max) }

func (c caja) toca(d caja, cerca float64) bool {
	return c.Min[0] <= d.Max[0]+cerca && d.Min[0] <= c.Max[0]+cerca && c.Min[1] <= d.Max[1]+cerca && d.Min[1] <= c.Max[1]+cerca
}

func (c caja) lleva(p Punto, cerca float64) bool { return c.toca(caja{p, p}, cerca) }

// caja es la del tramo, ceñida a él y no a sus asas.
func (t Tramo) caja() caja {
	c := cajaDe(t.A, t.D)
	for eje := range 2 {
		for _, s := range t.vueltas(eje) {
			c = c.con(t.en(s))
		}
	}
	return c
}

// cerca es el sitio del tramo más cercano a un punto.
func (t Tramo) cerca(p Punto) float64 {
	if t.recto() {
		d := menos(t.D, t.A)
		l := d[0]*d[0] + d[1]*d[1]
		if l == 0 {
			return 0
		}
		q := menos(p, t.A)
		return t.donde(min(1, max(0, (q[0]*d[0]+q[1]*d[1])/l)))
	}
	const pasos = 24
	mejor, cual := math.Inf(1), 0.0
	for i := range pasos + 1 {
		if d := largoDe(menos(t.en(float64(i)/pasos), p)); d < mejor {
			mejor, cual = d, float64(i)/pasos
		}
	}
	// Se afina partiendo por la mitad: cerca del mínimo, la distancia no da más vueltas.
	for k := 0.5 / pasos; k > 1e-12; k /= 2 {
		for _, s := range [2]float64{max(0, cual-k), min(1, cual+k)} {
			if d := largoDe(menos(t.en(s), p)); d < mejor {
				mejor, cual = d, s
			}
		}
	}
	return cual
}

// donde es el sitio de uno recto en el que lleva andada esa parte: con las asas en los nudos, no va siempre
// igual de deprisa.
func (t Tramo) donde(parte float64) float64 {
	d := menos(t.D, t.A)
	eje := 0
	if math.Abs(d[1]) > math.Abs(d[0]) {
		eje = 1
	}
	return t.alPasar(eje, t.A[eje]+parte*d[eje])
}

// alPasar es el sitio en el que uno que no da la vuelta pasa por ese valor.
func (t Tramo) alPasar(eje int, v float64) float64 {
	a, b := 0.0, 1.0
	sube := t.D[eje] > t.A[eje]
	s := 0.5
	if d := t.D[eje] - t.A[eje]; d != 0 {
		s = min(1, max(0, (v-t.A[eje])/d))
	}
	for range 60 {
		f := t.en(s)[eje] - v
		if f == 0 {
			return s
		}
		if (f < 0) == sube {
			a = s
		} else {
			b = s
		}
		// Por la recta que lo roza, si no se sale; si no, por la mitad.
		sig := s - f/t.deriva(s)[eje]
		if !(sig > a && sig < b) {
			sig = (a + b) / 2
		}
		if math.Abs(sig-s) < 1e-15 || b-a < 1e-15 {
			return sig
		}
		s = sig
	}
	return s
}

// # Dónde se cruzan dos

// encuentro es dónde se cruzan: qué parte de cada uno.
type encuentro struct{ s, t float64 }

// lisuraDeCruce es lo que se puede apartar una curva de su cuerda para buscar el cruce como si fuera recta,
// en partes de lo que mide.
const lisuraDeCruce = 1e-6

// cruzan son los cruces de dos tramos que no dan la vuelta, así que lo que ocupa cada trozo suyo son sus dos
// puntas. Los que solo se rozan pueden no salir: ahí no cambia nada de lado.
func cruzan(p, q Tramo, cerca float64) []encuentro {
	var sale []encuentro
	fino := max(1e-9, lisuraDeCruce*(largoDe(menos(p.D, p.A))+largoDe(menos(q.D, q.A))))
	type media struct {
		Tramo
		a, b float64
	}
	var busca func(p1, q1 media, hondo int)
	busca = func(p1, q1 media, hondo int) {
		if !cajaDe(p1.A, p1.D).toca(cajaDe(q1.A, q1.D), fino) {
			return
		}
		fp, fq := p1.flecha(), q1.flecha()
		if fp <= fino && fq <= fino || hondo > 48 {
			if c, hay := deRectas(p1.Tramo, q1.Tramo); hay {
				c = afinar(p, q, encuentro{p1.a + c.s*(p1.b-p1.a), q1.a + c.t*(q1.b-q1.a)})
				if c.s >= 0 && c.s <= 1 && c.t >= 0 && c.t <= 1 && largoDe(menos(p.en(c.s), q.en(c.t))) < fino+cerca &&
					!slices.ContainsFunc(sale, func(d encuentro) bool { return largoDe(menos(p.en(c.s), p.en(d.s))) < cerca }) {
					sale = append(sale, c)
				}
			}
			return
		}
		mitades := func(m media) [2]media {
			x, y := m.partir(0.5)
			k := (m.a + m.b) / 2
			return [2]media{{x, m.a, k}, {y, k, m.b}}
		}
		if fp >= fq {
			for _, m := range mitades(p1) {
				busca(m, q1, hondo+1)
			}
			return
		}
		for _, m := range mitades(q1) {
			busca(p1, m, hondo+1)
		}
	}
	busca(media{p, 0, 1}, media{q, 0, 1}, 0)
	return sale
}

// flecha es lo más que se puede apartar de su cuerda.
func (t Tramo) flecha() float64 {
	a := largoDe(mas(menos(t.A, por(t.B, 2)), t.C))
	b := largoDe(mas(menos(t.B, por(t.C, 2)), t.D))
	return 0.75 * max(a, b)
}

// deRectas cruza las cuerdas. Se pasa un poco de las puntas: un cruce justo donde se ha partido un tramo no
// se puede perder, y si sale dos veces, se queda uno.
func deRectas(p, q Tramo) (encuentro, bool) {
	u, v, w := menos(p.D, p.A), menos(q.D, q.A), menos(q.A, p.A)
	det := u[0]*v[1] - u[1]*v[0]
	if math.Abs(det) < 1e-12*largoDe(u)*largoDe(v) || det == 0 {
		return encuentro{}, false
	}
	s, t := (w[0]*v[1]-w[1]*v[0])/det, (w[0]*u[1]-w[1]*u[0])/det
	const pasa = 0.02
	return encuentro{s, t}, s >= -pasa && s <= 1+pasa && t >= -pasa && t <= 1+pasa
}

// afinar lo lleva justo a donde se cruzan las curvas, y no sus cuerdas.
func afinar(p, q Tramo, c encuentro) encuentro {
	for range 8 {
		f := menos(q.en(c.t), p.en(c.s))
		u, v := p.deriva(c.s), q.deriva(c.t)
		det := u[1]*v[0] - u[0]*v[1]
		if math.Abs(det) < 1e-14*largoDe(u)*largoDe(v) || det == 0 {
			break
		}
		ds, dt := (f[1]*v[0]-f[0]*v[1])/det, (u[0]*f[1]-u[1]*f[0])/det
		s, t := c.s+ds, c.t+dt
		if math.Abs(ds)+math.Abs(dt) < 1e-15 {
			break
		}
		c = encuentro{min(1, max(0, s)), min(1, max(0, t))}
	}
	return c
}
