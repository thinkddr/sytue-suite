// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"errors"
	"math"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// El marco de estas pruebas.
const (
	marcoW = 400.0
	marcoH = 300.0
)

// enCapa es una capa con esas curvas, con su caja girada y dada la vuelta: nada de lo que se hace con los nudos
// tiene que notarlo.
func enCapa(t *testing.T, girada bool, c ...Curva) model.Paso {
	t.Helper()
	p := model.Paso{Tipo: model.PasoTrazado, Params: Params{"opacidad": 1, "tinta": 1}}
	if girada {
		p.Params["angulo"], p.Params["inclinar"], p.Params["espejoh"] = 30, 20, 1
	}
	p = conCurvas(p, marcoW, marcoH, c)
	if err := p.Valida(); err != nil {
		t.Fatal(err)
	}
	return p
}

// picos es una curva de rectas.
func picos(cerrada bool, p ...Punto) Curva {
	c := Curva{Cerrada: cerrada}
	for _, q := range p {
		c.Nudos = append(c.Nudos, Nudo{P: q, Antes: q, Despues: q})
	}
	return c
}

func suave(antes, p, despues Punto) Nudo {
	return Nudo{P: p, Antes: antes, Despues: despues, Clase: model.NudoSuave}
}

func dichoDe(p model.Paso) string { return nudosDe(curvasEnMarco(&p, marcoW, marcoH)) }

func cuadroDe(t *testing.T, girada bool) model.Paso {
	return enCapa(t, girada, picos(true, Punto{100, 100}, Punto{200, 100}, Punto{200, 200}, Punto{100, 200}))
}

func ordenada(t *testing.T, o Orden, ps ...model.Paso) Hecho {
	t.Helper()
	h, err := Ordenar(ps, marcoW, marcoH, o)
	if err != nil {
		t.Fatalf("%s: %v", o.Que, err)
	}
	return h
}

