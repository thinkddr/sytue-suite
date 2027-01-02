// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	nsMathML = "http://www.w3.org/1998/Math/MathML"
	// aplicacion es la aplicación de una función: no se ve, pero da el aire y se lee «de».
	aplicacion = "\u2061"
)

// MathML es la ecuación en MathML de presentación: lo que pinta un navegador y lo que guarda un objeto
// de fórmula de ODF. Aparte es una ecuación en su propio renglón. Lleva detrás el LaTeX como anotación,
// que es de donde se vuelve a leer sin perder nada.
func MathML(latex string, aparte bool) string {
	n, _ := Leer(latex)
	var b strings.Builder
	b.WriteString(`<math xmlns="` + nsMathML + `" display="` + map[bool]string{false: "inline", true: "block"}[aparte] + `" alttext="` + escaparXML(n.Lineal()) + `"><semantics><mrow>`)
	n.mathml(&b, aparte)
	b.WriteString(`</mrow><annotation encoding="application/x-tex">` + escaparXML(latex) + `</annotation></semantics></math>`)
	return b.String()
}

// ODF es el `content.xml` de un objeto de fórmula de ODF, con el cuerpo de su letra en puntos.
func ODF(latex string, aparte bool, pt float64) string {
	cuerpo := `<semantics><mstyle mathsize="` + strconv.FormatFloat(pt, 'f', -1, 64) + `pt">`
	return strings.NewReplacer("<semantics><mrow>", cuerpo, "</mrow><annotation", "</mstyle><annotation").Replace(MathML(latex, aparte))
}

func escaparXML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func hoja(b *strings.Builder, tag, atributos, texto string) {
	b.WriteString("<" + tag + atributos + ">" + escaparXML(texto) + "</" + tag + ">")
}

func envuelto(b *strings.Builder, tag, atributos string, aparte bool, hs ...*Nodo) {
	b.WriteString("<" + tag + atributos + ">")
	for _, h := range hs {
		h.mathmlUno(b, aparte)
	}
	b.WriteString("</" + tag + ">")
}

// mathmlUno escribe un nodo como UN elemento: una fila va en su mrow.
func (n *Nodo) mathmlUno(b *strings.Builder, aparte bool) {
	if n == nil || n.Tipo == Fila {
		b.WriteString("<mrow>")
		n.mathml(b, aparte)
		b.WriteString("</mrow>")
		return
	}
	n.mathml(b, aparte)
}

//nolint:gocyclo // una rama por clase de nodo: la ramificación ES la tabla
func (n *Nodo) mathml(b *strings.Builder, aparte bool) {
	if n == nil {
		return
	}
	switch n.Tipo {
	case Fila:
		for i, h := range n.Hijos {
			h.mathml(b, aparte)
			if h.aplica() && i < len(n.Hijos)-1 {
				hoja(b, "mo", "", aplicacion)
			}
		}
	case ID:
		recta := ""
		if n.Recta && len([]rune(n.Texto)) == 1 {
			recta = ` mathvariant="normal"`
		}
		hoja(b, "mi", recta, n.Texto)
	case Num:
		hoja(b, "mn", "", n.Texto)
	case Op:
		n.mathmlOp(b)
	case Nario:
		hoja(b, "mo", "", n.Texto)
	case Letrero:
		hoja(b, "mtext", "", strings.ReplaceAll(n.Texto, " ", "\u00a0"))
	case Espacio:
		b.WriteString(`<mspace width="` + strconv.FormatFloat(n.Ancho, 'f', -1, 64) + `em"/>`)
	case Funcion:
		hoja(b, "mi", "", n.Texto)
	case Fraccion:
		if !n.SinRaya {
			envuelto(b, "mfrac", "", false, n.hijo(0), n.hijo(1))
			return
		}
		b.WriteString("<mrow>")
		cercar(b, "(", "prefix")
		envuelto(b, "mfrac", ` linethickness="0"`, false, n.hijo(0), n.hijo(1))
		cercar(b, ")", "postfix")
		b.WriteString("</mrow>")
	case Raiz:
		if i := n.hijo(1); i != nil {
			envuelto(b, "mroot", "", aparte, n.hijo(0), i)
			return
		}
		envuelto(b, "msqrt", "", aparte, n.hijo(0))
	case Indices:
		n.mathmlIndices(b, aparte)
	case Grupo:
		b.WriteString("<mrow>")
		cercar(b, n.Texto, "prefix")
		n.hijo(0).mathml(b, aparte)
		cercar(b, n.Cierre, "postfix")
		b.WriteString("</mrow>")
	case Matriz:
		n.mathmlMatriz(b, aparte)
	case Acento:
		b.WriteString(`<mover accent="true">`)
		n.hijo(0).mathmlUno(b, aparte)
		hoja(b, "mo", ` stretchy="false"`, sueltoDe[n.Texto])
		b.WriteString("</mover>")
	case Raya:
		tag, c := "mover", map[string]string{"overline": "‾", "underline": "_", "overbrace": "⏞", "underbrace": "⏟"}[n.Texto]
		if strings.HasPrefix(n.Texto, "under") {
			tag = "munder"
		}
		b.WriteString("<" + tag + ">")
		n.hijo(0).mathmlUno(b, aparte)
		hoja(b, "mo", ` stretchy="true"`, c)
		b.WriteString("</" + tag + ">")
	}
}

