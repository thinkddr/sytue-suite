// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// Las formas libres en los ficheros: `a:custGeom` en los de Office; en los de LibreOffice, el trazado de
// una forma personalizada, un polígono o un `draw:path`. En el editor una forma libre es su propio trazado
// en proporciones de la caja (`escena.EsLibre`), y aquí va y viene en cienmilésimas, así que vuelve igual.

const ladoLibre = 100_000

// nombreFormaLibre es lo que dice de ella el nombre de la forma, donde las demás ponen la suya.
const nombreFormaLibre = "libre"

func nombreDeForma(forma string) string {
	if escena.EsLibre(forma) {
		return prefijoForma + nombreFormaLibre
	}
	return prefijoForma + escena.SinAjustes(forma)
}

// ajustesDML son los de una forma retocada con sus tiradores amarillos; la que no, lleva los de fábrica.
func ajustesDML(forma string) string {
	if !escena.EsAjustada(forma) {
		return `<a:avLst/>`
	}
	v := escena.AjustesDe(forma)
	var b strings.Builder
	for i, x := range v {
		nombre := "adj" + strconv.Itoa(i+1)
		if len(v) == 1 && !strings.HasPrefix(forma, "math") {
			nombre = "adj"
		}
		b.WriteString(`<a:gd name="` + nombre + `" fmla="val ` + strconv.Itoa(x) + `"/>`)
	}
	return `<a:avLst>` + b.String() + `</a:avLst>`
}

// prstAjustado es el nombre que tiene aquí la geometría de un `a:prstGeom`, con sus ajustes.
func prstAjustado(g *xnode) string {
	id := g.attr("prst")
	v := escena.AjustesDe(id)
	for _, gd := range g.kids("avLst") {
		n, suyo := strings.CutPrefix(gd.attr("name"), "adj")
		x, fijo := strings.CutPrefix(gd.attr("fmla"), "val ")
		if i := max(atoiDefault(n, 1), 1) - 1; suyo && fijo && i < len(v) {
			v[i] = int(numeroLibre(x))
		}
	}
	return escena.ConAjustes(id, v)
}

// prstDeODF es el de una forma de Office en un fichero de LibreOffice, con los suyos (`draw:modifiers`).
func prstDeODF(id, ajustes string) string {
	v := escena.AjustesDe(id)
	for i, x := range strings.Fields(ajustes) {
		if i < len(v) {
			v[i] = int(numeroLibre(x))
		}
	}
	return escena.ConAjustes(id, v)
}

// geometriaDML es la geometría de una forma del editor; la que no se conozca, un rectángulo.
func geometriaDML(forma string) string {
	if !escena.EsLibre(forma) {
		return `<a:prstGeom prst="` + cmp.Or(prstDe(forma), "rect") + `">` + ajustesDML(forma) + `</a:prstGeom>`
	}
	cuerpo, lineas, _ := escena.TrazadoJusto(forma, ladoLibre, ladoLibre)
	var b strings.Builder
	camino := func(d, atributos string) {
		if d == "" {
			return
		}
		lado := strconv.Itoa(ladoLibre)
		b.WriteString(`<a:path w="` + lado + `" h="` + lado + `"` + atributos + `>`)
		t := strings.Fields(d)
		for i := 0; i < len(t); {
			tag, puntos := "lnTo", 1
			switch t[i] {
			case "L":
			case "M":
				tag = "moveTo"
			case "C":
				tag, puntos = "cubicBezTo", 3
			default:
				b.WriteString(`<a:close/>`)
				i++
				continue
			}
			b.WriteString(`<a:` + tag + `>`)
			for i++; puntos > 0; puntos, i = puntos-1, i+2 {
				b.WriteString(`<a:pt x="` + t[i] + `" y="` + t[i+1] + `"/>`)
			}
			b.WriteString(`</a:` + tag + `>`)
		}
		b.WriteString(`</a:path>`)
	}
	camino(cuerpo, "")
	camino(lineas, ` fill="none"`)
	return `<a:custGeom><a:avLst/><a:gdLst/><a:ahLst/><a:cxnLst/><a:rect l="0" t="0" r="r" b="b"/><a:pathLst>` + b.String() + `</a:pathLst></a:custGeom>`
}

// lapiz escribe una forma libre con lo que lee de un fichero, de su lienzo a proporciones de la caja.
type lapiz struct {
	x0, y0, w, h float64 // el lienzo
	cuerpo, raya []string
	hueca        bool // lo que se dibuja no se rellena
	ini, cur     cpt
	mal          bool // algo que no se sabe leer
}

