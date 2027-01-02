// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"math"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

const (
	grosorMin = 0.5
	grosorMax = 24
)

// GrosorDeSerie es el de una forma sin grosor propio: 3 en la línea y la flecha, 2 en lo demás.
func GrosorDeSerie(forma string) float64 {
	if forma == "line" || forma == "arrow" {
		return 3
	}
	return 2
}

// GrosorDe es el grosor que se pinta: el propio, acotado, o el de serie.
func GrosorDe(v *float64, serie float64) float64 {
	n, ok := Finito(v)
	if !ok || n <= 0 {
		return serie
	}
	return Acotar(n, grosorMin, grosorMax)
}

// RayasDe es el `stroke-dasharray` de ese trazo con ese grosor; "" si es continuo.
func RayasDe(raya string, grosor float64) string {
	d := escena.Rayas(raya, grosor)
	partes := make([]string, len(d))
	for i, n := range d {
		partes[i] = N2(n)
	}
	return strings.Join(partes, " ")
}

// Finito es el número de un campo opcional, si lo lleva y es un número de verdad.
func Finito(p *float64) (float64, bool) {
	if p == nil || math.IsNaN(*p) || math.IsInf(*p, 0) {
		return 0, false
	}
	return *p, true
}

// Redondo es `Math.round`: la mitad, hacia arriba también con negativos.
func Redondo(v float64) float64 { return math.Floor(v + 0.5) }

// R2 y R3 redondean a centésimas y a milésimas, como `r2` y `r3` de la web.
func R2(v float64) float64 { return Redondo(v*100) / 100 }
func R3(v float64) float64 { return Redondo(v*1000) / 1000 }