// aplica dice si un nodo es el nombre de una función, con sus índices o sin ellos.
func (n *Nodo) aplica() bool {
	if n.Tipo == Indices && n.hijo(0) != nil {
		return n.hijo(0).aplica()
	}
	return n.Tipo == Funcion
}

func (n *Nodo) mathmlOp(b *strings.Builder) {
	switch n.Texto {
	case "-":
		hoja(b, "mo", "", "−")
	case "|", "‖":
		hoja(b, "mo", ` stretchy="false" lspace="0" rspace="0"`, n.Texto) // no se sabe si abre o cierra
	default:
		if strings.ContainsRune("()[]{}⟨⟩⌊⌋⌈⌉", inicial(n.Texto)) {
			hoja(b, "mo", ` stretchy="false"`, n.Texto)
			return
		}
		hoja(b, "mo", "", n.Texto)
	}
}

func cercar(b *strings.Builder, d, forma string) {
	if d != "" {
		hoja(b, "mo", ` fence="true" stretchy="true" form="`+forma+`"`, d)
	}
}

func (n *Nodo) mathmlIndices(b *strings.Builder, aparte bool) {
	base, sub, sup := n.hijo(0), n.hijo(1), n.hijo(2)
	tags := [3]string{"msub", "msup", "msubsup"}
	if base != nil && base.limites() && (aparte || base.Tipo == Raya) {
		tags = [3]string{"munder", "mover", "munderover"}
	}
	switch {
	case sup == nil:
		envuelto(b, tags[0], "", false, base, sub)
	case sub == nil:
		envuelto(b, tags[1], "", false, base, sup)
	default:
		envuelto(b, tags[2], "", false, base, sub, sup)
	}
}

func (n *Nodo) mathmlMatriz(b *strings.Builder, aparte bool) {
	d := []rune(Datos.Entornos[n.Texto])
	b.WriteString("<mrow>")
	if len(d) > 0 {
		cercar(b, string(d[0]), "prefix")
	}
	b.WriteString("<mtable")
	switch n.Texto {
	case "cases":
		b.WriteString(` columnalign="left"`)
	case "aligned":
		b.WriteString(` displaystyle="true" columnspacing="0em" columnalign="right left"`)
	}
	b.WriteString(">")
	for i, c := range n.Hijos {
		if i%n.Cols == 0 {
			b.WriteString("<mtr>")
		}
		b.WriteString("<mtd>")
		c.mathml(b, aparte && n.Texto == "aligned")
		b.WriteString("</mtd>")
		if i%n.Cols == n.Cols-1 {
			b.WriteString("</mtr>")
		}
	}
	b.WriteString("</mtable>")
	if len(d) > 1 {
		cercar(b, string(d[1]), "postfix")
	}
	b.WriteString("</mrow>")
}

// sueltoDe es el carácter suelto de cada acento combinable.
var sueltoDe = map[string]string{
	"\u0302": "^", "\u0303": "~", "\u0304": "¯", "\u20d7": "→", "\u0307": "˙", "\u0308": "¨", "\u030c": "ˇ", "\u0306": "˘",
}

