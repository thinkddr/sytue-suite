// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"
	"reflect"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Los nudos a la vista
//
// Dónde está cada uno, cuál se toca y cuáles se rodean. En píxeles del marco, y contados como en las órdenes. El
// navegador hace las mismas cuentas en `editor/nudos.ts`, y los dos pasan los casos de `testdata/nudos.json`.

// Vista son las curvas de unas capas.
type Vista []CurvaALaVista

// CurvaALaVista es una de ellas, de qué capa es y qué número hace su primer nudo.
type CurvaALaVista struct {
	Curva
	Capa, Primero int
}

// AsaALaVista es una de las dos de un nudo: la de antes (0) o la de después (1).
type AsaALaVista struct {
	Nudo int   `json:"nudo"`
	Asa  int   `json:"asa"`
	En   Punto `json:"en"`
}

// VistaDe son las de esas capas; las que no son de curvas no tienen.
func VistaDe(ps []model.Paso, w, h float64) (v Vista) {
	n := 0
	for i := range ps {
		if ps[i].Tipo != model.PasoTrazado || ps[i].Figura != "" {
			continue
		}
		for _, c := range curvasEnMarco(&ps[i], w, h) {
			v = append(v, CurvaALaVista{c, i, n})
			n += len(c.Nudos)
		}
	}
	return v
}

// Cuantos nudos hay.
func (v Vista) Cuantos() int {
	if len(v) == 0 {
		return 0
	}
	ultima := v[len(v)-1]
	return ultima.Primero + len(ultima.Nudos)
}

// Curva es la que lleva ese nudo, y cuál de los suyos es. Sin él, nil.
func (v Vista) Curva(n int) (c *CurvaALaVista, i int) {
	for k := range v {
		if i := n - v[k].Primero; i >= 0 && i < len(v[k].Nudos) {
			return &v[k], i
		}
	}
	return nil, 0
}

// EsCabo dice si es el primero o el último de una curva abierta.
func (v Vista) EsCabo(n int) bool {
	c, i := v.Curva(n)
	return c != nil && c.esCabo(i)
}

// Asas son las que se enseñan con esos nudos elegidos: las suyas, y las que van hacia ellos desde los de al lado.
func (v Vista) Asas(elegidos []int) (asas []AsaALaVista) {
	for _, c := range v {
		n := len(c.Nudos)
		for i, x := range c.Nudos {
			elegido := func(j int) bool {
				if j < 0 || j >= n {
					if !c.Cerrada {
						return false
					}
					j = (j + n) % n
				}
				return slices.Contains(elegidos, c.Primero+j)
			}
			for lado, en := range [2]Punto{x.Antes, x.Despues} {
				if en != x.P && (elegido(i) || elegido(i+2*lado-1)) {
					asas = append(asas, AsaALaVista{c.Primero + i, lado, en})
				}
			}
		}
	}
	return asas
}

// Lo que se puede tocar.
const (
	TocaNudo  = "nudo"
	TocaAsa   = "asa"
	TocaTramo = "tramo"
)

// Toque es lo que hay en un punto: un nudo, un asa de las que se enseñan o el tramo que sale de un nudo. Sin Que,
// nada.
type Toque struct {
	Que  string `json:"que"`
	Nudo int    `json:"nudo"`
	Asa  int    `json:"asa"`
}

// Tocar es lo que hay a menos de `cerca`. Lo que está más cerca gana, y un nudo gana a su asa y a sus tramos.
func (v Vista) Tocar(p Punto, cerca float64, elegidos []int) (t Toque) {
	lejos := math.Inf(1)
	mira := func(en Punto, x Toque) {
		if d := largoDe(menos(en, p)); d <= cerca && d < lejos {
			lejos, t = d, x
		}
	}
	for _, c := range v {
		for i, n := range c.Nudos {
			mira(n.P, Toque{TocaNudo, c.Primero + i, 0})
		}
	}
	for _, a := range v.Asas(elegidos) {
		mira(a.En, Toque{TocaAsa, a.Nudo, a.Asa})
	}
	if t.Que != "" {
		return t
	}
	for _, c := range v {
		for i, tramo := range c.Tramos() {
			if tramo.caja().lleva(p, cerca) {
				mira(tramo.en(tramo.cerca(p)), Toque{TocaTramo, c.Primero + i, 0})
			}
		}
	}
	return t
}

// EnElLazo son los que rodea una línea, que se cierra sola.
func (v Vista) EnElLazo(lazo []Punto) (cuales []int) {
	for _, c := range v {
		for i, n := range c.Nudos {
			if rodeado(n.P, lazo) {
				cuales = append(cuales, c.Primero+i)
			}
		}
	}
	return cuales
}

func rodeado(p Punto, lazo []Punto) (si bool) {
	for i, a := range lazo {
		b := lazo[(i+1)%len(lazo)]
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < a[0]+(p[1]-a[1])/(b[1]-a[1])*(b[0]-a[0]) {
			si = !si
		}
	}
	return si
}

