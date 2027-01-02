// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"encoding/xml"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Las ecuaciones de Word (OMML, ECMA-376 Parte 1 §22.1), de ida y de vuelta. Clean-room sobre la
// especificación.

const nsOMML = "http://schemas.openxmlformats.org/officeDocument/2006/math"

// OMML es la ecuación como `<m:oMath>`, con el prefijo w ya declarado fuera. rPr es lo que llevan todos
// sus tramos detrás de la letra (`<w:color…/><w:sz…/>`). Con jc, una ecuación aparte y su alineación.
func OMML(latex, rPr, jc string) string {
	return ommlCon(latex, `<w:rPr><w:rFonts w:ascii="Cambria Math" w:hAnsi="Cambria Math"/>`+rPr+`</w:rPr>`, jc)
}

// OMMLDeDiapositiva es la de PowerPoint: los mismos elementos, y en cada tramo rPr, su `<a:rPr>` entero
// ([MS-ODRAWXML] §2.3.1.12).
func OMMLDeDiapositiva(latex, rPr, jc string) string { return ommlCon(latex, rPr, jc) }

// letraDeTramo es el sitio de la letra en los tramos que escribe `tramo`: un carácter que XML no admite, y
// que por tanto no lleva ningún texto.
const letraDeTramo = "\x00"

func ommlCon(latex, letra, jc string) string {
	n, _ := Leer(strings.ReplaceAll(latex, letraDeTramo, ""))
	var b strings.Builder
	n.omml(&b)
	dentro := strings.ReplaceAll(b.String(), letraDeTramo, letra)
	if jc == "" {
		return `<m:oMath xmlns:m="` + nsOMML + `">` + dentro + "</m:oMath>"
	}
	return `<m:oMathPara xmlns:m="` + nsOMML + `"><m:oMathParaPr>` + prop("jc", jc) + "</m:oMathParaPr><m:oMath>" + dentro + "</m:oMath></m:oMathPara>"
}

// en escribe `<m:tag>` con un nodo dentro.
func en(b *strings.Builder, tag string, n *Nodo) {
	b.WriteString("<m:" + tag + ">")
	n.omml(b)
	b.WriteString("</m:" + tag + ">")
}

func prop(nombre, val string) string {
	return "<m:" + nombre + ` m:val="` + escaparXML(val) + `"/>`
}

// tramo escribe un `<m:r>`.
func tramo(b *strings.Builder, props, texto string) {
	if props != "" {
		props = "<m:rPr>" + props + "</m:rPr>"
	}
	b.WriteString("<m:r>" + props + letraDeTramo + `<m:t xml:space="preserve">` + escaparXML(texto) + "</m:t></m:r>")
}

func (n *Nodo) omml(b *strings.Builder) {
	if n == nil {
		return
	}
	if n.Tipo != Fila {
		n.ommlCon(b, nil)
		return
	}
	for i := 0; i < len(n.Hijos); i++ {
		h := n.Hijos[i]
		var opera []*Nodo
		if h.opera() { // una suma, una integral y una función llevan dentro lo que operan
			opera = operando(n.Hijos[i+1:], h)
			i += len(opera)
		}
		h.ommlCon(b, opera)
	}
}

// operando es lo que coge una suma o una función de lo que tiene detrás: hasta un signo o una
// relación, sin mirar dentro de los paréntesis; una integral, también las sumas, que acaba en su dx.
func operando(ns []*Nodo, de *Nodo) []*Nodo {
	integral := strings.ContainsAny(de.nucleo().Texto, "∫∬∭∮")
	dentro := 0
	for i, n := range ns {
		if n.Tipo != Op {
			continue
		}
		switch t := n.Texto; {
		case t == "(" || t == "[":
			dentro++
		case (t == ")" || t == "]") && dentro > 0:
			dentro--
		case dentro > 0:
		case relacion[t] || t == "," || t == ";" || t == ")" || t == "]" || binarios[t] && !integral && i > 0:
			return ns[:i]
		}
	}
	return ns
}

// nucleo es el nodo de dentro de unos índices.
func (n *Nodo) nucleo() *Nodo {
	if n.Tipo == Indices && n.hijo(0) != nil {
		return n.hijo(0).nucleo()
	}
	return n
}

