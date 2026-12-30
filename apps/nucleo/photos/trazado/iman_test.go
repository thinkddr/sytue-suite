// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func TestElImanDeLosNudos(t *testing.T) {
	uno := []Curva{picos(false, Punto{100, 100}, Punto{200, 103}, Punto{250, 180})}
	otra := enCapa(t, false, picos(true, Punto{300, 50}, Punto{350, 50}, Punto{350, 120}, Punto{300, 120}))
	fuera := func(x, y float64) *Punto { return &Punto{x, y} }
	for _, c := range []struct {
		nombre string
		de     []Curva
		o      Orden
		quiere string
		guias  []Guia
	}{
		{"sin iman", uno, Orden{Cuales: []int{1}, Nudo: 1, Va: Punto{10, 0}}, "100,100 210,103 250,180", nil},
		{"a la altura de otro", uno, Orden{Cuales: []int{1}, Nudo: 1, Va: Punto{10, 0}, Iman: &ImanDeNudos{Nudos: true, Cerca: 5}}, "100,100 210,100 250,180", []Guia{{Punto{100, 100}, Punto{210, 100}, GuiaAncho}}},
		{"y debajo de otro", uno, Orden{Cuales: []int{1}, Nudo: 1, Va: Punto{47, 0}, Iman: &ImanDeNudos{Nudos: true, Cerca: 5}}, "100,100 250,100 250,180", []Guia{{Punto{250, 180}, Punto{250, 100}, GuiaAlto}, {Punto{100, 100}, Punto{250, 100}, GuiaAncho}}},
		{"si está lejos, no", uno, Orden{Cuales: []int{1}, Nudo: 1, Va: Punto{10, 30}, Iman: &ImanDeNudos{Nudos: true, Cerca: 5}}, "100,100 210,133 250,180", nil},
		{"a un nudo de otra capa", uno, Orden{Cuales: []int{2}, Nudo: 2, Va: Punto{48, -57}, Iman: &ImanDeNudos{Trazo: true, Nudos: true, Cerca: 5}}, "100,100 200,103 300,120", []Guia{{Punto{300, 120}, Punto{300, 120}, GuiaTrazo}}},
		{"o a su línea", uno, Orden{Cuales: []int{2}, Nudo: 2, Va: Punto{48, -100}, Iman: &ImanDeNudos{Trazo: true, Cerca: 5}}, "100,100 200,103 300,80", []Guia{{Punto{300, 80}, Punto{300, 80}, GuiaTrazo}}},
		{"el que se lleva", uno, Orden{Cuales: []int{0, 1}, Nudo: 0, Va: Punto{0, 74}, Iman: &ImanDeNudos{Nudos: true, Cerca: 4}}, "100,174 200,177 250,180", nil},
		{"o cualquiera", uno, Orden{Cuales: []int{0, 1}, Nudo: 0, Va: Punto{0, 74}, Iman: &ImanDeNudos{Nudos: true, Todos: true, Cerca: 4}}, "100,177 200,180 250,180", []Guia{{Punto{250, 180}, Punto{200, 180}, GuiaAncho}}},
		{"y lo que no pega, a lo de fuera", uno, Orden{Cuales: []int{1}, Nudo: 1, Va: Punto{10, 0}, Iman: &ImanDeNudos{Nudos: true, Cerca: 5, Fuera: fuera(12, 4)}}, "100,100 212,100 250,180", []Guia{{Punto{100, 100}, Punto{212, 100}, GuiaAncho}}},
		{"en recto no se pega a nada", uno, Orden{Cuales: []int{1}, Nudo: 1, Va: Punto{10, 1}, Recto: true, Iman: &ImanDeNudos{Nudos: true, Cerca: 5}}, "100,100 210,103 250,180", nil},
		{"un cabo encima de otro", uno, Orden{Cuales: []int{2}, Nudo: 2, Va: Punto{-146, -78}, Cose: 6}, "100,100 200,103 100,100", nil},
		{"pero solo si va él solo", uno, Orden{Cuales: []int{1, 2}, Nudo: 2, Va: Punto{-146, -78}, Cose: 6}, "100,100 54,25 104,102", nil},
	} {
		if c.o.Que = "mover"; c.guias == nil {
			c.guias = []Guia{}
		}
		h, err := Ordenar([]model.Paso{enCapa(t, false, c.de...)}, marcoW, marcoH, c.o, otra)
		if err != nil {
			t.Fatal(err)
		}
		if sale := dichoDe(h.Pasos[0]); sale != c.quiere {
			t.Errorf("%s: %s; se quería %s", c.nombre, sale, c.quiere)
		}
		igual := slices.EqualFunc(h.Guias, c.guias, func(a, b Guia) bool { return a.Clase == b.Clase && casi(a.De, b.De, 0.01) && casi(a.A, b.A, 0.01) })
		if !igual {
			t.Errorf("%s: guías %v; se querían %v", c.nombre, h.Guias, c.guias)
		}
	}
}

