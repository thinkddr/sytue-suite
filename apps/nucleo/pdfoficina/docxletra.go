// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/bidi"
)

// Lo que dice un párrafo de un DOCX: sus trozos (<w:r>) con su letra, sus enlaces y sus campos.

// campoPagina y campoPaginas son, dentro de un texto, el número de la página y cuántas hay.
const (
	campoPagina  = '\x01'
	campoPaginas = '\x02'
)

var genericas = map[Genero][2]string{ // la que se pone si no está, y su clase
	SinRemate: {"Arial", "swiss"}, ConRemate: {"Times New Roman", "roman"}, Fija: {"Courier New", "modern"},
}

// marcaDe es el nombre del marcador de una página.
func marcaDe(pagina int) string { return "pagina" + strconv.Itoa(pagina) }

// tramos escribe los de un párrafo. base es la letra de su estilo: solo se dice en qué cambia.
func (e *escritorDOCX) tramos(ts []Tramo, base Letra, rtl bool) string {
	var b strings.Builder
	for i := 0; i < len(ts); {
		t := ts[i]
		j := i + 1
		for j < len(ts) && ts[j].URL == t.URL && ts[j].Pagina == t.Pagina {
			j++
		}
		abre, cierra := "", ""
		switch u := direccionValida(t.URL); {
		case u != "":
			abre, cierra = `<w:hyperlink r:id="`+e.rels.a("hyperlink", u, true)+`">`, `</w:hyperlink>`
		case t.Pagina > 0:
			abre, cierra = `<w:hyperlink w:anchor="`+marcaDe(t.Pagina)+`" w:history="1">`, `</w:hyperlink>`
		}
		b.WriteString(abre)
		for _, x := range ts[i:j] {
			e.tramo(&b, x, base, rtl)
		}
		b.WriteString(cierra)
		i = j
	}
	return b.String()
}

func (e *escritorDOCX) tramo(b *strings.Builder, t Tramo, base Letra, rtl bool) {
	e.familias[t.Letra.Familia] = t.Letra.Genero
	for _, x := range porEscritura(t.Texto, rtl) {
		pr := e.letra(t.Letra, base, x.rtl)
		abre := func() { b.WriteString(`<w:r>` + pr) }
		abierto := false
		texto := func(s string) {
			if s == "" {
				return
			}
			if !abierto {
				abre()
				abierto = true
			}
			b.WriteString(`<w:t xml:space="preserve">` + escapar(s) + `</w:t>`)
		}
		suelto := func(s string) {
			if !abierto {
				abre()
				abierto = true
			}
			b.WriteString(s)
		}
		campo := func(instr string) {
			if abierto {
				b.WriteString(`</w:r>`)
				abierto = false
			}
			b.WriteString(`<w:fldSimple w:instr=" ` + instr + ` "><w:r>` + pr + `<w:t>1</w:t></w:r></w:fldSimple>`)
		}
		desde := 0
		for i, r := range x.texto {
			if !strings.ContainsRune("\n\t\u00AD\x01\x02", r) {
				continue
			}
			texto(x.texto[desde:i])
			desde = i + len(string(r))
			switch r {
			case '\n':
				suelto(`<w:br/>`)
			case '\t':
				suelto(`<w:tab/>`)
			case '\u00AD':
				suelto(`<w:softHyphen/>`)
			case campoPagina:
				campo("PAGE")
			case campoPaginas:
				campo("NUMPAGES")
			}
		}
		texto(x.texto[desde:])
		if abierto {
			b.WriteString(`</w:r>`)
		}
	}
}

