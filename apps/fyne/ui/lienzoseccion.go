// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import "fyne.io/fyne/v2"

// # El lienzo de una sección (conjunto)
//
// Dentro de un conjunto (`apps/fyne/conjunto`, Sytue One en las tiendas de Apple) varias
// secciones comparten UNA ventana, y cada una ve un APODERADO de su lienzo que guarda
// sus teclas, sus runas y sus atajos y solo los deja llegar mientras está al frente. Lo
// que `ui` apunta por lienzo tiene que saberlo:
//
//   - lo que es de la VENTANA —la pila de avisos, el cajón abierto, el portal de las
//     pistas, la barra de «?»— se apunta con el lienzo real aunque llegue el apoderado
//     (`claveLienzo`, [LienzoApoderado]);
//   - lo que es de la SECCIÓN —su «atrás» ([AlAtras])— se apunta con el apoderado, y
//     `atras` pregunta primero a la que está al frente;
//   - quien busca el lienzo de un objeto para ponerle un atajo ([LienzoDeSeccion]) recibe
//     el de su sección, no el real, que lo vería la ventana entera con otra al frente.
//
// Fuera de un conjunto nada de esto cambia nada: no hay apoderados y el lienzo de la
// sección es el de la ventana.

// LienzoApoderado es el lienzo que una sección de un conjunto ve en lugar del real: lo
// cumple el apoderado de `conjunto`, y dice cuál es el real.
type LienzoApoderado interface {
	fyne.Canvas
	LienzoReal() fyne.Canvas
}

// lienzoReal es el lienzo de la ventana: el mismo, o el real si es un apoderado.
func lienzoReal(c fyne.Canvas) fyne.Canvas {
	if a, es := c.(LienzoApoderado); es {
		return a.LienzoReal()
	}
	return c
}

// PonerSeccionAlFrente dice qué sección está al frente bajo esta barra: `c` es su lienzo
// (el apoderado que le dio el conjunto). Lo llama el anfitrión del conjunto cada vez que
// cambia de sección; una app suelta no lo llama nunca.
func (b *BarraSuite) PonerSeccionAlFrente(c fyne.Canvas) { b.alFrente = c }

// seccionAlFrente es el lienzo de la sección al frente en la ventana de `c`, o nil si la
// ventana no es un conjunto.
func seccionAlFrente(c fyne.Canvas) fyne.Canvas {
	if b := barraSuiteDe(lienzoReal(c)); b != nil {
		return b.alFrente
	}
	return nil
}

// LienzoDeSeccion es el lienzo en el que `o` está montado TAL COMO LO VE SU SECCIÓN: el
// apoderado de la que está al frente si la ventana es un conjunto (`o` solo está en el
// árbol con su sección al frente), y el de la ventana si no. Es el que hay que usar para
// ponerle atajos o teclas a la ventana desde un widget, en vez de
// `Driver().CanvasForObject`, que siempre da el real. nil si `o` no está montado.
func LienzoDeSeccion(o fyne.CanvasObject) fyne.Canvas {
	c := lienzoDe(o)
	if c == nil {
		return nil
	}
	if s := seccionAlFrente(c); s != nil {
		return s
	}
	return c
}