func TestLasOrdenesDeNudos(t *testing.T) {
	onda := Curva{Nudos: []Nudo{
		{P: Punto{50, 100}, Antes: Punto{50, 100}, Despues: Punto{80, 40}},
		suave(Punto{120, 60}, Punto{150, 100}, Punto{180, 140}),
		{P: Punto{250, 100}, Antes: Punto{220, 160}, Despues: Punto{250, 100}},
	}}
	abierta := picos(false, Punto{50, 50}, Punto{150, 50}, Punto{150, 150}, Punto{50, 150})
	fuera := &Punto{-10, 0}
	for _, c := range []struct {
		nombre  string
		de      []Curva
		o       Orden
		quiere  string
		elegido []int
	}{
		{"mover uno", nil, Orden{Que: "mover", Cuales: []int{2}, Va: Punto{30, 10}}, "100,100 200,100 230,210 100,200", []int{2}},
		{"mover dos, de 45 en 45", nil, Orden{Que: "mover", Cuales: []int{1, 2}, Va: Punto{30, 4}, Recto: true}, "100,100 230,100 230,200 100,200", []int{1, 2}},
		{"mover uno con sus asas", []Curva{onda}, Orden{Que: "mover", Cuales: []int{1}, Va: Punto{0, 20}}, "50,100(50,100 80,40) 150,120(120,80 180,160) 250,100(220,160 250,100)", []int{1}},
		{"y sin ellas", []Curva{onda}, Orden{Que: "mover", Cuales: []int{1}, Va: Punto{0, 20}, Fijas: true}, "50,100(50,100 80,40) 150,120(120,60 180,140) 250,100(220,160 250,100)", []int{1}},
		{"y copiando las de otro", []Curva{onda}, Orden{Que: "mover", Cuales: []int{1}, Va: Punto{0, 0}, Como: 1}, "50,100(50,100 80,40) 150,100(150,100 180,40) 250,100(220,160 250,100)", []int{1}},
		{"un asa: la otra gira con ella", []Curva{onda}, Orden{Que: "asa", Cuales: []int{1}, Nudo: 1, Asa: 1, En: Punto{150, 160}}, "50,100(50,100 80,40) 150,100(150,50 150,160) 250,100(220,160 250,100)", []int{1}},
		{"o no, si se suelta", []Curva{onda}, Orden{Que: "asa", Nudo: 1, Asa: 0, En: Punto{150, 60}, Suelto: true}, "50,100(50,100 80,40) 150,100(150,60 180,140) 250,100(220,160 250,100)", nil},
		{"de 45 en 45", []Curva{onda}, Orden{Que: "asa", Nudo: 0, Asa: 1, En: Punto{100, 105}, Recto: true}, "50,100(50,100 100,100) 150,100(120,60 180,140) 250,100(220,160 250,100)", nil},
		{"o por donde iba", []Curva{onda}, Orden{Que: "asa", Nudo: 0, Asa: 1, En: Punto{91, 19}, Recto: true}, "50,100(50,100 90.6,18.8) 150,100(120,60 180,140) 250,100(220,160 250,100)", nil},
		{"poner uno donde se toca", nil, Orden{Que: "anyadir", Nudo: 3, En: Punto{98, 130}}, "100,100 200,100 200,200 100,200 100,130", []int{4}},
		{"quitar dos", []Curva{abierta}, Orden{Que: "quitar", Cuales: []int{0, 2}}, "150,50 50,150", []int{}},
		{"enderezar un tramo", []Curva{onda}, Orden{Que: "recta", Nudo: 0}, "50,100 150,100(150,100 180,140) 250,100(220,160 250,100)", nil},
		{"quitar un tramo abre la curva por ahí", nil, Orden{Que: "soltar", Nudo: 1}, "200,200 100,200 100,100 200,100", nil},
		{"o la deja en dos", []Curva{abierta}, Orden{Que: "soltar", Nudo: 1}, "50,50 150,50 · 150,150 50,150", nil},
		{"y lo que se queda en un nudo no está", []Curva{abierta}, Orden{Que: "soltar", Nudo: 0}, "150,50 150,150 50,150", nil},
		{"enderezar los que van de un elegido a otro", []Curva{onda}, Orden{Que: "recta", Nudo: -1, Cuales: []int{0, 1, 2}}, "50,100 150,100 250,100", []int{0, 1, 2}},
		{"o quitarlos", nil, Orden{Que: "soltar", Nudo: -1, Cuales: []int{0, 1, 2}}, "200,200 100,200 100,100", []int{0, 2}},
		{"y todos menos uno", []Curva{abierta}, Orden{Que: "soltar", Nudo: -1, Cuales: []int{1, 2, 3}}, "50,50 150,50", []int{1}},
		{"partir detrás de uno", nil, Orden{Que: "partir", Cuales: []int{0, 3}}, "100,100 150,100 200,100 200,200 100,200 100,150", []int{1, 5}},
		{"romper por uno", nil, Orden{Que: "romper", Cuales: []int{1}}, "200,100 200,200 100,200 100,100 200,100", []int{4}},
		{"y por dos", nil, Orden{Que: "romper", Cuales: []int{1, 3}}, "200,100 200,200 100,200 · 100,200 100,100 200,100", []int{2, 5}},
		{"cerrar", []Curva{abierta}, Orden{Que: "cerrar"}, "50,50 150,50 150,150 50,150", nil},
		{"unir dos por donde están más cerca", []Curva{picos(false, Punto{10, 10}, Punto{50, 10}), picos(false, Punto{10, 90}, Punto{60, 20})}, Orden{Que: "unir"}, "10,10 50,10 60,20 10,90", nil},
		{"o por los cabos elegidos", []Curva{picos(false, Punto{10, 10}, Punto{50, 10}), picos(false, Punto{10, 90}, Punto{60, 20})}, Orden{Que: "unir", Cuales: []int{0, 2}}, "50,10 10,10 10,90 60,20", []int{1, 2}},
		{"coser dos cabos juntos", []Curva{picos(false, Punto{10, 10}, Punto{50, 10}), picos(false, Punto{50, 10}, Punto{60, 90})}, Orden{Que: "coser", Cuales: []int{1}}, "10,10 50,10 60,90", []int{1}},
		{"o los de la misma", []Curva{picos(false, Punto{10, 10}, Punto{50, 10}, Punto{30, 60}, Punto{10, 10})}, Orden{Que: "coser", Cuales: []int{3}}, "10,10 50,10 30,60", []int{0}},
		{"darle la vuelta", []Curva{onda}, Orden{Que: "revertir", Cuales: []int{0}}, "250,100(250,100 220,160) 150,100(180,140 120,60) 50,100(80,40 50,100)", []int{2}},
		{"y a una cerrada, por el mismo nudo", nil, Orden{Que: "revertir"}, "100,100 100,200 200,200 200,100", nil},
		{"hacer picos", []Curva{onda}, Orden{Que: "clase", Cuales: []int{1}, Clase: model.NudoPico}, "50,100(50,100 80,40) 150,100(120,60 180,140) 250,100(220,160 250,100)", []int{1}},
		{"a un lado", []Curva{abierta}, Orden{Que: "alinear", Cuales: []int{0, 1, 2}, Eje: 0, Lado: -1}, "50,50 50,50 50,150 50,150", []int{0, 1, 2}},
		{"al medio de la foto", []Curva{abierta}, Orden{Que: "alinear", Cuales: []int{0}, Eje: 1, Marco: true}, "50,150 150,50 150,150 50,150", []int{0}},
		{"repartir", []Curva{picos(false, Punto{10, 0}, Punto{20, 50}, Punto{90, 0}, Punto{110, 50})}, Orden{Que: "repartir", Cuales: []int{0, 1, 2, 3}}, "10,0 43.33,50 76.67,0 110,50", []int{0, 1, 2, 3}},
		{"seguir por el final", []Curva{abierta}, Orden{Que: "seguir", Nudo: 3, En: Punto{20, 100}, Va: Punto{0, -30}, Clase: 1}, "50,50 150,50 150,150 50,150 20,100(20,130 20,70)", []int{4}},
		{"por el principio", []Curva{abierta}, Orden{Que: "seguir", Nudo: 0, En: Punto{20, 100}, Va: Punto{0, 30}, Clase: 1}, "20,100(20,130 20,70) 50,50 150,50 150,150 50,150", []int{0}},
		{"sin asa de llegada", []Curva{abierta}, Orden{Que: "seguir", Nudo: 3, En: Punto{20, 100}, Va: Punto{0, -30}, Llega: &Punto{}}, "50,50 150,50 150,150 50,150 20,100(20,100 20,70)", []int{4}},
		{"en recto", []Curva{abierta}, Orden{Que: "seguir", Nudo: 3, En: Punto{20, 146}, Recto: true}, "50,50 150,50 150,150 50,150 20,150", []int{4}},
		{"hasta el principio, que la cierra", []Curva{abierta}, Orden{Que: "seguir", Nudo: 3, En: Punto{50, 50}}, "50,50 150,50 150,150 50,150", []int{0}},
		{"llegando por un asa", []Curva{abierta}, Orden{Que: "seguir", Nudo: 0, En: Punto{50, 150}, Va: Punto{20, 0}, Llega: fuera}, "50,150(50,150 40,150) 50,50 150,50 150,150", []int{0}},
		{"otra curva en la capa", []Curva{abierta}, Orden{Que: "otra", Curva: &model.Curva{Nudos: []float64{0, 5, 5, 0, 0, 0, 0, 0, 9, 9, 0, 0, 0, 0}}}, "50,50 150,50 150,150 50,150 · 5,5 9,9", []int{5}},
		{"o en el sitio de la de muestra", []Curva{abierta}, Orden{Que: "otra", Sola: true, Curva: &model.Curva{Nudos: []float64{0, 5, 5, 0, 0, 0, 0, 0, 9, 9, 0, 0, 0, 0}}}, "5,5 9,9", []int{1}},
	} {
		for _, girada := range []bool{false, true} {
			p := cuadroDe(t, girada)
			if c.de != nil {
				p = enCapa(t, girada, c.de...)
			}
			antes := dichoDe(p)
			h := ordenada(t, c.o, p)
			if sale := dichoDe(h.Pasos[0]); sale != c.quiere {
				t.Errorf("%s (girada: %v):\n  sale    %s\n  quiere  %s", c.nombre, girada, sale, c.quiere)
			}
			if c.elegido == nil {
				c.elegido = []int{}
			}
			if !slices.Equal(h.Cuales, c.elegido) {
				t.Errorf("%s: quedan elegidos %v; se querían %v", c.nombre, h.Cuales, c.elegido)
			}
			if dichoDe(p) != antes {
				t.Errorf("%s: ha tocado la capa de partida", c.nombre)
			}
			if girada && len(h.Pasos[0].Curvas[0].Nudos) > 14 && h.Pasos[0].Params["angulo"] != 30 {
				t.Errorf("%s: la caja ya no está girada: %v", c.nombre, h.Pasos[0].Params)
			}
		}
	}
}