// ---- de MathML a la ecuación ----

// elemento es uno de XML ya leído: el de MathML o el de OMML.
type elemento struct {
	nombre string
	atr    map[string]string
	hijos  []*elemento
	texto  string
}

// leerXML lee el elemento se con lo que tiene dentro. Iterativo sobre una pila, con tope de hondura y de
// piezas: el fichero viene de fuera.
func leerXML(dec *xml.Decoder, se xml.StartElement) *elemento {
	nuevo := func(se xml.StartElement) *elemento {
		e := &elemento{nombre: se.Name.Local, atr: map[string]string{}}
		for _, a := range se.Attr {
			e.atr[a.Name.Local] = a.Value
		}
		return e
	}
	raiz := nuevo(se)
	pila, piezas := []*elemento{raiz}, 0
	for len(pila) > 0 {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		cima := pila[len(pila)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			piezas++
			if len(pila) >= 64 || piezas > 20000 {
				_ = dec.Skip()
				continue
			}
			e := nuevo(t)
			cima.hijos = append(cima.hijos, e)
			pila = append(pila, e)
		case xml.CharData:
			cima.texto += string(t)
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		}
	}
	return raiz
}

// DeMathML lee una ecuación en MathML: su LaTeX si lo trae anotado, o el que sale de cómo se presenta.
func DeMathML(r io.Reader) (latex string, aparte bool, err error) {
	dec := xml.NewDecoder(r)
	dec.Strict, dec.Entity = false, xml.HTMLEntity // el de una página web no siempre es XML del todo
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false, errors.Join(errors.New("ecuacion: no hay math"), err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "math" {
			continue
		}
		latex, aparte = LeerMathML(dec, se)
		return latex, aparte, nil
	}
}

// LeerMathML es DeMathML desde el elemento math ya abierto en dec, que consume.
func LeerMathML(dec *xml.Decoder, se xml.StartElement) (latex string, aparte bool) {
	e := leerXML(dec, se)
	aparte = e.atr["display"] == "block"
	if a := e.anotacion(); a != "" {
		return a, aparte
	}
	return noNulo(deMathML(e)).LaTeX(), aparte
}

// anotacion es el LaTeX que acompaña a la presentación, si se entiende.
func (e *elemento) anotacion() string {
	for _, h := range e.hijos {
		if h.nombre == "semantics" {
			return h.anotacion()
		}
		if h.nombre == "annotation" && slices.Contains([]string{"application/x-tex", "TeX", "LaTeX"}, h.atr["encoding"]) {
			if s := strings.TrimSpace(h.texto); s != "" {
				if _, raro := Leer(s); raro == "" {
					return s
				}
			}
		}
	}
	return ""
}

func filaDe(hs []*elemento) *Nodo {
	out := make([]*Nodo, 0, len(hs))
	for _, h := range hs {
		if u := len(out) - 1; h.nombre == "mo" && strings.TrimSpace(h.texto) == aplicacion && u >= 0 && out[u] != nil {
			if n := out[u].nucleo(); n.Tipo == ID && n.Recta { // lo que se aplica es una función
				n.Tipo, n.Recta = Funcion, false
			}
			continue
		}
		out = append(out, deMathML(h))
	}
	return recoger(cercados(out))
}

// uno es el hijo i leído: nunca es nil.
func (e *elemento) uno(i int) *Nodo {
	if i < len(e.hijos) {
		if n := deMathML(e.hijos[i]); n != nil {
			return n
		}
	}
	return fila()
}