// El segundo nudo de una curva nueva se pega como los que vengan: al primero, a otra curva o a su rumbo.
func TestLaCurvaNuevaSePega(t *testing.T) {
	otra := enCapa(t, false, picos(true, Punto{300, 50}, Punto{350, 50}, Punto{350, 120}, Punto{300, 120}))
	muestra := enCapa(t, false, picos(false, Punto{0, 0}, Punto{10, 10}))
	iman := &ImanDeNudos{Nudos: true, Cerca: 5}
	for _, x := range []struct {
		nombre string
		en     Punto
		recto  bool
		iman   *ImanDeNudos
		quiere string
	}{
		{"sin iman", Punto{200, 103}, false, nil, "100,100 200,103(190,103 210,103)"},
		{"a la altura del primero", Punto{200, 103}, false, iman, "100,100 200,100(190,100 210,100)"},
		{"y debajo de otra", Punto{297, 160}, false, iman, "100,100 300,160(290,160 310,160)"},
		{"la de muestra no está", Punto{12, 200}, false, iman, "100,100 12,200(2,200 22,200)"},
		{"en su rumbo", Punto{200, 203}, true, iman, "100,100 201.5,201.5(191.5,201.5 211.5,201.5)"},
	} {
		c := &model.Curva{Nudos: []float64{0, 100, 100, 0, 0, 0, 0, 1, x.en[0], x.en[1], -10, 0, 10, 0}}
		h, err := Ordenar([]model.Paso{muestra}, marcoW, marcoH, Orden{Que: "otra", Sola: true, Curva: c, Recto: x.recto, Iman: x.iman}, otra)
		if err != nil {
			t.Fatal(err)
		}
		if sale := dichoDe(h.Pasos[0]); sale != x.quiere {
			t.Errorf("%s: %s; se quería %s", x.nombre, sale, x.quiere)
		}
		n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Nudos[1]
		if d := menos(n.Despues, n.P); !casi(d, Punto{10, 0}, 0.01) || n.Clase != model.NudoSuave {
			t.Errorf("%s: el asa va a %v y es de la clase %d", x.nombre, d, n.Clase)
		}
	}
}

