// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package numeracion

import (
	"regexp"
	"strconv"
)

// Los números de línea de una sección de Docus, que van en su papel (`data-lineas="pagina 5 1"`): es
// `canvas/lineas.ts`, con los mismos casos (docus-lineas.json).

// Lineas son los de una sección; la vacía no lleva.
type Lineas struct {
	Modo  string // dónde vuelve a empezar la cuenta: LineasSeguidas, LineasPorPagina o LineasPorSeccion
	Cada  int    // se escribe el número de una de cada tantas: las múltiplos de él
	Desde int    // el de la primera
}

// Los modos.
const (
	LineasSeguidas   = "seguida"
	LineasPorPagina  = "pagina"
	LineasPorSeccion = "seccion"
)

// Los topes de Word.
const (
	CadaMax  = 100
	DesdeMax = 32767
)

// Cómo se pintan, en px: el cuerpo del número y lo que lo separa del texto, un cuarto de pulgada y, entre
// dos columnas, la mitad.
const (
	CuerpoDeLinea           = 12
	SeparaLinea             = 24
	SeparaLineaEntreColumna = 12
)

// PropSinLineas, a `no`, es la propiedad del párrafo que ni los lleva ni cuenta.
const PropSinLineas = "--sytue-lineas"

var reLineas = regexp.MustCompile(`^(seguida|pagina|seccion) (\d{1,3}) (\d{1,5})$`)

// LeerLineas lee el atributo; lo que no se entiende es que no lleva.
func LeerLineas(valor string) Lineas {
	m := reLineas.FindStringSubmatch(valor)
	if m == nil {
		return Lineas{}
	}
	cada, _ := strconv.Atoi(m[2])
	desde, _ := strconv.Atoi(m[3])
	if cada < 1 || cada > CadaMax || desde < 1 || desde > DesdeMax {
		return Lineas{}
	}
	return Lineas{Modo: m[1], Cada: cada, Desde: desde}
}

// Valor es el del atributo; "" sin ellos.
func (l Lineas) Valor() string {
	if l == (Lineas{}) {
		return ""
	}
	return l.Modo + " " + strconv.Itoa(l.Cada) + " " + strconv.Itoa(l.Desde)
}

// SitioDeLinea es dónde está un renglón de los que cuentan: su sección y su página.
type SitioDeLinea struct{ Seccion, Pagina int }

// NumerarLineas es el número que lleva escrito cada renglón; 0 es que ninguno.
func NumerarLineas(secciones []Lineas, renglones []SitioDeLinea) []int {
	out := make([]int, len(renglones))
	cuenta := 0
	var antes *SitioDeLinea
	for i := range renglones {
		r := &renglones[i]
		l := secciones[r.Seccion]
		if l == (Lineas{}) {
			continue
		}
		cuenta++
		if antes == nil || l.Modo == LineasPorPagina && r.Pagina != antes.Pagina || l.Modo != LineasSeguidas && r.Seccion != antes.Seccion {
			cuenta = l.Desde
		}
		antes = r
		if cuenta%l.Cada == 0 {
			out[i] = cuenta
		}
	}
	return out
}
