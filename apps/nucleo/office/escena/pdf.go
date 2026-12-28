// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// PDF VECTORIAL de la escena, una página del tamaño del dibujo: el port de `pdf.ts`, escrito
// a mano igual que allí (PDF 1.4, sin comprimir, Helvetica en WinAnsi) para que el fichero que
// se descarga sea el mismo desde la web y desde aquí.
//
// ponytail: como en la web, una imagen sale como un marco con su texto alternativo, y lo que
// WinAnsi no tiene, como «?».

// Un punto de escena son 0,75 pt: 96 px por pulgada.
const puntosPorUnidad = 0.75

// anchosHelvetica son los de U+0020 a U+007E, en milésimas de em (AFM).
var anchosHelvetica = [...]float64{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556,
	556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, 1015, 667, 667, 722, 722, 667,
	611, 778, 722, 278, 500, 667, 556, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667,
	667, 611, 278, 278, 278, 469, 556, 333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500,
	222, 833, 556, 556, 556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584,
}

// winAnsi es el código de cada carácter en cp1252; lo que no está, «?».
func winAnsi(r rune) byte {
	if r >= 0x20 && r <= 0x7e || r >= 0xa0 && r <= 0xff {
		return byte(r) //nolint:gosec // G115: entre 0x20 y 0xff
	}
	const altos = "€\x00‚ƒ„…†‡ˆ‰Š‹Œ\x00Ž\x00\x00‘’“”•–—˜™š›œ\x00žŸ"
	i := 0x80
	for _, x := range altos {
		if x == r && r != 0 {
			return byte(i)
		}
		i++
	}
	return '?'
}

func literalPDF(s string) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, r := range s {
		switch c := winAnsi(r); {
		case c == '(' || c == ')' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c >= 0x20 && c <= 0x7e:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, `\%03o`, c)
		}
	}
	return b.String() + ")"
}

func anchoHelvetica(s string, tam float64, negrita bool) float64 {
	w := 0.0
	for _, r := range s {
		if c := winAnsi(r); c >= 0x20 && c <= 0x7e {
			w += anchosHelvetica[c-0x20]
		} else {
			w += 556
		}
	}
	w = w / 1000 * tam
	if negrita {
		w *= 1.06
	}
	return w
}

// s3 escribe un número con tres decimales como mucho.
func s3(v float64) string { return strconv.FormatFloat(a3(v), 'f', -1, 64) }

func nums(vs ...float64) string {
	p := make([]string, len(vs))
	for i, v := range vs {
		p[i] = s3(v)
	}
	return strings.Join(p, " ")
}

func rgbPDF(hex string) string {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return nums(float64(n>>16&255)/255, float64(n>>8&255)/255, float64(n&255)/255)
}

// arcoPDF pasa un arco de SVG a curvas de 90° como mucho.
func arcoPDF(x0, y0, rx, ry float64, grande, barrido bool, x, y float64) []string {
	if rx == 0 || ry == 0 || x0 == x && y0 == y {
		return []string{nums(x, y) + " l"}
	}
	x1, y1 := (x0-x)/2, (y0-y)/2
	if lam := x1*x1/(rx*rx) + y1*y1/(ry*ry); lam > 1 {
		rx *= math.Sqrt(lam)
		ry *= math.Sqrt(lam)
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	co := math.Sqrt(max(0, num/den))
	if grande == barrido {
		co = -co
	}
	cxp, cyp := co*rx*y1/ry, -co*ry*x1/rx
	cx, cy := cxp+(x0+x)/2, cyp+(y0+y)/2
	ang := func(ux, uy, vx, vy float64) float64 { return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy) }
	ux, uy := (x1-cxp)/rx, (y1-cyp)/ry
	a := ang(1, 0, ux, uy)
	giro := ang(ux, uy, (-x1-cxp)/rx, (-y1-cyp)/ry)
	if !barrido && giro > 0 {
		giro -= 2 * math.Pi
	} else if barrido && giro < 0 {
		giro += 2 * math.Pi
	}
	n := max(1, math.Ceil(math.Abs(giro)/(math.Pi/2)-1e-9))
	paso := giro / n
	t := 4.0 / 3 * math.Tan(paso/4)
	pt := func(ex, ey float64) string { return nums(cx+rx*ex, cy+ry*ey) }
	var out []string
	for range int(n) {
		b := a + paso
		sa, ca := math.Sincos(a)
		sb, cb := math.Sincos(b)
		out = append(out, pt(ca-t*sa, sa+t*ca)+" "+pt(cb+t*sb, sb-t*cb)+" "+pt(cb, sb)+" c")
		a = b
	}
	return out
}

