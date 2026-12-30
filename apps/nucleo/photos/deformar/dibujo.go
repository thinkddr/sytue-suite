// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package deformar

import (
	"maps"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// tramos son los de una curva dibujada con rectas.
const tramos = 12

// Lineas son las que enseñan encima de la foto cómo es una capa, en partes del marco: la rejilla de una
// malla, los cuadros de una perspectiva con tantas casillas a lo ancho y a lo alto —con una, solo sus
// lados—, lo que abarca la vista de una esfera y, de unas anclas, de dónde a dónde va cada una. El
// navegador dibuja las mismas (`testdata/dibujo.json`).
func Lineas(p model.Paso, casillas int) [][]Punto {
	switch p.Tipo {
	case model.PasoMalla:
		return MallaDe(p).lineas()
	case model.PasoPlanos:
		var l [][]Punto
		z := PlanosDe(p)
		for cara := range z.Caras {
			l = append(l, cuadricula(z.cuadro(z.Vista, cara), casillas)...)
		}
		return l
	case model.PasoAnclas:
		var l [][]Punto
		for i, todos := 0, enPuntos(p.Puntos); i+1 < len(todos); i += 2 {
			l = append(l, []Punto{todos[i], todos[i+1]})
		}
		return l
	case model.PasoProyeccion:
		if len(p.Puntos) == 8 {
			return cuadricula(Cuadro(enPuntos(p.Puntos)), casillas)
		}
		return contornoDeVista(p.Params)
	}
	return nil
}

// Borde es el de una malla, o el de cada cuadro de una perspectiva: dentro de él se coge para llevarla
// entera.
func Borde(p model.Paso) [][]Punto {
	switch {
	case p.Tipo == model.PasoMalla:
		m := MallaDe(p)
		l := m.lineas()
		izquierda, abajo := slices.Clone(l[m.Filas]), slices.Clone(l[m.Filas-1])
		slices.Reverse(izquierda)
		slices.Reverse(abajo)
		return [][]Punto{slices.Concat(l[0], l[m.Filas+m.Columnas-1], abajo, izquierda)}
	case p.Tipo == model.PasoPlanos:
		var b [][]Punto
		z := PlanosDe(p)
		for cara := range z.Caras {
			c := z.cuadro(z.Vista, cara)
			b = append(b, c[:])
		}
		return b
	case p.Tipo == model.PasoProyeccion && len(p.Puntos) == 8:
		return [][]Punto{enPuntos(p.Puntos)}
	}
	return nil
}

// Punta es la de una de las asas de un nudo, donde se ve.
func (n Nudo) Punta(asa int) Punto { return mas(n.Vista.En, n.Vista.Asas[asa]) }

// AsasQueSalen son las que enseña un nudo: hacia un borde no sale ninguna curva.
func (m Malla) AsasQueSalen(n int) (asas []int) {
	i, j := n%m.Columnas, n/m.Columnas
	for asa, sale := range [...]bool{Izquierda: i > 0, Derecha: i < m.Columnas-1, Arriba: j > 0, Abajo: j < m.Filas-1} {
		if sale {
			asas = append(asas, asa)
		}
	}
	return asas
}

func (m Malla) lineas() [][]Punto {
	curva := func(l []Punto, a, b Cruz, sale, llega int) []Punto {
		q := [4]Punto{a.En, mas(a.En, a.Asas[sale]), mas(b.En, b.Asas[llega]), b.En}
		for i := range tramos {
			var s Punto
			for k, w := range pesos(float64(i+1) / tramos) {
				s = mas(s, por(q[k], w))
			}
			l = append(l, s)
		}
		return l
	}
	sale := make([][]Punto, 0, m.Filas+m.Columnas)
	for j := range m.Filas {
		l := []Punto{m.nudo(0, j).Vista.En}
		for i := range m.Columnas - 1 {
			l = curva(l, m.nudo(i, j).Vista, m.nudo(i+1, j).Vista, Derecha, Izquierda)
		}
		sale = append(sale, l)
	}
	for i := range m.Columnas {
		l := []Punto{m.nudo(i, 0).Vista.En}
		for j := range m.Filas - 1 {
			l = curva(l, m.nudo(i, j).Vista, m.nudo(i, j+1).Vista, Abajo, Arriba)
		}
		sale = append(sale, l)
	}
	return sale
}

func cuadricula(c Cuadro, casillas int) [][]Punto {
	m := DelCuadro(c)
	en := func(u, v float64) Punto {
		x, y := m.Aplicar(u, v)
		return Punto{x, y}
	}
	l := make([][]Punto, 0, 2*(casillas+1))
	for i := range casillas + 1 {
		k := float64(i) / float64(casillas)
		l = append(l, []Punto{en(k, 0), en(k, 1)}, []Punto{en(0, k), en(1, k)})
	}
	return l
}

// contornoDeVista es el de lo que se ve mirando a un sitio de la esfera. Donde la foto da la vuelta se
// parte en dos líneas.
func contornoDeVista(q map[string]float64) [][]Punto {
	e, tan := EsferaDe(q["giro"], q["cabeceo"], q["alabeo"]), math.Tan(q["campo"]*math.Pi/360)
	esquinas := [5]Punto{{-1, 1}, {1, 1}, {1, -1}, {-1, -1}, {-1, 1}}
	var sale [][]Punto
	l := make([]Punto, 0, 4*tramos+1)
	for i := range 4*tramos + 1 {
		lado := min(3, i/tramos)
		p := entre(esquinas[lado], esquinas[lado+1], float64(i-lado*tramos)/tramos)
		a := enLaFoto(e.deLaVista(vector{p[0] * tan, p[1] * tan / proporcionDeEsfera, 1}))
		if n := len(l); n > 0 && math.Abs(a[0]-l[n-1][0]) > 0.5 {
			sale, l = append(sale, l), nil
		}
		l = append(l, a)
	}
	return append(sale, l)
}

// Mira es el punto de una foto de 360×180 al que mira la vista de una proyección.
func Mira(q map[string]float64) Punto {
	return Punto{0.5 + q["giro"]/360, 0.5 - q["cabeceo"]/180}
}

// ConModo es la misma vista de la otra clase: a una se le ponen las esquinas y a la otra, hacia dónde
// mira.
func ConModo(p model.Paso, modo float64) model.Paso {
	p = p.Clonar()
	redonda := map[string]float64{"giro": 0, "cabeceo": 0, "alabeo": 0, "campo": 90}
	if p.Params["modo"] = modo; modo == model.ProyeccionEsfera {
		maps.Copy(p.Params, redonda)
		p.Puntos = nil
		return p
	}
	maps.DeleteFunc(p.Params, func(q string, _ float64) bool { _, suyo := redonda[q]; return suyo })
	p.Puntos = enNumeros(Entero[:])
	return p
}

// Mirando deja la vista mirando a un punto.
func Mirando(p model.Paso, a Punto) model.Paso {
	p = p.Clonar()
	p.Params["giro"] = enGrados(360 * (min(1, max(0, a[0])) - 0.5))
	p.Params["cabeceo"] = enGrados(180 * (0.5 - min(1, max(0, a[1]))))
	return p
}
