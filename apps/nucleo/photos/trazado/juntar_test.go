// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// enRectas es un camino hecho rectas, para contar vueltas muchas veces.
func enRectas(c Camino) [][]Punto {
	sale := make([][]Punto, len(c))
	for i, k := range c {
		k.Cerrada = true
		sale[i] = puntosDe(k.rectas())
	}
	return sale
}

// vueltasDe son las que da alrededor de un punto, y lo cerca que pasa.
func vueltasDe(c [][]Punto, p Punto) (vueltas int, cerca float64) {
	cerca = math.Inf(1)
	for _, r := range c {
		for i := 1; i < len(r); i++ {
			a, b := r[i-1], r[i]
			d := menos(b, a)
			t := 0.0
			if l := d[0]*d[0] + d[1]*d[1]; l > 0 {
				t = min(1, max(0, ((p[0]-a[0])*d[0]+(p[1]-a[1])*d[1])/l))
			}
			cerca = min(cerca, largoDe(menos(entre(a, b, t), p)))
			if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(p[1]-a[1])*(b[0]-a[0])/(b[1]-a[1]) {
				vueltas += signo(b[1] > a[1])
			}
		}
	}
	return vueltas, cerca
}

// alAzar es una curva cerrada cualquiera, que se puede cruzar consigo misma.
func alAzar(r *rand.Rand, nudos int, curva bool) Curva {
	c := Curva{Cerrada: true}
	for range nudos {
		p := Punto{r.Float64() * 200, r.Float64() * 200}
		n := Nudo{P: p, Antes: p, Despues: p}
		if curva {
			n.Antes = mas(p, Punto{r.Float64()*120 - 60, r.Float64()*120 - 60})
			n.Despues = mas(p, Punto{r.Float64()*120 - 60, r.Float64()*120 - 60})
		}
		c.Nudos = append(c.Nudos, n)
	}
	return c
}

func figuraEn(t *testing.T, cual string, q Params, x, y, w, h float64) Camino {
	t.Helper()
	p := model.Paso{Tipo: model.PasoTrazado, Figura: cual, Params: q}
	c, err := De(&p, w, h, 200)
	if err != nil {
		t.Fatal(err)
	}
	return c.a(func(p Punto) Punto { return Punto{p[0] + x, p[1] + y} })
}

// quiereJuntas mira, punto a punto, que en lo que sale se esté dentro justo donde toca.
func quiereJuntas(t *testing.T, nombre string, zonas []zona, ops []int, sale Camino) {
	t.Helper()
	si, rectas, hecho := enCadena(ops), make([][][]Punto, len(zonas)), enRectas(sale)
	for i := range zonas {
		rectas[i] = enRectas(zonas[i].c)
	}
	malos, mirados := 0, 0
	for y := 0.5; y < 200; y += 7.1 {
		for x := 0.5; x < 200; x += 7.1 {
			p := Punto{x, y}
			dentro, cerca := make([]bool, len(zonas)), math.Inf(1)
			for i := range zonas {
				v, d := vueltasDe(rectas[i], p)
				dentro[i], cerca = zonas[i].dentro(v), min(cerca, d)
			}
			if cerca < 0.3 {
				continue
			}
			mirados++
			v, _ := vueltasDe(hecho, p)
			if v != 0 && v != 1 {
				t.Fatalf("%s: %d vueltas en %v", nombre, v, p)
			}
			if (v == 1) != si(dentro) {
				malos++
			}
		}
	}
	if malos > 0 {
		t.Fatalf("%s: %d puntos mal de %d", nombre, malos, mirados)
	}
}

func TestLoQueSaleEsLoQueToca(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for i := range 80 {
		cuantas := 2 + r.IntN(3)
		zonas, ops := make([]zona, 0, cuantas), make([]int, 0, cuantas)
		for range cuantas {
			zonas = append(zonas, zona{c: Camino{alAzar(r, 3+r.IntN(5), r.IntN(3) > 0)}, parImpar: r.IntN(2) == 0})
			ops = append(ops, r.IntN(4))
		}
		quiereJuntas(t, fmt.Sprint("al azar ", i), zonas, ops, juntar(zonas, ops, 0.0006))
	}
}

