// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package silabas dice por dónde se puede partir una palabra al final de un renglón: tras un guion escrito,
// en un guion opcional (U+00AD) y, si el documento divide las palabras, entre sus sílabas. Lo consultan la
// maqueta nativa de Docus y la de los PDF; en la web lo hace el navegador (`hyphens`), con sus diccionarios.
//
// Las reglas son propias, y ante la duda no parten: una palabra entera de más no es un error, y una mal
// partida sí. En los idiomas que se dividen como se escriben (los romances, los eslavos, el griego, el
// búlgaro, los bálticos, el finés y el estonio) basta con saber qué letras son vocales, qué consonantes se
// escriben con dos letras y qué pares abren sílaba. En los que juntan palabras o se dividen por su origen (el
// inglés, los germánicos y el húngaro) solo se parten las consonantes dobles y delante o detrás de lo que
// siempre es una pieza. El irlandés, el islandés y el maltés no se dividen solos.
package silabas

import (
	"slices"
	"strings"
	"unicode"
)

// GuionOpcional es el «guion opcional» de Word: solo se ve donde parte la palabra.
const GuionOpcional = '\u00ad'

// Corte es un sitio por el que se puede partir: detrás de En letras.
type Corte struct {
	En    int
	Guion bool // hay que enseñar uno, que no está escrito
}

const (
	menosLetras = 5 // las de una palabra que se divide sola
	izquierda   = 2 // las que quedan delante, al menos
	derecha     = 2 // y las que pasan
)

// Cortes son los de una palabra, en orden. Sin idioma, solo los que están escritos.
func Cortes(palabra []rune, idioma string) []Corte {
	var out []Corte
	for i, r := range palabra {
		switch {
		case i == 0 || i == len(palabra)-1:
		case r == GuionOpcional:
			out = append(out, Corte{En: i + 1, Guion: true})
		case esGuion(r) && deLetra(palabra[i-1]) && deLetra(palabra[i+1]):
			out = append(out, Corte{En: i + 1})
		}
	}
	reglas, hay := idiomas[lenguaDe(idioma)]
	// Quien ha escrito un guion opcional ha dicho por dónde.
	if !hay || slices.Contains(palabra, GuionOpcional) {
		return out
	}
	for de := 0; de < len(palabra); {
		if !unicode.IsLetter(palabra[de]) {
			de++
			continue
		}
		a := de
		for a < len(palabra) && unicode.IsLetter(palabra[a]) {
			a++
		}
		// Ni una con cifras o arrobas dentro, ni unas siglas.
		if a-de >= menosLetras && entera(palabra, de, a) && !siglas(palabra[de:a]) {
			for _, k := range reglas.partir(minusculas(palabra[de:a])) {
				out = append(out, Corte{En: de + k, Guion: true})
			}
		}
		de = a
	}
	slices.SortFunc(out, func(a, b Corte) int { return a.En - b.En })
	return out
}

func lenguaDe(idioma string) string {
	l, _, _ := strings.Cut(strings.ToLower(idioma), "-")
	if l == "no" {
		return "nb"
	}
	return l
}

func esGuion(r rune) bool { return r == '-' || r == '\u2010' || r == '\u2013' }

