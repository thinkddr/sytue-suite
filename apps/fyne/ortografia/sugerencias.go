// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ortografia

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Sugiere son las palabras que se quiso escribir, la más probable primero.
func (h *hunspell) Sugiere(palabra string) []string {
	p := h.sinIgnorar(sustituir(palabra, h.entran))
	c := cajaDe(p)
	bases := []string{p}
	if c != cajaBaja {
		bases = []string{strings.ToLower(p), enInicial(strings.ToLower(p))}
	}
	s := &sugeridas{h: h, vistas: map[string]bool{palabra: true}, como: func(x string) string {
		switch {
		case c == cajaTodas:
			x = strings.ToUpper(x)
		case c == cajaInicio || c == cajaMixta && unicode.IsUpper(primeraLetra(p)):
			x = enInicial(x)
		}
		return sustituir(x, h.salen)
	}}
	for _, b := range bases {
		s.mira(strings.ToLower(b))
		s.mira(enInicial(strings.ToLower(b)))
		s.mira(strings.ToUpper(b))
	}
	for _, retoque := range []func(string){s.porCambios, s.porParecidas, s.porOrden, s.porTeclas, s.porSobra, s.porFalta, s.porOtra} {
		for _, b := range bases {
			retoque(b)
		}
	}
	if len(s.son) == 0 {
		s.enDos(bases[0], 3) // «porfavor»
		s.porSemejanza(bases[0])
	}
	s.enDos(bases[0], 1)
	return s.son[:min(len(s.son), maxSugerencias)]
}

