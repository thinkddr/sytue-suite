// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Las asas de un nudo: hacia dónde sale cada una de sus cuatro curvas.
const (
	Izquierda = iota
	Derecha
	Arriba
	Abajo
)

// Cruz es un punto con sus cuatro asas, medidas desde él.
type Cruz struct {
	En   Punto
	Asas [4]Punto
}

// Nudo es uno de una malla: dónde se ve y de dónde sale. En uno agudo, cada asa va por su lado.
type Nudo struct {
	Agudo       bool
	Vista, Foto Cruz
}

// Malla son los de una rejilla, por filas. Entre cuatro hay un parche, que es de Bézier por los dos
// lados: con las asas alineadas, la foto pasa de uno a otro sin que se note.
type Malla struct {
	Columnas, Filas int
	Nudos           []Nudo
}

// MallaDe lee la de un paso.
func MallaDe(p model.Paso) Malla {
	m := Malla{Columnas: int(p.Params["columnas"]), Filas: int(p.Params["filas"])}
	for v := range slices.Chunk(p.Puntos, model.NumerosPorNudo) {
		m.Nudos = append(m.Nudos, Nudo{Agudo: v[0] != 0, Vista: cruzDe(v[1:]), Foto: cruzDe(v[11:])})
	}
	return m
}

func cruzDe(v []float64) (c Cruz) {
	c.En = Punto{v[0], v[1]}
	for i := range c.Asas {
		c.Asas[i] = Punto{v[2+2*i], v[3+2*i]}
	}
	return c
}

// En la deja en el paso.
func (m Malla) En(p model.Paso) model.Paso {
	p = p.Clonar()
	p.Params["columnas"], p.Params["filas"] = float64(m.Columnas), float64(m.Filas)
	p.Puntos = make([]float64, 0, len(m.Nudos)*model.NumerosPorNudo)
	for _, n := range m.Nudos {
		p.Puntos = append(p.Puntos, siNo(n.Agudo))
		for _, c := range []Cruz{n.Vista, n.Foto} {
			p.Puntos = append(p.Puntos, enNumeros(append([]Punto{c.En}, c.Asas[:]...))...)
		}
	}
	return p
}

// MallaNueva es una recta, con sus nudos a la misma distancia.
func MallaNueva(columnas, filas int) Malla {
	m := Malla{Columnas: columnas, Filas: filas}
	ax, ay := 1/float64(3*(columnas-1)), 1/float64(3*(filas-1))
	for j := range filas {
		for i := range columnas {
			c := Cruz{Punto{float64(i) / float64(columnas-1), float64(j) / float64(filas-1)}, [4]Punto{{-ax, 0}, {ax, 0}, {0, -ay}, {0, ay}}}
			m.Nudos = append(m.Nudos, Nudo{Vista: c, Foto: c})
		}
	}
	return m
}

func (m Malla) clonar() Malla {
	m.Nudos = slices.Clone(m.Nudos)
	return m
}

func (m Malla) nudo(i, j int) *Nudo { return &m.Nudos[j*m.Columnas+i] }

// Quieta dice si la foto se ve como si no estuviera.
func (m Malla) Quieta() bool {
	return !slices.ContainsFunc(m.Nudos, func(n Nudo) bool { return n.Vista != n.Foto })
}

// Parche es la superficie que hay entre cuatro nudos, con sus dieciséis puntos de control por filas.
type Parche [16]Punto

func parcheDe(a, b, c, d Cruz) Parche {
	// Los de dentro salen de los del borde, sin más torcedura.
	junta := func(k Cruz, x, y int) Punto { return mas(k.En, mas(k.Asas[x], k.Asas[y])) }
	return Parche{
		a.En, mas(a.En, a.Asas[Derecha]), mas(b.En, b.Asas[Izquierda]), b.En,
		mas(a.En, a.Asas[Abajo]), junta(a, Derecha, Abajo), junta(b, Izquierda, Abajo), mas(b.En, b.Asas[Abajo]),
		mas(c.En, c.Asas[Arriba]), junta(c, Derecha, Arriba), junta(d, Izquierda, Arriba), mas(d.En, d.Asas[Arriba]),
		c.En, mas(c.En, c.Asas[Derecha]), mas(d.En, d.Asas[Izquierda]), d.En,
	}
}