// Una orden de «llegar por un asa» a la que se le dice que no la hay no cuenta como la del otro lado.
func TestLoQueNoSePuedePedir(t *testing.T) {
	for _, o := range []Orden{
		{Que: "volar"},
		{Que: "asa", Nudo: 4},
		{Que: "asa", Nudo: -1},
		{Que: "clase", Cuales: []int{0}, Clase: 7},
		{Que: "seguir", Nudo: 0, En: Punto{1, 1}},
		{Que: "llevar", Cuales: []int{0}},
		{Que: "otra"},
		{Que: "recta", Nudo: -1, Cuales: []int{0, 2}},
		{Que: "otra", Curva: &model.Curva{Nudos: []float64{0, 5, 5, 0, 0, 0, 0}}},
	} {
		if _, err := Ordenar([]model.Paso{cuadroDe(t, false)}, marcoW, marcoH, o); !errors.Is(err, model.ErrInvalidInput) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	abierta := enCapa(t, false, picos(false, Punto{50, 50}, Punto{150, 50}, Punto{150, 150}))
	for _, o := range []Orden{{Que: "tirar", Nudo: 2}, {Que: "seguir", Nudo: 1}} {
		if _, err := Ordenar([]model.Paso{abierta}, marcoW, marcoH, o); !errors.Is(err, model.ErrInvalidInput) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	figura := model.Paso{Tipo: model.PasoTrazado, Figura: model.FiguraElipse, Params: Params{"x": 0.5, "y": 0.5, "ancho": 0.2}}
	if _, err := Ordenar([]model.Paso{figura}, marcoW, marcoH, Orden{Que: "cerrar"}); !errors.Is(err, model.ErrInvalidInput) {
		t.Errorf("una figura no tiene nudos: %v", err)
	}
}

func TestQuitarTodosQuitaLaCapa(t *testing.T) {
	h := ordenada(t, Orden{Que: "quitar", Cuales: []int{0, 1, 2}}, cuadroDe(t, false))
	if h.Pasos[0].Tipo != "" || len(h.Cuales) != 0 {
		t.Errorf("sigue ahí: %+v", h)
	}
}

// Los nudos se cuentan por todas las capas elegidas, y solo cambian las que se tocan.
func TestVariasCapas(t *testing.T) {
	una, otra := cuadroDe(t, false), enCapa(t, true, picos(false, Punto{250, 50}, Punto{300, 50}, Punto{300, 90}))
	h := ordenada(t, Orden{Que: "mover", Cuales: []int{5}, Va: Punto{0, -20}}, una, otra)
	if dichoDe(h.Pasos[1]) != "250,50 300,30 300,90" {
		t.Errorf("sale %s", dichoDe(h.Pasos[1]))
	}
	if h.Pasos[0].Params["x"] != una.Params["x"] || &h.Pasos[0].Curvas[0] != &una.Curvas[0] {
		t.Error("la otra no se tenía que tocar")
	}
	// Unidas, son de la primera, y la segunda ya no está.
	tercera := enCapa(t, false, picos(false, Punto{10, 10}, Punto{50, 10}))
	h = ordenada(t, Orden{Que: "unir"}, tercera, otra)
	if dichoDe(h.Pasos[0]) != "10,10 50,10 250,50 300,50 300,90" || h.Pasos[1].Tipo != "" {
		t.Errorf("unidas: %s y %+v", dichoDe(h.Pasos[0]), h.Pasos[1])
	}
}

func casi(a, b Punto, cuanto float64) bool { return largoDe(menos(a, b)) <= cuanto }

// Cuatro nudos listos en las esquinas de un cuadrado hacen un círculo.
func TestLosNudosListos(t *testing.T) {
	c := picos(true, Punto{100, 50}, Punto{150, 100}, Punto{100, 150}, Punto{50, 100})
	h := ordenada(t, Orden{Que: "clase", Cuales: []int{0, 1, 2, 3}, Clase: model.NudoListo}, enCapa(t, false, c))
	k := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0]
	for _, tramo := range k.Tramos() {
		for s := 0.0; s <= 1; s += 0.1 {
			if r := largoDe(menos(tramo.en(s), Punto{100, 100})); math.Abs(r-50) > 0.05 {
				t.Fatalf("a %g del centro", r)
			}
		}
	}
	// Al mover uno cambian los de al lado, y el de enfrente no.
	h = ordenada(t, Orden{Que: "mover", Cuales: []int{0}, Va: Punto{0, -30}}, h.Pasos...)
	m := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0]
	for i, cambia := range []bool{true, true, false, true} {
		if casi(menos(m.Nudos[i].Antes, m.Nudos[i].P), menos(k.Nudos[i].Antes, k.Nudos[i].P), 0.01) == cambia {
			t.Errorf("el nudo %d: %v y %v", i, k.Nudos[i], m.Nudos[i])
		}
	}
	// Poner uno en medio no mueve la curva.
	h = ordenada(t, Orden{Que: "anyadir", Nudo: 0, En: m.Tramos()[0].en(0.3)}, h.Pasos...)
	n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0]
	a, b := m.Tramos()[0], n.Tramos()
	for s := 0.0; s <= 1; s += 0.1 {
		p := a.en(s)
		if !casi(b[0].en(b[0].cerca(p)), p, 0.01) && !casi(b[1].en(b[1].cerca(p)), p, 0.01) {
			t.Errorf("la curva se ha movido en %v", p)
		}
	}
	// Y en una abierta los cabos salen como llega el de al lado.
	arco := picos(false, Punto{50, 100}, Punto{100, 50}, Punto{150, 100})
	h = ordenada(t, Orden{Que: "clase", Cuales: []int{0, 1, 2}, Clase: model.NudoListo}, enCapa(t, true, arco))
	for _, tramo := range curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Tramos() {
		if r := largoDe(menos(tramo.en(0.5), Punto{100, 100})); math.Abs(r-50) > 0.05 {
			t.Errorf("el arco pasa a %g del centro", r)
		}
	}
}

