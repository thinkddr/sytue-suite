// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ortografia

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Las palabras compuestas del alemán, el neerlandés, el húngaro y las lenguas nórdicas: no están en
// la lista, se hacen con las que sí.

// paso es una bandera de una regla (COMPOUNDRULE), con cuántas veces: 0 una, '*' o '?'.
type paso struct {
	bandera uint32
	veces   byte
}

// leerRegla lee «n*1t», o «(ab)*(cd)» si las banderas no son de una letra.
func (h *hunspell) leerRegla(s string) []paso {
	var out []paso
	for s != "" {
		var b string
		if dentro, ok := strings.CutPrefix(s, "("); ok {
			b, s, _ = strings.Cut(dentro, ")")
		} else {
			n := 1
			if !h.enBytes || h.modoBandera == "UTF-8" {
				_, n = utf8.DecodeRuneInString(s)
			}
			b, s = s[:n], s[n:]
		}
		p := paso{bandera: h.bandera(b)}
		if s != "" && (s[0] == '*' || s[0] == '?') {
			p.veces, s = s[0], s[1:]
		}
		out = append(out, p)
	}
	return out
}

// parte es un trozo de una compuesta.
type parte struct {
	texto string
	forma forma
}

// topeDePartes corta las palabras absurdas.
const topeDePartes = 12

func (h *hunspell) compuesta(p string, mayuscula bool) bool {
	if utf8.RuneCountInString(p) < 2*h.minComp || len(p) > 200 || h.enComp|h.primera|h.media|h.ultima == 0 && len(h.reglas) == 0 {
		return false
	}
	if h.enComp|h.primera|h.media|h.ultima != 0 && h.partir(p, nil, mayuscula, map[string]bool{}) && (!h.noCambio || !h.esUnaErrata(p)) {
		return true
	}
	return len(h.reglas) > 0 && h.porReglas(p, nil)
}

// esUnaErrata: con un cambio de los habituales sale una palabra de la lista (CHECKCOMPOUNDREP).
func (h *hunspell) esUnaErrata(p string) bool {
	for _, c := range h.cambios {
		de, a := strings.Trim(c.de, "^$"), c.a
		for i := 0; de != "" && i+len(de) <= len(p); i++ {
			if p[i:i+len(de)] == de && h.formas(p[:i]+a+p[i+len(de):], func(f forma) bool { return !h.tiene(f.raiz, h.soloEnComp) && !h.tiene(f.raiz, h.prohibida) }) {
				return true
			}
		}
	}
	return false
}

// partir busca por dónde se parte p, detrás de las partes que ya hay.
func (h *hunspell) partir(p string, antes []parte, mayuscula bool, fallan map[string]bool) bool {
	if len(antes) >= topeDePartes || h.maxComp > 0 && len(antes) >= h.maxComp && h.maxSilabas == 0 {
		return false
	}
	// Lo que falla no depende de cómo se partió lo de delante, salvo por su último trozo.
	clave := p
	if len(antes) > 0 {
		clave = antes[len(antes)-1].texto + "|" + p
	}
	if fallan[clave] {
		return false
	}
	if len(antes) > 0 && h.vale(p, antes, true, mayuscula) {
		return true
	}
	letras := utf8.RuneCountInString(p)
	n := 0
	for i := range p {
		if n >= h.minComp && letras-n >= h.minComp {
			if h.sigue(p, i, antes, mayuscula, fallan) {
				return true
			}
		}
		n++
	}
	fallan[clave] = true
	return false
}

func (h *hunspell) sigue(p string, i int, antes []parte, mayuscula bool, fallan map[string]bool) bool {
	return h.cadaParte(p[:i], antes, false, func(x parte) bool {
		if h.partir(p[i:], append(slices.Clip(antes), x), mayuscula, fallan) {
			return true
		}
		// «Schiffahrt»: de tres letras iguales queda una menos.
		r, n := utf8.DecodeLastRuneInString(p[:i])
		if !h.tripleSimple || i < 2*n || !strings.HasSuffix(p[:i], string(r)+string(r)) {
			return false
		}
		return h.partir(string(r)+p[i:], append(slices.Clip(antes), x), mayuscula, fallan)
	})
}

func (h *hunspell) vale(p string, antes []parte, final, mayuscula bool) bool {
	return h.cadaParte(p, antes, final, func(x parte) bool {
		if !mayuscula && (h.tiene(x.forma.raiz, h.fuerzaMay) || x.forma.lleva(h.fuerzaMay)) {
			return false
		}
		todas := append(slices.Clip(antes), x)
		return h.maxSilabas == 0 || h.maxComp == 0 || len(todas) <= h.maxComp || h.silabas(todas) <= h.maxSilabas
	})
}

