// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package efectos

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Raya es cómo es la de un subrayado o la de un tachado. En el documento es el CSS de su propio `<u>` o
// `<s>`, que es el único elemento en el que manda. Sin nada, la corriente. Es el espejo de
// `editor/rayas.ts`.
type Raya struct {
	Clase string // una de [Rayas]; vacía, la simple
	Color string // RRGGBB; vacío, el de la letra
}

// Las clases que no son la simple. De un tachado, Office solo tiene la doble.
const (
	RayaDoble    = "double"
	RayaGruesa   = "thick"
	RayaPuntos   = "dotted"
	RayaGuiones  = "dashed"
	RayaOndulada = "wavy"
)

// Rayas son las del subrayado, en el orden de la galería.
var Rayas = []string{"single", RayaDoble, RayaGruesa, RayaPuntos, RayaGuiones, RayaOndulada}

var (
	reClaseDeRaya = expresion.Perezosa(`(?:^| )(double|dotted|dashed|wavy)(?: |$)`)
	// De dos píxeles, o de una décima de la letra, en adelante es gruesa.
	reRayaGruesa  = expresion.Perezosa(`(?:^| )(?:(?:[2-9]|\d\d+)(?:\.\d+)?(?:px|pt)|0?\.[1-9]\d*em)(?: |$)`)
	reColorDeRaya = expresion.Perezosa(`(?:^| )` + reColor + `(?: |$)`)
)

// LeerRaya es la que dice el `style` de un `<u>` o de un `<s>`.
func LeerRaya(css string) Raya {
	var r Raya
	for d := range strings.SplitSeq(css, ";") {
		prop, v, ok := strings.Cut(d, ":")
		cual, deRaya := strings.CutPrefix(junto(prop), "text-decoration")
		if !ok || !deRaya || !slices.Contains([]string{"", "-style", "-color", "-thickness"}, cual) {
			continue
		}
		v = junto(v)
		if m := reClaseDeRaya.FindStringSubmatch(v); m != nil {
			r.Clase = m[1]
		} else if r.Clase == "" && reRayaGruesa.MatchString(v) {
			r.Clase = RayaGruesa
		}
		if m := reColorDeRaya.FindStringSubmatch(v); m != nil {
			r.Color = hex(m[1])
		}
	}
	return r
}

// CSS es el `style` de su elemento; vacío, el de una raya corriente.
func (r Raya) CSS() string {
	var partes []string
	switch r.Clase {
	case "":
	case RayaGruesa:
		partes = append(partes, "text-decoration-thickness: 0.15em;")
	default:
		partes = append(partes, "text-decoration-style: "+r.Clase+";")
	}
	if r.Color != "" {
		partes = append(partes, "text-decoration-color: #"+r.Color+";")
	}
	return strings.Join(partes, " ")
}

// ConOrden es la raya con la orden `underlineStyle`: una clase, o `color:#2563EB` (sin color, el de la
// letra). false, no es una orden.
func (r Raya) ConOrden(orden string) (Raya, bool) {
	if slices.Contains(Rayas, orden) {
		if r.Clase = orden; orden == Rayas[0] {
			r.Clase = ""
		}
		return r, true
	}
	color, ok := strings.CutPrefix(orden, "color:")
	if !ok || color != "" && !reHex.MatchString(color) {
		return r, false
	}
	r.Color = strings.ToUpper(strings.TrimPrefix(color, "#"))
	return r, true
}