//nolint:gocyclo // una rama por elemento de MathML: la ramificación ES la tabla
func deMathML(e *elemento) *Nodo {
	texto := strings.Join(strings.Fields(e.texto), " ")
	switch e.nombre {
	case "annotation", "annotation-xml", "none", "mprescripts", "mphantom":
		return nil
	case "mi":
		return nombreDe(texto, e.atr["mathvariant"] == "normal")
	case "mn":
		return &Nodo{Tipo: Num, Texto: texto}
	case "mtext", "ms":
		return &Nodo{Tipo: Letrero, Texto: strings.ReplaceAll(strings.Trim(e.texto, "\n\t "), "\u00a0", " ")}
	case "mspace":
		w, _ := strconv.ParseFloat(strings.TrimSuffix(e.atr["width"], "em"), 64)
		return &Nodo{Tipo: Espacio, Ancho: w}
	case "mo":
		return operadorDe(e, texto)
	case "mfrac":
		sinRaya := strings.HasPrefix(e.atr["linethickness"], "0")
		return &Nodo{Tipo: Fraccion, SinRaya: sinRaya, Hijos: []*Nodo{e.uno(0), e.uno(1)}}
	case "msqrt":
		return &Nodo{Tipo: Raiz, Hijos: []*Nodo{noNulo(filaDe(e.hijos)), nil}}
	case "mroot":
		return &Nodo{Tipo: Raiz, Hijos: []*Nodo{e.uno(0), e.uno(1)}}
	case "msub", "munder":
		return conRaya(e, &Nodo{Tipo: Indices, Hijos: []*Nodo{e.uno(0), e.uno(1), nil}})
	case "msup", "mover":
		return conRaya(e, &Nodo{Tipo: Indices, Hijos: []*Nodo{e.uno(0), nil, e.uno(1)}})
	case "msubsup", "munderover":
		return &Nodo{Tipo: Indices, Hijos: []*Nodo{e.uno(0), e.uno(1), e.uno(2)}}
	case "mfenced":
		return &Nodo{Tipo: Grupo, Texto: cmpOr(e.atr, "open", "("), Cierre: cmpOr(e.atr, "close", ")"), Hijos: []*Nodo{noNulo(filaDe(e.hijos))}}
	case "mtable":
		filas := make([][]*Nodo, 0, len(e.hijos))
		for _, f := range e.hijos {
			celdas := make([]*Nodo, 0, len(f.hijos))
			for _, c := range f.hijos {
				celdas = append(celdas, noNulo(filaDe(c.hijos)))
			}
			filas = append(filas, celdas)
		}
		if strings.HasPrefix(e.atr["columnalign"], "right left") {
			return nuevaMatriz("aligned", filas)
		}
		return nuevaMatriz("matrix", filas)
	}
	return filaDe(e.hijos) // math, mrow, mstyle, mpadded, semantics…
}

func cmpOr(atr map[string]string, clave, defecto string) string {
	if v, ok := atr[clave]; ok {
		return v
	}
	return defecto
}

func noNulo(n *Nodo) *Nodo {
	if n == nil {
		return fila()
	}
	return n
}

// nombreDe es un identificador: una letra, un símbolo o el nombre de una función.
func nombreDe(s string, recta bool) *Nodo {
	r := []rune(s)
	switch {
	case len(r) == 0:
		return nil
	case len(r) == 1:
		if n := suelto(enCorriente(r[0])); n != nil && n.Tipo != Num {
			v, _ := deVariante(r[0])
			n.Recta = n.Tipo == ID && (v != "" || recta && unicode.IsLetter(r[0]))
			return n
		}
	case esFuncion(s):
		return &Nodo{Tipo: Funcion, Texto: s}
	}
	return &Nodo{Tipo: ID, Recta: true, Texto: strings.ReplaceAll(s, " ", "")}
}

// enCorriente es la letra corriente de una inclinada de Unicode: aquí todas lo están.
func enCorriente(r rune) rune {
	switch {
	case r == 'ℎ':
		return 'h'
	case r >= '𝐴' && r <= '𝑍':
		return r - '𝐴' + 'A'
	case r >= '𝑎' && r <= '𝑧':
		return r - '𝑎' + 'a'
	case r >= '𝛢' && r <= '𝛺' && r != '𝛳':
		return r - '𝛢' + 'Α'
	case r >= '𝛼' && r <= '𝜔':
		return r - '𝛼' + 'α'
	}
	return r
}

func operadorDe(e *elemento, s string) *Nodo {
	r := []rune(s)
	if len(r) == 0 || r[0] >= '\u2061' && r[0] <= '\u2064' {
		return nil // operadores que no se ven
	}
	if len(r) > 1 {
		return nombreDe(s, true)
	}
	n := suelto(r[0])
	if n != nil && e.atr["fence"] == "true" && e.atr["stretchy"] != "false" {
		n.Cierre = cmpOr(e.atr, "form", "infix") // lo junta `cercados`
	}
	return n
}