func (h *hunspell) silabas(ps []parte) int {
	n := 0
	for _, p := range ps {
		for _, r := range p.texto {
			if strings.ContainsRune(h.vocales, r) {
				n++
			}
		}
	}
	return n
}

// cadaParte llama con las formas en que p puede ir detrás de las partes que hay, la última si final.
func (h *hunspell) cadaParte(p string, antes []parte, final bool, f func(parte) bool) bool {
	if len(antes) > 0 && !h.casan(antes[len(antes)-1], p) {
		return false
	}
	sitio := h.media
	switch {
	case len(antes) == 0:
		sitio = h.primera
	case final:
		sitio = h.ultima
	}
	return h.formas(p, func(x forma) bool {
		va := h.tiene(x.raiz, h.enComp) || x.lleva(h.enComp) || h.tiene(x.raiz, sitio) || x.lleva(sitio)
		if !va || x.lleva(h.noComp) || h.tiene(x.raiz, h.prohibida) {
			return false
		}
		// Por dentro de la palabra no van afijos, salvo los que dicen que sí.
		if x.pre != nil && len(antes) > 0 && !h.tiene(x.pre.siguen, h.permite) {
			return false
		}
		if s := x.ultimo(); s != nil && !final && !h.tiene(s.siguen, h.permite) {
			return false
		}
		if len(antes) > 0 && h.malaJunta(antes[len(antes)-1], parte{p, x}) {
			return false
		}
		return f(parte{p, x})
	})
}

func (f forma) ultimo() *afijo {
	if f.segundo != nil {
		return f.segundo
	}
	return f.suf
}

// casan mira lo que no puede haber en la junta de dos partes.
func (h *hunspell) casan(a parte, b string) bool {
	if h.noRepite && a.texto == b {
		return false
	}
	ultima, n := utf8.DecodeLastRuneInString(a.texto)
	primera, m := utf8.DecodeRuneInString(b)
	if h.noCaja && (unicode.IsUpper(ultima) || unicode.IsUpper(primera)) && ultima != '-' && primera != '-' {
		return false
	}
	if h.noTriple && ultima == primera {
		penultima, _ := utf8.DecodeLastRuneInString(a.texto[:len(a.texto)-n])
		segunda, _ := utf8.DecodeRuneInString(b[m:])
		if penultima == ultima || segunda == primera {
			return false
		}
	}
	return true
}

func (h *hunspell) malaJunta(a, b parte) bool {
	for _, p := range h.patrones {
		fin := p.fin
		if fin == "0" { // la parte va sin afijos
			fin = ""
			if a.forma.pre != nil || a.forma.suf != nil {
				continue
			}
		}
		if strings.HasSuffix(a.texto, fin) && strings.HasPrefix(b.texto, p.principio) &&
			(p.banFin == 0 || h.tiene(a.forma.raiz, p.banFin) || a.forma.lleva(p.banFin)) &&
			(p.banPrinc == 0 || h.tiene(b.forma.raiz, p.banPrinc) || b.forma.lleva(p.banPrinc)) {
			return true
		}
	}
	return false
}

// porReglas parte p en raíces cuyas banderas cumplen alguna regla: «1» «0» «th».
func (h *hunspell) porReglas(p string, antes [][]uint32) bool {
	if p == "" {
		return len(antes) > 1 && slices.ContainsFunc(h.reglas, func(r []paso) bool { return cumpleRegla(r, antes) })
	}
	if len(antes) >= topeDePartes {
		return false
	}
	letras, n := utf8.RuneCountInString(p), 0
	for i, r := range p {
		n++
		fin := i + utf8.RuneLen(r)
		if n < h.minComp || letras-n < h.minComp && letras != n {
			continue
		}
		if h.deRaiz(p[:fin], func(b []uint32) bool {
			return !h.tiene(b, h.prohibida) && slices.ContainsFunc(b, func(x uint32) bool { return slices.Contains(h.enReglas, x) }) &&
				h.porReglas(p[fin:], append(slices.Clip(antes), b))
		}) {
			return true
		}
	}
	return false
}

func cumpleRegla(r []paso, ps [][]uint32) bool {
	if len(r) == 0 {
		return len(ps) == 0
	}
	una := len(ps) > 0 && slices.Contains(ps[0], r[0].bandera)
	switch r[0].veces {
	case '*':
		return cumpleRegla(r[1:], ps) || una && cumpleRegla(r, ps[1:])
	case '?':
		return cumpleRegla(r[1:], ps) || una && cumpleRegla(r[1:], ps[1:])
	}
	return una && cumpleRegla(r[1:], ps[1:])
}