// ommlCon escribe un nodo que no es una fila, con lo que opera si es una suma o una función.
//
//nolint:gocyclo // una rama por clase de nodo: la ramificación ES la tabla
func (n *Nodo) ommlCon(b *strings.Builder, opera []*Nodo) {
	switch n.Tipo {
	case Fila:
		n.omml(b)
	case ID:
		n.ommlID(b)
	case Num:
		tramo(b, "", n.Texto)
	case Op:
		t := n.Texto
		if t == "-" {
			t = "−"
		}
		tramo(b, "", t)
	case Letrero:
		tramo(b, "<m:nor/>", n.Texto)
	case Espacio:
		if n.Ancho > 0 {
			tramo(b, "", espacioUnicode(n.Ancho))
		}
	case Funcion, Nario:
		(&Nodo{Tipo: Indices, Hijos: []*Nodo{n, nil, nil}}).ommlIndices(b, opera)
	case Indices:
		n.ommlIndices(b, opera)
	case Fraccion:
		if n.SinRaya {
			b.WriteString("<m:d><m:e><m:f><m:fPr>" + prop("type", "noBar") + "</m:fPr>")
		} else {
			b.WriteString("<m:f>")
		}
		en(b, "num", n.hijo(0))
		en(b, "den", n.hijo(1))
		b.WriteString("</m:f>")
		if n.SinRaya {
			b.WriteString("</m:e></m:d>")
		}
	case Raiz:
		b.WriteString("<m:rad>")
		if n.hijo(1) == nil {
			b.WriteString("<m:radPr>" + prop("degHide", "1") + "</m:radPr>")
		}
		en(b, "deg", n.hijo(1))
		en(b, "e", n.hijo(0))
		b.WriteString("</m:rad>")
	case Grupo:
		delimitados(b, n.Texto, n.Cierre, func() { n.hijo(0).omml(b) })
	case Matriz:
		n.ommlMatriz(b)
	case Acento:
		b.WriteString("<m:acc><m:accPr>" + prop("chr", n.Texto) + "</m:accPr>")
		en(b, "e", n.hijo(0))
		b.WriteString("</m:acc>")
	case Raya:
		n.ommlRaya(b)
	}
}

func delimitados(b *strings.Builder, abre, cierra string, dentro func()) {
	b.WriteString("<m:d><m:dPr>" + prop("begChr", abre) + prop("endChr", cierra) + "</m:dPr><m:e>")
	dentro()
	b.WriteString("</m:e></m:d>")
}

var escrituras = map[string]string{"mathbb": "double-struck", "mathcal": "script", "mathfrak": "fraktur"}

func (n *Nodo) ommlID(b *strings.Builder) {
	props, texto := "", n.Texto
	switch v, _ := deVariante(inicial(texto)); {
	case v == "mathbf":
		props = prop("sty", "b")
	case v != "":
		props = prop("scr", escrituras[v]) + prop("sty", "p")
	case n.Recta:
		props = prop("sty", "p")
	}
	if n.Recta {
		texto = strings.Map(func(r rune) rune { _, c := deVariante(r); return c }, texto)
	}
	tramo(b, props, texto)
}

func espacioUnicode(em float64) string {
	switch {
	case em < 0.2:
		return "\u2009"
	case em < 0.25:
		return "\u205f"
	case em < 0.5:
		return "\u2005"
	case em < 1.5:
		return "\u2003"
	}
	return "\u2003\u2003"
}

// ommlIndices escribe una base con índices: un m:nary, el nombre de un m:func o unos corrientes.
func (n *Nodo) ommlIndices(b *strings.Builder, opera []*Nodo) {
	base, sub, sup := n.hijo(0), n.hijo(1), n.hijo(2)
	resto := func() {
		b.WriteString("<m:e>")
		fila(opera...).omml(b)
		b.WriteString("</m:e>")
	}
	switch {
	case base != nil && base.Tipo == Nario:
		donde := "subSup"
		if base.limites() {
			donde = "undOvr"
		}
		b.WriteString("<m:nary><m:naryPr>" + prop("chr", base.Texto) + prop("limLoc", donde))
		if sub == nil {
			b.WriteString(prop("subHide", "1"))
		}
		if sup == nil {
			b.WriteString(prop("supHide", "1"))
		}
		b.WriteString("</m:naryPr>")
		en(b, "sub", sub)
		en(b, "sup", sup)
		resto()
		b.WriteString("</m:nary>")
	case base != nil && base.Tipo == Funcion:
		b.WriteString("<m:func><m:fName>")
		nombre := &Nodo{Tipo: ID, Recta: true, Texto: base.Texto}
		if base.limites() && sup == nil && sub != nil {
			b.WriteString("<m:limLow>")
			en(b, "e", nombre)
			en(b, "lim", sub)
			b.WriteString("</m:limLow>")
		} else {
			indicesCorrientes(b, nombre, sub, sup)
		}
		b.WriteString("</m:fName>")
		resto()
		b.WriteString("</m:func>")
	default:
		if base != nil && base.Tipo == Raya && base.limites() {
			b.WriteString("<m:" + map[bool]string{true: "limUpp", false: "limLow"}[sup != nil] + ">")
			en(b, "e", base)
			en(b, "lim", noNulo(primero(sup, sub)))
			b.WriteString("</m:" + map[bool]string{true: "limUpp", false: "limLow"}[sup != nil] + ">")
			return
		}
		indicesCorrientes(b, base, sub, sup)
	}
}

