// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Las listas de un DOCX son listas de Word: al añadir un elemento se numera solo. Cada una lleva el
// número por el que empieza, y la que se salta alguno, otra vez el suyo: lo que se lee es siempre lo
// del PDF.

// maxNiveles son los que admite una lista de Word.
const maxNiveles = 9

// listasDOCX es word/numbering.xml.
type listasDOCX struct {
	formas []string       // <w:abstractNum>, una por cada forma de numerar
	deForm map[string]int // la forma -> cuál es
	nums   strings.Builder
	n      int
	van    [maxNiveles]*serie // la que sigue abierta en cada nivel
	puntos map[int]int        // la forma de un punto -> su lista
}

// serie es una lista numerada en curso.
type serie struct {
	forma, num, toca int
}

// de da la lista en la que va ese signo, o cero si no es de los que sabe poner Word.
func (l *listasDOCX) de(signo string, nivel int) (num, ilvl int) {
	ilvl = min(max(nivel, 0), maxNiveles-1)
	antes, numero, detras, ok := partesDelSigno(signo)
	clear(l.van[ilvl+1:])
	if !ok {
		if utf8.RuneCountInString(signo) != 1 {
			l.van[ilvl] = nil
			return 0, ilvl
		}
		f := l.forma("bullet", signo, ilvl)
		if l.puntos == nil {
			l.puntos = map[int]int{}
		}
		if l.puntos[f] == 0 {
			l.puntos[f] = l.nueva(f, ilvl, 0)
		}
		return l.puntos[f], ilvl
	}
	va := l.van[ilvl]
	for _, x := range lecturasDe(numero) {
		if f := l.forma(x.formato, antes+"%"+strconv.Itoa(ilvl+1)+detras, ilvl); va != nil && va.forma == f && va.toca == x.valor {
			va.toca++
			return va.num, ilvl
		}
	}
	x := lecturasDe(numero)[0]
	f := l.forma(x.formato, antes+"%"+strconv.Itoa(ilvl+1)+detras, ilvl)
	l.van[ilvl] = &serie{forma: f, num: l.nueva(f, ilvl, x.valor), toca: x.valor + 1}
	return l.van[ilvl].num, ilvl
}

func (l *listasDOCX) forma(formato, texto string, ilvl int) int {
	clave := formato + "\x00" + texto + "\x00" + strconv.Itoa(ilvl)
	if n, ya := l.deForm[clave]; ya {
		return n
	}
	if l.deForm == nil {
		l.deForm = map[string]int{}
	}
	n := len(l.formas)
	l.deForm[clave] = n
	l.formas = append(l.formas, `<w:abstractNum w:abstractNumId="`+strconv.Itoa(n)+`"><w:multiLevelType w:val="hybridMultilevel"/>`+
		`<w:lvl w:ilvl="`+strconv.Itoa(ilvl)+`"><w:start w:val="1"/><w:numFmt w:val="`+formato+`"/><w:lvlText w:val="`+escapar(texto)+`"/><w:lvlJc w:val="left"/>`+
		`<w:pPr><w:ind w:left="`+strconv.Itoa(720*(ilvl+1))+`" w:hanging="360"/></w:pPr></w:lvl></w:abstractNum>`)
	return n
}

// nueva abre una lista de esa forma que empieza por ahí.
func (l *listasDOCX) nueva(forma, ilvl, empieza int) int {
	l.n++
	l.nums.WriteString(`<w:num w:numId="` + strconv.Itoa(l.n) + `"><w:abstractNumId w:val="` + strconv.Itoa(forma) + `"/>`)
	if empieza > 0 {
		l.nums.WriteString(`<w:lvlOverride w:ilvl="` + strconv.Itoa(ilvl) + `"><w:startOverride w:val="` + strconv.Itoa(empieza) + `"/></w:lvlOverride>`)
	}
	l.nums.WriteString(`</w:num>`)
	return l.n
}

func (l *listasDOCX) parte() string {
	return `<w:numbering xmlns:w="` + espacioW + `">` + strings.Join(l.formas, "") + l.nums.String() + `</w:numbering>`
}

// partesDelSigno separa «(iii)» en lo de delante, el número y lo de detrás.
func partesDelSigno(s string) (antes, numero, detras string, ok bool) {
	alfa := func(r rune) bool { return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }
	i := strings.IndexFunc(s, alfa)
	if i < 0 {
		return "", "", "", false
	}
	j := strings.LastIndexFunc(s, alfa) + 1
	antes, numero, detras = s[:i], s[i:j], s[j:]
	if len(antes) > 1 || len(detras) > 2 || len(lecturasDe(numero)) == 0 {
		return "", "", "", false
	}
	return antes, numero, detras, true
}

type lecturaDeNumero struct {
	formato string
	valor   int
}

// lecturasDe son las maneras de leer un número: «i» es el 1 en romanos o la novena letra.
func lecturasDe(s string) []lecturaDeNumero {
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 || n > 9999 || len(s) > 1 && s[0] == '0' {
			return nil
		}
		return []lecturaDeNumero{{"decimal", n}}
	}
	bajas := strings.ToLower(s)
	caso := "lower"
	switch {
	case s == bajas:
	case s == strings.ToUpper(s):
		caso = "upper"
	default:
		return nil
	}
	var out []lecturaDeNumero
	if n := deRomano(bajas); n > 0 {
		out = append(out, lecturaDeNumero{caso + "Roman", n})
	}
	if len(bajas) == 1 && bajas[0] >= 'a' && bajas[0] <= 'z' {
		letra := lecturaDeNumero{caso + "Letter", int(bajas[0]-'a') + 1}
		if bajas == "i" {
			return append(out, letra)
		}
		return append([]lecturaDeNumero{letra}, out...)
	}
	return out
}

// deRomano lee uno, o da cero si no lo es.
func deRomano(s string) int {
	valores := map[byte]int{'i': 1, 'v': 5, 'x': 10, 'l': 50, 'c': 100, 'd': 500, 'm': 1000}
	n := 0
	for i := range len(s) {
		v := valores[s[i]]
		if v == 0 {
			return 0
		}
		if i+1 < len(s) && valores[s[i+1]] > v {
			n -= v
		} else {
			n += v
		}
	}
	if n <= 0 || n > 3999 || enRomanos(n) != s {
		return 0
	}
	return n
}

func enRomanos(n int) string {
	var b strings.Builder
	for _, x := range []struct {
		v int
		s string
	}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}} {
		for ; n >= x.v; n -= x.v {
			b.WriteString(x.s)
		}
	}
	return b.String()
}