func primeraLetra(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

type sugeridas struct {
	h      *hunspell
	son    []string
	vistas map[string]bool
	como   func(string) string
}

// mira la apunta si es una palabra que se puede sugerir.
func (s *sugeridas) mira(x string) {
	if len(s.son) < maxSugerencias && x != "" && !s.vistas[x] {
		s.vistas[x] = true
		if s.h.sugerible(x) {
			s.pon(x)
		}
	}
}

func (s *sugeridas) pon(x string) {
	if x = s.como(x); !slices.Contains(s.son, x) {
		s.son = append(s.son, x)
	}
}

func (h *hunspell) sugerible(p string) bool {
	prohibida := false
	bien := h.formas(p, func(f forma) bool {
		prohibida = prohibida || h.tiene(f.raiz, h.prohibida)
		return prohibida || !h.tiene(f.raiz, h.noSugerir) && !h.tiene(f.raiz, h.soloEnComp) && !f.lleva(h.soloEnComp)
	})
	return !prohibida && (bien || h.compuesta(p, cajaDe(p) != cajaBaja))
}

// porCambios: las erratas habituales que trae el diccionario.
func (s *sugeridas) porCambios(p string) {
	for _, c := range s.h.cambios {
		de, delante := strings.CutPrefix(c.de, "^")
		de, detras := strings.CutSuffix(de, "$")
		for i := 0; de != "" && i+len(de) <= len(p); i++ {
			if p[i:i+len(de)] != de || delante && i > 0 || detras && i+len(de) < len(p) {
				continue
			}
			x := p[:i] + c.a + p[i+len(de):]
			if a, b, dos := strings.Cut(x, " "); dos {
				if s.h.Sabe(a) && s.h.Sabe(b) {
					s.pon(x)
				}
				continue
			}
			s.mira(x)
		}
	}
}

// porParecidas: una letra por otra de su grupo, y si no, dos.
func (s *sugeridas) porParecidas(p string) {
	var unas []string
	for _, de := range s.h.parecidas {
		for _, x := range de {
			for i := 0; i+len(x) <= len(p); i++ {
				if p[i:i+len(x)] != x {
					continue
				}
				for _, y := range de {
					if y != x {
						unas = append(unas, p[:i]+y+p[i+len(x):])
					}
				}
			}
		}
	}
	for _, x := range unas {
		s.mira(x)
	}
}

func (s *sugeridas) porOrden(p string) {
	r := []rune(p)
	for i := 0; i+1 < len(r); i++ {
		for j := i + 1; j < min(i+3, len(r)); j++ {
			if r[i] != r[j] {
				r[i], r[j] = r[j], r[i]
				s.mira(string(r))
				r[i], r[j] = r[j], r[i]
			}
		}
	}
}

// porTeclas: la de al lado en el teclado.
func (s *sugeridas) porTeclas(p string) {
	teclas := []rune(s.h.teclas)
	if len(teclas) == 0 {
		teclas = []rune("qwertyuiop|asdfghjkl|zxcvbnm")
	}
	r := []rune(p)
	for i, l := range r {
		for k, t := range teclas {
			if t != l {
				continue
			}
			for _, v := range []int{k - 1, k + 1} {
				if v >= 0 && v < len(teclas) && teclas[v] != '|' {
					r[i] = teclas[v]
					s.mira(string(r))
				}
			}
		}
		r[i] = l
	}
}

func (s *sugeridas) porSobra(p string) {
	for i, r := range p {
		s.mira(p[:i] + p[i+utf8.RuneLen(r):])
	}
}

func (s *sugeridas) porFalta(p string) {
	for _, l := range s.h.letras() {
		for i := range p {
			s.mira(p[:i] + string(l) + p[i:])
		}
		s.mira(p + string(l))
	}
}

func (s *sugeridas) porOtra(p string) {
	r := []rune(p)
	for _, l := range s.h.letras() {
		for i, era := range r {
			r[i] = l
			s.mira(string(r))
			r[i] = era
		}
	}
}

// enDos: las dos palabras que se pegaron, de no menos de esas letras.
func (s *sugeridas) enDos(p string, letras int) {
	r := []rune(p)
	for i := letras; !s.h.sinPartir && i+letras <= len(r) && len(s.son) < maxSugerencias; i++ {
		if una, otra := string(r[:i]), string(r[i:]); s.h.sugerible(una) && s.h.sugerible(otra) {
			s.pon(una + " " + otra)
		}
	}
}

// letras son las de probar (TRY); si el diccionario no las dice, las de sus palabras, de la más
// usada a la menos.
func (h *hunspell) letras() []rune {
	if h.prueba == "" {
		cuantas := map[rune]int{}
		for p := range h.raices {
			for _, r := range strings.ToLower(p) {
				if unicode.IsLetter(r) {
					cuantas[r]++
				}
			}
		}
		ls := make([]rune, 0, len(cuantas))
		for r := range cuantas {
			ls = append(ls, r)
		}
		slices.SortFunc(ls, func(a, b rune) int {
			return cmp.Or(cmp.Compare(cuantas[b], cuantas[a]), cmp.Compare(a, b))
		})
		h.prueba = string(ls[:min(len(ls), 60)])
	}
	return []rune(h.prueba)
}

// porSemejanza busca, si con un retoque no sale nada, las raíces que más se parecen y prueba con
// sus afijos.
func (s *sugeridas) porSemejanza(p string) {
	const raices, distintas = 80, 4
	type puesta struct {
		palabra string
		nota    int
	}
	letras := utf8.RuneCountInString(p)
	pares := map[string]bool{}
	for i := range len(p) - 1 {
		pares[p[i:i+2]] = true
	}
	porNota := func(a, b puesta) int { return cmp.Or(b.nota-a.nota, strings.Compare(a.palabra, b.palabra)) }
	var mejores []puesta
	peor := 0
	for r := range s.h.raices {
		if n := utf8.RuneCountInString(r); n > letras+3 || n+5 < letras {
			continue
		}
		b, nota := strings.ToLower(r), 0
		for i := range len(b) - 1 {
			if pares[b[i:i+2]] {
				nota += 2
			}
		}
		if nota += comun(b, p) - max(len(b)-len(p), len(p)-len(b)); nota <= peor {
			continue
		}
		mejores = append(mejores, puesta{r, nota})
		if len(mejores) >= 4*raices {
			slices.SortFunc(mejores, porNota)
			mejores = mejores[:raices]
			peor = mejores[raices-1].nota
		}
	}
	tope := 1 + letras/4
	var salen []puesta
	slices.SortFunc(mejores, porNota)
	for _, m := range mejores[:min(len(mejores), raices)] {
		s.h.conAfijos(m.palabra, func(x string) {
			if d := distancia(strings.ToLower(x), p, tope); d <= tope && !s.vistas[x] {
				s.vistas[x] = true
				if s.h.sugerible(x) {
					salen = append(salen, puesta{x, 100*d - comun(x, p)})
				}
			}
		})
	}
	slices.SortFunc(salen, func(a, b puesta) int { return cmp.Or(a.nota-b.nota, strings.Compare(a.palabra, b.palabra)) })
	for _, x := range salen[:min(len(salen), distintas)] {
		s.pon(x.palabra)
	}
}

// comun es cuánto comparten por delante.
func comun(a, b string) int {
	n := 0
	for n < min(len(a), len(b)) && a[n] == b[n] {
		n++
	}
	return n
}

// conAfijos llama con cada forma de la raíz: ella, con un sufijo, y con un prefijo.
func (h *hunspell) conAfijos(raiz string, f func(string)) {
	f(raiz)
	banderas := map[uint32]bool{}
	for i, ok := h.raices[raiz]; ok && i >= 0; i = h.entradas[i].otra {
		for _, b := range h.entradas[i].banderas {
			banderas[b] = true
		}
	}
	if h.deBandera == nil {
		h.deBandera = map[uint32][]*afijo{}
		for _, as := range h.sufijos {
			for _, a := range as {
				h.deBandera[a.bandera] = append(h.deBandera[a.bandera], a)
			}
		}
	}
	for b := range banderas {
		for _, a := range h.deBandera[b] {
			if strings.HasSuffix(raiz, a.quita) && a.cumple(raiz, true) {
				f(raiz[:len(raiz)-len(a.quita)] + a.pone)
			}
		}
	}
	for _, as := range h.prefijos {
		for _, a := range as {
			if banderas[a.bandera] && strings.HasPrefix(raiz, a.quita) && a.cumple(raiz, false) {
				f(a.pone + raiz[len(a.quita):])
			}
		}
	}
}

// distancia son las letras de más, de menos, cambiadas o trocadas entre las dos; por encima de tope
// da igual cuánto.
func distancia(a, b string, tope int) int {
	x, y := []rune(a), []rune(b)
	if d := len(x) - len(y); d > tope || -d > tope {
		return tope + 1
	}
	antes, fila := []int(nil), make([]int, len(y)+1)
	for j := range fila {
		fila[j] = j
	}
	for i := 1; i <= len(x); i++ {
		nueva := make([]int, len(y)+1)
		nueva[0] = i
		menor := i
		for j := 1; j <= len(y); j++ {
			coste := 1
			if x[i-1] == y[j-1] {
				coste = 0
			}
			nueva[j] = min(fila[j]+1, nueva[j-1]+1, fila[j-1]+coste)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				nueva[j] = min(nueva[j], antes[j-2]+1)
			}
			menor = min(menor, nueva[j])
		}
		if menor > tope {
			return tope + 1
		}
		antes, fila = fila, nueva
	}
	return fila[len(y)]
}