// Con los nudos en los cruces de una cuadrícula, casi todas comparten lados y esquinas.
func TestLosLadosCompartidos(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	enCuadros := func(p Punto) Punto { return Punto{math.Round(p[0]/40) * 40, math.Round(p[1]/40) * 40} }
	for i := range 150 {
		cuantas := 2 + r.IntN(4)
		zonas, ops := make([]zona, 0, cuantas), make([]int, 0, cuantas)
		for range cuantas {
			c := Camino{alAzar(r, 3+r.IntN(5), r.IntN(3) == 0)}
			zonas = append(zonas, zona{c: c.a(enCuadros), parImpar: r.IntN(2) == 0})
			ops = append(ops, r.IntN(4))
		}
		// Lo que se pierde al guardarlas.
		for _, z := range zonas {
			for j := range z.c[0].Nudos {
				n := &z.c[0].Nudos[j]
				n.P = mas(n.P, Punto{r.Float64()*2e-4 - 1e-4, r.Float64()*2e-4 - 1e-4})
			}
		}
		quiereJuntas(t, fmt.Sprint("en cuadros ", i), zonas, ops, juntar(zonas, ops, 0.0006))
	}
}

// Figuras de verdad, unas encima de otras: iguales, giradas un cuarto, y que solo se rozan.
func TestFigurasQueSeRozan(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	cuales := []struct {
		figura string
		q      Params
	}{
		{model.FiguraElipse, nil},
		{model.FiguraRectangulo, nil},
		{model.FiguraRectangulo, Params{"esquina1": 0.5, "clase1": 1}},
		{model.FiguraEstrella, Params{"lados": 5, "radio": 0.5}},
		{model.FiguraRosquilla, Params{"radio": 0.5, "fin": 360}},
		{model.FiguraEngranaje, Params{"lados": 8, "radio": 0.8, "agujero": 0.3, "diente": 0.4, "base": 0.6}},
		{model.FiguraCorazon, Params{"lobulos": 0.8}},
	}
	for i := range 120 {
		cuantas := 2 + r.IntN(3)
		zonas, ops := make([]zona, 0, cuantas), make([]int, 0, cuantas)
		for range cuantas {
			f := cuales[r.IntN(len(cuales))]
			lado := 40 * float64(1+r.IntN(3))
			c := figuraEn(t, f.figura, f.q, 40*float64(r.IntN(3)), 40*float64(r.IntN(3)), lado, lado)
			if r.IntN(4) == 0 {
				c = c.a(func(p Punto) Punto { return Punto{200 - p[1], p[0]} })
			}
			zonas, ops = append(zonas, zona{c: c}), append(ops, r.IntN(4))
		}
		quiereJuntas(t, fmt.Sprint("figuras ", i), zonas, ops, juntar(zonas, ops, 0.0006))
	}
}

// nudosDe es dónde están los de un camino, curva a curva, y sus asas si no están en ellos.
func nudosDe(c Camino) string {
	curvas := make([]string, 0, len(c))
	for _, k := range c {
		nudos := make([]string, 0, len(k.Nudos))
		for _, n := range k.Nudos {
			en := func(p Punto) string {
				return fmt.Sprintf("%g,%g", math.Round(p[0]*100)/100+0, math.Round(p[1]*100)/100+0)
			}
			dicho := en(n.P)
			if largoDe(menos(n.Antes, n.P)) > 0.005 || largoDe(menos(n.Despues, n.P)) > 0.005 {
				dicho += "(" + en(n.Antes) + " " + en(n.Despues) + ")"
			}
			nudos = append(nudos, dicho)
		}
		curvas = append(curvas, strings.Join(nudos, " "))
	}
	return strings.Join(curvas, " · ")
}