func primero(ns ...*Nodo) *Nodo {
	for _, n := range ns {
		if n != nil {
			return n
		}
	}
	return nil
}

func indicesCorrientes(b *strings.Builder, base, sub, sup *Nodo) {
	var tag string
	switch {
	case sub != nil && sup != nil:
		tag = "sSubSup"
	case sub != nil:
		tag = "sSub"
	case sup != nil:
		tag = "sSup"
	default:
		base.omml(b)
		return
	}
	b.WriteString("<m:" + tag + ">")
	en(b, "e", base)
	if sub != nil {
		en(b, "sub", sub)
	}
	if sup != nil {
		en(b, "sup", sup)
	}
	b.WriteString("</m:" + tag + ">")
}

func (n *Nodo) ommlMatriz(b *strings.Builder) {
	d := []rune(Datos.Entornos[n.Texto])
	if len(d) > 0 {
		cierra := ""
		if len(d) > 1 {
			cierra = string(d[1])
		}
		sola := *n
		sola.Texto = map[bool]string{true: "casos", false: "matrix"}[n.Texto == "cases"]
		delimitados(b, string(d[0]), cierra, func() { sola.ommlMatriz(b) })
		return
	}
	if n.Texto == "aligned" {
		b.WriteString("<m:eqArr>")
		for i := 0; i < len(n.Hijos); i += n.Cols {
			b.WriteString("<m:e>")
			for j, c := range n.Hijos[i : i+n.Cols] {
				if j > 0 {
					tramo(b, "", "&")
				}
				c.omml(b)
			}
			b.WriteString("</m:e>")
		}
		b.WriteString("</m:eqArr>")
		return
	}
	jc := map[bool]string{true: "left", false: "center"}[n.Texto == "casos"]
	b.WriteString("<m:m><m:mPr><m:mcs><m:mc><m:mcPr>" + prop("count", itoa(n.Cols)) + prop("mcJc", jc) + "</m:mcPr></m:mc></m:mcs></m:mPr>")
	for i := 0; i < len(n.Hijos); i += n.Cols {
		b.WriteString("<m:mr>")
		for _, c := range n.Hijos[i : i+n.Cols] {
			en(b, "e", c)
		}
		b.WriteString("</m:mr>")
	}
	b.WriteString("</m:m>")
}

func (n *Nodo) ommlRaya(b *strings.Builder) {
	switch n.Texto {
	case "overline", "underline":
		pos := map[bool]string{true: "top", false: "bot"}[n.Texto == "overline"]
		b.WriteString("<m:bar><m:barPr>" + prop("pos", pos) + "</m:barPr>")
		en(b, "e", n.hijo(0))
		b.WriteString("</m:bar>")
	default:
		chr, pos, vert := "⏟", "bot", "top"
		if n.Texto == "overbrace" {
			chr, pos, vert = "⏞", "top", "bot"
		}
		b.WriteString("<m:groupChr><m:groupChrPr>" + prop("chr", chr) + prop("pos", pos) + prop("vertJc", vert) + "</m:groupChrPr>")
		en(b, "e", n.hijo(0))
		b.WriteString("</m:groupChr>")
	}
}

// ---- de Word a la ecuación ----

// DeWord es lo que se lee de un m:oMath o de un m:oMathPara.
type DeWord struct {
	Latex      []string // uno por ecuación
	Alineacion string   // la de una aparte: centrada salvo que diga otra (§22.1.2.51); "" si no lo es
	// Color («RRGGBB») y Cuerpo (en puntos) son los de su primer tramo, si los dice. En una diapositiva el
	// color puede ser uno del tema, y entonces va en DelTema («accent1»).
	Color   string
	DelTema string
	Cuerpo  float64
}

