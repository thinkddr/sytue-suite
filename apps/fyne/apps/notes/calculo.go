// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// CALCULAR AL ESCRIBIR «=»: `12*3=` deja `12*3=36`. Es `calcular` de la web, con los mismos
// casos (`testdata/calculo.json`). Solo se calcula lo que se entiende ENTERO: una fecha, una
// división por cero o una palabra pegada a un número dejan el «=» y nada más.

// cifrasDeResultado son las significativas del resultado: las que esconden el 0,30000000000000004.
// Un entero más largo lleva todas las suyas.
const cifrasDeResultado = 12

// Fuera de estos valores no se escribe el resultado: haría falta notación científica.
const (
	resultadoMaximo = 1e15
	resultadoMinimo = 1e-6
)

// reFechaSuelta es una fecha con el año entero, que también se podría leer como una resta o una
// división. Con el año detrás, los dos separadores iguales: «10/5-2000» es una operación.
var reFechaSuelta = expresion.Perezosa(`(?:^|[\s(])(?:\d{4}-\d{1,2}-\d{1,2}|\d{1,2}/\d{1,2}/\d{4}|\d{1,2}-\d{1,2}-\d{4})(?:$|[\s)])`)

// calcular es lo que se inserta detrás de «=» si `antes` acaba en una operación: el resultado,
// con el mismo espacio que hubiera delante del «=». `decimal` es el separador del idioma.
func calcular(antes, decimal string) (string, bool) {
	linea := antes[strings.LastIndex(antes, "\n")+1:]
	expr := strings.TrimRightFunc(linea, unicode.IsSpace)
	hueco := linea[len(expr):]
	// Desde el principio de la línea o detrás de un espacio; la primera que se entiende entera
	// es la que se ha escrito: «el 24 3+4» es 7.
	for i := 0; i < len(expr); {
		if c := expr[i:]; !strings.HasPrefix(c, " ") {
			if n, sep, ok := evaluar(c, decimal); ok {
				if reFechaSuelta.MatchString(c) || cuelga(strings.TrimSpace(expr[:i])) {
					return "", false
				}
				s, ok := escribirResultado(n, sep)
				return hueco + s, ok
			}
		}
		k := strings.IndexFunc(expr[i:], unicode.IsSpace)
		if k < 0 {
			break
		}
		_, w := utf8.DecodeRuneInString(expr[i+k:])
		i += k + w
	}
	return "", false
}

// cuelga dice si lo de delante deja la operación a medias: el «3 + 4» de «x * 3 + 4» es el final
// de otra que no se entiende entera. Un signo solo es la raya de una lista.
func cuelga(delante string) bool {
	r, w := utf8.DecodeLastRuneInString(delante)
	return w > 0 && w < len(delante) && strings.ContainsRune("+*/^×÷(-−", r)
}

// calcularAqui mira, recién escrito un «=», si delante hay una operación, y pone el resultado en
// su propio paso de deshacer: Ctrl/⌘+Z quita solo el resultado. Al final del bloque y con el
// cursor suelto: en mitad de una frase, un «=» es un «=».
func (e *EditorNota) calcularAqui() {
	if !e.AutoformatoEnLinea || e.haySeleccion() || len(e.doc.Bloques) == 0 {
		return
	}
	b := e.bloqueActual()
	r := []rune(b.Texto())
	if b.Tipo == Codigo || !editable(b) || e.cur.O != len(r) || len(r) == 0 || tieneMarca(estiloEn(b, e.cur.O), "code") {
		return
	}
	s, ok := calcular(string(r[inicioEditable(b):len(r)-1]), e.decimal())
	if !ok {
		return
	}
	e.hacer(func() {
		e.cur = e.doc.Insertar(e.cur, s, estiloEn(e.bloqueActual(), e.cur.O))
		e.ancla = e.cur
	})
	e.decirEnPie(e.tr.T("editor.calculated", i18n.Vars{"result": strings.TrimSpace(s)}))
}

func escribirResultado(n float64, sep string) (string, bool) {
	a := math.Abs(n)
	if math.IsNaN(n) || a >= resultadoMaximo || a != 0 && a < resultadoMinimo {
		return "", false
	}
	cifras := max(cifrasDeResultado, len(strconv.FormatFloat(math.Trunc(a), 'f', 0, 64)))
	n, err := strconv.ParseFloat(strconv.FormatFloat(n, 'g', cifras, 64), 64)
	if err != nil {
		return "", false
	}
	if n == 0 {
		return "0", true // y no «-0»
	}
	return strings.Replace(strconv.FormatFloat(n, 'f', -1, 64), ".", sep, 1), true
}