// Lo que no se parte sale como estaba, con sus mismos nudos.
func TestLoQueNoSeParteSigueIgual(t *testing.T) {
	circulo := func(x, y, lado float64) Camino { return figuraEn(t, model.FiguraElipse, nil, x, y, lado, lado) }
	cuadro := func(x, y, w, h float64) Camino { return figuraEn(t, model.FiguraRectangulo, nil, x, y, w, h) }
	for _, c := range []struct {
		nombre string
		formas []Camino
		op     int
		quiere string
	}{
		{"un cuadro y el de al lado son uno", []Camino{cuadro(0, 0, 100, 100), cuadro(100, 0, 100, 100)}, model.JuntaSuma, "0,0 200,0 200,100 0,100"},
		{"uno encima de otro igual", []Camino{cuadro(0, 0, 100, 100), cuadro(0, 0, 100, 100)}, model.JuntaSuma, "0,0 100,0 100,100 0,100"},
		{"y si se quitan, nada", []Camino{cuadro(0, 0, 100, 100), cuadro(0, 0, 100, 100)}, model.JuntaResta, ""},
		{"una esquina", []Camino{cuadro(0, 0, 100, 100), cuadro(50, 50, 100, 100)}, model.JuntaResta, "0,0 100,0 100,50 50,50 50,100 0,100"},
		{"un agujero", []Camino{cuadro(0, 0, 100, 100), cuadro(25, 25, 50, 50)}, model.JuntaResta, "0,0 100,0 100,100 0,100 · 75,25 25,25 25,75 75,75"},
		{"dos que solo se tocan en una esquina", []Camino{cuadro(0, 0, 50, 50), cuadro(50, 50, 50, 50)}, model.JuntaSuma, "0,0 50,0 50,50 0,50 · 50,50 100,50 100,100 50,100"},
		{"dos que no se tocan, y lo común", []Camino{cuadro(0, 0, 40, 40), cuadro(50, 50, 40, 40)}, model.JuntaCruza, ""},
		{"el círculo de dentro", []Camino{circulo(0, 0, 100), circulo(25, 25, 50)}, model.JuntaCruza, nudosDe(circulo(25, 25, 50))},
	} {
		zonas, ops := make([]zona, 0, len(c.formas)), make([]int, 0, len(c.formas))
		for _, f := range c.formas {
			zonas, ops = append(zonas, zona{c: f}), append(ops, c.op)
		}
		if sale := nudosDe(juntar(zonas, ops, 0.0006)); sale != c.quiere {
			t.Errorf("%s: %s; se quería %s", c.nombre, sale, c.quiere)
		}
	}
	// Dos círculos que se cruzan: a cada uno le quedan tres de sus cuatro nudos, más los dos cruces.
	sale := juntar([]zona{{c: circulo(0, 0, 100)}, {c: circulo(50, 0, 100)}}, []int{0, 0}, 0.0006)
	if len(sale) != 1 || len(sale[0].Nudos) != 8 {
		t.Fatalf("dos círculos: %s", sale.SVG(1, 1))
	}
	picos := 0
	for _, n := range sale[0].Nudos {
		if n.Clase == model.NudoPico {
			picos++
		}
	}
	if picos != 2 {
		t.Errorf("%d picos: %s", picos, sale.SVG(1, 1))
	}
	// Una sola que se cruza consigo misma se queda en su contorno.
	ocho := Curva{Cerrada: true}
	for _, p := range []Punto{{0, 0}, {100, 100}, {100, 0}, {0, 100}} {
		ocho.Nudos = append(ocho.Nudos, Nudo{P: p, Antes: p, Despues: p})
	}
	if sale := juntar([]zona{{c: Camino{ocho}}}, []int{0}, 0.0006); len(sale) != 2 || len(sale[0].Nudos) != 3 || len(sale[1].Nudos) != 3 {
		t.Errorf("un ocho: %s", sale.SVG(1, 1))
	}
	// Y un rizo, en la gota que encierra, que son dos nudos.
	a, b := Punto{0, 100}, Punto{100, 100}
	rizo := Curva{Nudos: []Nudo{{P: a, Antes: a, Despues: Punto{200, -100}}, {P: b, Antes: Punto{-100, -100}, Despues: b}}}
	if sale := juntar([]zona{{c: Camino{rizo}}}, []int{0}, 0.0006); len(sale) != 2 || len(sale[0].Nudos) < 2 || len(sale[1].Nudos) < 2 {
		t.Errorf("un rizo: %s", sale.SVG(1, 1))
	}
}