// Caja es la de esos nudos, con los parámetros de la de una forma; con `deCurvas`, la de lo que se ve de los
// tramos que hay entre ellos. Sin dos nudos no hay.
func (v Vista) Caja(cuales []int, w, h float64, deCurvas bool) (Params, bool) {
	var toda *caja
	pon := func(c caja) {
		if toda != nil {
			c = c.y(*toda)
		}
		toda = &c
	}
	elegidos := 0
	for _, c := range v {
		n := len(c.Nudos)
		tramos := c.Tramos()
		for i, x := range c.Nudos {
			if !slices.Contains(cuales, c.Primero+i) {
				continue
			}
			elegidos++
			pon(cajaDe(x.P))
			if deCurvas && i < len(tramos) && slices.Contains(cuales, c.Primero+(i+1)%n) {
				pon(tramos[i].caja())
			}
		}
	}
	if elegidos < 2 {
		return nil, false
	}
	ancho, alto := max(ladoMinimo, toda.Max[0]-toda.Min[0]), max(ladoMinimo, toda.Max[1]-toda.Min[1])
	return Params{
		"x": marco.Redondeado((toda.Min[0] + toda.Max[0]) / 2 / w), "y": marco.Redondeado((toda.Min[1] + toda.Max[1]) / 2 / h),
		"ancho": marco.Redondeado(ancho / max(w, h)), "estirar": marco.Redondeado(alto / ancho),
	}, true
}

// # Lo que va con una forma compuesta

var deSitio = []string{"x", "y", "ancho", "estirar", "angulo", "inclinar", "espejoh", "espejov"}

func mismoSitio(a, b Params) bool {
	return !slices.ContainsFunc(deSitio, func(p string) bool { return vale(a, p) != vale(b, p) })
}

// ConLoDeDentro lleva lo que llevan dentro las formas compuestas de `ahora` a donde haya ido su caja desde `antes`.
// `base` es lo que había al empezar el gesto: lo que se estrecha hasta nada tiene que poder volver a ensancharse.
func ConLoDeDentro(base, antes, ahora []model.Paso, w, h float64) []model.Paso {
	habia := compuestasDe(antes, nil)
	if len(habia) == 0 {
		return ahora
	}
	enBase := compuestasDe(base, nil)
	return conSusSitios(ahora, func(p model.Paso) model.Paso {
		cual := -1
		for i, x := range habia {
			if !mismosPasos(x.Pasos, p.Pasos) {
				continue
			}
			if mismoSitio(x.Params, p.Params) {
				return p
			}
			if cual < 0 {
				cual = i
			}
		}
		if cual < 0 {
			return p
		}
		de := *habia[cual]
		if len(enBase) == len(habia) && len(enBase[cual].Pasos) == len(de.Pasos) {
			de = *enBase[cual]
		}
		p.Pasos = ConSitio(de, p.Params, w, h).Pasos
		return p
	})
}

// Cenyidas pone la caja de las formas compuestas de `ahora` alrededor de lo que se ve de ellas, si ha cambiado lo que
// llevan dentro desde `antes`.
func Cenyidas(antes, ahora []model.Paso, w, h float64) []model.Paso {
	return cenyidas(compuestasDe(antes, nil), ahora, w, h)
}

func cenyidas(habia []*model.Paso, ahora []model.Paso, w, h float64) []model.Paso {
	sale := ahora
	for i, p := range ahora {
		if len(p.Pasos) == 0 || slices.ContainsFunc(habia, func(x *model.Paso) bool { return mismosPasos(x.Pasos, p.Pasos) }) {
			continue
		}
		p.Pasos = cenyidas(habia, p.Pasos, w, h)
		if p.EsCompuesta() {
			p = cenyida(p, w, h)
		} else if &p.Pasos[0] == &ahora[i].Pasos[0] {
			continue
		}
		if len(sale) > 0 && &sale[0] == &ahora[0] {
			sale = slices.Clone(ahora)
		}
		sale[i] = p
	}
	return sale
}

func compuestasDe(ps []model.Paso, sale []*model.Paso) []*model.Paso {
	for i := range ps {
		if ps[i].EsCompuesta() {
			sale = append(sale, &ps[i])
		}
		sale = compuestasDe(ps[i].Pasos, sale)
	}
	return sale
}

// conSusSitios cambia las que lo necesiten. Una compuesta dentro de otra va con ella.
func conSusSitios(ps []model.Paso, como func(model.Paso) model.Paso) []model.Paso {
	sale := ps
	for i := range ps {
		p := ps[i]
		if p.EsCompuesta() {
			p = como(p)
		}
		if mismosPasos(p.Pasos, ps[i].Pasos) {
			p.Pasos = conSusSitios(p.Pasos, como)
		}
		if mismosPasos(p.Pasos, ps[i].Pasos) {
			continue
		}
		if len(sale) > 0 && &sale[0] == &ps[0] {
			sale = slices.Clone(ps)
		}
		sale[i] = p
	}
	return sale
}

// mismosPasos: si lo que llevan dentro vale lo mismo, formas o lo que sean.
func mismosPasos(a, b []model.Paso) bool {
	if len(a) != len(b) {
		return false
	}
	return len(a) == 0 || &a[0] == &b[0] || reflect.DeepEqual(a, b)
}
