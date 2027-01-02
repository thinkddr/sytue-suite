// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"strconv"
	"strings"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// Parte es un tramo del dibujo listo para pintar, para quien no tiene un navegador que
// entienda el SVG entero. Se pintan en orden, una encima de otra. Es una de tres cosas:
//
//   - SVG: una figura, un trazado o un renglón YA en contornos, con la tinta puesta. No sale
//     de `Caja`: componer cada trazado sobre el lienzo entero es lo que cuesta, así que se
//     pinta solo ese trozo, con el documento que da [Parte.Documento].
//   - Imagen: una imagen (`href`) en la caja W×H de su sistema local, encajada y centrada
//     (`xMidYMid meet`).
//   - Linea: un renglón con caracteres que las fuentes de la casa no traen (emoji, árabe,
//     chino…), que tiene que pintar quien sí tenga letra para ellos: con su ancla en (X, Y).
type Parte struct {
	SVG           string
	Caja          Rect // en unidades de la escena
	Imagen, Linea string
	// M lleva el sistema local de la imagen o del renglón al lienzo.
	M          Matriz
	X, Y, W, H float64
	Tam        float64
	Ancla      string // "start", "middle" o "end"
	Color      string
	Negrita    bool
	Opacidad   float64
}

// Partes reparte la escena para pintarla con esa tinta (`#RRGGBB`) donde no fije color.
func Partes(e *Escena, tinta string) []Parte {
	p := &repartidor{e: e, tinta: tinta}
	if e.Fondo != "" {
		p.vector(Rect{W: e.Ancho, H: e.Alto}, 0, Identidad, `<rect x="0" y="0" width="`+s2(e.Ancho)+`" height="`+s2(e.Alto)+`" fill="`+e.Fondo+`"/>`)
	}
	for _, c := range e.Capas {
		if !c.Visible {
			continue
		}
		for _, n := range c.Nodos {
			p.nodo(n, Identidad)
		}
	}
	return p.partes
}

// Documento es el SVG de ese recuadro de la escena.
func (p Parte) Documento(r Rect) string {
	n := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + n(r.W) + " " + n(r.H) + `"><g transform="translate(` + n(-r.X) + " " + n(-r.Y) + `)">` + p.SVG + `</g></svg>`
}

type repartidor struct {
	e      *Escena
	tinta  string
	partes []Parte
}

// vector añade un trozo de SVG que ocupa la caja, más `margen` por cada lado, en el sistema
// que lleva m al lienzo.
func (p *repartidor) vector(caja Rect, margen float64, m Matriz, svg string) {
	x1, y1, x2, y2 := caja.X-margen, caja.Y-margen, caja.X+caja.W+margen, caja.Y+caja.H+margen
	p.partes = append(p.partes, Parte{
		SVG:  `<g transform="` + m.svg() + `">` + svg + `</g>`,
		Caja: envolventeDe([]Punto{m.Aplicar(Punto{x1, y1}), m.Aplicar(Punto{x2, y1}), m.Aplicar(Punto{x2, y2}), m.Aplicar(Punto{x1, y2})}),
	})
}

// cajaDeCaminos es la de sus puntos, también los de control: una curva no sale de ellos. Solo
// hay órdenes absolutas de pares (M, L, Q y C).
func cajaDeCaminos(caminos []string) Rect {
	pts := make([]Punto, 0, 4*len(caminos))
	for _, d := range caminos {
		var nums []float64
		for _, t := range strings.Fields(d) {
			if v, err := strconv.ParseFloat(t, 64); err == nil {
				nums = append(nums, v)
			}
		}
		pts = append(pts, paresDe(nums)...)
	}
	return envolventeDe(pts)
}

