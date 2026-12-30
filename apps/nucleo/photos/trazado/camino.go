// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package trazado dibuja las formas y las curvas de una capa [model.PasoTrazado]: qué nudos tiene cada
// figura, por dónde va su línea, con sus rayas y sus puntas, y cuánto tapan las dos en cada píxel. Lo usan
// el motor, para pintarla, y los editores, para enseñar sus asas.
//
// Dentro, todo va en píxeles: los de la caja de la figura, primero, y los del marco, después.
package trazado

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Punto son dos coordenadas, en píxeles.
type Punto = marco.Punto

// Nudo es uno de una curva, con sus dos asas en su sitio. Un asa encima de él es que no la hay.
type Nudo struct {
	P, Antes, Despues Punto
	Clase             int
	// Mientras se cambian: si está elegido, y si se ha movido.
	elegido, tocado bool
}

// Curva es una línea de nudos, abierta o cerrada.
type Curva struct {
	Nudos   []Nudo
	Cerrada bool
}

// Camino son las curvas de una forma. Una dentro de otra, y dibujada al revés, es un agujero.
type Camino []Curva

func mas(a, b Punto) Punto              { return Punto{a[0] + b[0], a[1] + b[1]} }
func menos(a, b Punto) Punto            { return Punto{a[0] - b[0], a[1] - b[1]} }
func por(a Punto, k float64) Punto      { return Punto{a[0] * k, a[1] * k} }
func entre(a, b Punto, t float64) Punto { return mas(a, por(menos(b, a), t)) }
func largoDe(a Punto) float64           { return math.Hypot(a[0], a[1]) }

// deLado es la dirección girada un cuarto, a la derecha de quien va por ella con el eje y hacia abajo.
func deLado(a Punto) Punto { return Punto{-a[1], a[0]} }

func rumbo(a Punto) Punto {
	l := largoDe(a)
	if l < 1e-12 {
		return Punto{}
	}
	return por(a, 1/l)
}

// Tramo es lo que hay entre dos nudos.
type Tramo struct{ A, B, C, D Punto }

func (t Tramo) en(s float64) Punto {
	u := 1 - s
	a, b, c, d := u*u*u, 3*u*u*s, 3*u*s*s, s*s*s
	return Punto{a*t.A[0] + b*t.B[0] + c*t.C[0] + d*t.D[0], a*t.A[1] + b*t.B[1] + c*t.C[1] + d*t.D[1]}
}

// partir lo corta en dos.
func (t Tramo) partir(s float64) (Tramo, Tramo) {
	ab, bc, cd := entre(t.A, t.B, s), entre(t.B, t.C, s), entre(t.C, t.D, s)
	abc, bcd := entre(ab, bc, s), entre(bc, cd, s)
	m := entre(abc, bcd, s)
	return Tramo{t.A, ab, abc, m}, Tramo{m, bcd, cd, t.D}
}

// salida y llegada son hacia dónde va al empezar y al acabar.
func (t Tramo) salida() Punto {
	for _, p := range []Punto{t.B, t.C, t.D} {
		if r := rumbo(menos(p, t.A)); r != (Punto{}) {
			return r
		}
	}
	return Punto{}
}

func (t Tramo) llegada() Punto { return por(Tramo{t.D, t.C, t.B, t.A}.salida(), -1) }

func (t Tramo) recto() bool {
	d := menos(t.D, t.A)
	l := largoDe(d)
	lejos := func(p Punto) float64 {
		if l < 1e-9 {
			return largoDe(menos(p, t.A))
		}
		q := menos(p, t.A)
		return math.Abs(d[0]*q[1]-d[1]*q[0]) / l
	}
	return lejos(t.B) < 1e-6 && lejos(t.C) < 1e-6
}

// lisura es lo que se puede apartar una curva de las rectas con las que se dibuja, en píxeles.
const lisura = 0.08

// trozos son las rectas que hacen falta.
func (t Tramo) trozos() int {
	if t.recto() {
		return 1
	}
	a := largoDe(mas(menos(t.A, por(t.B, 2)), t.C))
	b := largoDe(mas(menos(t.B, por(t.C, 2)), t.D))
	return min(200, max(2, int(math.Ceil(math.Sqrt(0.75*max(a, b)/lisura)))))
}

// Tramos son los de la curva; el último vuelve al principio si está cerrada.
func (c Curva) Tramos() []Tramo {
	n := len(c.Nudos)
	if n < 2 {
		return nil
	}
	hasta := n
	if !c.Cerrada {
		hasta--
	}
	t := make([]Tramo, hasta)
	for i := range t {
		a, b := &c.Nudos[i], &c.Nudos[(i+1)%n]
		t[i] = Tramo{a.P, a.Despues, b.Antes, b.P}
	}
	return t
}