// DeOMML lee el elemento se, un m:oMath o un m:oMathPara, hasta su cierre.
func DeOMML(dec *xml.Decoder, se xml.StartElement) DeWord {
	e := leerXML(dec, se)
	var d DeWord
	if r := e.primerTramo(); r != nil {
		rPr := r.ultimo("rPr") // el de WordprocessingML va detrás del de OMML
		if c := rPr.hijoDe("color"); c != nil && esHex(c.atr["val"]) {
			d.Color = c.atr["val"]
		}
		if s := rPr.hijoDe("sz"); s != nil {
			n, _ := strconv.ParseFloat(s.atr["val"], 64)
			d.Cuerpo = min(max(n/2, 0), 400)
		}
		d.letraDML(rPr)
	}
	if e.nombre == "oMath" {
		d.Latex = []string{noNulo(deOMML(e)).LaTeX()}
		return d
	}
	for _, h := range e.hijos {
		if h.nombre == "oMath" {
			d.Latex = append(d.Latex, noNulo(deOMML(h)).LaTeX())
		}
	}
	d.Alineacion = "center"
	if jc := e.val("oMathParaPr", "jc", ""); jc == "left" || jc == "right" {
		d.Alineacion = jc
	}
	return d
}

// letraDML es la de un tramo de PowerPoint, que va en DrawingML: el cuerpo, en centésimas de punto, y el
// color, en su relleno.
func (d *DeWord) letraDML(rPr *elemento) {
	if rPr == nil {
		return
	}
	if n, err := strconv.ParseFloat(rPr.atr["sz"], 64); err == nil {
		d.Cuerpo = min(max(n/100, 0), 400)
	}
	relleno := rPr.hijoDe("solidFill")
	if c := relleno.hijoDe("srgbClr"); c != nil && esHex(c.atr["val"]) {
		d.Color = strings.ToUpper(c.atr["val"])
	} else if c := relleno.hijoDe("schemeClr"); c != nil {
		d.DelTema = c.atr["val"]
	}
}

func esHex(s string) bool {
	_, err := strconv.ParseUint(s, 16, 32)
	return err == nil && len(s) == 6
}

func (e *elemento) primerTramo() *elemento {
	for _, h := range e.hijos {
		if h.nombre == "r" {
			return h
		}
		if r := h.primerTramo(); r != nil {
			return r
		}
	}
	return nil
}

// ultimo es el último hijo con ese nombre, o nil.
func (e *elemento) ultimo(nombre string) *elemento {
	for _, h := range slices.Backward(e.hijos) {
		if h.nombre == nombre {
			return h
		}
	}
	return nil
}

// hijoDe es el primer hijo con ese nombre, o nil.
func (e *elemento) hijoDe(nombre string) *elemento {
	if e == nil {
		return nil
	}
	for _, h := range e.hijos {
		if h.nombre == nombre {
			return h
		}
	}
	return nil
}

// val es el val de una propiedad dentro de las propiedades pr (dPr, naryPr…), o defecto. Un interruptor
// sin val está encendido; begChr="" es que no hay delimitador.
func (e *elemento) val(pr, nombre, defecto string) string {
	p := e.hijoDe(pr).hijoDe(nombre)
	if p == nil {
		return defecto
	}
	if v, ok := p.atr["val"]; ok {
		return v
	}
	return "on"
}

func encendido(v string) bool { return v == "on" || v == "1" || v == "true" }

// parte es lo que hay en el hijo con ese nombre: nunca es nil.
func (e *elemento) parte(nombre string) *Nodo { return noNulo(deOMML(e.hijoDe(nombre))) }

