// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/camino"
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

// s3 escribe un número con tres decimales como mucho, y nums, varios.
var s3, nums = camino.Num, camino.Nums

func rgbPDF(hex string) string {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return nums(float64(n>>16&255)/255, float64(n>>8&255)/255, float64(n&255)/255)
}

const kappa = 0.5522847498

// RectPDF es un rectángulo de w × h con las esquinas de radio r, desde el origen.
func RectPDF(w, h, r float64) []string {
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
	// sombreados son los diccionarios de los degradados.
	sombreados []string
}

// sombreado es el nombre del recurso que guarda uno.
func (p *paginaPDF) sombreado(dic string) string {
	i := slices.Index(p.sombreados, dic)
	if i < 0 {
		i = len(p.sombreados)
		p.sombreados = append(p.sombreados, dic)
	}
	return "D" + strconv.Itoa(i+1)
}

// estado es el operador que pone esas opacidades.
func (p *paginaPDF) estado(clave string) string {
	i := slices.Index(p.estados, clave)
	if i < 0 {
		i = len(p.estados)
		p.estados = append(p.estados, clave)
	}
	return "/G" + strconv.Itoa(i+1) + " gs"
}

func (p *paginaPDF) op(s ...string) { p.ops = append(p.ops, s...) }

func (p *paginaPDF) pintar(ops []string, e *Estilo, cerrada bool) {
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
	estado := p.estado(nums(opRelleno, opTrazo))
	p.op("q", estado)
	if d, ok := LeerDegradado(e.Relleno); ok && cerrada {
		// El degradado se pinta por el hueco de la forma, y el borde, encima.
		p.op(append(camino.Sombrear(ops, p.sombreado(d.SombreadoPDF())), "Q")...)
		if g <= 0 {
			return
		}
		p.op("q", estado)
		cerrada = false
	}
	if cerrada {
		p.op(rgbPDF(cmp.Or(e.Relleno, "#000000")) + " rg")
	}
	if g > 0 {
		p.op(rgbPDF(cmp.Or(e.Trazo, "#000000"))+" RG", s3(g)+" w", "1 J 1 j")
		if e.Discontinuo {
			p.op("[" + nums(g*3, g*2) + "] 0 d")
		}
	}
	p.op(ops...)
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

// forma es el dibujo de una forma, sin su texto.
func (p *paginaPDF) forma(n *Nodo) {
	switch n.Forma {
	case "rect":
		p.pintar(RectPDF(n.W, n.H, min(6, min(n.W, n.H)/6)), n.Estilo, true)
		return
	case "ellipse":
		p.pintar(camino.Elipse(n.W/2, n.H/2, n.W/2, n.H/2), n.Estilo, true)
		return
	}
	cuerpo, lineas, ok := TrazadoDeForma(n.Forma, n.W, n.H)
	if n.Forma == "cylinder" {
		cuerpo, lineas = Cilindro(0, 0, n.W, n.H)
	} else if !ok {
		var ops []string
		for i, q := range Poligono(n.Forma, n.W, n.H) {
			orden := " l"
			if i == 0 {
				orden = " m"
			}
			ops = append(ops, nums(q.X, q.Y)+orden)
		}
		p.pintar(append(ops, "h"), n.Estilo, true)
		return
	}
	if cuerpo != "" {
		p.pintar(camino.PDF(cuerpo), n.Estilo, true)
	}
	if lineas != "" {
		p.pintar(camino.PDF(lineas), n.Estilo, false)
	}
}

func (p *paginaPDF) nodo(n *Nodo) {
	if !n.EsCaja() {
		for i, d := range trazado(p.e, n) {
			ops := camino.PDF(d)
			if i == 0 && n.Tipo == Linea { // la web la lleva aquí sin redondear a dos decimales
				ops = []string{nums(n.X1, n.Y1) + " m", nums(n.X2, n.Y2) + " l"}
			}
			p.pintar(ops, n.Estilo, false)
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
		p.forma(n)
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
	degradados := ""
	for i, dic := range p.sombreados {
		degradados += fmt.Sprintf(" /D%d %s", i+1, dic)
	}
	if degradados != "" {
		degradados = " /Shading <<" + degradados + " >>"
	}
	objs := append(make([]string, 0, 8+len(p.estados)),
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 "+nums(w, h)+"] /Contents 4 0 R "+
			"/Resources << /Font << /F1 5 0 R /F2 6 0 R >> /ExtGState << "+gs+" >>"+degradados+" >> >>",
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
