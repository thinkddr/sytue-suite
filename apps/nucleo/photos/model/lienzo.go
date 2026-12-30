// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

// # El tamaño de la imagen y el del lienzo
//
// [PasoTamanyo] cambia cuántos píxeles tiene lo que hay; [PasoLienzo], cuánto se ve de ello: es un
// recorte que también puede agrandar, y lo que añade está vacío o es de un color. Los dos van en
// partes del marco que había, así que valen igual para la previa que para el original.

// Remuestreos son las maneras de cambiar de tamaño, en el orden del parámetro `modo`. Las dos
// últimas agrandan un dibujo hecho a píxeles dos, tres o cuatro veces sin emborronarlo.
var Remuestreos = []string{"vecino", "bilineal", "bicubico", "lanczos", "lanczosredondo", "xbr", "epx"}

// Los que hay que conocer por su nombre.
const (
	RemuestreoVecino = iota
	RemuestreoBilineal
	RemuestreoBicubico
	RemuestreoLanczos
	RemuestreoLanczosRedondo
	RemuestreoXBR
	RemuestreoEPX
)

const (
	// MaxEnderezar es cuánto se endereza, a un lado o al otro: lo de más es girar.
	MaxEnderezar = 45
	// MaxAlcance es hasta dónde llega un lienzo, en veces lo que mide la foto.
	MaxAlcance = 40
	// MaxLadoDelMarco y MaxPixelesDelMarco son lo mayor que puede salir una foto. Lo que se pida
	// de más se queda ahí, con su proporción.
	MaxLadoDelMarco    = 16384
	MaxPixelesDelMarco = 40_000_000
)

// deGeometria son los que un paso de geometría puede llevar o no: los puntos por pulgada, que solo
// se escriben en el fichero, y el color de lo que se añade.
var deGeometria = map[TipoPaso]limites{
	PasoTamanyo: {"ppp": {1, 9600}},
	PasoLienzo:  rgb,
}

func (p Paso) validaLienzo() error {
	ancho, alto := p.Params["ancho"], p.Params["alto"]
	if p.Tipo == PasoTamanyo {
		if p.Params["modo"] >= RemuestreoXBR && (ancho != alto || ancho != 2 && ancho != 3 && ancho != 4) {
			return invalido("un dibujo a píxeles se agranda dos, tres o cuatro veces")
		}
		return nil
	}
	if p.Tipo == PasoRecorte && (p.Params["x"]+ancho > 1.0000001 || p.Params["y"]+alto > 1.0000001) {
		return invalido("el recorte se sale del lienzo")
	}
	if ancho <= 0 || alto <= 0 {
		return invalido("el lienzo no puede tener lado cero")
	}
	if n := p.colores(); n != 0 && n != len(rgb) {
		return invalido("al color del lienzo le falta algo")
	}
	return nil
}

// Ajustar deja los números que se hayan salido de sus límites en el límite: lo que se recoloca al
// cambiar de marco puede irse más lejos de lo que admite una receta.
func (p *Paso) Ajustar() {
	enSuSitio(p.Params, rangos[p.Tipo], p.opcionales())
	if l, hay := numerosDePaso[p.Tipo]; hay {
		for i, v := range p.Puntos {
			de := l.De[i%len(l.De)]
			p.Puntos[i] = min(de[1], max(de[0], v))
		}
	}
}

// Ajustar es lo mismo con los de un efecto.
func (e *Efecto) Ajustar() {
	enSuSitio(e.Params, rangosDeEfecto[e.Tipo], opcionalesDeEfecto[e.Tipo])
}

func enSuSitio(q map[string]float64, limites ...limites) {
	for _, l := range limites {
		for n, de := range l {
			if v, hay := q[n]; hay {
				q[n] = min(de[1], max(de[0], v))
			}
		}
	}
}

func (p Paso) colores() (n int) {
	for c := range rgb {
		if _, hay := p.Params[c]; hay {
			n++
		}
	}
	return n
}

// PPP son los puntos por pulgada que dice la receta, o cero.
func (r Receta) PPP() (ppp float64) {
	for _, p := range r.Pasos {
		if v := p.Params["ppp"]; p.Tipo == PasoTamanyo && v > 0 {
			ppp = v
		}
	}
	return ppp
}
