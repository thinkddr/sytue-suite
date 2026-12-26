// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"regexp"
	"strings"
	"unicode"
)

// patronDeDatos encuentra un dato personal por su forma y, si la tiene, por su cifra
// de control: un número de factura de ocho cifras y una letra no es un NIF.
type patronDeDatos struct {
	formas []*regexp.Regexp
	// vale comprueba lo encontrado, sin separadores y en mayúsculas.
	vale func(string) bool
	// sinPuntoFinal no se lleva el punto, la coma o el paréntesis con que acaba la frase.
	sinPuntoFinal bool
}

// patronesDeDatos son los que se pueden pedir.
var patronesDeDatos = map[string]patronDeDatos{
	"correo": {formas: expresionesDe(`(?i)[\p{L}\d][\p{L}\d._%+\-]*@(?:[\p{L}\d\-]+\.)+(?:\p{L}{2,}|xn--[a-z\d\-]+)`)},
	// Con prefijo internacional o las nueve cifras españolas, sueltas o agrupadas.
	"telefono": {
		formas: expresionesDe(`(?:\+|00)[1-9](?:[ .\-()]{0,2}\d){7,13}`, `[6789]\d{8}`,
			`[6789]\d{2}([ .\-])\d{3}[ .\-]?\d{3}`, `[6789]\d{2}([ .\-])\d{2}[ .\-]\d{2}[ .\-]\d{2}`, `[89]\d([ .\-])\d{3}[ .\-]\d{2}[ .\-]\d{2}`),
	},
	"iban":    {formas: expresionesDe(`(?i)[A-Z]{2}\d{2}(?:[ \-]?[A-Z\d]){11,30}`), vale: valeIBAN},
	"tarjeta": {formas: expresionesDe(`[2-6]\d{3}(?:[ \-]?\d){9,15}`), vale: valeLuhn},
	// NIF, NIE y NIF de empresa (España), codice fiscale (Italia), NIR (Francia) y
	// PESEL (Polonia): los que llevan cifra de control.
	"identidad": {
		formas: expresionesDe(`(?i)\d{2}\.?\d{3}\.?\d{3}[ \-]?[A-Z]`, `(?i)[XYZ][ \-]?\d{7}[ \-]?[A-Z]`,
			`(?i)[A-HJNP-SUVW][ \-]?\d{7}[ \-]?[\dA-J]`, `(?i)[A-Z]{6}\d{2}[A-EHLMPR-T]\d{2}[A-Z]\d{3}[A-Z]`,
			`[12] ?\d{2} ?\d{2} ?\d{2} ?\d{3} ?\d{3} ?\d{2}`, `\d{11}`),
		vale: valeIdentidad,
	},
}

func expresionesDe(textos ...string) []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(textos))
	for i, e := range textos {
		out[i] = regexp.MustCompile(e)
	}
	return out
}

// buscar devuelve los rangos, en runas, de lo que casa y vale. No parte números ni
// palabras: el dato empieza y acaba donde lo hacen ellos.
func (p patronDeDatos) buscar(rs []rune) [][2]int {
	texto := string(rs)
	// runaEn[b] es la runa que empieza en el byte b.
	runaEn := make([]int, len(texto)+1)
	n := 0
	for b := range texto {
		runaEn[b] = n
		n++
	}
	runaEn[len(texto)] = n
	var out [][2]int
	for _, forma := range p.formas {
		for desde := 0; desde < len(texto); {
			m := forma.FindStringIndex(texto[desde:])
			if m == nil {
				break
			}
			ini, fin := runaEn[desde+m[0]], runaEn[desde+m[1]]
			if fin = p.recortar(rs, ini, fin); fin > ini {
				out = append(out, [2]int{ini, fin})
				desde += len(string(rs[runaEn[desde]:fin]))
				continue
			}
			desde += m[0] + len(string(rs[ini]))
		}
	}
	return out
}

// recortar da el final del dato que empieza en `ini`: lo más largo que vale entero y
// no corta una palabra. La forma de un IBAN se come la palabra siguiente si va en
// mayúsculas («ES91… BIC»). ini si nada vale.
func (p patronDeDatos) recortar(rs []rune, ini, fin int) int {
	if ini > 0 && p.sigueLaPalabra(rs[ini-1]) && esDePalabra(rs[ini]) {
		return ini
	}
	if p.sinPuntoFinal {
		return ini + len([]rune(sinPuntuacionFinal(string(rs[ini:fin]))))
	}
	for ; fin > ini; fin-- {
		if !esDePalabra(rs[fin-1]) || (fin < len(rs) && esDePalabra(rs[fin])) {
			continue
		}
		if p.vale == nil {
			return fin
		}
		if p.vale(sinSeparadores(string(rs[ini:fin]))) {
			return fin
		}
	}
	return ini
}