// marca es un punto de una curva hecha rectas. Con quiebro, ahí cambia de dirección de golpe.
type marca struct {
	Punto
	quiebro bool
}

// quiebroDesde es el coseno de los tres grados desde los que se nota una esquina.
const quiebroDesde = 0.9986

// rectas es la curva en rectas. Cerrada, el último punto es el primero.
func (c Curva) rectas() []marca {
	tramos := c.Tramos()
	if len(tramos) == 0 {
		return nil
	}
	sale := []marca{{Punto: tramos[0].A}}
	for i, t := range tramos {
		n := t.trozos()
		for k := 1; k < n; k++ {
			sale = append(sale, marca{Punto: t.en(float64(k) / float64(n))})
		}
		m := marca{Punto: t.D}
		if i+1 < len(tramos) || c.Cerrada {
			a, b := t.llegada(), tramos[(i+1)%len(tramos)].salida()
			m.quiebro = a[0]*b[0]+a[1]*b[1] < quiebroDesde
		}
		sale = append(sale, m)
	}
	sale[0].quiebro = c.Cerrada && sale[len(sale)-1].quiebro
	return sale
}

func puntosDe(m []marca) []Punto {
	p := make([]Punto, len(m))
	for i := range m {
		p[i] = m[i].Punto
	}
	return p
}

// a mueve todos los puntos de un camino.
func (c Camino) a(donde func(Punto) Punto) Camino {
	sale := make(Camino, len(c))
	for i, k := range c {
		sale[i] = Curva{Nudos: make([]Nudo, len(k.Nudos)), Cerrada: k.Cerrada}
		for j, n := range k.Nudos {
			n.P, n.Antes, n.Despues = donde(n.P), donde(n.Antes), donde(n.Despues)
			sale[i].Nudos[j] = n
		}
	}
	return sale
}

// lapiz va haciendo un camino.
type lapiz struct {
	hecho Camino
	va    Curva
}

func (l *lapiz) pon(n Nudo) { l.va.Nudos = append(l.va.Nudos, n) }

func (l *lapiz) ultimo() *Nudo { return &l.va.Nudos[len(l.va.Nudos)-1] }

// empezar es otra curva, en ese punto.
func (l *lapiz) empezar(p Punto) {
	l.acabar(false)
	l.pon(Nudo{P: p, Antes: p, Despues: p})
}

// recta sigue hasta ese punto; si ya está en él, nada.
func (l *lapiz) recta(p Punto) {
	if len(l.va.Nudos) == 0 {
		l.empezar(p)
		return
	}
	if largoDe(menos(p, l.ultimo().P)) > 1e-9 {
		l.pon(Nudo{P: p, Antes: p, Despues: p})
	}
}

func (l *lapiz) curva(b, c, d Punto) {
	l.ultimo().Despues = b
	l.pon(Nudo{P: d, Antes: c, Despues: d})
}

func (l *lapiz) acabar(cerrada bool) {
	c := l.va
	l.va = Curva{}
	if len(c.Nudos) < 2 {
		return
	}
	if n := len(c.Nudos) - 1; cerrada && n > 1 && largoDe(menos(c.Nudos[n].P, c.Nudos[0].P)) < 1e-6 {
		c.Nudos[0].Antes = c.Nudos[n].Antes
		c.Nudos = c.Nudos[:n]
	}
	c.Cerrada = cerrada
	for i := range c.Nudos {
		c.Nudos[i].Clase = c.Nudos[i].clase()
	}
	l.hecho = append(l.hecho, c)
}

// clase dice si las dos asas de un nudo van en la misma recta.
func (n Nudo) clase() int {
	a, b := rumbo(menos(n.P, n.Antes)), rumbo(menos(n.Despues, n.P))
	if a == (Punto{}) || b == (Punto{}) || a[0]*b[0]+a[1]*b[1] < 1-1e-6 {
		return model.NudoPico
	}
	return model.NudoSuave
}

// elipse es la que ocupa una caja: las figuras redondas se piensan en un círculo de radio uno.
type elipse struct{ cx, cy, rx, ry float64 }

func (e elipse) en(p Punto) Punto { return Punto{e.cx + e.rx*p[0], e.cy + e.ry*p[1]} }

// Las vueltas empiezan arriba y van como un reloj, en radianes.
func (e elipse) a(vuelta, radio float64) Punto {
	sen, cos := math.Sincos(vuelta)
	return e.en(Punto{sen * radio, -cos * radio})
}