func TestHacerSuave(t *testing.T) {
	// Sin asas, las del arco de sus vecinos.
	h := ordenada(t, Orden{Que: "clase", Cuales: []int{1}, Clase: model.NudoSuave}, cuadroDe(t, false))
	n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Nudos[1]
	if n.Clase != model.NudoSuave || n.clase() != model.NudoSuave || !casi(rumbo(menos(n.Despues, n.P)), Punto{math.Sqrt2 / 2, math.Sqrt2 / 2}, 1e-3) {
		t.Errorf("sale %+v", n)
	}
	// Con dos que no van en la misma recta, entre las dos, y tan largas como eran.
	c := Curva{Nudos: []Nudo{
		{P: Punto{50, 100}, Antes: Punto{50, 100}, Despues: Punto{50, 100}},
		{P: Punto{150, 100}, Antes: Punto{100, 100}, Despues: Punto{150, 170}},
		{P: Punto{250, 200}, Antes: Punto{250, 200}, Despues: Punto{250, 200}},
	}}
	h = ordenada(t, Orden{Que: "clase", Cuales: []int{1}, Clase: model.NudoSuave}, enCapa(t, false, c))
	n = curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Nudos[1]
	k := math.Sqrt2 / 2
	if !casi(n.Antes, Punto{150 - 50*k, 100 - 50*k}, 0.01) || !casi(n.Despues, Punto{150 + 70*k, 100 + 70*k}, 0.01) {
		t.Errorf("sale %+v", n)
	}
}