// sigueLaPalabra dice si lo que empieza detrás de r es el resto de una palabra. Una
// dirección va pegada al número de su nota («²https://…») y, en chino, a la frase.
func (p patronDeDatos) sigueLaPalabra(r rune) bool {
	if p.sinPuntoFinal {
		return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z'
	}
	return esDePalabra(r)
}

// sinPuntuacionFinal deja una dirección sin lo que es de la frase. Un paréntesis se queda
// si se abrió dentro («…/Madrid_(ciudad)»); el que cierra uno de fuera la acaba.
func sinPuntuacionFinal(s string) string {
	abiertos := 0
	for i, r := range s {
		switch r {
		case '(':
			abiertos++
		case ')':
			abiertos--
		}
		if abiertos < 0 {
			s = s[:i]
			break
		}
	}
	return strings.TrimRight(s, ".,;:!?…'*_]}#")
}

func sinSeparadores(s string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == '.' {
			return -1
		}
		return unicode.ToUpper(r)
	}, s)
}

// valeIBAN comprueba el resto 97 (ISO 13616).
func valeIBAN(s string) bool {
	if len(s) < 15 || len(s) > 34 {
		return false
	}
	return resto97(s[4:]+s[:4]) == 1
}

// resto97 es el resto de dividir por 97 un número escrito con cifras y letras (A es
// 10). -1 si hay otra cosa.
func resto97(s string) int {
	r := 0
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			r = (r*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			r = (r*100 + int(c-'A') + 10) % 97
		default:
			return -1
		}
	}
	return r
}

// valeLuhn comprueba la cifra de control de una tarjeta.
func valeLuhn(s string) bool {
	if len(s) < 13 || len(s) > 19 || strings.Count(s, s[:1]) == len(s) {
		return false
	}
	suma := 0
	for i := range len(s) {
		n := int(s[len(s)-1-i] - '0')
		if n < 0 || n > 9 {
			return false
		}
		if i%2 == 1 {
			if n *= 2; n > 9 {
				n -= 9
			}
		}
		suma += n
	}
	return suma%10 == 0
}

const letrasNIF = "TRWAGMYFPDXBNJZSQVHLCKE"

func valeIdentidad(s string) bool {
	switch {
	case len(s) == 9 && s[0] >= '0' && s[0] <= '9':
		return letrasNIF[entero(s[:8])%23] == s[8]
	case len(s) == 9 && s[0] >= 'X' && s[0] <= 'Z':
		return letrasNIF[(int(s[0]-'X')*10_000_000+entero(s[1:8]))%23] == s[8]
	case len(s) == 9:
		return valeNIFDeEmpresa(s)
	case len(s) == 16:
		return valeCodiceFiscale(s)
	case len(s) == 15:
		return s[3:5] >= "01" && s[3:5] <= "99" && 97-resto97(s[:13]) == entero(s[13:])
	case len(s) == 11:
		return valePESEL(s)
	}
	return false
}

func entero(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// valeNIFDeEmpresa: las cifras pares se suman y las impares, dobladas; el control es
// una cifra o una letra según la clase de entidad.
func valeNIFDeEmpresa(s string) bool {
	suma := 0
	for i := 1; i <= 7; i++ {
		n := int(s[i] - '0')
		if i%2 == 1 {
			if n *= 2; n > 9 {
				n -= 9
			}
		}
		suma += n
	}
	control := (10 - suma%10) % 10
	return s[8] == "0123456789"[control] || s[8] == "JABCDEFGHI"[control]
}

// valeCodiceFiscale: cada carácter vale una cantidad según su lugar, y la suma da la
// letra final.
func valeCodiceFiscale(s string) bool {
	impares := map[byte]int{}
	for i, v := range []int{1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 2, 4, 18, 20, 11, 3, 6, 8, 12, 14, 16, 10, 22, 25, 24, 23} {
		impares["ABCDEFGHIJKLMNOPQRSTUVWXYZ"[i]] = v
		if i < 10 {
			impares["0123456789"[i]] = v
		}
	}
	suma := 0
	for i := range 15 {
		c := s[i]
		switch {
		case i%2 == 0:
			suma += impares[c]
		case c >= 'A':
			suma += int(c - 'A')
		default:
			suma += int(c - '0')
		}
	}
	return int(s[15]-'A') == suma%26
}

// valePESEL comprueba la fecha y la cifra de control.
func valePESEL(s string) bool {
	mes, dia := entero(s[2:4])%20, entero(s[4:6])
	if mes < 1 || mes > 12 || dia < 1 || dia > 31 {
		return false
	}
	suma := 0
	for i, peso := range []int{1, 3, 7, 9, 1, 3, 7, 9, 1, 3} {
		suma += int(s[i]-'0') * peso
	}
	return (10-suma%10)%10 == int(s[10]-'0')
}