// caminoPDF pasa un trazado de los que se generan aquí (M L V C Q A Z absolutos, con todo
// separado por espacios) a los operadores de PDF.
func caminoPDF(d string) []string {
	t := strings.Fields(d)
	n := func() float64 {
		if len(t) == 0 {
			return 0
		}
		v, _ := strconv.ParseFloat(t[0], 64)
		t = t[1:]
		return v
	}
	var ops []string
	var c, ini Punto
	punto := func() Punto { c = Punto{n(), n()}; return c }
	for len(t) > 0 {
		orden := t[0]
		t = t[1:]
		switch orden {
		case "M":
			ini = punto()
			ops = append(ops, nums(c.X, c.Y)+" m")
		case "L":
			punto()
			ops = append(ops, nums(c.X, c.Y)+" l")
		case "V":
			c.Y = n()
			ops = append(ops, nums(c.X, c.Y)+" l")
		case "C":
			a, b := punto(), punto()
			punto()
			ops = append(ops, nums(a.X, a.Y, b.X, b.Y, c.X, c.Y)+" c")
		case "Q": // PDF no tiene cuadráticas
			de := c
			q := punto()
			punto()
			ops = append(ops, nums(de.X+2.0/3*(q.X-de.X), de.Y+2.0/3*(q.Y-de.Y), c.X+2.0/3*(q.X-c.X), c.Y+2.0/3*(q.Y-c.Y), c.X, c.Y)+" c")
		case "A":
			de, rx, ry := c, n(), n()
			n() // la rotación: aquí siempre 0
			grande, barrido := n() == 1, n() == 1
			punto()
			ops = append(ops, arcoPDF(de.X, de.Y, rx, ry, grande, barrido, c.X, c.Y)...)
		case "Z":
			ops = append(ops, "h")
			c = ini
		}
	}
	return ops
}

const kappa = 0.5522847498

func elipsePDF(cx, cy, rx, ry float64) []string {
	const k = kappa
	return []string{
		nums(cx+rx, cy) + " m",
		nums(cx+rx, cy+k*ry, cx+k*rx, cy+ry, cx, cy+ry) + " c",
		nums(cx-k*rx, cy+ry, cx-rx, cy+k*ry, cx-rx, cy) + " c",
		nums(cx-rx, cy-k*ry, cx-k*rx, cy-ry, cx, cy-ry) + " c",
		nums(cx+k*rx, cy-ry, cx+rx, cy-k*ry, cx+rx, cy) + " c",
		"h",
	}
}

func rectPDF(w, h, r float64) []string {
	k := kappa * r
	return []string{
		nums(r, 0) + " m",
		nums(w-r, 0) + " l",
		nums(w-r+k, 0, w, r-k, w, r) + " c",
		nums(w, h-r) + " l",
		nums(w, h-r+k, w-r+k, h, w-r, h) + " c",
		nums(r, h) + " l",
		nums(r-k, h, 0, h-r+k, 0, h-r) + " c",
		nums(0, r) + " l",
		nums(0, r-k, r-k, 0, r, 0) + " c",
		"h",
	}
}

type paginaPDF struct {
	e   *Escena
	ops []string
	// estados son las parejas de opacidad (relleno y trazo), cada una con su ExtGState.
	estados []string
}

func (p *paginaPDF) op(s ...string) { p.ops = append(p.ops, s...) }

func (p *paginaPDF) pintar(camino []string, e *Estilo, cerrada bool) {
	if e == nil {
		e = &Estilo{}
	}
	g, op := e.grosor(), 1.0
	if e.Opacidad != nil {
		op = *e.Opacidad
	}
	opRelleno, opTrazo := op, op
	if cerrada && e.Relleno == "" {
		opRelleno = 0.08 * op
	}
	if cerrada && e.Trazo == "" {
		opTrazo = 0.5 * op
	}
	negro := func(c string) string {
		if c == "" {
			return "#000000"
		}
		return c
	}
	clave := nums(opRelleno, opTrazo)
	i := 0
	for i < len(p.estados) && p.estados[i] != clave {
		i++
	}
	if i == len(p.estados) {
		p.estados = append(p.estados, clave)
	}
	p.op("q", "/G"+strconv.Itoa(i+1)+" gs")
	if cerrada {
		p.op(rgbPDF(negro(e.Relleno)) + " rg")
	}
	if g > 0 {
		p.op(rgbPDF(negro(e.Trazo))+" RG", s3(g)+" w", "1 J 1 j")
		if e.Discontinuo {
			p.op("[" + nums(g*3, g*2) + "] 0 d")
		}
	}
	p.op(camino...)
	switch {
	case cerrada && g > 0:
		p.op("B")
	case cerrada:
		p.op("f")
	case g > 0:
		p.op("S")
	default:
		p.op("n")
	}
	p.op("Q")
}

