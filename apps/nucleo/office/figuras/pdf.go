// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"bytes"
	"encoding/xml"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/camino"
)

// PDF pasa a operadores de una página de PDF uno de los SVG de este paquete: los mismos
// elementos y atributos que escriben Forma.SVG, SVGConectores, EscenaGrafico.SVG y SVGSmart, y no
// SVG en general. Las coordenadas son las del SVG, con la y hacia abajo: quien lo pone en la página
// le da la vuelta.
func PDF(svg []byte, r Recursos) string {
	var out strings.Builder
	degradados := map[string]*escena.Degradado{}
	var abierto *escena.Degradado
	d := xml.NewDecoder(bytes.NewReader(svg))
	pila := []atributosSVG{{}}
	for {
		tok, err := d.Token()
		if err != nil {
			return out.String()
		}
		switch t := tok.(type) {
		case xml.StartElement:
			a := pila[len(pila)-1].con(t.Attr)
			pila = append(pila, a)
			if t.Name.Local == "g" {
				out.WriteString("q\n")
				if v, ok := strings.CutPrefix(a["transform"], "translate("); ok {
					out.WriteString("1 0 0 1 " + strings.TrimSuffix(v, ")") + " cm\n")
				}
				continue
			}
			if d := degradadoSVG(t.Name.Local, a); d != nil {
				abierto = d
				degradados["url(#"+a["id"]+")"] = d
			}
			if t.Name.Local == "stop" && abierto != nil {
				abierto.Paradas = append(abierto.Paradas, escena.Parada{Color: a["stop-color"], En: int(a.num("offset", 0))})
			}
			if ops := caminoSVG(t.Name.Local, a); len(ops) > 0 {
				a.pintar(&out, ops, r, degradados[a["fill"]])
			}
		case xml.EndElement:
			pila = pila[:len(pila)-1]
			if t.Name.Local == "g" {
				out.WriteString("Q\n")
			}
		}
	}
}

// Recursos son los de la página donde se pinta (`pdfdoc.Doc`): Estado da el operador que pone las
// opacidades del relleno y del trazo de lo siguiente y Sombreado, el nombre del de un degradado.
type Recursos interface {
	Estado(relleno, trazo float64) string
	Sombreado(diccionario string) string
}

// degradadoSVG es el que define un elemento de `escena.DefsDegradado`, aún sin sus paradas; nil si
// no es uno.
func degradadoSVG(elemento string, a atributosSVG) *escena.Degradado {
	switch elemento {
	case "radialGradient":
		return &escena.Degradado{Radial: true}
	case "linearGradient":
		g := math.Atan2(a.num("y2", 0)-a.num("y1", 0), a.num("x2", 1)-a.num("x1", 0)) * 180 / math.Pi
		return &escena.Degradado{Giro: (int(math.Round(g)) + 360) % 360}
	}
	return nil
}

// atributosSVG son los de un elemento, con los que hereda de sus grupos.
type atributosSVG map[string]string

func (a atributosSVG) con(propios []xml.Attr) atributosSVG {
	n := make(atributosSVG, len(a)+len(propios))
	for k, v := range a {
		if k == "fill" || strings.HasPrefix(k, "stroke") { // lo demás no se hereda
			n[k] = v
		}
	}
	for _, p := range propios {
		n[p.Name.Local] = p.Value
	}
	return n
}

func (a atributosSVG) num(k string, defecto float64) float64 {
	v, err := strconv.ParseFloat(strings.TrimSuffix(a[k], "%"), 64)
	if err != nil {
		return defecto
	}
	return v
}

// caminoSVG es el trazado de un elemento; vacío si no dibuja nada.
func caminoSVG(elemento string, a atributosSVG) []string {
	n := func(k string) float64 { return a.num(k, 0) }
	switch elemento {
	case "path":
		return camino.PDF(a["d"])
	case "rect":
		if r := n("rx"); r > 0 {
			return append([]string{"1 0 0 1 " + N2(n("x")) + " " + N2(n("y")) + " cm"}, escena.RectPDF(n("width"), n("height"), min(r, n("width")/2, n("height")/2))...)
		}
		return []string{N2(n("x")) + " " + N2(n("y")) + " " + N2(n("width")) + " " + N2(n("height")) + " re"}
	case "circle":
		return camino.Elipse(n("cx"), n("cy"), n("r"), n("r"))
	case "ellipse":
		return camino.Elipse(n("cx"), n("cy"), n("rx"), n("ry"))
	case "line":
		return []string{N2(n("x1")) + " " + N2(n("y1")) + " m", N2(n("x2")) + " " + N2(n("y2")) + " l"}
	case "polygon":
		var out []string
		orden := " m"
		for p := range strings.FieldsSeq(a["points"]) {
			out = append(out, strings.Replace(p, ",", " ", 1)+orden)
			orden = " l"
		}
		return append(out, "h")
	}
	return nil
}

// cabosPDF y unionesPDF son los códigos de los remates y las uniones de un trazo.
var (
	cabosPDF   = map[string]string{"butt": "0", "round": "1", "square": "2"}
	unionesPDF = map[string]string{"miter": "0", "round": "1", "bevel": "2"}
)

func (a atributosSVG) pintar(out *strings.Builder, ops []string, r Recursos, degradado *escena.Degradado) {
	if degradado != nil && len(degradado.Paradas) > 1 { // va por el hueco, y el trazo, encima
		out.WriteString("q " + r.Estado(a.num("fill-opacity", 1), 1) + "\n" +
			strings.Join(camino.Sombrear(ops, r.Sombreado(degradado.SombreadoPDF())), "\n") + "\nQ\n")
	}
	relleno, conRelleno := rgbSVG(a["fill"])
	trazo, conTrazo := rgbSVG(a["stroke"])
	grosor := a.num("stroke-width", 1)
	conTrazo = conTrazo && grosor > 0
	if !conRelleno && !conTrazo {
		return
	}
	out.WriteString("q " + r.Estado(a.num("fill-opacity", 1), a.num("stroke-opacity", 1)) + "\n")
	if conRelleno {
		out.WriteString(relleno + " rg\n")
	}
	if conTrazo {
		out.WriteString(trazo + " RG " + N2(grosor) + " w")
		if c := cabosPDF[a["stroke-linecap"]]; c != "" {
			out.WriteString(" " + c + " J")
		}
		if u := unionesPDF[a["stroke-linejoin"]]; u != "" {
			out.WriteString(" " + u + " j")
		}
		if raya := a["stroke-dasharray"]; raya != "" {
			out.WriteString(" [" + raya + "] 0 d")
		}
		out.WriteString("\n")
	}
	out.WriteString(strings.Join(ops, "\n") + "\n")
	switch {
	case conRelleno && conTrazo:
		out.WriteString("B Q\n")
	case conRelleno:
		out.WriteString("f Q\n")
	default:
		out.WriteString("S Q\n")
	}
}

// rgbSVG es un color «#RRGGBB» en los tres componentes de PDF; false para `none` y lo que no es un
// color.
func rgbSVG(c string) (string, bool) {
	if !reHex.MatchString(c) {
		return "", false
	}
	n, _ := strconv.ParseUint(c[1:], 16, 32) // lo acaba de mirar la expresión
	f := func(v uint64) string { return strconv.FormatFloat(float64(v&255)/255, 'f', 3, 64) }
	return f(n>>16) + " " + f(n>>8) + " " + f(n), true
}
