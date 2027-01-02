// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Una punta de flecha se piensa con la línea yendo hacia la derecha: su pico está en el cero, y se mide en
// veces el grosor.
type punta struct {
	// largo es dónde se acaba la línea, desde el pico, para que no asome.
	largo float64
	// llena son sus lados, y hueca, los de una de la que solo se dibuja el borde.
	llena, hueca []Punto
	// rayas son líneas sueltas, del grosor de la que las lleva.
	rayas [][]Punto
}

// deCirculo son los lados de uno de ese radio, con el pico en el cero.
func deCirculo(r float64) []Punto {
	const n = 48
	p := make([]Punto, n)
	for i := range p {
		sen, cos := math.Sincos(2 * math.Pi * float64(i) / n)
		p[i] = Punto{r*cos - r, r * sen}
	}
	return p
}

// Las huecas y las abiertas se dibujan por el medio de su borde: su pico está donde hace falta para que el de
// fuera llegue al cero.
var puntas = map[int]punta{
	model.PuntaFlecha:        {largo: 2.8, llena: []Punto{{0, 0}, {-3, 1.75}, {-3, -1.75}}},
	model.PuntaAbierta:       {largo: 0.73, rayas: [][]Punto{{{-2.73, 1.9}, {-0.73, 0}, {-2.73, -1.9}}}},
	model.PuntaAfilada:       {largo: 3, llena: []Punto{{0, 0}, {-4, 1.75}, {-3, 0}, {-4, -1.75}}},
	model.PuntaDoble:         {largo: 5.6, llena: []Punto{{0, 0}, {-3, 1.75}, {-3, 0.5}, {-5.8, 1.75}, {-5.8, -1.75}, {-3, -0.5}, {-3, -1.75}}},
	model.PuntaCirculo:       {largo: 1.5, llena: deCirculo(1.5)},
	model.PuntaCuadrada:      {largo: 1.5, llena: []Punto{{0, -1.5}, {0, 1.5}, {-3, 1.5}, {-3, -1.5}}},
	model.PuntaRombo:         {largo: 2, llena: []Punto{{0, 0}, {-2, 1.75}, {-4, 0}, {-2, -1.75}}},
	model.PuntaBarra:         {largo: 0.5, llena: []Punto{{0, -2}, {0, 2}, {-1, 2}, {-1, -2}}},
	model.PuntaFlechaHueca:   {largo: 3.5, hueca: []Punto{{-1, 0}, {-3.5, 1.5}, {-3.5, -1.5}}},
	model.PuntaCirculoHueco:  {largo: 3, hueca: corridas(deCirculo(1.25), -0.5)},
	model.PuntaCuadradaHueca: {largo: 3, hueca: []Punto{{-0.5, -1.25}, {-0.5, 1.25}, {-3, 1.25}, {-3, -1.25}}},
	model.PuntaRomboHueco:    {largo: 4, hueca: []Punto{{-0.74, 0}, {-2.37, 1.5}, {-4, 0}, {-2.37, -1.5}}},
	model.PuntaCola:          {largo: 1.5, llena: []Punto{{0, 1.5}, {-3, 1.5}, {-1.5, 0}, {-3, -1.5}, {0, -1.5}, {1.5, 0}}},
}

func corridas(p []Punto, cuanto float64) []Punto {
	for i := range p {
		p[i][0] += cuanto
	}
	return p
}

// conPuntas dibuja las de los dos cabos y devuelve lo que queda de línea entre ellas.
func (t *trazo) conPuntas(p []paso) []paso {
	de, a := 0.0, t.total
	poner := func(clase int, talla float64, alReves bool) {
		pt, hay := puntas[clase]
		if !hay {
			return
		}
		talla *= 2 * t.medio
		corta := pt.largo * talla
		// Más corta que su punta, la línea se queda en nada.
		if !t.l.PuntaFuera {
			corta = min(corta, t.total)
		}
		pico := p[len(p)-1].Punto
		if alReves {
			pico = p[0].Punto
		}
		if t.l.PuntaFuera {
			hacia := t.rumboEnCabo(p, alReves, 0)
			t.punta(pt, mas(pico, por(hacia, corta)), hacia, talla)
			return
		}
		if alReves {
			de = corta
		} else {
			a = t.total - corta
		}
		// Mira hacia donde va la línea al llegar a ella, no hacia donde acaba.
		t.punta(pt, pico, t.rumboEnCabo(p, alReves, corta), talla)
	}
	poner(t.l.Punta1, t.l.Talla1, true)
	poner(t.l.Punta2, t.l.Talla2, false)
	if de >= a {
		return nil
	}
	if de == 0 && a == t.total {
		return p
	}
	return trozo(p, de, a)
}

// rumboEnCabo es hacia dónde sale la línea por uno de sus cabos: desde donde la punta la corta.
func (t *trazo) rumboEnCabo(p []paso, alReves bool, corta float64) Punto {
	if alReves {
		if corta <= 0 {
			return rumbo(menos(p[0].Punto, p[1].Punto))
		}
		q := trozo(p, 0, corta)
		return rumbo(menos(p[0].Punto, q[len(q)-1].Punto))
	}
	n := len(p) - 1
	if corta <= 0 {
		return rumbo(menos(p[n].Punto, p[n-1].Punto))
	}
	return rumbo(menos(p[n].Punto, trozo(p, t.total-corta, t.total)[0].Punto))
}

func (t *trazo) punta(pt punta, pico, hacia Punto, talla float64) {
	lado := deLado(hacia)
	en := func(p Punto) Punto { return mas(pico, mas(por(hacia, p[0]*talla), por(lado, p[1]*talla))) }
	mover := func(p []Punto) []Punto {
		m := make([]Punto, len(p))
		for i := range p {
			m[i] = en(p[i])
		}
		return m
	}
	if pt.llena != nil {
		t.d.trozo(t.clase, mover(pt.llena)...)
	}
	// Los bordes de una hueca y las rayas de una abierta son una línea como otra, con sus esquinas.
	suya := trazo{d: t.d, l: &Linea{Grosor: talla, Inglete: 8}, clase: t.clase, medio: talla / 2}
	linea := func(p []Punto, cerrada bool) {
		if cerrada {
			p = append(p, p[0])
		}
		pasos := make([]paso, len(p))
		for i, k := range p {
			pasos[i] = paso{Punto: k, quiebro: len(p) < 12} // un círculo no tiene esquinas
		}
		suya.seguida(pasos, cerrada, [2]int{})
	}
	if pt.hueca != nil {
		linea(mover(pt.hueca), true)
	}
	for _, r := range pt.rayas {
		linea(mover(r), false)
	}
}