// Las asas, en los ángulos con los que se construye.
func TestLasAsasEnObra(t *testing.T) {
	// Un tramo de 100 a lo ancho, con su otra asa hacia arriba y a la derecha.
	c := Curva{Nudos: []Nudo{
		{P: Punto{100, 100}, Antes: Punto{100, 100}, Despues: Punto{120, 100}},
		{P: Punto{200, 100}, Antes: Punto{170, 60}, Despues: Punto{200, 100}},
	}}
	for _, x := range []struct {
		nombre     string
		en, quiere Punto
		igual      bool
	}{
		{"hacia el otro nudo", Punto{130, 102}, Punto{130, 100}, false},
		{"en ángulo recto", Punto{102, 70}, Punto{100, 70}, false},
		{"como en un espejo", Punto{118.5, 74}, Punto{119.14, 74.48}, false},
		{"y tan larga", Punto{128, 60}, Punto{130, 60}, true},
		{"a la par", Punto{88, 86}, Punto{88.96, 85.28}, false},
		{"y en ángulo recto con ella", Punto{117, 88}, Punto{116.64, 87.52}, false},
		{"lejos de todo", Punto{160, 70}, Punto{160, 70}, false},
	} {
		o := Orden{Que: "asa", Nudo: 0, Asa: 1, En: x.en, Suelto: true, Iman: &ImanDeNudos{Obra: true, Cerca: 4}}
		h := ordenada(t, o, enCapa(t, false, c))
		n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Nudos[0]
		if !casi(n.Despues, x.quiere, 0.1) {
			t.Errorf("%s: %v; se quería %v", x.nombre, n.Despues, x.quiere)
		}
		igual := slices.ContainsFunc(h.Guias, func(g Guia) bool { return g.Clase == GuiaIgual })
		obra := slices.ContainsFunc(h.Guias, func(g Guia) bool { return g.Clase == GuiaObra && casi(g.A, n.Despues, 0.01) })
		if igual != x.igual || obra != (x.nombre != "lejos de todo") {
			t.Errorf("%s: guías %v", x.nombre, h.Guias)
		}
	}
	// Un asa también se pega a los nudos, si se pide, y a lo de fuera.
	o := Orden{Que: "asa", Nudo: 0, Asa: 1, En: Punto{197, 60}, Iman: &ImanDeNudos{Nudos: true, Asas: true, Cerca: 4, Fuera: &Punto{195, 62}}}
	h := ordenada(t, o, enCapa(t, false, c))
	if n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Nudos[0]; !casi(n.Despues, Punto{200, 62}, 0.01) {
		t.Errorf("pegada a un nudo: %v", n.Despues)
	}
	o.Iman.Asas = false
	h = ordenada(t, o, enCapa(t, false, c))
	if n := curvasEnMarco(&h.Pasos[0], marcoW, marcoH)[0].Nudos[0]; !casi(n.Despues, Punto{197, 60}, 0.01) {
		t.Errorf("sin pedirlo: %v", n.Despues)
	}
}

// Dónde va a caer un nudo que aún no está.
func TestPegarUnPunto(t *testing.T) {
	c := enCapa(t, false, picos(false, Punto{100, 100}, Punto{200, 150}))
	m := &ImanDeNudos{Nudos: true, Trazo: true, Cerca: 5}
	h := ordenada(t, Orden{Que: "pegar", En: Punto{203, 52}, Iman: m}, c)
	if h.En == nil || !casi(*h.En, Punto{200, 52}, 0.01) || len(h.Guias) != 1 || h.Pasos[0].Params["x"] != c.Params["x"] {
		t.Errorf("sale %+v", h)
	}
	h = ordenada(t, Orden{Que: "pegar", En: Punto{149, 128}, Iman: m}, c)
	if h.En == nil || math.Abs((h.En[1]-100)-(h.En[0]-100)/2) > 0.01 {
		t.Errorf("a la línea: %+v", h.En)
	}
	// Sin ninguna capa no hay a qué pegarse, salvo a lo de fuera.
	if h = ordenada(t, Orden{Que: "pegar", En: Punto{203, 52}, Iman: &ImanDeNudos{Nudos: true, Cerca: 5, Fuera: &Punto{205, 50}}}); !casi(*h.En, Punto{205, 50}, 0) {
		t.Errorf("sale %v", h.En)
	}
	// Cerca del principio, la cierra aunque no haya imán.
	l := enCapa(t, false, picos(false, Punto{100, 100}, Punto{200, 150}, Punto{100, 150}))
	if h = ordenada(t, Orden{Que: "seguir", Nudo: 2, En: Punto{103, 97}, Cose: 6}, l); !h.Pasos[0].Curvas[0].Cerrada {
		t.Errorf("no se ha cerrado: %s", dichoDe(h.Pasos[0]))
	}
	if h = ordenada(t, Orden{Que: "seguir", Nudo: 2, En: Punto{103, 92}, Cose: 6}, l); h.Pasos[0].Curvas[0].Cerrada {
		t.Error("se ha cerrado desde lejos")
	}
	// Al seguir una curva se pega igual, y no a su propio cabo.
	h = ordenada(t, Orden{Que: "seguir", Nudo: 1, En: Punto{103, 170}, Iman: m}, c)
	if dichoDe(h.Pasos[0]) != "100,100 200,150 100,170" {
		t.Errorf("sale %s", dichoDe(h.Pasos[0]))
	}
}