func deLetra(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// entera dice si las letras de [de, a) no van pegadas a algo que no se divide: una cifra, una arroba, una
// barra o un punto con más letras detrás (un correo, una dirección, una referencia).
func entera(palabra []rune, de, a int) bool {
	const pegan = "@/\\_.:#&=+~%"
	antes := de > 0 && (unicode.IsDigit(palabra[de-1]) || strings.ContainsRune(pegan, palabra[de-1]))
	detras := a < len(palabra) && unicode.IsDigit(palabra[a]) ||
		a+1 < len(palabra) && strings.ContainsRune(pegan, palabra[a]) && deLetra(palabra[a+1])
	return !antes && !detras
}

func siglas(letras []rune) bool {
	return !slices.ContainsFunc(letras, unicode.IsLower)
}

func minusculas(letras []rune) []rune {
	out := make([]rune, len(letras))
	for i, r := range letras {
		out[i] = unicode.ToLower(r) // de una en una: las posiciones son las de la palabra
	}
	return out
}

// reglas es cómo divide un idioma.
type reglas struct {
	vocales string
	// silabas: se divide como se escribe. Si no, solo por las consonantes dobles y las piezas.
	silabas bool
	juntas  []string // las consonantes que se escriben con varias letras, las más largas delante
	abren   []string // los pares que abren sílaba y no se separan
	// enteras son las dobles que suelen acabar una raíz: solo se parten ante estas vocales.
	enteras, ante string
	antes         []string // piezas del final de una palabra: se parte delante
	detras        []string // piezas del principio: se parte detrás, si sigue una consonante
	arrastra      []string // finales que se llevan la consonante de delante («Lei-tung»)
	pasan         int      // las letras que pasan, si son más que las de todos
	// diptongos son los que hay; dos vocales seguidas que no lo son pueden ser de dos palabras («yli-opisto»),
	// y detrás no se parte. Vacío, no se mira.
	diptongos []string
}

func (g *reglas) vocal(r rune) bool { return strings.ContainsRune(g.vocales, r) }

// partir son las posiciones por las que se divide una palabra en minúsculas.
func (g *reglas) partir(p []rune) []int {
	var out []int
	for _, k := range append(g.entreVocales(p), g.porPiezas(p)...) {
		if k >= izquierda && len(p)-k >= max(derecha, g.pasan) && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
}

// entreVocales son las de las consonantes que van entre dos vocales.
func (g *reglas) entreVocales(p []rune) []int {
	var out []int
	for i := 1; i < len(p); i++ {
		if g.vocal(p[i]) || !g.vocal(p[i-1]) {
			continue
		}
		fin := i
		for fin < len(p) && !g.vocal(p[fin]) {
			fin++
		}
		if fin == len(p) {
			break
		}
		doble := fin == i+2 && p[i] == p[i+1] && (!strings.ContainsRune(g.enteras, p[i]) || strings.ContainsRune(g.ante, p[fin]))
		switch {
		case g.silabas && !g.hiato(p[:i]):
			out = append(out, i+g.abreEn(p[i:fin]))
		case !g.silabas && doble:
			out = append(out, i+1)
		}
	}
	return out
}

// porPiezas son las de lo que siempre es una pieza de la palabra.
func (g *reglas) porPiezas(p []rune) []int {
	var out []int
	palabra := string(p)
	for _, x := range g.antes {
		if s, ok := strings.CutSuffix(palabra, x); ok && g.conVocal(s) {
			out = append(out, len([]rune(s)))
		}
	}
	for _, x := range g.detras {
		n := len(x) // sin acentos en ningún idioma
		if strings.HasPrefix(palabra, x) && len(p) > n && !g.vocal(p[n]) && g.conVocal(string(p[n:])) {
			out = append(out, n)
		}
	}
	for _, x := range g.arrastra {
		if s, ok := strings.CutSuffix(palabra, x); ok {
			if k := len([]rune(s)); k > 1 && !g.vocal(p[k-1]) && g.conVocal(string(p[:k-1])) {
				out = append(out, k-g.ultima(p[:k]))
			}
		}
	}
	return out
}

// hiato dice si las vocales con las que acaba no son de una sola sílaba.
func (g *reglas) hiato(p []rune) bool {
	for i := len(p) - 1; g.diptongos != nil && i > 0 && g.vocal(p[i-1]); i-- {
		if p[i] != p[i-1] && !slices.Contains(g.diptongos, string(p[i-1:i+1])) {
			return true
		}
	}
	return false
}

func (g *reglas) conVocal(s string) bool { return strings.ContainsAny(s, g.vocales) }

// abreEn es dónde empieza la sílaba siguiente en las consonantes que hay entre dos vocales: en la primera
// que la abre con la que le sigue o, sin ninguna, en la última.
func (g *reglas) abreEn(c []rune) int {
	var en []int // dónde empieza cada consonante
	for i := 0; i < len(c); i += g.primera(c[i:]) {
		en = append(en, i)
	}
	for k := 0; k+1 < len(en); k++ {
		fin := len(c)
		if k+2 < len(en) {
			fin = en[k+2]
		}
		if slices.Contains(g.abren, string(c[en[k]:fin])) {
			return en[k]
		}
	}
	return en[len(en)-1]
}

// primera es cuántas letras tiene la primera consonante, y ultima, la última.
func (g *reglas) primera(c []rune) int {
	for _, j := range g.juntas {
		if strings.HasPrefix(string(c), j) {
			return len([]rune(j))
		}
	}
	return 1
}

func (g *reglas) ultima(c []rune) int {
	for _, j := range g.juntas {
		if strings.HasSuffix(string(c), j) {
			return len([]rune(j))
		}
	}
	return 1
}
