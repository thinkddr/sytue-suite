// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import "time"

// Latido es la animación sin fin de los indicadores de carga ([animacionSinFin]) para el widget de
// una app que tenga que moverse mientras se ve: se duerme sola cuando nadie lo pinta. El renderer
// llama a [Latido.Pintado] desde su `Objects()` y a [Latido.Parar] al destruirse.
type Latido struct{ a animacionSinFin }

// Arrancar la pone en marcha: `paso` recibe la fase, de 0 a 1, en cada fotograma.
func (l *Latido) Arrancar(vuelta time.Duration, paso func(fase float32)) { l.a.arrancar(vuelta, paso) }

// Pintado es el aviso de que se sigue viendo.
func (l *Latido) Pintado() { l.a.pintada() }

// Parar la detiene hasta el próximo Arrancar.
func (l *Latido) Parar() { l.a.parar() }

// Andando dice si está en marcha, aunque se haya dormido porque nadie la pinta.
func (l *Latido) Andando() bool {
	l.a.mu.Lock()
	defer l.a.mu.Unlock()
	return l.a.anim != nil || l.a.dormida
}
