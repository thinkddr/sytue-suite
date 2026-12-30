// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// El tamaño de letra de Docus y Diapos (`valores.ts` de la web, con los mismos vectores:
// `docus-herramientas.json`). Viaja como puntos («10.5pt») o, en lo de antes, como un
// peldaño de `fontSize` («1»…«7»).

// puntosDePeldano es lo que mide cada peldaño, del «1» al «7».
var puntosDePeldano = []float64{8, 10, 12, 14, 18, 24, 36}

// Puntos son los tamaños que se ofrecen.
var Puntos = []float64{8, 9, 10, 11, 12, 14, 16, 18, 20, 22, 24, 26, 28, 36, 48, 72}

const puntosMax = 400

var (
	reTalla = regexp.MustCompile(`^\d{1,3}(?:\.5)?pt$`)
	// rePuntos es lo que escribe una persona: «10,5», «12 pt».
	rePuntos = regexp.MustCompile(`(?i)^\s*(\d{1,3}(?:[.,]\d+)?)\s*(?:pt)?\s*$`)
)

// PuntosDeTalla son los puntos de un valor de `Tamano`; false si no es ninguno.
func PuntosDeTalla(v string) (float64, bool) {
	if len(v) == 1 && v[0] >= '1' && v[0] <= '7' {
		return puntosDePeldano[v[0]-'1'], true
	}
	if !reTalla.MatchString(v) {
		return 0, false
	}
	n, err := strconv.ParseFloat(strings.TrimSuffix(v, "pt"), 64)
	return n, err == nil && n >= 1 && n <= puntosMax
}

// PuntosDeFormato son los que enseña la cinta de un [Formato]; indeterminado, 12.
func PuntosDeFormato(tamano string) float64 {
	if pt, ok := PuntosDeTalla(tamano); ok {
		return pt
	}
	return 12
}

// Talla escribe unos puntos como valor de `Tamano`, de medio en medio: «10.5pt».
func Talla(pt float64) string {
	return strconv.FormatFloat(math.Round(pt*2)/2, 'f', -1, 64) + "pt"
}

// PasoDeTalla es el tamaño de al lado: por la lista de Puntos y, fuera de ella, de diez en
// diez hacia arriba y de uno en uno hacia abajo. Indeterminado («») cuenta como 12.
func PasoDeTalla(actual string, dir int) string {
	pt := PuntosDeFormato(actual)
	i, esta := slices.BinarySearch(Puntos, pt)
	tope := Puntos[len(Puntos)-1]
	var sig float64
	switch {
	case dir > 0:
		if esta {
			i++
		}
		if sig = math.Floor(pt/10)*10 + 10; i < len(Puntos) {
			sig = Puntos[i]
		}
	case pt > tope:
		sig = max(tope, math.Ceil(pt/10)*10-10)
	case i > 0:
		sig = Puntos[i-1]
	default:
		sig = math.Ceil(pt) - 1
	}
	return Talla(min(puntosMax, max(1, sig)))
}

// LeerPuntos lee un tamaño escrito por una persona en puntos, de medio en medio; false si no
// es ninguno o pasa del tope (cero, el de Docus y Diapos).
func LeerPuntos(texto string, tope float64) (float64, bool) {
	if tope <= 0 {
		tope = puntosMax
	}
	m := rePuntos.FindStringSubmatch(texto)
	if m == nil {
		return 0, false
	}
	n, err := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
	n = math.Floor(n*2+0.5) / 2
	return n, err == nil && n >= 1 && n <= tope
}
