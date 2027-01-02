// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"errors"
	"fmt"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Expresiones regulares de «Buscar y reemplazar»: el gemelo de `expresiones.ts`, con los mismos
// vectores. El `regexp` de Go ya no retrocede, así que aquí basta con traducir lo que la web
// admite —y solo eso— a la sintaxis de Go: lo demás (miradas, referencias atrás, `\b`) se
// rechaza diciéndolo, en vez de casar otra cosa. `\w` y `\s` son Unicode, `^` y `$` son el
// principio y el final del párrafo, y sin distinguir mayúsculas se pliegan los literales y los
// rangos, no las clases (`\p{Lu}` sigue siendo mayúscula).

// Por qué no se puede usar una expresión (`ErrorDeExpresion`): es el final de su clave.
var (
	errSintaxis   = errors.New("sintaxis")
	errNoAdmitido = errors.New("noAdmitido")
	errLarga      = errors.New("larga")
)

const (
	largoMaximo      = 200
	repeticionMaxima = 100
	ordenesMaximas   = 1000 // las de la expresión compilada: `(a{100}){100}` no llega a existir
)

const (
	digitos  = `0-9`
	palabras = `\p{L}\p{N}_`
	espacios = `\t\n\f\r \x{a0}\x{2000}-\x{200a}\x{202f}\x{3000}`
)

type traductor struct {
	cs         []rune
	i          int
	distinguir bool
}

// trozo es una parte traducida y las órdenes que ocupa compilada.
type trozo struct {
	re      string
	ordenes int
	borde   bool // `^` o `$`: no se repiten
}

// compilarExpresion la traduce y la compila, o dice por qué no se puede.
func compilarExpresion(patron string, distinguir bool) (*regexp.Regexp, error) {
	t := &traductor{cs: []rune(patron), distinguir: distinguir}
	switch {
	case len(t.cs) == 0:
		return nil, errSintaxis
	case len(t.cs) > largoMaximo:
		return nil, errLarga
	}
	r, err := t.alternativa()
	if err == nil && t.i < len(t.cs) {
		err = errSintaxis // un `)` de más
	}
	if err == nil && r.ordenes+1 > ordenesMaximas {
		err = errLarga
	}
	if err != nil {
		return nil, err
	}
	re, err := regexp.Compile(r.re)
	if err != nil {
		return nil, errLarga // ya es sintaxis buena: solo queda el tamaño
	}
	return re, nil
}

func (t *traductor) mira() rune {
	if t.i < len(t.cs) {
		return t.cs[t.i]
	}
	return -1
}

func (t *traductor) alternativa() (trozo, error) {
	var ramas []string
	n := 0
	for {
		s, err := t.secuencia()
		if err != nil {
			return trozo{}, err
		}
		ramas = append(ramas, s.re)
		n += s.ordenes
		if n > ordenesMaximas {
			return trozo{}, errLarga
		}
		if t.mira() != '|' {
			break
		}
		t.i++
	}
	if len(ramas) == 1 {
		return trozo{re: ramas[0], ordenes: n}, nil
	}
	return trozo{re: `(?:` + strings.Join(ramas, `|`) + `)`, ordenes: n + 2*(len(ramas)-1)}, nil
}

func (t *traductor) secuencia() (trozo, error) {
	var b strings.Builder
	n := 0
	for t.i < len(t.cs) && t.mira() != '|' && t.mira() != ')' {
		a, err := t.atomo()
		if err == nil {
			a, err = t.repeticion(a)
		}
		if err != nil {
			return trozo{}, err
		}
		b.WriteString(a.re)
		n += a.ordenes
	}
	return trozo{re: b.String(), ordenes: n}, nil
}

func (t *traductor) atomo() (trozo, error) {
	c := t.cs[t.i]
	t.i++
	uno := func(clase string) (trozo, error) { return trozo{re: `[` + clase + `]`, ordenes: 1}, nil }
	switch c {
	case '.':
		return uno(`^\n`)
	case '^':
		return trozo{re: `\A`, ordenes: 1, borde: true}, nil
	case '$':
		return trozo{re: `\z`, ordenes: 1, borde: true}, nil
	case '*', '+', '?':
		return trozo{}, errSintaxis
	case '[':
		clase, err := t.clase()
		if err != nil {
			return trozo{}, err
		}
		return uno(clase)
	case '\\':
		clase, r, err := t.escape()
		if err != nil {
			return trozo{}, err
		}
		if clase == "" {
			clase = t.entre(r, r)
		}
		return uno(clase)
	case '(':
		return t.grupo()
	}
	return uno(t.entre(c, c))
}