func (l *lapiz) orden(letra string, puntos ...cpt) {
	d := &l.cuerpo
	if l.hueca {
		d = &l.raya
	}
	if len(*d) == 0 && letra != "M" {
		if letra == "Z" {
			return
		}
		*d = append(*d, l.punto("M", l.cur)) // sigue donde se quedó
	}
	s := letra
	for _, p := range puntos {
		s = l.punto(s, p)
		l.cur = p
	}
	switch letra {
	case "M":
		l.ini = l.cur
		if n := len(*d); n > 0 && strings.HasPrefix((*d)[n-1], "M") {
			(*d)[n-1] = s // dos veces seguidas: vale la última
			return
		}
	case "Z":
		l.cur = l.ini
	}
	*d = append(*d, s)
}

func (l *lapiz) punto(s string, p cpt) string {
	parte := func(v, desde, largo float64) string {
		if largo <= 0 {
			return "0" // una raya recta: no tiene ese lado
		}
		return cienmilesimas((v - desde) / largo)
	}
	return s + " " + parte(p.x, l.x0, l.w) + " " + parte(p.y, l.y0, l.h)
}

func cienmilesimas(v float64) string { return numeroXML(math.Round(v*ladoLibre)/ladoLibre + 0) }

// cuadratica es una curva de un solo punto de control.
func (l *lapiz) cuadratica(c, p cpt) {
	a := l.cur
	dos := func(de cpt) cpt { return cpt{de.x + (c.x-de.x)*2/3, de.y + (c.y-de.y)*2/3} }
	l.orden("C", dos(a), dos(p), p)
}

// arco es el `arcTo` de DrawingML: desde donde está, un trozo de elipse de radios rx y ry que empieza en el
// ángulo de y barre lo que diga, en grados y en el sentido del reloj.
func (l *lapiz) arco(rx, ry, de, barre float64) {
	if rx <= 0 || ry <= 0 || math.Abs(barre) > 360 {
		l.mal = l.mal || math.Abs(barre) > 360
		return
	}
	// El ángulo es el que se ve; el de la elipse, otro si no es un círculo.
	enElipse := func(g float64) float64 {
		s, c := math.Sincos(g * math.Pi / 180)
		return math.Atan2(rx*s, ry*c)
	}
	a, b := enElipse(de), enElipse(de+barre)
	total := b - a
	for total > 0 && barre < 0 {
		total -= 2 * math.Pi
	}
	for total < 0 && barre > 0 {
		total += 2 * math.Pi
	}
	if math.Abs(barre) == 360 {
		total = math.Copysign(2*math.Pi, barre)
	}
	s, c := math.Sincos(a)
	centro := cpt{l.cur.x - rx*c, l.cur.y - ry*s}
	n := int(math.Ceil(math.Abs(total)/(math.Pi/2) - 1e-6))
	for i := range n {
		paso := total / float64(n)
		t0 := a + paso*float64(i)
		k := 4.0 / 3 * math.Tan(paso/4)
		s0, c0 := math.Sincos(t0)
		s1, c1 := math.Sincos(t0 + paso)
		en := func(x, y float64) cpt { return cpt{centro.x + rx*x, centro.y + ry*y} }
		l.orden("C", en(c0-k*s0, s0+k*c0), en(c1+k*s1, s1-k*c1), en(c1, s1))
	}
}

// maxNormal es hasta cuántas órdenes se ordenan los contornos de una forma.
const maxNormal = 400

// forma es la forma libre que ha salido; "" si no es ninguna.
func (l *lapiz) forma() string {
	if l.mal {
		return ""
	}
	cuerpo := strings.Join(l.cuerpo, " ")
	// Un hueco se ve porque su contorno va al revés; en un fichero, porque está dentro de otro.
	if n := strings.Count(cuerpo, "M"); n > 1 && n == strings.Count(cuerpo, "Z") && len(l.cuerpo) <= maxNormal {
		const px = 1000
		escalado := func(d string, k float64) string {
			return escena.ConPuntos(d, func(p escena.Punto) string { return cienmilesimas(p.X*k) + " " + cienmilesimas(p.Y*k) })
		}
		if u := escena.Combinar("union", []string{escalado(cuerpo, px)}); len(u) == 1 {
			cuerpo = escalado(u[0], 1.0/px)
		}
	}
	f := cuerpo
	if len(l.raya) > 0 {
		f += "|" + strings.Join(l.raya, " ")
	}
	if !escena.EsLibre(f) {
		return ""
	}
	return f
}