func TestDividir(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for i := range 120 {
		var zonas []zona
		for range 2 + r.IntN(3) {
			zonas = append(zonas, zona{c: Camino{alAzar(r, 3+r.IntN(4), r.IntN(2) == 0)}})
		}
		if i%2 == 0 {
			linea := alAzar(r, 2+r.IntN(3), r.IntN(2) == 0)
			linea.Cerrada = false
			zonas = append(zonas, zona{c: Camino{linea}, corta: true})
		}
		partes := partidas(zonas, 0.0006).dividir(false)
		rectas, sale := make([][][]Punto, len(zonas)), make([][][]Punto, len(partes))
		for j := range zonas {
			rectas[j] = enRectas(zonas[j].c)
		}
		for j := range partes {
			sale[j] = enRectas(partes[j].c)
		}
		for y := 0.5; y < 200; y += 9.1 {
			for x := 0.5; x < 200; x += 9.1 {
				p, quiere, cerca := Punto{x, y}, -1, math.Inf(1)
				for j := range zonas {
					v, d := vueltasDe(rectas[j], p)
					if cerca = min(cerca, d); !zonas[j].corta && zonas[j].dentro(v) {
						quiere = j
					}
				}
				if cerca < 0.3 {
					continue
				}
				hay, cuantas := -1, 0
				for j := range partes {
					if v, _ := vueltasDe(sale[j], p); v != 0 {
						hay, cuantas = partes[j].z, cuantas+1
					}
				}
				if hay != quiere || cuantas > 1 {
					t.Fatalf("%d: en %v hay %d trozos, de la %d; se quería la %d", i, p, cuantas, hay, quiere)
				}
			}
		}
	}
}

func TestUnaLineaParteUnaForma(t *testing.T) {
	linea := func(p ...Punto) zona {
		c := Curva{}
		for _, q := range p {
			c.Nudos = append(c.Nudos, Nudo{P: q, Antes: q, Despues: q})
		}
		return zona{c: Camino{c}, corta: true}
	}
	cuadro := zona{c: figuraEn(t, model.FiguraRectangulo, nil, 0, 0, 100, 100)}
	for _, c := range []struct {
		nombre            string
		zonas             []zona
		partes, conLineas int
	}{
		{"de lado a lado", []zona{cuadro, linea(Punto{50, -20}, Punto{50, 120})}, 2, 5},
		{"que no llega", []zona{cuadro, linea(Punto{50, -20}, Punto{50, 60})}, 1, 3},
		{"por dentro", []zona{cuadro, linea(Punto{20, 20}, Punto{50, 60})}, 1, 2},
		{"dos en cruz", []zona{cuadro, linea(Punto{50, -20}, Punto{50, 120}), linea(Punto{-20, 50}, Punto{120, 50})}, 4, 12},
		{"dos que se cruzan y no llegan", []zona{cuadro, linea(Punto{50, 20}, Punto{50, 80}), linea(Punto{20, 50}, Punto{80, 50})}, 1, 5},
		{"un rodeo por dentro", []zona{cuadro, linea(Punto{20, 0}, Punto{20, 50}, Punto{80, 50}, Punto{80, 0})}, 2, 3},
		{"fuera", []zona{cuadro, linea(Punto{150, -20}, Punto{150, 120})}, 1, 2},
	} {
		l := partidas(c.zonas, 0.0006)
		if n := len(l.dividir(false)); n != c.partes {
			t.Errorf("%s: %d partes; se querían %d", c.nombre, n, c.partes)
		}
		if n := len(l.dividir(true)); n != c.conLineas {
			t.Errorf("%s: %d con las líneas; se querían %d", c.nombre, n, c.conLineas)
		}
	}
}
