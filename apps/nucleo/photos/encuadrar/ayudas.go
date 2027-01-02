// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// deLado dice si lo que iba a lo ancho va ahora a lo alto.
func (m mudanza) deLado() bool { return math.Abs(m.a) < math.Abs(m.b) }

// ayudas lleva las guías y la cuadrícula, que marcan sitios de la foto, con ella. Los márgenes son del
// marco: con otro recorte siguen a lo mismo de sus bordes.
func (m mudanza) ayudas(a *model.Ayudas) {
	if !a.Hay() {
		return
	}
	for i, v := range a.Verticales {
		x, y := m.punto(v, 0.5)
		a.Verticales[i] = x
		if m.deLado() {
			a.Verticales[i] = y
		}
	}
	for i, v := range a.Horizontales {
		x, y := m.punto(0.5, v)
		a.Horizontales[i] = y
		if m.deLado() {
			a.Horizontales[i] = x
		}
	}
	if m.deLado() {
		a.Verticales, a.Horizontales = a.Horizontales, a.Verticales
	}
	if q := a.Params; q != nil {
		m.sitio(q, "origenx", "origeny")
		m.sitio(q, "centrox", "centroy")
		m.margenes(q)
		m.cuadricula(q)
		if v, hay := q["metros"]; hay {
			q["metros"] = v / m.largos()
		}
	}
	for _, v := range a.Vistas {
		v.Params["x"], v.Params["y"] = m.punto(v.Params["x"], v.Params["y"])
		v.Params["z"] /= m.largos() // la foto entera es ahora otra
	}
	a.Muestras = slices.DeleteFunc(a.Muestras, func(s model.Muestra) bool {
		x, y := m.punto(s.Params["x"], s.Params["y"])
		s.Params["x"], s.Params["y"] = x, y
		return min(x, y) < 0 || max(x, y) > 1 // de lo que ya no está no hay color que decir
	})
	a.Ajustar()
}

// sitio lleva uno que puede faltar; el que falta es la esquina, y lo sigue siendo.
func (m mudanza) sitio(q map[string]float64, nx, ny string) {
	x, hayX := q[nx]
	y, hayY := q[ny]
	if hayX || hayY {
		q[nx], q[ny] = m.punto(x, y)
	}
}

func (m mudanza) margenes(q map[string]float64) {
	m.largo(q, "izquierda", "arriba", "derecha", "abajo", "medianil")
	cambia := func(a, b string) {
		va, hayA := q[a]
		vb, hayB := q[b]
		delete(q, a)
		delete(q, b)
		if hayB {
			q[a] = vb
		}
		if hayA {
			q[b] = va
		}
	}
	aLoAncho, aLoAlto := m.a, m.d
	if m.deLado() {
		cambia("izquierda", "arriba")
		cambia("derecha", "abajo")
		cambia("columnas", "filas")
		aLoAncho, aLoAlto = m.b, m.c
	}
	if aLoAncho < 0 {
		cambia("izquierda", "derecha")
	}
	if aLoAlto < 0 {
		cambia("arriba", "abajo")
	}
}

// cuadricula: la misma, en el marco de ahora. Una cuadrada que se estira deja de serlo, y de un cubo que
// se estira quedan sus tres ejes.
func (m mudanza) cuadricula(q map[string]float64) {
	clase := q["rejilla"]
	if clase == model.RejillaAutomatica {
		return
	}
	antes, largo := ayudas.Hoja{W: m.w0, H: m.h0}, max(m.w1, m.h1)
	igual := math.Abs(math.Hypot(m.a, m.c)-math.Hypot(m.b, m.d)) < 1e-9
	if clase == model.RejillaCubo && igual {
		vuelta := math.Atan2(m.c, m.a)
		if m.reves { // un espejo y, después, una vuelta
			vuelta = math.Atan2(-m.c, -m.a)
			poner(q, "orientacion", -porDefecto(q, "orientacion", 45), 45)
			q["alabeo"] = -q["alabeo"]
		}
		poner(q, "alabeo", mediaVuelta(q["alabeo"]+vuelta*180/math.Pi), 0)
		q["cada1"] = porDefecto(q, "cada1", ayudas.CadaDeOficio) * m.largos()
		return
	}
	cada := func(e ayudas.Punto) (float64, float64) {
		x, y := m.recta(e[0], e[1])
		return math.Hypot(x, y) / largo, enGrados(x, y)
	}
	if clase < model.RejillaDosEjes {
		c1 := porDefecto(q, "cada1", ayudas.CadaDeOficio)
		c2 := porDefecto(q, "cada2", c1)
		p1 := porDefecto(q, "partes1", ayudas.PartesDeOficio)
		p2 := porDefecto(q, "partes2", p1)
		if clase == model.RejillaCuadrada {
			c2, p2 = c1, p1
		}
		c1, _ = cada(ayudas.Punto{c1 * antes.Largo(), 0})
		c2, _ = cada(ayudas.Punto{0, c2 * antes.Largo()})
		if m.deLado() {
			c1, c2, p1, p2 = c2, c1, p2, p1
		}
		if clase == model.RejillaCuadrada && math.Abs(c1-c2) > 1e-9 {
			q["rejilla"], clase = model.RejillaRectangular, model.RejillaRectangular
		}
		q["cada1"], q["partes1"] = c1, p1
		if clase == model.RejillaRectangular {
			poner(q, "cada2", c2, c1)
			poner(q, "partes2", p2, p1)
		}
		return
	}
	ejes := ayudas.Ejes(q, antes)
	if clase == model.RejillaCubo {
		q["rejilla"] = model.RejillaTresEjes
	}
	for i, n := range []string{"1", "2", "3"} {
		mide, angulo := cada(ejes[i])
		if i == 0 {
			q["cada1"] = mide
		} else {
			poner(q, "cada"+n, mide, q["cada1"])
		}
		poner(q, "angulo"+n, angulo+0, ayudas.EjesDeOficio[i])
	}
}

func porDefecto(q map[string]float64, nombre string, si float64) float64 {
	if v, hay := q[nombre]; hay {
		return v
	}
	return si
}

// mediaVuelta deja un ángulo entre -180 y 180.
func mediaVuelta(g float64) float64 { return casiEntero(math.Remainder(g, 360)) + 0 }