func (t *traductor) grupo() (trozo, error) {
	abre, de := `(`, 2
	if t.mira() == '?' {
		if t.i+1 >= len(t.cs) || t.cs[t.i+1] != ':' {
			return trozo{}, errNoAdmitido
		}
		t.i += 2
		abre, de = `(?:`, 0
	}
	a, err := t.alternativa()
	if err != nil {
		return trozo{}, err
	}
	if t.mira() != ')' {
		return trozo{}, errSintaxis
	}
	t.i++
	return trozo{re: abre + a.re + `)`, ordenes: a.ordenes + de}, nil
}

// entre son los caracteres que van de «a» hasta «b», para dentro de una clase; sin distinguir, con el plegado
// simple de Unicode.
func (t *traductor) entre(a, b rune) string {
	if t.distinguir {
		return fmt.Sprintf(`\x{%x}-\x{%x}`, a, b)
	}
	return pares(fmt.Sprintf(`[\x{%x}-\x{%x}]`, a, b), syntax.FoldCase)
}

// pares escribe como rangos los caracteres de una expresión de un solo carácter.
func pares(expr string, modo syntax.Flags) string {
	re, err := syntax.Parse(expr, syntax.UnicodeGroups|syntax.PerlX|modo)
	if err != nil {
		return ``
	}
	rangos := re.Rune
	if re.Op == syntax.OpLiteral { // un solo carácter, con sus equivalentes si pliega
		r := re.Rune[0]
		rangos = []rune{r, r}
		for x := unicode.SimpleFold(r); re.Flags&syntax.FoldCase != 0 && x != r; x = unicode.SimpleFold(x) {
			rangos = append(rangos, x, x)
		}
	}
	var b strings.Builder
	for i := 0; i+1 < len(rangos); i += 2 {
		fmt.Fprintf(&b, `\x{%x}-\x{%x}`, rangos[i], rangos[i+1])
	}
	return b.String()
}