// arco sigue por la elipse de ese radio, de una vuelta a otra. Llega a su principio en recta.
func (l *lapiz) arco(e elipse, radio, desde, hasta float64) {
	l.recta(e.a(desde, radio))
	n := max(1, int(math.Ceil(math.Abs(hasta-desde)/(math.Pi/2)-1e-9)))
	paso := (hasta - desde) / float64(n)
	k := 4.0 / 3 * math.Tan(paso/4) * radio
	for i := range n {
		a, b := desde+paso*float64(i), desde+paso*float64(i+1)
		sa, ca := math.Sincos(a)
		sb, cb := math.Sincos(b)
		l.curva(
			e.en(Punto{sa*radio + ca*k, -ca*radio + sa*k}),
			e.en(Punto{sb*radio - cb*k, -cb*radio - sb*k}),
			e.a(b, radio))
	}
}

func (l *lapiz) vueltaEntera(e elipse, radio float64, alReves bool) {
	hasta := 2 * math.Pi
	if alReves {
		hasta = -hasta
	}
	l.acabar(false)
	l.arco(e, radio, 0, hasta)
	l.acabar(true)
}

// abombada es una recta que se curva hacia su izquierda `cuanto` veces la mitad de lo que mide.
func (l *lapiz) abombada(hasta Punto, cuanto float64) {
	de := l.ultimo().P
	if cuanto == 0 {
		l.recta(hasta)
		return
	}
	d := menos(hasta, de)
	fuera := por(deLado(d), -cuanto/2)
	l.curva(mas(entre(de, hasta, 1.0/3), fuera), mas(entre(de, hasta, 2.0/3), fuera), hasta)
}

// redondear quita las esquinas de una curva cerrada: `cuanto` dice, de cada nudo, qué parte de la mitad
// de sus lados se gasta en ello.
func (c Curva) redondear(cuanto func(i int) float64) Curva {
	tramos := c.Tramos()
	n := len(tramos)
	largos := make([]float64, n)
	for i, t := range tramos {
		largos[i] = t.mide()
	}
	var l lapiz
	corta := func(i int) float64 { // lo que se gasta en el nudo i
		return min(1, max(0, cuanto(i))) * min(largos[i], largos[(i+n-1)%n]) / 2
	}
	for i := range n {
		de, a := corta(i), corta((i+1)%n)
		t := tramos[i]
		if a > 0 {
			t, _ = t.partir(t.aLos(largos[i] - a))
		}
		llega := t.llegada()
		if de > 0 {
			_, t = t.partir(t.aLos(de))
		}
		if i == 0 {
			l.empezar(t.A)
		}
		if largos[i]-a-de > 1e-6 { // puede que no quede nada entre las dos
			l.curva(t.B, t.C, t.D)
		}
		if a > 0 {
			sig := tramos[(i+1)%n]
			_, sig = sig.partir(sig.aLos(a))
			hasta := sig.A
			if i == n-1 {
				hasta = l.va.Nudos[0].P // el mismo, medido desde el otro lado
			}
			l.codo(llega, sig.salida(), hasta)
		}
	}
	l.acabar(true)
	return l.hecho[0]
}

// codo une con un arco dos rectas que van a la misma esquina, de la que quedan igual de lejos.
func (l *lapiz) codo(llega, sale, hasta Punto) {
	de := l.ultimo().P
	giro := math.Acos(max(-1, min(1, llega[0]*sale[0]+llega[1]*sale[1])))
	if giro < 1e-6 {
		l.recta(hasta)
		return
	}
	radio := largoDe(menos(hasta, de)) / 2 / math.Sin(giro/2)
	asa := 4.0 / 3 * math.Tan(giro/4) * radio
	l.curva(mas(de, por(llega, asa)), mas(hasta, por(sale, -asa)), hasta)
}

// mide es lo que mide el tramo, y aLos, a qué parte de él se han andado esos píxeles.
func (t Tramo) mide() (l float64) {
	n := t.trozos()
	antes := t.A
	for i := 1; i <= n; i++ {
		p := t.en(float64(i) / float64(n))
		l, antes = l+largoDe(menos(p, antes)), p
	}
	return l
}

func (t Tramo) aLos(andado float64) float64 {
	n := t.trozos()
	if t.recto() { // las asas de una recta pueden repartirla mal
		n = 32
	}
	antes := t.A
	for i := 1; i <= n; i++ {
		p := t.en(float64(i) / float64(n))
		d := largoDe(menos(p, antes))
		if d >= andado && d > 0 {
			return (float64(i-1) + andado/d) / float64(n)
		}
		andado, antes = andado-d, p
	}
	return 1
}
