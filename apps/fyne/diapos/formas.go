// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"fmt"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/figuras"
)

// # Las formas, los gráficos, los diagramas y los conectores son el MISMO SVG
//
// La web pinta todo lo que no es texto ni imagen con un `<svg>` en línea cuyo viewBox es
// la caja en píxeles del escenario (`renderBox`, `SlideChartView`, `SmartArtView`,
// `ConnectorLayer`). Aquí se escribe ese mismo SVG, número a número, y lo rasteriza
// `iconos.DeSVG` a píxeles de dispositivo: no hay una segunda geometría que se separe
// de la de la web con el tiempo. El texto va aparte (`oksvg` no pinta `<text>`): lo
// coloca el lienzo con `canvas.Text` en la línea base que el SVG le habría dado.

// Colores de contenido por defecto de una forma: SHAPE_FILL y SHAPE_STROKE.
const (
	rellenoForma = "#475569" // CONTENT_PALETTE[1]
	trazoForma   = "#0A0A0A" // CONTENT_PALETTE[0]
)

var n2 = figuras.N2

// colorSVG es el color de un atributo `fill`/`stroke`: el hex tal cual y, para
// 'transparent' (sin relleno), `none`, que es lo que `oksvg` entiende. Lo que no sea un
// hex de contenido cae al de por defecto, como hace el saneado de la web al leer.
func colorSVG(c, porDefecto string) string {
	if c == "transparent" {
		return "none"
	}
	if _, ok := editor.Hex(c); ok {
		return c
	}
	return porDefecto
}

// cabeceraSVG abre el `<svg>` con el viewBox en px de la caja.
func cabeceraSVG(b *strings.Builder, w, h float64) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%s" height="%s">`,
		n2(w), n2(h), n2(w), n2(h))
}

// trazoSVG son los atributos del trazo de una forma o de un conector: color, grosor y, si
// no es continuo, sus rayas.
func trazoSVG(color string, grosor float64, raya string) string {
	a := `stroke="` + color + `" stroke-width="` + n2(grosor) + `"`
	if r := RayasDe(raya, grosor); r != "" {
		a += ` stroke-dasharray="` + r + `"`
	}
	return a
}

// cabo es el remate de un trazo abierto: un extremo redondeado se comería los huecos de uno
// discontinuo.
func cabo(raya string) string {
	if RayasDe(raya, 1) != "" {
		return "butt"
	}
	return "round"
}

// svgForma es `FormaSvg`: el SVG de la forma en una caja de w×h px del escenario. Un borde
// más grueso que el de serie mete el dibujo hacia dentro, para no salirse de la caja.
func svgForma(c Caja, w, h float64) []byte {
	relleno := colorSVG(c.Relleno, rellenoForma)
	color := colorSVG(c.Trazo, trazoForma)
	grosor := GrosorDe(c.Grosor, grosorDeSerie(c.Forma))
	trazo := trazoSVG(color, grosor, c.Raya)
	e := margenDeTrazo(grosor)
	iw, ih := max(1, w-2*e), max(1, h-2*e)
	var b strings.Builder
	cabeceraSVG(&b, w, h)
	if pts := figuras.Vertices(c.Forma, iw, ih); len(pts) > 0 {
		for i := range pts {
			pts[i].X, pts[i].Y = pts[i].X+e, pts[i].Y+e
		}
		fmt.Fprintf(&b, `<polygon points="%s" fill="%s" %s stroke-linejoin="round"/>`, figuras.PuntosSVG(pts), relleno, trazo)
	} else {
		switch c.Forma {
		case "cylinder":
			d := figuras.MedidasCilindro(iw, ih)
			fmt.Fprintf(&b, `<g transform="translate(%s %s)">`, n2(e), n2(e))
			fmt.Fprintf(&b, `<path d="%s" fill="%s" %s stroke-linejoin="round"/>`, d.Cuerpo(), relleno, trazo)
			fmt.Fprintf(&b, `<path d="%s" fill="none" %s stroke-linecap="round"/></g>`, d.Costura(), trazo)
		case "ellipse":
			fmt.Fprintf(&b, `<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" %s/>`,
				n2(w/2), n2(h/2), n2(max(1, iw/2-1)), n2(max(1, ih/2-1)), relleno, trazo)
		case "line", "arrow":
			x0, k := max(2, grosor/2), max(1, grosor/3)
			fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" %s stroke-linecap="%s"/>`,
				n2(x0), n2(h/2), n2(w-x0), n2(h/2), trazo, cabo(c.Raya))
			if c.Forma == "arrow" {
				fmt.Fprintf(&b, `<path d="M%s %s L%s %s L%s %s" fill="none" %s stroke-linecap="round" stroke-linejoin="round"/>`,
					n2(w-x0-12*k), n2(h/2-7*k), n2(w-x0), n2(h/2), n2(w-x0-12*k), n2(h/2+7*k), trazoSVG(color, grosor, ""))
			}
		default:
			fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s" %s/>`,
				n2(1+e), n2(1+e), n2(max(1, iw-2)), n2(max(1, ih-2)), relleno, trazo)
		}
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

// punto es un punto del escenario, en px.
type punto struct{ x, y float64 }

var acotar = figuras.Acotar