// escape es lo que sigue a una barra: una clase, o un carácter literal con la clase vacía.
func (t *traductor) escape() (clase string, r rune, err error) {
	c := t.mira()
	t.i++
	switch c {
	case -1:
		return "", 0, errSintaxis
	case 'd':
		return digitos, 0, nil
	case 'w':
		return palabras, 0, nil
	case 's':
		return espacios, 0, nil
	case 'D':
		return pares(`[^`+digitos+`]`, 0), 0, nil
	case 'W':
		return pares(`[^`+palabras+`]`, 0), 0, nil
	case 'S':
		return pares(`[^`+espacios+`]`, 0), 0, nil
	case 't':
		return "", '\t', nil
	case 'p', 'P':
		for _, p := range []string{"L", "Lu", "Ll", "N", "P", "S"} {
			if v := "{" + p + "}"; strings.HasPrefix(string(t.cs[t.i:min(len(t.cs), t.i+len(v))]), v) {
				t.i += len(v)
				return `\` + string(c) + v, 0, nil
			}
		}
		return "", 0, errNoAdmitido
	}
	if c < unicode.MaxASCII && (unicode.IsPunct(c) || unicode.IsSymbol(c)) {
		return "", c, nil
	}
	return "", 0, errNoAdmitido
}

func (t *traductor) clase() (string, error) {
	var b strings.Builder
	if t.mira() == '^' {
		t.i++
		b.WriteByte('^')
	}
	uno := func() (string, rune, error) {
		c := t.mira()
		if c == -1 {
			return "", 0, errSintaxis
		}
		t.i++
		if c == '\\' {
			return t.escape()
		}
		return "", c, nil
	}
	hay := false
	for t.mira() != ']' {
		clase, a, err := uno()
		if err != nil {
			return "", err
		}
		hay = true
		z := a
		if clase == "" && t.mira() == '-' && t.i+1 < len(t.cs) && t.cs[t.i+1] != ']' {
			t.i++
			if clase, z, err = uno(); err != nil {
				return "", err
			}
			if clase != "" || a > z {
				return "", errSintaxis
			}
		}
		if clase == "" {
			clase = t.entre(a, z)
		}
		b.WriteString(clase)
	}
	t.i++
	if !hay {
		return "", errSintaxis
	}
	return b.String(), nil
}

var reVeces = expresion.Perezosa(`^\{(\d+)(?:(,)(\d*))?\}`)

// veces es cuántas veces se repite lo anterior; ok es false si lo que sigue no es una
// repetición. Con `hasta` negativo no hay tope.
func (t *traductor) veces() (desde, hasta int, ok bool, err error) {
	switch t.mira() {
	case '*':
		t.i++
		return 0, -1, true, nil
	case '+':
		t.i++
		return 1, -1, true, nil
	case '?':
		t.i++
		return 0, 1, true, nil
	case '{': // una llave que no es `{n}`, `{n,}` ni `{n,m}` es una llave
		m := reVeces.FindStringSubmatch(string(t.cs[t.i:min(len(t.cs), t.i+24)]))
		if m == nil {
			return 0, 0, false, nil
		}
		t.i += len(m[0])
		numero := func(s string) int {
			n, err := strconv.Atoi(s)
			if err != nil {
				return 1 << 30
			}
			return n
		}
		desde, hasta = numero(m[1]), -1
		if m[2] == "" {
			hasta = desde
		} else if m[3] != "" {
			hasta = numero(m[3])
		}
		switch {
		case hasta >= 0 && hasta < desde:
			return 0, 0, false, errSintaxis
		case desde > repeticionMaxima || hasta > repeticionMaxima:
			return 0, 0, false, errLarga
		}
		return desde, hasta, true, nil
	}
	return 0, 0, false, nil
}

func (t *traductor) repeticion(a trozo) (trozo, error) {
	desde, hasta, ok, err := t.veces()
	if err != nil || !ok {
		return a, err
	}
	if a.borde {
		return a, errSintaxis
	}
	perezosa := ``
	if t.mira() == '?' {
		t.i++
		perezosa = `?`
	}
	if _, _, otra, err := t.veces(); err != nil {
		return a, err
	} else if otra {
		return a, errSintaxis // `a**`, `a++`
	}
	n, tope := hasta*a.ordenes+hasta-desde, strconv.Itoa(hasta)
	if hasta < 0 {
		n, tope = max(1, desde)*a.ordenes+1, ``
		if desde == 0 {
			n++
		}
	}
	if n > ordenesMaximas {
		return a, errLarga
	}
	return trozo{re: fmt.Sprintf(`(?:%s){%d,%s}%s`, a.re, desde, tope, perezosa), ordenes: n}, nil
}

// casado es una coincidencia: sus runas y sus grupos (el 0 es todo; uno que no participó, "").
type casado struct {
	desde, hasta int
	grupos       []string
}

// casarExpresion es lo que casa en el texto, de izquierda a derecha y sin solaparse; lo vacío
// no cuenta.
func casarExpresion(re *regexp.Regexp, texto string) []casado {
	var out []casado
	runas, byteEn := 0, 0
	for _, m := range re.FindAllStringSubmatchIndex(texto, -1) {
		if m[1] <= m[0] {
			continue
		}
		c := casado{}
		for k := 0; k+1 < len(m); k += 2 {
			g := ""
			if m[k] >= 0 {
				g = texto[m[k]:m[k+1]]
			}
			c.grupos = append(c.grupos, g)
		}
		runas += len([]rune(texto[byteEn:m[0]]))
		c.desde = runas
		runas += len([]rune(texto[m[0]:m[1]]))
		c.hasta, byteEn = runas, m[1]
		out = append(out, c)
	}
	return out
}

var reSustituto = expresion.Perezosa(`\$[$&0-9]`)

// sustitutoDe es el texto que sustituye a una coincidencia: `$1`…`$9` son sus grupos, `$0` y
// `$&` todo, y `$$` un `$`.
func (c casado) sustitutoDe(plantilla string) string {
	return reSustituto.ReplaceAllStringFunc(plantilla, func(v string) string {
		switch v[1] {
		case '$':
			return "$"
		case '&':
			return c.grupos[0]
		}
		if k := int(v[1] - '0'); k < len(c.grupos) {
			return c.grupos[k]
		}
		return ""
	})
}