//nolint:gocyclo // una rama por estructura de OMML: la ramificación ES la tabla
func deOMML(e *elemento) *Nodo {
	if e == nil || strings.HasSuffix(e.nombre, "Pr") || e.nombre == "del" || e.nombre == "moveFrom" {
		return nil
	}
	sobre := func(n *Nodo) []*Nodo { return []*Nodo{n} }
	switch e.nombre {
	case "r":
		return tramoOMML(e)
	case "f":
		n := &Nodo{Tipo: Fraccion, Hijos: []*Nodo{e.parte("num"), e.parte("den")}}
		if e.val("fPr", "type", "") == "noBar" {
			n.SinRaya = true
			return &Nodo{Tipo: Grupo, Hijos: sobre(n)} // solo entre paréntesis es un binomio
		}
		return n
	case "sSup":
		return &Nodo{Tipo: Indices, Hijos: []*Nodo{e.parte("e"), nil, e.parte("sup")}}
	case "sSub":
		return &Nodo{Tipo: Indices, Hijos: []*Nodo{e.parte("e"), e.parte("sub"), nil}}
	case "sSubSup":
		return &Nodo{Tipo: Indices, Hijos: []*Nodo{e.parte("e"), e.parte("sub"), e.parte("sup")}}
	case "sPre":
		return fila(&Nodo{Tipo: Indices, Hijos: []*Nodo{fila(), e.parte("sub"), e.parte("sup")}}, e.parte("e"))
	case "rad":
		n := &Nodo{Tipo: Raiz, Hijos: []*Nodo{e.parte("e"), nil}}
		if g := e.parte("deg"); !g.vacio() && !encendido(e.val("radPr", "degHide", "")) {
			n.Hijos[1] = g
		}
		return n
	case "d":
		return delimitadoOMML(e)
	case "nary":
		return naryOMML(e)
	case "func":
		return fila(funcionDe(e.parte("fName")), e.parte("e"))
	case "limLow":
		return &Nodo{Tipo: Indices, Hijos: []*Nodo{funcionDe(e.parte("e")), e.parte("lim"), nil}}
	case "limUpp":
		return &Nodo{Tipo: Indices, Hijos: []*Nodo{funcionDe(e.parte("e")), nil, e.parte("lim")}}
	case "acc":
		if a := acentoDe(e.val("accPr", "chr", "\u0302")); a != "" {
			return &Nodo{Tipo: Acento, Texto: a, Hijos: sobre(e.parte("e"))}
		}
		return e.parte("e")
	case "bar":
		return &Nodo{Tipo: Raya, Texto: map[bool]string{true: "overline", false: "underline"}[e.val("barPr", "pos", "bot") == "top"], Hijos: sobre(e.parte("e"))}
	case "groupChr":
		return &Nodo{Tipo: Raya, Texto: map[bool]string{true: "overbrace", false: "underbrace"}[e.val("groupChrPr", "pos", "bot") == "top"], Hijos: sobre(e.parte("e"))}
	case "m", "eqArr":
		return matrizOMML(e)
	}
	out := make([]*Nodo, 0, len(e.hijos))
	for _, h := range e.hijos {
		out = append(out, deOMML(h))
	}
	return recoger(out)
}

// tramoOMML lee un m:r: sus letras una a una, sus números enteros y sus palabras rectas juntas.
func tramoOMML(e *elemento) *Nodo {
	var texto strings.Builder
	normal, sty, scr := false, "", ""
	for _, h := range e.hijos {
		switch h.nombre {
		case "t":
			texto.WriteString(h.texto)
		case "rPr":
			if p := h.hijoDe("nor"); p != nil {
				v, ok := p.atr["val"]
				normal = !ok || encendido(v)
			}
			if p := h.hijoDe("sty"); p != nil {
				sty = p.atr["val"]
			}
			if p := h.hijoDe("scr"); p != nil {
				scr = p.atr["val"]
			}
		}
	}
	if normal {
		return &Nodo{Tipo: Letrero, Texto: texto.String()}
	}
	variante := ""
	for v, s := range escrituras {
		if s == scr {
			variante = v
		}
	}
	if variante == "" && strings.HasPrefix(sty, "b") {
		variante = "mathbf"
	}
	n := escrito(texto.String(), sty == "p" && variante == "")
	if variante != "" {
		return enLetra(variante, n)
	}
	return n
}

var blancoDe = map[rune]float64{'\u2009': 0.167, '\u200a': 0.167, '\u205f': 0.222, '\u2005': 0.278, '\u2004': 0.333, '\u2002': 0.333, '\u2003': 1, '\u00a0': 0.333}