// El punto del que se tira va a donde se lleva.
func TestTirarDeUnTramo(t *testing.T) {
	for _, s := range []float64{0.2, 0.5, 0.75} {
		p := cuadroDe(t, true)
		de := Punto{100 + 100*s, 100}
		h := ordenada(t, Orden{Que: "tirar", Nudo: 0, En: de, Va: Punto{10, -40}}, p)
		tramo := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Tramos()[0]
		a := mas(de, Punto{10, -40})
		if en := tramo.en(tramo.cerca(a)); !casi(en, a, 0.01) {
			t.Errorf("tirando de %v no pasa por %v, sino por %v", de, a, en)
		}
	}
	// Un nudo suave no se quiebra.
	onda := Curva{Nudos: []Nudo{
		{P: Punto{50, 100}, Antes: Punto{50, 100}, Despues: Punto{80, 40}},
		suave(Punto{120, 60}, Punto{150, 100}, Punto{180, 140}),
		{P: Punto{250, 100}, Antes: Punto{220, 160}, Despues: Punto{250, 100}},
	}}
	h := ordenada(t, Orden{Que: "tirar", Nudo: 1, En: Punto{200, 130}, Va: Punto{0, 40}}, enCapa(t, false, onda))
	n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Nudos[1]
	if n.clase() != model.NudoSuave || math.Abs(largoDe(menos(n.Antes, n.P))-50) > 0.01 {
		t.Errorf("se ha quebrado: %+v", n)
	}
}

