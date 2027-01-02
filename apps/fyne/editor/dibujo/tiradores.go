// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dibujo

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// Retocable es una forma en su caja de W×H px, con sus tiradores amarillos (`TiradoresForma.tsx`):
// cada uno cambia una de sus proporciones, como la esquina de un rectángulo redondeado.
type Retocable struct {
	Forma            string
	W, H             float64
	Grosor           *float64
	Giro             float64
	VolteoH, VolteoV bool
}

// dentro es lo que mide el dibujo, sin lo que el borde lo mete hacia dentro.
func (r Retocable) dentro() (w, h float64) {
	m := escena.MargenDeTrazo(GrosorDe(r.Grosor, GrosorDeSerie(r.Forma)))
	return max(1, r.W-2*m), max(1, r.H-2*m)
}

func signo(volteo bool) float64 {
	if volteo {
		return -1
	}
	return 1
}

// Tiradores son los suyos, medidos desde el centro de la caja sin girar.
func (r Retocable) Tiradores() []escena.Tirador {
	w, h := r.dentro()
	ts := escena.TiradoresDe(r.Forma, w, h)
	for i, t := range ts {
		ts[i].X, ts[i].Y = (t.X-w/2)*signo(r.VolteoH), (t.Y-h/2)*signo(r.VolteoV)
	}
	return ts
}

// Retocar es la forma con su tirador n llevado (dx, dy) px por la pantalla.
func (r Retocable) Retocar(n int, dx, dy float64) string {
	x, y := Girar(dx, dy, -r.Giro)
	return r.llevar(n, x, y)
}

// Lo que mueve un tirador cada flecha, en px, y cuántas veces más con Mayús.
const (
	pasoTirador  = 2
	pasoConMayus = 5
)

// PasoTirador es lo que mueve esa flecha un tirador por su eje, en px. Falso si la tecla no es una.
func PasoTirador(tecla fyne.KeyName, mayus bool) (float64, bool) {
	d := float64(pasoTirador)
	if mayus {
		d *= pasoConMayus
	}
	switch tecla {
	case fyne.KeyLeft, fyne.KeyUp:
		return -d, true
	case fyne.KeyRight, fyne.KeyDown:
		return d, true
	default:
		return 0, false
	}
}

// Empujar es la forma con su tirador n movido con una flecha: por su eje y hacia donde se ve, sea cual
// sea la flecha. Falso si la tecla no es una.
func (r Retocable) Empujar(n int, tecla fyne.KeyName, mayus bool) (string, bool) {
	d, ok := PasoTirador(tecla, mayus)
	if !ok {
		return r.Forma, false
	}
	return r.llevar(n, d, d), true
}

// llevar es la forma con su tirador n movido (x, y) px en los ejes de la caja sin girar.
func (r Retocable) llevar(n int, x, y float64) string {
	w, h := r.dentro()
	for _, t := range escena.TiradoresDe(r.Forma, w, h) {
		switch {
		case t.N != n:
		case t.EnAlto:
			return escena.MoverTirador(r.Forma, n, w, h, t.Y+y*signo(r.VolteoV))
		default:
			return escena.MoverTirador(r.Forma, n, w, h, t.X+x*signo(r.VolteoH))
		}
	}
	return r.Forma
}