// escrito lee un texto corriente de una ecuación.
func escrito(s string, recto bool) *Nodo {
	r := []rune(s)
	var out []*Nodo
	for i := 0; i < len(r); {
		fin := i + 1
		switch {
		case unicode.IsDigit(r[i]):
			for fin < len(r) && (unicode.IsDigit(r[fin]) || r[fin] == '.' && fin+1 < len(r) && unicode.IsDigit(r[fin+1])) {
				fin++
			}
			out = append(out, &Nodo{Tipo: Num, Texto: string(r[i:fin])})
		case recto && unicode.IsLetter(r[i]):
			for fin < len(r) && unicode.IsLetter(r[fin]) {
				fin++
			}
			out = append(out, nombreDe(string(r[i:fin]), true))
		case blancoDe[r[i]] > 0:
			out = append(out, &Nodo{Tipo: Espacio, Ancho: blancoDe[r[i]]})
		case r[i] >= '\u2061' && r[i] <= '\u2064':
		default:
			if n := suelto(enCorriente(r[i])); n != nil {
				if v, _ := deVariante(r[i]); v != "" {
					n.Recta = true
				}
				out = append(out, n)
			}
		}
		i = fin
	}
	return recoger(out)
}

// funcionDe reconoce el nombre de una función escrito con sus letras, con índices o sin ellos.
func funcionDe(n *Nodo) *Nodo {
	switch n.Tipo {
	case Indices:
		n.Hijos[0] = funcionDe(noNulo(n.Hijos[0]))
	case ID, Fila, Letrero:
		if s := strings.TrimSpace(n.Lineal()); esFuncion(s) || n.Recta && len(s) > 1 {
			return &Nodo{Tipo: Funcion, Texto: s}
		}
	default:
	}
	return n
}

func delimitadoOMML(e *elemento) *Nodo {
	sep := &Nodo{Tipo: Op, Texto: e.val("dPr", "sepChr", "|")}
	if sep.Texto == "│" || sep.Texto == "" {
		sep.Texto = "|"
	}
	var hs []*Nodo
	for _, h := range e.hijos {
		if h.nombre != "e" {
			continue
		}
		if len(hs) > 0 {
			hs = append(hs, sep)
		}
		hs = append(hs, noNulo(deOMML(h)))
	}
	abre, cierra, dentro := e.val("dPr", "begChr", "("), e.val("dPr", "endChr", ")"), noNulo(recoger(hs))
	if dentro.Tipo == Grupo && dentro.Texto == "" && dentro.Cierre == "" && dentro.hijo(0) != nil && dentro.hijo(0).SinRaya {
		dentro = dentro.hijo(0)
	}
	return entornoDe(abre, cierra, dentro)
}

func naryOMML(e *elemento) *Nodo {
	n := noNulo(suelto(inicial(cmpVacio(e.val("naryPr", "chr", "∫"), "∫"))))
	n.Tipo = Nario
	var sub, sup *Nodo
	if s := e.parte("sub"); !s.vacio() && !encendido(e.val("naryPr", "subHide", "")) {
		sub = s
	}
	if s := e.parte("sup"); !s.vacio() && !encendido(e.val("naryPr", "supHide", "")) {
		sup = s
	}
	if sub != nil || sup != nil {
		n = &Nodo{Tipo: Indices, Hijos: []*Nodo{n, sub, sup}}
	}
	return fila(n, e.parte("e"))
}

func cmpVacio(s, defecto string) string {
	if s == "" {
		return defecto
	}
	return s
}

// matrizOMML lee una matriz (m:mr con sus m:e) o un sistema de ecuaciones (m:e, alineadas en sus «&»).
func matrizOMML(e *elemento) *Nodo {
	var filas [][]*Nodo
	for _, h := range e.hijos {
		switch {
		case h.nombre == "mr":
			var celdas []*Nodo
			for _, c := range h.hijos {
				if c.nombre == "e" {
					celdas = append(celdas, noNulo(deOMML(c)))
				}
			}
			filas = append(filas, celdas)
		case h.nombre == "e" && e.nombre == "eqArr":
			celdas := [][]*Nodo{nil}
			for _, n := range fila(noNulo(deOMML(h))).Hijos {
				for _, x := range desenvuelta(n) {
					if x.Tipo == Op && x.Texto == "&" {
						celdas = append(celdas, nil)
						continue
					}
					celdas[len(celdas)-1] = append(celdas[len(celdas)-1], x)
				}
			}
			juntas := make([]*Nodo, len(celdas))
			for i, c := range celdas {
				juntas[i] = recoger(c)
			}
			filas = append(filas, juntas)
		}
	}
	if len(filas) == 0 {
		return nil
	}
	return nuevaMatriz(map[bool]string{true: "aligned", false: "matrix"}[e.nombre == "eqArr"], filas)
}

func desenvuelta(n *Nodo) []*Nodo {
	if n.Tipo == Fila {
		return n.Hijos
	}
	return []*Nodo{n}
}