// Quitar el nudo que se acaba de poner con «ajustando» deja la curva como estaba.
func TestQuitarAjustando(t *testing.T) {
	c := Curva{Nudos: []Nudo{
		{P: Punto{50, 200}, Antes: Punto{50, 200}, Despues: Punto{80, 40}},
		{P: Punto{250, 200}, Antes: Punto{300, 60}, Despues: Punto{250, 200}},
	}}
	for _, cerrada := range []bool{false, true} {
		c.Cerrada = cerrada
		p := enCapa(t, false, c)
		h := ordenada(t, Orden{Que: "anyadir", Nudo: 0, En: Punto{150, 80}}, p)
		h = ordenada(t, Orden{Que: "quitar", Cuales: h.Cuales, Ajusta: true}, h.Pasos...)
		n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0]
		if len(n.Nudos) != 2 || !casi(n.Nudos[0].Despues, Punto{80, 40}, 0.5) || !casi(n.Nudos[1].Antes, Punto{300, 60}, 0.5) {
			t.Errorf("cerrada %v: sale %s", cerrada, dichoDe(h.Pasos[0]))
		}
	}
	// Sin ajustar, las asas de los otros siguen como las dejó ponerlo.
	c.Cerrada = false
	h := ordenada(t, Orden{Que: "anyadir", Nudo: 0, En: Punto{150, 80}}, enCapa(t, false, c))
	puesto := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0]
	h = ordenada(t, Orden{Que: "quitar", Cuales: h.Cuales}, h.Pasos...)
	if n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0]; !casi(n.Nudos[0].Despues, puesto.Nudos[0].Despues, 0.01) {
		t.Errorf("sale %s", dichoDe(h.Pasos[0]))
	}
}