// Parches son los de una casilla: el de lo que se ve y el de la foto.
func (m Malla) Parches(i, j int) (vista, foto Parche) {
	a, b, c, d := m.nudo(i, j), m.nudo(i+1, j), m.nudo(i, j+1), m.nudo(i+1, j+1)
	return parcheDe(a.Vista, b.Vista, c.Vista, d.Vista), parcheDe(a.Foto, b.Foto, c.Foto, d.Foto)
}

func pesos(t float64) [4]float64 {
	s := 1 - t
	return [4]float64{s * s * s, 3 * s * s * t, 3 * s * t * t, t * t * t}
}

func cuestas(t float64) [4]float64 {
	s := 1 - t
	return [4]float64{-3 * s * s, 3 * s * (s - 2*t), 3 * t * (2*s - t), 3 * t * t}
}

func (p *Parche) con(a, b [4]float64) (s Punto) {
	for f := range 4 {
		for c := range 4 {
			k := a[c] * b[f]
			s[0] += p[4*f+c][0] * k
			s[1] += p[4*f+c][1] * k
		}
	}
	return s
}

// En es el punto de un parche, a lo ancho y a lo alto.
func (p *Parche) En(u, v float64) Punto { return p.con(pesos(u), pesos(v)) }

// Cuestas son hacia dónde va al moverse por cada lado.
func (p *Parche) Cuestas(u, v float64) (du, dv Punto) {
	return p.con(cuestas(u), pesos(v)), p.con(pesos(u), cuestas(v))
}

// Sitio es un punto de la malla: su casilla, y dónde cae dentro de ella.
type Sitio struct {
	I, J int
	U, V float64
}

// Donde busca el sitio que se ve en un punto, o el más cercano, y dice a qué distancia. `cerca` es lo
// que cuenta como uno a lo ancho y a lo alto, que el marco no es cuadrado.
func (m Malla) Donde(p, cerca Punto) (en Sitio, lejos float64) {
	const n = 6
	lejos = math.Inf(1)
	mide := func(q Punto) float64 { return math.Hypot((q[0]-p[0])/cerca[0], (q[1]-p[1])/cerca[1]) }
	for j := range m.Filas - 1 {
		for i := range m.Columnas - 1 {
			vista, _ := m.Parches(i, j)
			s, d := Sitio{I: i, J: j}, math.Inf(1)
			for b := range n + 1 {
				for a := range n + 1 {
					u, v := float64(a)/n, float64(b)/n
					if x := mide(vista.En(u, v)); x < d {
						s.U, s.V, d = u, v, x
					}
				}
			}
			for range 12 {
				du, dv := vista.Cuestas(s.U, s.V)
				de := menos(p, vista.En(s.U, s.V))
				det := du[0]*dv[1] - du[1]*dv[0]
				if math.Abs(det) < 1e-12 {
					break
				}
				u := min(1, max(0, s.U+(de[0]*dv[1]-de[1]*dv[0])/det))
				v := min(1, max(0, s.V+(du[0]*de[1]-du[1]*de[0])/det))
				x := mide(vista.En(u, v))
				if x >= d {
					break
				}
				s.U, s.V, d = u, v, x
			}
			if d < lejos {
				en, lejos = s, d
			}
		}
	}
	return en, lejos
}

// foto es de dónde sale un sitio, y hacia dónde va la foto al moverse por lo que se ve.
func (m Malla) foto(s Sitio) (de Punto, lleva func(Punto) Punto) {
	vista, foto := m.Parches(s.I, s.J)
	du, dv := vista.Cuestas(s.U, s.V)
	fu, fv := foto.Cuestas(s.U, s.V)
	det := du[0]*dv[1] - du[1]*dv[0]
	return foto.En(s.U, s.V), func(d Punto) Punto {
		if math.Abs(det) < 1e-12 {
			return d
		}
		a, b := (d[0]*dv[1]-d[1]*dv[0])/det, (du[0]*d[1]-du[1]*d[0])/det
		return mas(por(fu, a), por(fv, b))
	}
}

