// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/visores"
)

// barrasHistograma son las del histograma del editor.
const barrasHistograma = 64

// Histograma es cuántos píxeles hay de cada luminancia, y el tanto por ciento que se ha
// quedado sin detalle por abajo y por arriba.
type Histograma struct {
	Barras         [barrasHistograma]int
	Sombras, Luces int
}

// histograma es el de la luz de lo contado. La web lo hace igual (`editor/histograma.ts`), con los
// mismos casos (`testdata/histograma.json`).
func histograma(n *visores.Cuenta) (h Histograma) {
	h.Barras = enBarras(&n.Canales[visores.Luz])
	if n.Pixeles == 0 {
		return h
	}
	tanto := func(hay int) int { return int(math.Floor(float64(hay)*100/float64(n.Pixeles) + 0.5)) }
	h.Sombras, h.Luces = tanto(h.Barras[0]), tanto(h.Barras[barrasHistograma-1])
	return h
}

// enBarras junta los tonos de cuatro en cuatro: así una foto pequeña no sale a dientes.
func enBarras(tonos *[256]int) (barras [barrasHistograma]int) {
	for v, hay := range tonos {
		barras[v*barrasHistograma/256] += hay
	}
	return barras
}

// ajusteAutomatico propone exposición y contraste para esas barras: lleva la mitad de los
// píxeles hacia el tono medio y estira lo que queda corto, sin quemar las luces. false, no
// hay nada que mejorar. Los topes y los redondeos los fijan los casos compartidos
// (`testdata/ajuste-automatico.json`).
func ajusteAutomatico(barras [barrasHistograma]int) (exposicion, contraste float64, hay bool) {
	total := 0
	for _, n := range &barras {
		total += n
	}
	if total == 0 {
		return 0, 0, false
	}
	percentil := func(q float64) float64 {
		acumulado := 0
		for i, n := range &barras {
			if acumulado += n; float64(acumulado) >= q*float64(total) {
				return (float64(i) + 0.5) / barrasHistograma
			}
		}
		return 1
	}
	bajo, medio, techo, alto := percentil(0.005), percentil(0.5), percentil(0.95), percentil(0.995)
	if alto-bajo < 2.0/barrasHistograma {
		return 0, 0, false // de un solo tono: no hay contraste que estirar
	}
	e := min(max(0.5*math.Log2(0.46/medio), -1), 1)
	if e > 0 {
		e = max(0, min(e, math.Log2(1.05/techo)))
	}
	c := min(max(0.6*(0.92/max((alto-bajo)*math.Pow(2, e), 0.1)-1), 0), 0.4)
	redondear := func(v float64) float64 {
		if v = math.Floor(v*100+0.5) / 100; math.Abs(v) < 0.05 {
			return 0
		}
		return v
	}
	e, c = redondear(e), redondear(c)
	return e, c, e != 0 || c != 0
}