func (p *paginaPDF) texto(r rotulo) {
	color, letra := r.color, "/F1 "
	if color == "" {
		color = "#000000"
	}
	if r.negrita {
		letra = "/F2 "
	}
	p.op("q", "/G0 gs", rgbPDF(color)+" rg", "BT", letra+s3(r.tam)+" Tf")
	for i, l := range r.lineas {
		if l == "" {
			continue
		}
		x := r.x
		switch w := anchoHelvetica(l, r.tam, r.negrita); r.ancla {
		case "middle":
			x -= w / 2
		case "end":
			x -= w
		}
		// La y de la escena crece hacia abajo: el texto lleva la suya invertida.
		p.op("1 0 0 -1 "+nums(x, r.base(i))+" Tm", literalPDF(l)+" Tj")
	}
	p.op("ET", "Q")
}

func (p *paginaPDF) nodo(n *Nodo) {
	if !n.EsCaja() {
		for i, d := range trazado(p.e, n) {
			camino := caminoPDF(d)
			if i == 0 && n.Tipo == Linea { // la web la lleva aquí sin redondear a dos decimales
				camino = []string{nums(n.X1, n.Y1) + " m", nums(n.X2, n.Y2) + " l"}
			}
			p.pintar(camino, n.Estilo, false)
		}
		return
	}
	m := MatrizDe(n)
	p.op("q", nums(m[:]...)+" cm")
	switch n.Tipo {
	case Grupo:
		for _, h := range n.Hijos {
			p.nodo(h)
		}
	case Imagen:
		uno := 1.0
		p.pintar([]string{"0 0 " + nums(n.W, n.H) + " re"}, &Estilo{Trazo: "#888888", Grosor: &uno, Discontinuo: true}, false)
		if n.Alt != "" {
			p.texto(rotulo{lineas: ajustarTexto(n.Alt, max(1, n.W-8), 11), x: n.W / 2, y: n.H / 2, tam: 11, ancla: "middle", color: "#555555"})
		}
	case Forma:
		switch n.Forma {
		case "rect":
			p.pintar(rectPDF(n.W, n.H, min(6, min(n.W, n.H)/6)), n.Estilo, true)
		case "ellipse":
			p.pintar(elipsePDF(n.W/2, n.H/2, n.W/2, n.H/2), n.Estilo, true)
		case "cylinder":
			cuerpo, costura := cilindro(n.W, n.H)
			p.pintar(caminoPDF(cuerpo), n.Estilo, true)
			p.pintar(caminoPDF(costura), n.Estilo, false)
		default:
			var camino []string
			for i, q := range Poligono(n.Forma, n.W, n.H) {
				orden := " l"
				if i == 0 {
					orden = " m"
				}
				camino = append(camino, nums(q.X, q.Y)+orden)
			}
			p.pintar(append(camino, "h"), n.Estilo, true)
		}
		fallthrough
	default:
		if r, ok := rotuloDe(n); ok {
			p.texto(r)
		}
	}
	p.op("Q")
}

// PDF es el fichero con la escena entera, de una página.
func PDF(e *Escena) []byte {
	const k = puntosPorUnidad
	w, h := e.Ancho*k, e.Alto*k
	p := &paginaPDF{e: e}
	p.op("q " + nums(k) + " 0 0 " + nums(-k) + " 0 " + nums(h) + " cm")
	if e.Fondo != "" {
		p.op(rgbPDF(e.Fondo) + " rg 0 0 " + nums(e.Ancho, e.Alto) + " re f")
	}
	for _, c := range e.Capas {
		if !c.Visible {
			continue
		}
		for _, n := range c.Nodos {
			p.nodo(n)
		}
	}
	p.op("Q")
	contenido := strings.Join(p.ops, "\n")

	gs := "/G0 7 0 R"
	for i := range p.estados {
		gs += fmt.Sprintf(" /G%d %d 0 R", i+1, 8+i)
	}
	objs := append(make([]string, 0, 8+len(p.estados)),
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 "+nums(w, h)+"] /Contents 4 0 R "+
			"/Resources << /Font << /F1 5 0 R /F2 6 0 R >> /ExtGState << "+gs+" >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
		"<< /Type /ExtGState /ca 1 /CA 1 >>",
	)
	for _, clave := range p.estados {
		rell, traz, _ := strings.Cut(clave, " ")
		objs = append(objs, "<< /Type /ExtGState /ca "+rell+" /CA "+traz+" >>")
	}
	objs = append(objs, "<< /Producer (Sytue Docus) /Title "+literalPDF(e.Titulo)+" >>")

	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	desp := make([]int, len(objs))
	for i, o := range objs {
		desp[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, d := range desp {
		fmt.Fprintf(&b, "%010d 00000 n \n", d)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, len(objs), xref)
	return b.Bytes()
}
