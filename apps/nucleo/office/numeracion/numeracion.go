// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package numeracion son los estilos de numeración de una lista de Docus y del número de
// página: el gemelo de `canvas/listas.ts` y `numeroPagina.ts`, con los mismos vectores. Los
// usan el editor nativo, que los pinta, y los exportadores, que los escriben.
package numeracion

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Estilos son `[id del comando, list-style-type]`, en el orden del menú. Los del paréntesis
// («a)») son `@counter-style` del editor de la web.
var Estilos = [][2]string{
	{"decimal", ""},
	{"decimal-par", "sytue-decimal-par"},
	{"lower-alpha", "lower-alpha"},
	{"lower-alpha-par", "sytue-lower-alpha-par"},
	{"upper-alpha", "upper-alpha"},
	{"upper-alpha-par", "sytue-upper-alpha-par"},
	{"lower-roman", "lower-roman"},
	{"lower-roman-par", "sytue-lower-roman-par"},
	{"upper-roman", "upper-roman"},
}

// DeCSS es el estilo de un `list-style-type`, o "" si no es de los nuestros.
func DeCSS(valor string) string {
	v := strings.ToLower(strings.TrimSpace(valor))
	if v == "decimal" {
		return v
	}
	for _, e := range Estilos[1:] {
		if e[1] == v {
			return e[0]
		}
	}
	return ""
}

// CSS es el `list-style-type` de un estilo; "" es el de siempre.
func CSS(estilo string) string {
	for _, e := range Estilos {
		if e[0] == estilo {
			return e[1]
		}
	}
	return ""
}

// Rotulo es el rótulo de un número en un estilo: «3.», «c)», «III.».
func Rotulo(n int, estilo string) string {
	base, par := strings.CutSuffix(estilo, "-par")
	s := strconv.Itoa(n)
	switch {
	case strings.HasSuffix(base, "alpha"):
		s = letras(n)
	case strings.HasSuffix(base, "roman"):
		s = Romano(n)
	}
	if strings.HasPrefix(base, "upper") {
		s = strings.ToUpper(s)
	}
	if par {
		return s + ")"
	}
	return s + "."
}

// letras es el `lower-alpha`: «a»…«z», «aa»…; por debajo de uno, la cifra.
func letras(n int) string {
	if n < 1 {
		return strconv.Itoa(n)
	}
	var out []byte
	for ; n > 0; n = (n - 1) / 26 {
		out = append(out, 'a'+byte((n-1)%26)) //nolint:gosec // de 0 a 25
	}
	slices.Reverse(out)
	return string(out)
}

// Romano es el `lower-roman` de CSS: de 1 a 3999; fuera, la cifra.
func Romano(n int) string {
	if n < 1 || n > 3999 {
		return strconv.Itoa(n)
	}
	var b strings.Builder
	for _, s := range []struct {
		v int
		s string
	}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}} {
		for ; n >= s.v; n -= s.v {
			b.WriteString(s.s)
		}
	}
	return b.String()
}

// Pagina es el formato y el comienzo del número de página, que van en el valor del campo
// (`data-page-field="lower-roman 3"`).
type Pagina struct {
	Formato string // decimal, lower-roman o upper-roman
	Desde   int    // el número de la primera página
}

// PaginaCorriente es la de siempre, que se guarda sin valor.
var PaginaCorriente = Pagina{Formato: "decimal", Desde: 1}

var rePagina = regexp.MustCompile(`^(decimal|lower-roman|upper-roman) (\d{1,4})$`)

// LeerPagina lee el valor del campo; lo que no se entiende es la corriente.
func LeerPagina(valor string) Pagina {
	m := rePagina.FindStringSubmatch(valor)
	if m == nil {
		return PaginaCorriente
	}
	n, _ := strconv.Atoi(m[2])
	return Pagina{Formato: m[1], Desde: n}
}

// Valor es el que se guarda en el campo; el corriente, como siempre, vacío.
func (p Pagina) Valor() string {
	if p == PaginaCorriente || p.Formato == "" {
		return ""
	}
	return p.Formato + " " + strconv.Itoa(p.Desde)
}

// Escrito es el número de la página (la primera es la 1) en su formato.
func (p Pagina) Escrito(pagina int) string {
	n := max(0, pagina-1+p.Desde)
	switch p.Formato {
	case "lower-roman":
		return Romano(n)
	case "upper-roman":
		return strings.ToUpper(Romano(n))
	}
	return strconv.Itoa(n)
}