// formaDeCustGeom es la de un `a:custGeom` cuyos trazados llevan números, que es como los escribe quien
// dibuja a mano; "" si llevan fórmulas. w y h son lo que mide la forma, por si el trazado no lo dice.
func formaDeCustGeom(g *xnode, w, h float64) string {
	var l lapiz
	for _, p := range g.kids("pathLst") {
		l.w, l.h = cmp.Or(numeroLibre(p.attr("w")), w), cmp.Or(numeroLibre(p.attr("h")), h)
		l.hueca = p.attr("fill") == "none"
		if l.hueca && (p.attr("stroke") == "0" || p.attr("stroke") == "false") {
			continue
		}
		for i := range p.Kids {
			l.ordenDML(&p.Kids[i])
		}
	}
	return l.forma()
}

func numeroLibre(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

func (l *lapiz) ordenDML(n *xnode) {
	ps := make([]cpt, 0, len(n.Kids))
	for _, pt := range n.Kids {
		x, malX := l.guia(pt.attr("x"))
		y, malY := l.guia(pt.attr("y"))
		l.mal = l.mal || malX || malY
		ps = append(ps, cpt{x, y})
	}
	switch tag := n.XMLName.Local; {
	case tag == "close":
		l.orden("Z")
	case tag == "moveTo" && len(ps) == 1:
		l.orden("M", ps...)
	case tag == "lnTo" && len(ps) == 1:
		l.orden("L", ps...)
	case tag == "cubicBezTo" && len(ps) == 3:
		l.orden("C", ps...)
	case tag == "quadBezTo" && len(ps) == 2:
		l.cuadratica(ps[0], ps[1])
	case tag == "arcTo":
		var v [4]float64
		for i, k := range []string{"wR", "hR", "stAng", "swAng"} {
			n, mal := l.guia(n.attr(k))
			v[i], l.mal = n, l.mal || mal
		}
		l.arco(v[0], v[1], v[2]/60000, v[3]/60000)
	default:
		l.mal = true
	}
}

// guia es una coordenada de DrawingML: un número o una de las guías que hay siempre.
func (l *lapiz) guia(s string) (v float64, mal bool) {
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return v, false
	}
	switch s {
	case "l", "t":
		return 0, false
	case "r", "w":
		return l.w, false
	case "b", "h":
		return l.h, false
	case "hc":
		return l.w / 2, false
	case "vc":
		return l.h / 2, false
	case "cd2":
		return 10800000, false
	case "cd4":
		return 5400000, false
	case "3cd4":
		return 16200000, false
	}
	return 0, true
}

var pasoDeTrazado = expresion.Perezosa(`[A-Za-z]|[-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?|[^\s,]`)

// trazadoODF lee un trazado de ODF: el de una forma personalizada, con las órdenes que no son fórmulas, o
// el de un `draw:path`, que es el de SVG.
type trazadoODF struct {
	lapiz
	pasos []string
	svg   bool
	// control es el último punto de control, para la orden que lo refleja.
	control cpt
}

// lienzoODF pone el `svg:viewBox`; sin él, no hay a qué referirse.
func (l *lapiz) lienzoODF(caja string) bool {
	c := strings.Fields(strings.ReplaceAll(caja, ",", " "))
	if len(c) != 4 {
		return false
	}
	l.x0, l.y0, l.w, l.h = numeroLibre(c[0]), numeroLibre(c[1]), numeroLibre(c[2]), numeroLibre(c[3])
	return l.w > 0 || l.h > 0
}

func formaDeTrazadoODF(d, caja string, svg bool) string {
	t := trazadoODF{svg: svg}
	if len(d) > 4*escena.MaxFormaLibre || !t.lienzoODF(caja) {
		return ""
	}
	t.pasos = pasoDeTrazado.FindAllString(d, -1)
	for len(t.pasos) > 0 && !t.mal {
		letra := t.pasos[0]
		t.pasos = t.pasos[1:]
		for {
			antes := len(t.pasos)
			t.una(letra)
			if t.mal || len(t.pasos) == 0 || len(t.pasos) == antes || esLetra(t.pasos[0]) {
				break
			}
			letra = laSiguiente(letra)
		}
	}
	return t.forma()
}

