// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// extremo es uno de los dos lados de una flecha: su clase, lo que mide a lo largo y cuánto entra, en píxeles.
type extremo struct {
	clase       int
	largo, mete float64
}

// extremos son los de la izquierda y la derecha. Entre los dos no miden más que la flecha.
func (f *figura) extremos() (izq, der extremo) {
	de := func(n string) extremo {
		e := extremo{int(f.q["extremo"+n]), f.q["largo"+n] * f.w, f.q["hondo"+n]}
		if f.hay("proporcion") {
			e.largo = f.q["largo"+n] * f.h
		}
		if e.clase == model.ExtremoLlano {
			e.largo = 0
		}
		return e
	}
	izq, der = de("1"), de("2")
	if suma := izq.largo + der.largo; suma > f.w {
		izq.largo, der.largo = izq.largo*f.w/suma, der.largo*f.w/suma
	}
	izq.mete, der.mete = izq.mete*izq.largo, der.mete*der.largo
	// Lo que una punta se estira hacia dentro sale de lo que mide el cuerpo.
	saca := func(e extremo) float64 {
		if e.clase != model.ExtremoFlecha {
			return 0
		}
		return max(0, -e.mete)
	}
	if quiere, queda := saca(izq)+saca(der), max(0, f.w-izq.largo-der.largo); quiere > queda {
		for _, e := range []*extremo{&izq, &der} {
			if saca(*e) > 0 {
				e.mete *= queda / quiere
			}
		}
	}
	return izq, der
}

func (f *figura) flecha() {
	izq, der := f.extremos()
	medio, cuerpo := f.h/2, f.q["cuerpo"]*f.h/2
	// Cada extremo se dibuja como si fuera el de la derecha: `u` es lo que falta para la punta, y `v`, lo que
	// hay desde el eje. El otro es el mismo con media vuelta.
	f.rematar(der, cuerpo, func(u, v float64) Punto { return Punto{f.w - u, medio + v} })
	f.rematar(izq, cuerpo, func(u, v float64) Punto { return Punto{u, medio - v} })
	f.acabar(true)
	f.asa("cuerpo", Punto{f.w / 2, medio}, Punto{f.w / 2, 0}, 0, 1)
	f.asasDeExtremo("1", izq, func(u, v float64) Punto { return Punto{u, medio - v} })
	f.asasDeExtremo("2", der, func(u, v float64) Punto { return Punto{f.w - u, medio + v} })
}

func (f *figura) asasDeExtremo(n string, e extremo, en func(u, v float64) Punto) {
	if e.clase == model.ExtremoLlano {
		return
	}
	hasta, uno := 1.0, f.w
	if f.hay("proporcion") {
		hasta, uno = min(4, f.w/f.h), f.h
	}
	f.asas = append(f.asas, Asa{
		Param: "largo" + n, En: en(e.largo, -f.h/2), Desde: en(0, -f.h/2), Hasta: en(hasta*uno, -f.h/2), V1: hasta,
	})
	if e.clase == model.ExtremoFlecha || e.clase == model.ExtremoCola {
		// En una punta, positivo es que el cuerpo entra en ella; en una cola, que la muesca entra en el cuerpo.
		if e.clase == model.ExtremoFlecha {
			f.asa("hondo"+n, en(2*e.largo, 0), en(0, 0), -1, 1)
		} else {
			f.asa("hondo"+n, en(-e.largo, 0), en(e.largo, 0), -1, 1)
		}
	}
}

// rematar dibuja un extremo de arriba abajo: el cuerpo llega a él con la mitad de su grueso.
func (f *figura) rematar(e extremo, cuerpo float64, en func(u, v float64) Punto) {
	alto, largo := f.h/2, e.largo
	parte := 0.0
	if alto > 0 {
		parte = min(1, cuerpo/alto)
	}
	pon := func(u, v float64) {
		if p := en(u, v); len(f.va.Nudos) == 0 {
			f.empezar(p)
		} else {
			f.recta(p)
		}
	}
	// Las que son iguales por arriba que por abajo.
	doble := func(puntos ...Punto) {
		for _, p := range puntos {
			pon(p[0], -p[1])
		}
		for i := len(puntos) - 1; i >= 0; i-- {
			pon(puntos[i][0], puntos[i][1])
		}
	}
	switch e.clase {
	case model.ExtremoFlecha:
		// El cuerpo no asoma por los lados de la punta.
		mete := min(e.mete, (1-parte)*largo)
		doble(Punto{largo - mete, cuerpo}, Punto{largo, alto}, Punto{0, 0})
	case model.ExtremoCola:
		entra := e.mete
		dentro, fuera := largo, 0.0 // dónde acaban la línea de dentro y la de fuera, por el borde
		if entra < 0 {
			fuera = -entra
		}
		if entra > 0 {
			dentro = largo - entra
		}
		eje := dentro + entra
		doble(Punto{eje + (dentro-eje)*parte, cuerpo}, Punto{dentro, alto}, Punto{fuera, alto}, Punto{fuera + entra, 0})
	case model.ExtremoCirculo:
		abre := math.Asin(parte)
		f.redondo(en, largo/2, largo/2, alto, math.Pi/2-abre)
	case model.ExtremoRedondo:
		f.redondo(en, largo, largo, cuerpo, 0)
	case model.ExtremoCuadrado:
		doble(Punto{largo, cuerpo}, Punto{largo, alto}, Punto{0, alto})
	case model.ExtremoRombo:
		doble(Punto{largo - parte*largo/2, cuerpo}, Punto{largo / 2, alto}, Punto{0, 0})
	default:
		doble(Punto{0, cuerpo})
	}
}

// redondo es un arco de elipse con su centro a `centro` de la punta, que empieza `antes` de lo alto.
func (f *figura) redondo(en func(u, v float64) Punto, centro, rx, ry, antes float64) {
	c, lado := en(centro, 0), en(centro-1, 0)
	sentido := lado[0] - c[0]
	f.arco(elipse{c[0], c[1], sentido * rx, sentido * ry}, 1, -antes, math.Pi+antes)
}