// cercados junta en un Grupo lo que va entre dos delimitadores que crecen, aunque falte uno; una matriz
// sola entre ellos se queda con los suyos.
func cercados(ns []*Nodo) []*Nodo {
	var abiertos []int
	out := make([]*Nodo, 0, len(ns))
	for _, n := range ns {
		if n == nil {
			continue
		}
		forma := ""
		if n.Tipo == Op {
			forma, n.Cierre = n.Cierre, ""
		}
		switch {
		case forma == "prefix":
			abiertos = append(abiertos, len(out))
		case forma == "postfix" && len(abiertos) > 0:
			i := abiertos[len(abiertos)-1]
			abiertos = abiertos[:len(abiertos)-1]
			out = append(out[:i], entornoDe(out[i].Texto, n.Texto, recoger(slices.Clone(out[i+1:]))))
			continue
		case forma == "postfix":
			out = []*Nodo{entornoDe("", n.Texto, recoger(out))}
			continue
		}
		out = append(out, n)
	}
	for _, i := range slices.Backward(abiertos) {
		out = append(out[:i], entornoDe(out[i].Texto, "", recoger(slices.Clone(out[i+1:]))))
	}
	return out
}

// entornoDe es lo que hay entre dos delimitadores: el entorno de matriz que les corresponde, un
// coeficiente binomial o un Grupo.
func entornoDe(abre, cierra string, dentro *Nodo) *Nodo {
	if dentro.Tipo == Matriz && abre == "{" && cierra == "" { // un sistema de ecuaciones
		dentro.Texto = "cases"
		return dentro
	}
	if dentro.Tipo == Matriz && dentro.Texto == "matrix" {
		for _, e := range []string{"pmatrix", "bmatrix", "Bmatrix", "vmatrix", "Vmatrix"} {
			if Datos.Entornos[e] == abre+cierra {
				dentro.Texto = e
				return dentro
			}
		}
	}
	if dentro.Tipo == Fraccion && dentro.SinRaya && abre+cierra == "()" {
		return dentro
	}
	return &Nodo{Tipo: Grupo, Texto: abre, Cierre: cierra, Hijos: []*Nodo{dentro}}
}

// conRaya reconoce en un índice un acento, una raya o una llave.
func conRaya(e *elemento, n *Nodo) *Nodo {
	if len(e.hijos) < 2 || e.hijos[1].nombre != "mo" || e.nombre != "mover" && e.nombre != "munder" {
		return n
	}
	c := strings.TrimSpace(e.hijos[1].texto)
	base := []*Nodo{n.Hijos[0]}
	if e.nombre == "munder" {
		switch c {
		case "_", "̲", "¯", "‾":
			return &Nodo{Tipo: Raya, Texto: "underline", Hijos: base}
		case "⏟":
			return &Nodo{Tipo: Raya, Texto: "underbrace", Hijos: base}
		}
		return n
	}
	switch c {
	case "‾", "̅", "―":
		return &Nodo{Tipo: Raya, Texto: "overline", Hijos: base}
	case "⏞":
		return &Nodo{Tipo: Raya, Texto: "overbrace", Hijos: base}
	case "¯":
		if e.hijos[1].atr["stretchy"] == "true" {
			return &Nodo{Tipo: Raya, Texto: "overline", Hijos: base}
		}
	}
	if a := acentoDe(c); a != "" {
		return &Nodo{Tipo: Acento, Texto: a, Hijos: base}
	}
	return n
}

// acentoDe es el acento combinable de un carácter, venga suelto o combinable; "" si no es ninguno.
func acentoDe(c string) string {
	switch c {
	case "ˆ":
		c = "^"
	case "˜", "∼":
		c = "~"
	case "ˉ", "̅":
		c = "¯"
	case "⇀", "⃑", "⃗":
		c = "→"
	}
	for _, a := range Datos.Acentos {
		if c == a[1] || c == sueltoDe[a[1]] {
			return a[1]
		}
	}
	return ""
}
