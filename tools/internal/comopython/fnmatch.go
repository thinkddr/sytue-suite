// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package comopython

import (
	"slices"
	"strings"
	"unicode"
)

// FnmatchCase es `fnmatch.fnmatchcase(nombre, patron)`: `*` es cualquier
// secuencia (también con `/` y saltos de línea), `?` un carácter y `[…]` un
// conjunto con `!` para negarlo y rangos con `-`, que se leen exactamente como
// fnmatch.translate (un `[` sin cerrar es literal, un rango al revés no casa
// nada). No hay escape con `\`. Distingue mayúsculas, como fnmatchcase.
//
// path.Match no sirve: su `*` no cruza `/` y su `\` escapa.
func FnmatchCase(nombre, patron string) bool {
	return casar(traducir([]rune(patron)), []rune(nombre))
}

type tipoPieza int

const (
	literal tipoPieza = iota
	cualquiera
	estrella
	conjunto
	nunca
)

type pieza struct {
	tipo     tipoPieza
	r        rune
	negado   bool
	sueltos  []rune
	intervos [][2]rune
}

func (p pieza) admite(c rune) bool {
	switch p.tipo {
	case literal:
		return c == p.r
	case cualquiera:
		return true
	case conjunto:
		dentro := slices.Contains(p.sueltos, c)
		for _, iv := range p.intervos {
			dentro = dentro || (iv[0] <= c && c <= iv[1])
		}
		return dentro != p.negado
	case estrella, nunca:
	}
	return false
}

// traducir sigue a fnmatch._translate de Python 3.13 paso a paso.
func traducir(pat []rune) []pieza { //nolint:gocognit,gocyclo // traducción línea a línea de fnmatch._translate.
	var res []pieza
	i, n := 0, len(pat)
	for i < n {
		c := pat[i]
		i++
		switch c {
		case '*':
			if len(res) == 0 || res[len(res)-1].tipo != estrella {
				res = append(res, pieza{tipo: estrella})
			}
		case '?':
			res = append(res, pieza{tipo: cualquiera})
		case '[':
			j := i
			if j < n && pat[j] == '!' {
				j++
			}
			if j < n && pat[j] == ']' {
				j++
			}
			for j < n && pat[j] != ']' {
				j++
			}
			if j >= n {
				res = append(res, pieza{tipo: literal, r: '['})
				continue
			}
			var trozos [][]rune
			if !slices.Contains(pat[i:j], '-') {
				trozos = [][]rune{slices.Clone(pat[i:j])}
			} else {
				k := i + 1
				if pat[i] == '!' {
					k = i + 2
				}
				for {
					k = indice(pat, '-', k, j)
					if k < 0 {
						break
					}
					trozos = append(trozos, slices.Clone(pat[i:k]))
					i = k + 1
					k += 3
				}
				if trozo := pat[i:j]; len(trozo) > 0 {
					trozos = append(trozos, slices.Clone(trozo))
				} else {
					trozos[len(trozos)-1] = append(trozos[len(trozos)-1], '-')
				}
				// Los rangos vacíos (z-a) se quitan, como en Python.
				for k := len(trozos) - 1; k > 0; k-- {
					previo := trozos[k-1]
					if len(previo) > 0 && len(trozos[k]) > 0 && previo[len(previo)-1] > trozos[k][0] {
						trozos[k-1] = append(previo[:len(previo)-1:len(previo)-1], trozos[k][1:]...)
						trozos = slices.Delete(trozos, k, k+1)
					}
				}
			}
			i = j + 1
			res = append(res, conjuntoDe(trozos))
		default:
			res = append(res, pieza{tipo: literal, r: c})
		}
	}
	return res
}

// conjuntoDe es la clase [trozo0-trozo1-…] que escribe Python, leída como la lee
// re: cada `-` entre trozos une el carácter anterior con el siguiente, salvo si
// el anterior ya cerraba un rango, y entonces es un `-` literal.
func conjuntoDe(trozos [][]rune) pieza {
	type elemento struct {
		r   rune
		sep bool // el `-` que une dos trozos
	}
	var unido []elemento
	for k, t := range trozos {
		if k > 0 {
			unido = append(unido, elemento{'-', true})
		}
		for _, c := range t {
			unido = append(unido, elemento{c, false})
		}
	}
	switch {
	case len(unido) == 0:
		return pieza{tipo: nunca}
	case len(unido) == 1 && unido[0] == elemento{'!', false}:
		return pieza{tipo: cualquiera}
	}
	p := pieza{tipo: conjunto}
	if unido[0] == (elemento{'!', false}) {
		p.negado, unido = true, unido[1:]
	}
	for x := 0; x < len(unido); {
		if x+2 < len(unido) && unido[x+1].sep {
			p.intervos = append(p.intervos, [2]rune{unido[x].r, unido[x+2].r})
			x += 3
			continue
		}
		p.sueltos = append(p.sueltos, unido[x].r)
		x++
	}
	return p
}

func indice(pat []rune, c rune, desde, hasta int) int {
	for k := desde; k < hasta; k++ {
		if pat[k] == c {
			return k
		}
	}
	return -1
}

// casar recorre el patrón con vuelta atrás sobre la última estrella.
func casar(piezas []pieza, nombre []rune) bool {
	p, c := 0, 0
	estrellaP, estrellaC := -1, 0
	for c < len(nombre) {
		switch {
		case p < len(piezas) && piezas[p].tipo == estrella:
			estrellaP, estrellaC = p, c
			p++
		case p < len(piezas) && piezas[p].admite(nombre[c]):
			p++
			c++
		case estrellaP >= 0:
			estrellaC++
			p, c = estrellaP+1, estrellaC
		default:
			return false
		}
	}
	for p < len(piezas) && piezas[p].tipo == estrella {
		p++
	}
	return p == len(piezas)
}

// EsEspacio es `str.isspace()` para un carácter: lo de unicode.IsSpace y los
// separadores de información \x1c-\x1f, que Python también cuenta.
func EsEspacio(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

// Strip es `str.strip()` sin argumentos.
func Strip(s string) string { return strings.TrimFunc(s, EsEspacio) }