func (p *repartidor) nodo(n *Nodo, m Matriz) {
	m = m.Por(MatrizDe(n))
	switch n.Tipo {
	case Grupo:
		for _, h := range n.Hijos {
			p.nodo(h, m)
		}
		return
	case Imagen:
		x := Parte{Imagen: n.Href, M: m, W: n.W, H: n.H, Opacidad: 1}
		if n.Estilo != nil && n.Estilo.Opacidad != nil {
			x.Opacidad = *n.Estilo.Opacidad
		}
		p.partes = append(p.partes, x)
		return
	case Forma:
		p.vector(Rect{W: n.W, H: n.H}, n.GrosorTrazo()/2, m, figura(n, p.tinta))
	case Texto:
	default:
		caminos := trazado(p.e, n)
		p.vector(cajaDeCaminos(caminos), n.GrosorTrazo()/2, m, caminosSVG(caminos, atributos(n.Estilo, false, p.tinta)))
		return
	}
	r, ok := rotuloDe(n)
	if !ok {
		return
	}
	if r.color == "" {
		r.color = p.tinta
	}
	for i, l := range r.lineas {
		if l == "" {
			continue
		}
		d, caja, ok := contorno(l, r, i)
		if !ok {
			p.partes = append(p.partes, Parte{Linea: l, M: m, X: r.x, Y: r.base(i), Tam: r.tam, Ancla: r.ancla, Color: r.color, Negrita: r.negrita, Opacidad: 1})
			continue
		}
		if d != "" {
			p.vector(caja, 0, m, `<path d="`+d+`" fill="`+r.color+`"/>`)
		}
	}
}

// contorno es el renglón como trazado de sus glifos, con su caja, o false si algún carácter no está en las
// fuentes de la casa o necesita componerse de derecha a izquierda.
func contorno(l string, r rotulo, i int) (string, Rect, bool) {
	// La web pide «Inter, Helvetica, Arial»: la de la casa con las medidas de Arial es la
	// reserva de la pila, y la primera completa lo que le falte.
	pila := pdffuente.Pila(r.negrita, false)
	fuenteDe := func(c rune) (*pdffuente.Fuente, uint16) {
		for k := len(pila) - 1; k >= 0; k-- {
			if g := pila[k].Glifo(c); g != 0 {
				return pila[k], g
			}
		}
		return nil, 0
	}
	ancho := 0.0
	for _, c := range l {
		f, g := fuenteDe(c)
		if g == 0 || c >= 0x0590 && c <= 0x08FF || c >= 0xFB1D && c <= 0xFEFC {
			return "", Rect{}, false
		}
		ancho += float64(f.Avance(g)) / 1000 * r.tam
	}
	x := r.x
	switch r.ancla {
	case "middle":
		x -= ancho / 2
	case "end":
		x -= ancho
	}
	var d strings.Builder
	var pts []Punto
	var buf sfnt.Buffer
	for _, c := range l {
		f, g := fuenteDe(c)
		sf := f.SFNT()
		upem := sf.UnitsPerEm()
		segs, err := sf.LoadGlyph(&buf, sfnt.GlyphIndex(g), fixed.I(int(upem)), nil)
		if err != nil {
			return "", Rect{}, false
		}
		k := r.tam / float64(upem) / 64
		pt := func(q fixed.Point26_6) string {
			pts = append(pts, Punto{x + float64(q.X)*k, r.base(i) + float64(q.Y)*k})
			return pts[len(pts)-1].svg()
		}
		for _, s := range segs {
			switch s.Op {
			case sfnt.SegmentOpMoveTo:
				d.WriteString("M" + pt(s.Args[0]))
			case sfnt.SegmentOpLineTo:
				d.WriteString("L" + pt(s.Args[0]))
			case sfnt.SegmentOpQuadTo:
				d.WriteString("Q" + pt(s.Args[0]) + " " + pt(s.Args[1]))
			case sfnt.SegmentOpCubeTo:
				d.WriteString("C" + pt(s.Args[0]) + " " + pt(s.Args[1]) + " " + pt(s.Args[2]))
			}
		}
		x += float64(f.Avance(g)) / 1000 * r.tam
	}
	return d.String(), envolventeDe(pts), true
}