// evaluar lee la operación entera. `sep` es el separador del primer número con decimales o, si
// no hay ninguno, el del idioma. Hace falta al menos un operador entre dos valores.
func evaluar(s, decimal string) (n float64, sep string, ok bool) {
	c := &cuenta{r: []rune(s), decimal: decimal}
	n = c.suma()
	c.blancos()
	if c.mal || c.i < len(c.r) || !c.operado {
		return 0, "", false
	}
	if c.sep == "" {
		c.sep = decimal
	}
	return n, c.sep, true
}

// cuenta es el lector de la operación: descenso recursivo, de lo que menos une a lo que más.
type cuenta struct {
	r            []rune
	i            int
	decimal, sep string
	operado, mal bool
}

func (c *cuenta) blancos() {
	for c.i < len(c.r) && unicode.IsSpace(c.r[c.i]) {
		c.i++
	}
}

// signo toma el siguiente operador si es uno de esos; el menos tipográfico es un menos.
func (c *cuenta) signo(cuales string) rune {
	c.blancos()
	if c.i >= len(c.r) {
		return 0
	}
	r := c.r[c.i]
	switch r {
	case '×':
		r = '*'
	case '÷':
		r = '/'
	case '−':
		r = '-'
	}
	if !strings.ContainsRune(cuales, r) {
		return 0
	}
	c.i++
	return r
}

// suma: `200 + 10%` es el diez por ciento DE 200, que es lo que se quiere al escribirlo.
func (c *cuenta) suma() float64 {
	n, _ := c.producto()
	for {
		op := c.signo("+-")
		if op == 0 || c.mal {
			return n
		}
		c.operado = true
		m, tanto := c.producto()
		if tanto {
			m *= n
		}
		if op == '-' {
			m = -m
		}
		n += m
	}
}

// producto dice también si es solo un tanto por ciento («10%»).
func (c *cuenta) producto() (n float64, tanto bool) {
	n, tanto = c.conSigno()
	for {
		op := c.signo("*/")
		if op == 0 || c.mal {
			return n, tanto
		}
		c.operado, tanto = true, false
		m, _ := c.conSigno()
		if op == '/' {
			n /= m // entre cero sale infinito, que no se escribe
		} else {
			n *= m
		}
	}
}

// conSigno: el signo de un número va pegado a él («5 * -3», «+3 + 2»); suelto, es una raya de la
// frase. Uno solo.
func (c *cuenta) conSigno() (float64, bool) {
	if signo := c.signo("+-"); signo != 0 {
		if c.i >= len(c.r) || unicode.IsSpace(c.r[c.i]) {
			c.mal = true
			return 0, false
		}
		n, tanto := c.potencia()
		if signo == '-' {
			n = -n
		}
		return n, tanto
	}
	return c.potencia()
}

func (c *cuenta) potencia() (float64, bool) {
	n, tanto := c.valor()
	if c.mal || c.signo("^") == 0 {
		return n, tanto
	}
	c.operado = true
	m, _ := c.conSigno()
	return math.Pow(n, m), false
}

func (c *cuenta) valor() (n float64, tanto bool) {
	c.blancos()
	if c.i < len(c.r) && c.r[c.i] == '(' {
		c.i++
		n = c.suma()
		if c.signo(")") == 0 {
			c.mal = true
		}
	} else {
		n = c.numero()
	}
	if !c.mal && c.signo("%") != 0 {
		return n / 100, true
	}
	return n, false
}

func (c *cuenta) numero() float64 {
	desde := c.i
	for c.i < len(c.r) && (esCifra(c.r[c.i]) || strings.ContainsRune(".,'’", c.r[c.i]) || c.huecoDeMiles(desde)) {
		c.i++
	}
	escrito := string(c.r[desde:c.i])
	n, ok := numeroDe(escrito, c.decimal)
	if !ok {
		c.mal = true
		return 0
	}
	if c.sep == "" && n.decimales > 0 {
		c.sep = escrito[strings.LastIndexAny(escrito, ".,"):][:1]
	}
	return n.n
}

// huecoDeMiles dice si el blanco de aquí separa millares («1 234»): tres cifras justas detrás y
// de una a tres delante.
func (c *cuenta) huecoDeMiles(desde int) bool {
	if !unicode.IsSpace(c.r[c.i]) || c.i == desde || c.i+3 >= len(c.r) {
		return false
	}
	for k := 1; k <= 3; k++ {
		if !esCifra(c.r[c.i+k]) {
			return false
		}
	}
	if c.i+4 < len(c.r) && esCifra(c.r[c.i+4]) {
		return false
	}
	delante := c.i - 1
	for delante >= desde && esCifra(c.r[delante]) {
		delante--
	}
	grupo := c.i - 1 - delante
	return grupo == 3 || grupo > 0 && grupo < 3 && delante < desde
}

func esCifra(r rune) bool { return r >= '0' && r <= '9' }