// letra es el <w:rPr> de un trozo: en qué cambia de la de su estilo.
func (e *escritorDOCX) letra(l, base Letra, rtl bool) string {
	var b strings.Builder
	if l.Familia != base.Familia {
		b.WriteString(fuentesDe(l.Familia))
	}
	si := func(que, antes bool, nombres ...string) {
		if que == antes {
			return
		}
		for _, n := range nombres {
			b.WriteString(`<w:` + n)
			if !que {
				b.WriteString(` w:val="0"`)
			}
			b.WriteString(`/>`)
		}
	}
	si(l.Negrita, base.Negrita, "b", "bCs")
	si(l.Cursiva, base.Cursiva, "i", "iCs")
	si(l.Tachada, base.Tachada, "strike")
	if l.Color != base.Color {
		b.WriteString(`<w:color w:val="` + cual(l.Color, "000000") + `"/>`)
	}
	if l.Tam != base.Tam {
		b.WriteString(tamDe(l.Tam))
	}
	if l.Subrayada != base.Subrayada {
		b.WriteString(`<w:u w:val="` + map[bool]string{true: "single", false: "none"}[l.Subrayada] + `"/>`)
	}
	if l.Resaltado != "" {
		b.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="` + l.Resaltado + `"/>`)
	}
	switch {
	case l.Sube > 0:
		b.WriteString(`<w:vertAlign w:val="superscript"/>`)
	case l.Sube < 0:
		b.WriteString(`<w:vertAlign w:val="subscript"/>`)
	}
	if rtl {
		b.WriteString(`<w:rtl/>`)
	}
	if b.Len() == 0 {
		return ""
	}
	return `<w:rPr>` + b.String() + `</w:rPr>`
}

func cual(s, si string) string {
	if s == "" {
		return si
	}
	return s
}

func fuentesDe(familia string) string {
	f := escapar(familia)
	return `<w:rFonts w:ascii="` + f + `" w:hAnsi="` + f + `" w:eastAsia="` + f + `" w:cs="` + f + `"/>`
}

// tamDe es el tamaño en medios puntos. Word no admite menos de uno ni más de 1.638.
func tamDe(pt float64) string {
	v := entero(min(max(2*pt, 2), 3276))
	return `<w:sz w:val="` + v + `"/><w:szCs w:val="` + v + `"/>`
}

// trozoEscrito es texto seguido que se lee en la misma dirección.
type trozoEscrito struct {
	texto string
	rtl   bool
}

// direccion es la que manda cada clase de letra: si se lee de derecha a izquierda.
var direccion = map[bidi.Class]bool{bidi.R: true, bidi.AL: true, bidi.AN: true, bidi.L: false, bidi.EN: false}

// porEscritura lo separa por la dirección en que se lee: Word lo pide dicho en cada trozo.
func porEscritura(s string, rtl bool) []trozoEscrito {
	if !strings.ContainsFunc(s, deDerechaAIzquierda) {
		return []trozoEscrito{{s, false}}
	}
	var out []trozoEscrito
	desde, va := 0, rtl
	for i, r := range s {
		p, _ := bidi.LookupRune(r)
		es := va
		if dice, fuerte := direccion[p.Class()]; fuerte {
			es = dice
		}
		if es != va && i > desde {
			out = append(out, trozoEscrito{s[desde:i], va})
			desde = i
		}
		va = es
	}
	return append(out, trozoEscrito{s[desde:], va})
}

func deDerechaAIzquierda(r rune) bool {
	if r < 0x590 {
		return false
	}
	p, _ := bidi.LookupRune(r)
	return p.Class() == bidi.R || p.Class() == bidi.AL
}

// enRTL dice si un párrafo se lee de derecha a izquierda: si son más las letras que lo hacen.
func enRTL(ts []Tramo) bool {
	n := 0
	for _, t := range ts {
		for _, r := range t.Texto {
			switch {
			case deDerechaAIzquierda(r):
				n++
			case unicode.IsLetter(r):
				n--
			}
		}
	}
	return n > 0
}

// tablaDeFuentes dice de cada letra cuál poner si no está.
func (e *escritorDOCX) tablaDeFuentes() string {
	var b strings.Builder
	b.WriteString(`<w:fonts xmlns:w="` + espacioW + `">`)
	nombres := make([]string, 0, len(e.familias))
	for n := range e.familias {
		nombres = append(nombres, n)
	}
	slices.Sort(nombres)
	for _, n := range nombres {
		g, ok := genericas[e.familias[n]]
		if !ok || n == "" {
			continue
		}
		b.WriteString(`<w:font w:name="` + escapar(n) + `">`)
		if n != g[0] {
			b.WriteString(`<w:altName w:val="` + g[0] + `"/>`)
		}
		paso := "variable"
		if e.familias[n] == Fija {
			paso = "fixed"
		}
		b.WriteString(`<w:family w:val="` + g[1] + `"/><w:pitch w:val="` + paso + `"/></w:font>`)
	}
	return b.String() + `</w:fonts>`
}