// laSiguiente es la orden de los puntos que siguen sin decir otra: la misma, pero tras mover son líneas, y
// los cuartos de elipse se alternan.
func laSiguiente(letra string) string {
	switch letra {
	case "M":
		return "L"
	case "m":
		return "l"
	case "X":
		return "Y"
	case "Y":
		return "X"
	}
	return letra
}

func esLetra(s string) bool { return s[0] >= 'A' && s[0] <= 'Z' || s[0] >= 'a' && s[0] <= 'z' }

func (t *trazadoODF) numero() float64 {
	if len(t.pasos) == 0 {
		t.mal = true
		return 0
	}
	v, err := strconv.ParseFloat(t.pasos[0], 64)
	t.mal = t.mal || err != nil
	t.pasos = t.pasos[1:]
	return v
}

// puntos lee n; los de una orden en minúscula son desde donde está.
func (t *trazadoODF) puntos(n int, desde cpt) []cpt {
	out := make([]cpt, n)
	for i := range out {
		x := t.numero()
		out[i] = cpt{desde.x + x, desde.y + t.numero()}
	}
	return out
}

// una lee los números de una orden y la dibuja.
func (t *trazadoODF) una(letra string) {
	mayor := strings.ToUpper(letra)
	var desde cpt
	if letra != mayor {
		t.mal = t.mal || !t.svg
		desde = t.cur
	}
	control := cpt{math.NaN(), 0}
	switch mayor {
	case "Z":
		t.orden("Z")
	case "M", "L":
		t.orden(mayor, t.puntos(1, desde)...)
	case "C":
		p := t.puntos(3, desde)
		t.orden("C", p...)
		control = p[1]
	case "Q":
		p := t.puntos(2, desde)
		t.cuadratica(p[0], p[1])
		control = p[0]
	default:
		if t.svg {
			control = t.deSVG(mayor, desde)
		} else {
			t.deODF(mayor)
		}
	}
	if t.control = control; math.IsNaN(control.x) {
		t.control = t.cur
	}
}

// deSVG es una de las órdenes que solo tiene `svg:d`, y el punto de control que refleja la siguiente.
func (t *trazadoODF) deSVG(mayor string, desde cpt) cpt {
	reflejo := cpt{2*t.cur.x - t.control.x, 2*t.cur.y - t.control.y}
	switch mayor {
	case "S":
		p := t.puntos(2, desde)
		t.orden("C", reflejo, p[0], p[1])
		return p[0]
	case "T":
		t.cuadratica(reflejo, t.puntos(1, desde)[0])
		return reflejo
	case "H":
		t.orden("L", cpt{desde.x + t.numero(), t.cur.y})
	case "V":
		t.orden("L", cpt{t.cur.x, desde.y + t.numero()})
	default:
		t.mal = true
	}
	return cpt{math.NaN(), 0}
}

// deODF es una de las que solo tiene `draw:enhanced-path`.
func (t *trazadoODF) deODF(mayor string) {
	switch mayor {
	case "N":
		t.hueca = false
	case "F":
		t.hueca = true
	case "X", "Y":
		a, p := t.cur, t.puntos(1, cpt{})[0]
		dx, dy := cuartoDeElipse*(p.x-a.x), cuartoDeElipse*(p.y-a.y)
		if mayor == "X" {
			t.orden("C", cpt{a.x + dx, a.y}, cpt{p.x, p.y - dy}, p)
		} else {
			t.orden("C", cpt{a.x, a.y + dy}, cpt{p.x - dx, p.y}, p)
		}
	default:
		t.mal = true
	}
}

// cuartoDeElipse es lo que adelantan los puntos de control en un cuarto de elipse.
const cuartoDeElipse = 0.5523

// formaDeODF es la de un `draw:path`, un `draw:polygon` o un `draw:polyline`.
func formaDeODF(se xml.StartElement) string {
	caja := attrLocal(se, "viewBox")
	if se.Name.Local == "path" {
		return formaDeTrazadoODF(attrLocal(se, "d"), caja, true)
	}
	puntos := attrLocal(se, "points")
	if puntos == "" {
		return ""
	}
	if se.Name.Local == "polygon" {
		return formaDeTrazadoODF("M "+puntos+" Z", caja, true)
	}
	return formaDeTrazadoODF("F M "+puntos, caja, false)
}
