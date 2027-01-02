// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"fmt"
	"regexp"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// Colores de contenido por defecto de una forma: SHAPE_FILL y SHAPE_STROKE.
const (
	RellenoForma = "#475569" // CONTENT_PALETTE[1]
	TrazoForma   = "#0A0A0A" // CONTENT_PALETTE[0]
)

var reHex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// ColorSVG es el color de un atributo `fill`/`stroke`: el hex tal cual y, para
// 'transparent' (sin relleno), `none`, que es lo que `oksvg` entiende. Lo que no sea un
// hex de contenido cae al de por defecto, como hace el saneado de la web al leer.
func ColorSVG(c, porDefecto string) string {
	if c == "transparent" {
		return "none"
	}
	if reHex.MatchString(c) {
		return c
	}
	return porDefecto
}

// CabeceraSVG abre el `<svg>` con el viewBox en px de la caja.
func CabeceraSVG(b *strings.Builder, w, h float64) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%s" height="%s">`,
		N2(w), N2(h), N2(w), N2(h))
}

// TrazoSVG son los atributos del trazo de una forma o de un conector: color, grosor y, si
// no es continuo, sus rayas.
func TrazoSVG(color string, grosor float64, raya string) string {
	a := `stroke="` + color + `" stroke-width="` + N2(grosor) + `"`
	if r := RayasDe(raya, grosor); r != "" {
		a += ` stroke-dasharray="` + r + `"`
	}
	return a
}

// Cabo es el remate de un trazo abierto: un extremo redondeado se comería los huecos de uno
// discontinuo.
func Cabo(raya string) string {
	if RayasDe(raya, 1) != "" {
		return "butt"
	}
	return "round"
}

// Forma es lo que hace falta para dibujar una: su figura, sus colores y su trazo.
type Forma struct {
	Forma, Relleno, Trazo, Raya string
	Grosor                      *float64
	// PuntaInicio pone punta también al principio de una línea o de una flecha.
	PuntaInicio bool
}

// SVG es `FormaSvg`: el SVG de la forma en una caja de w×h px del escenario.
func (c Forma) SVG(w, h float64) []byte {
	relleno := ColorSVG(c.Relleno, RellenoForma)
	color := ColorSVG(c.Trazo, TrazoForma)
	grosor := GrosorDe(c.Grosor, GrosorDeSerie(c.Forma))
	var b strings.Builder
	CabeceraSVG(&b, w, h)
	if defs := escena.DefsDegradado(c.Relleno); defs != "" {
		b.WriteString(defs)
		relleno = escena.PinturaDe(c.Relleno)
	}
	piezas := escena.PiezasDeForma(c.Forma, w, h, grosor, c.Raya)
	if c.PuntaInicio && (c.Forma == "line" || c.Forma == "arrow") {
		piezas = append(piezas, escena.PuntaAlPrincipio(h, grosor))
	}
	for _, p := range piezas {
		fondo, raya := relleno, c.Raya
		if p.Abierta {
			fondo = "none"
		}
		if p.Continua {
			raya = ""
		}
		fmt.Fprintf(&b, `<path d="%s" fill="%s" %s`, p.D, fondo, TrazoSVG(color, grosor, raya))
		if p.Romos {
			b.WriteString(` stroke-linecap="round"`)
		}
		if !p.Picuda {
			b.WriteString(` stroke-linejoin="round"`)
		}
		b.WriteString(`/>`)
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}