// ConColumna parte por `t` las casillas que van de la columna `i` a la siguiente. Las curvas quedan
// donde estaban, y entre ellas la foto se mueve menos de una milésima, si es que se mueve: la
// torcedura que tuviera el parche en el nudo nuevo no se guarda.
func (m Malla) ConColumna(i int, t float64) Malla {
	sale := Malla{Columnas: m.Columnas + 1, Filas: m.Filas}
	for j := range m.Filas {
		fila := slices.Clone(m.Nudos[j*m.Columnas : (j+1)*m.Columnas])
		a, b := &fila[i], &fila[i+1]
		var n Nudo
		a.Vista, n.Vista, b.Vista = partida(a.Vista, b.Vista, t)
		a.Foto, n.Foto, b.Foto = partida(a.Foto, b.Foto, t)
		sale.Nudos = append(sale.Nudos, slices.Insert(fila, i+1, n)...)
	}
	return sale
}

// partida corta la curva que va de `a` a `b`, que está a su derecha (De Casteljau).
func partida(a, b Cruz, t float64) (Cruz, Cruz, Cruz) {
	p1, p2 := mas(a.En, a.Asas[Derecha]), mas(b.En, b.Asas[Izquierda])
	a1, medio, b1 := entre(a.En, p1, t), entre(p1, p2, t), entre(p2, b.En, t)
	a2, b2 := entre(a1, medio, t), entre(medio, b1, t)
	n := Cruz{En: entre(a2, b2, t)}
	n.Asas[Izquierda], n.Asas[Derecha] = menos(a2, n.En), menos(b2, n.En)
	a.Asas[Derecha], b.Asas[Izquierda] = menos(a1, a.En), menos(b1, b.En)
	// Las otras dos van de las de un lado a las del otro como va el parche por ahí.
	s := t * t * (3 - 2*t)
	n.Asas[Arriba], n.Asas[Abajo] = entre(a.Asas[Arriba], b.Asas[Arriba], s), entre(a.Asas[Abajo], b.Asas[Abajo], s)
	return a, n, b
}

// SinColumna junta las casillas que hay a los lados de una, que no es de las de fuera.
func (m Malla) SinColumna(i int) Malla {
	sale := Malla{Columnas: m.Columnas - 1, Filas: m.Filas}
	for j := range m.Filas {
		fila := slices.Clone(m.Nudos[j*m.Columnas : (j+1)*m.Columnas])
		a, n, b := &fila[i-1], fila[i], &fila[i+1]
		a.Vista, b.Vista = juntas(a.Vista, n.Vista, b.Vista)
		a.Foto, b.Foto = juntas(a.Foto, n.Foto, b.Foto)
		sale.Nudos = append(sale.Nudos, slices.Delete(fila, i, i+1)...)
	}
	return sale
}

// juntas es lo contrario de [partida]: las asas se estiran lo que la curva se alarga.
func juntas(a, n, b Cruz) (Cruz, Cruz) {
	uno, otro := math.Hypot(n.En[0]-a.En[0], n.En[1]-a.En[1]), math.Hypot(b.En[0]-n.En[0], b.En[1]-n.En[1])
	t := uno / max(uno+otro, 1e-9)
	a.Asas[Derecha] = por(a.Asas[Derecha], 1/max(t, 0.02))
	b.Asas[Izquierda] = por(b.Asas[Izquierda], 1/max(1-t, 0.02))
	return a, b
}

// alReves cambia las filas por las columnas.
func (m Malla) alReves() Malla {
	sale := Malla{Columnas: m.Filas, Filas: m.Columnas}
	vuelta := func(c Cruz) Cruz {
		c.Asas = [4]Punto{c.Asas[Arriba], c.Asas[Abajo], c.Asas[Izquierda], c.Asas[Derecha]}
		return c
	}
	for i := range m.Columnas {
		for j := range m.Filas {
			n := *m.nudo(i, j)
			n.Vista, n.Foto = vuelta(n.Vista), vuelta(n.Foto)
			sale.Nudos = append(sale.Nudos, n)
		}
	}
	return sale
}

// ConFila y SinFila hacen lo mismo que las de las columnas.
func (m Malla) ConFila(j int, t float64) Malla { return m.alReves().ConColumna(j, t).alReves() }

// SinFila junta las casillas que hay encima y debajo de una.
func (m Malla) SinFila(j int) Malla { return m.alReves().SinColumna(j).alReves() }