// Lo que se le hace a una caja se les hace a los nudos.
func TestLlevarLosNudos(t *testing.T) {
	de := Params{"x": 0.375, "y": 0.5, "ancho": 0.25}
	for _, c := range []struct {
		nombre string
		a      Params
		quiere string
	}{
		{"al doble de ancho", Params{"x": 0.375, "y": 0.5, "ancho": 0.5, "estirar": 0.5}, "100,100 200,100 250,200 50,200"},
		{"girada", Params{"x": 0.375, "y": 0.5, "ancho": 0.25, "angulo": 90}, "100,100 200,100 100,200 100,100"},
		{"a otro sitio", Params{"x": 0.625, "y": 0.5, "ancho": 0.25}, "100,100 200,100 300,200 200,200"},
	} {
		h := ordenada(t, Orden{Que: "llevar", Cuales: []int{2, 3}, De: de, A: c.a}, cuadroDe(t, false))
		if sale := dichoDe(h.Pasos[0]); sale != c.quiere {
			t.Errorf("%s: %s; se quería %s", c.nombre, sale, c.quiere)
		}
	}
}

// Alisar quita las esquinas, y cada vez más.
func TestAlisar(t *testing.T) {
	p := cuadroDe(t, false)
	esquina := func(p model.Paso) float64 {
		cerca := math.Inf(1)
		for _, tramo := range curvasEnMarco(&p, marcoW, marcoH)[0].Tramos() {
			cerca = min(cerca, largoDe(menos(tramo.en(tramo.cerca(Punto{100, 100})), Punto{100, 100})))
		}
		return cerca
	}
	antes := 0.0
	for range 4 {
		p = ordenada(t, Orden{Que: "alisar"}, p).Pasos[0]
		c := curvasEnMarco(&p, marcoW, marcoH)[0]
		if ahora := esquina(p); ahora < antes+0.5 {
			t.Errorf("la esquina queda a %g, y antes a %g", ahora, antes)
		} else {
			antes = ahora
		}
		if !c.Cerrada || len(c.Nudos) > 16 {
			t.Errorf("sale con %d nudos", len(c.Nudos))
		}
		for _, n := range c.Nudos {
			if n.Clase != model.NudoSuave {
				t.Errorf("queda un pico en %v", n.P)
			}
		}
	}
	// Los cabos de una abierta no se mueven.
	h := ordenada(t, Orden{Que: "alisar"}, enCapa(t, false, picos(false, Punto{50, 50}, Punto{150, 50}, Punto{150, 150})))
	c := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0]
	if c.Cerrada || !casi(c.Nudos[0].P, Punto{50, 50}, 0.01) || !casi(c.Nudos[len(c.Nudos)-1].P, Punto{150, 150}, 0.01) {
		t.Errorf("sale %s", dichoDe(h.Pasos[0]))
	}
}

// Una capa que se queda en una recta vuelve a ser una línea, que se coge por sus dos cabos.
func TestUnaRectaEsUnaLinea(t *testing.T) {
	h := ordenada(t, Orden{Que: "quitar", Cuales: []int{1}}, enCapa(t, true, picos(false, Punto{50, 50}, Punto{150, 50}, Punto{150, 150})))
	if p := h.Pasos[0]; !EsRecta(&p) || dichoDe(p) != "50,50 150,150" || p.Params["angulo"] != 45 || p.Params["estirar"] != altoDeRecta {
		t.Errorf("sale %s, %v", dichoDe(p), p.Params)
	}
	// Y moverle un cabo la deja en línea.
	h = ordenada(t, Orden{Que: "mover", Cuales: []int{1}, Va: Punto{0, -100}}, h.Pasos...)
	if p := h.Pasos[0]; !EsRecta(&p) || dichoDe(p) != "50,50 150,50" || p.Params["angulo"] != 0 {
		t.Errorf("sale %s, %v", dichoDe(p), p.Params)
	}
}
