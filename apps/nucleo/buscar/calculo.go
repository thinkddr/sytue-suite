// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package buscar

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// La calculadora de la búsqueda: «1250*1,21» en ⌘K da 1512,5. Su gemelo de la web es
// `packages/shell/src/calculo.ts`, y los dos leen los mismos casos de
// `testdata/calculos.json`.
//
// Es un analizador escrito a mano y no evalúa código: solo entiende números, + - * / ^,
// paréntesis y el tanto por ciento. Y prefiere callar: lo que se escribe ahí es casi
// siempre una búsqueda, así que una resta o una división sueltas («24-7», «2026-12-22»,
// «22/12», un teléfono) no se calculan si no lo pide un signo igual («24-7=»).

const (
	maxCalculo    = 200  // caracteres: más es un texto pegado, no una cuenta
	maxAnidado    = 32   // paréntesis y potencias unos dentro de otros
	topeResultado = 1e15 // a partir de aquí un float64 ya no da las unidades exactas
)

// Calcular resuelve la cuenta que haya escrita en `texto`, con `decimal` como separador
// decimal del idioma («,» o «.»). Falso si no es una cuenta, está a medias, divide entre
// cero o no cabe en lo que un float64 dice con exactitud.
func Calcular(texto, decimal string) (float64, bool) {
	texto = strings.TrimSpace(texto)
	if utf8.RuneCountInString(texto) > maxCalculo {
		return 0, false
	}
	pedida := false
	if s, ok := strings.CutSuffix(texto, "="); ok {
		texto, pedida = s, true
	} else if s, ok := strings.CutPrefix(texto, "="); ok {
		texto, pedida = s, true
	}
	piezas, ok := trocear(texto, decimal)
	if !ok || len(piezas) == 0 {
		return 0, false
	}
	c := cuenta{piezas: piezas}
	v, ok := c.suma()
	if !ok || c.i != len(piezas) || !c.esCuenta(pedida) {
		return 0, false
	}
	return redondear(v.n)
}

// TextoDelCalculo es el resultado sin separadores de millar y con el decimal del idioma:
// lo que se copia y se puede volver a pegar en una hoja o en la propia búsqueda.
func TextoDelCalculo(v float64, decimal string) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", decimal, 1)
}

// DecimalesDelCalculo son los que hay que enseñar al escribirlo con el formato del idioma.
func DecimalesDelCalculo(v float64) int {
	_, d, _ := strings.Cut(strconv.FormatFloat(v, 'f', -1, 64), ".")
	return len(d)
}

// redondear deja el resultado en 12 cifras significativas y diez decimales como mucho: se
// come el 0,30000000000000004 sin inventar precisión.
func redondear(v float64) (float64, bool) {
	abs := math.Abs(v)
	if math.IsNaN(v) || abs >= topeResultado {
		return 0, false
	}
	escala := 1e10
	for p := 100.0; p <= abs && escala > 1; p *= 10 {
		escala /= 10
	}
	r := math.Floor(abs*escala+0.5) / escala
	if r == 0 {
		// Un cero que no lo es (1/10^20) sería mentira.
		return 0, abs == 0
	}
	return math.Copysign(r, v), true
}

type piezaCalculo struct {
	op byte // 0 si es un número
	n  float64
}

var (
	numeroCalculo = regexp.MustCompile(`^(\d+(\.\d+)?|\.\d+)$`)
	millarCalculo = regexp.MustCompile(`^[1-9]\d{0,2}((,\d{3})+|(_\d{3})+)(\.\d+)?$`)
	otroDecimal   = regexp.MustCompile(`^\d+,\d+$`)
)

func trocear(texto, decimal string) ([]piezaCalculo, bool) {
	var piezas []piezaCalculo
	runas := []rune(texto)
	for i := 0; i < len(runas); {
		switch r := runas[i]; {
		case r == ' ':
			i++
		case esCifraOSeparador(r):
			j := i
			for j < len(runas) && (esCifraOSeparador(runas[j]) || espacioDeMillar(runas, j)) {
				j++
			}
			n, ok := leerNumero(string(runas[i:j]), decimal)
			if !ok {
				return nil, false
			}
			piezas = append(piezas, piezaCalculo{n: n})
			i = j
		default:
			op := operadorDe(r)
			if op == 0 {
				return nil, false
			}
			piezas = append(piezas, piezaCalculo{op: op})
			i++
		}
	}
	return piezas, true
}

func esCifraOSeparador(r rune) bool { return r >= '0' && r <= '9' || r == '.' || r == ',' }

// espacioDeMillar: los espacios duros que Intl pone entre millares, y que llegan al pegar
// un importe. Un espacio normal no cuenta: «600 123 456» es un teléfono.
func espacioDeMillar(s []rune, i int) bool {
	return (s[i] == '\u00a0' || s[i] == '\u202f' || s[i] == '\u2009') &&
		i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9'
}

func operadorDe(r rune) byte {
	switch r {
	case '+', '-', '*', '/', '^', '(', ')', '%':
		return byte(r)
	case '−':
		return '-'
	case '×', '·':
		return '*'
	case '÷':
		return '/'
	}
	return 0
}

// leerNumero manda con el separador del idioma y admite el otro cuando no hay duda, porque
// el teclado numérico escribe el que trae la tecla: en español «1.234» son mil doscientos
// treinta y cuatro y «12.5», doce y medio.
func leerNumero(s, decimal string) (float64, bool) {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == ',':
			if string(r) == decimal {
				b.WriteByte('.')
			} else {
				b.WriteByte(',')
			}
		default:
			b.WriteByte('_')
		}
	}
	s = b.String()
	switch {
	case numeroCalculo.MatchString(s):
	case millarCalculo.MatchString(s):
		s = strings.NewReplacer(",", "", "_", "").Replace(s)
	case otroDecimal.MatchString(s):
		s = strings.Replace(s, ",", ".", 1)
	default:
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil
}

// cuenta es el descenso recursivo. `clara` se pone en cuanto aparece algo que en una
// búsqueda normal no sale (una suma, un producto, una potencia o un paréntesis que forma
// parte de una cuenta mayor); `ops` cuenta los operadores entre dos valores.
type cuenta struct {
	piezas  []piezaCalculo
	i       int
	anidado int
	ops     int
	clara   bool
	niveles [2]bool // hay operador fuera y dentro de paréntesis
	dentro  int
}

type valorCalculo struct {
	n      float64
	porCen bool // «21%» tal cual: tras + o - se aplica a lo de su izquierda
}

func (c *cuenta) esCuenta(pedida bool) bool {
	return c.ops > 0 && (pedida || c.clara || c.niveles[0] && c.niveles[1])
}

func (c *cuenta) mira(ops string) byte {
	if c.i < len(c.piezas) && c.piezas[c.i].op != 0 && strings.IndexByte(ops, c.piezas[c.i].op) >= 0 {
		return c.piezas[c.i].op
	}
	return 0
}

func (c *cuenta) operador(ops string) byte {
	op := c.mira(ops)
	if op != 0 {
		c.i++
		c.ops++
		c.clara = c.clara || op != '-' && op != '/'
		c.niveles[min(c.dentro, 1)] = true
	}
	return op
}

func cabe(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

func (c *cuenta) suma() (valorCalculo, bool) {
	a, ok := c.producto()
	for ok {
		op := c.operador("+-")
		if op == 0 {
			break
		}
		var b valorCalculo
		if b, ok = c.producto(); !ok {
			break
		}
		if b.porCen {
			b.n *= a.n
		}
		if op == '-' {
			b.n = -b.n
		}
		a = valorCalculo{n: a.n + b.n}
		ok = cabe(a.n)
	}
	return a, ok
}

func (c *cuenta) producto() (valorCalculo, bool) {
	a, ok := c.signo()
	for ok {
		op := c.operador("*/")
		if op == 0 {
			break
		}
		var b valorCalculo
		if b, ok = c.signo(); !ok {
			break
		}
		if op == '/' {
			if b.n == 0 {
				return a, false
			}
			a = valorCalculo{n: a.n / b.n}
		} else {
			a = valorCalculo{n: a.n * b.n}
		}
		ok = cabe(a.n)
	}
	return a, ok
}

// signo admite UN signo delante de un valor («5*-3»); dos seguidos no son una cuenta.
func (c *cuenta) signo() (valorCalculo, bool) {
	c.anidado++
	defer func() { c.anidado-- }()
	if c.anidado > maxAnidado {
		return valorCalculo{}, false
	}
	op := c.mira("+-")
	if op != 0 {
		c.i++
		if c.mira("+-") != 0 {
			return valorCalculo{}, false
		}
	}
	v, ok := c.potencia()
	if op == '-' {
		v.n = -v.n
	}
	return v, ok
}

// potencia liga más que el signo de su izquierda (-2^2 es -4) y se asocia por la derecha.
func (c *cuenta) potencia() (valorCalculo, bool) {
	base, ok := c.valor()
	if !ok || c.operador("^") == 0 {
		return base, ok
	}
	exp, ok := c.signo()
	if !ok {
		return base, false
	}
	n := math.Pow(base.n, exp.n)
	return valorCalculo{n: n}, cabe(n)
}

func (c *cuenta) valor() (valorCalculo, bool) {
	if c.i >= len(c.piezas) {
		return valorCalculo{}, false
	}
	p := c.piezas[c.i]
	c.i++
	v := valorCalculo{n: p.n}
	switch p.op {
	case 0:
	case '(':
		c.dentro++
		dentro, ok := c.suma()
		c.dentro--
		if !ok || c.mira(")") == 0 {
			return v, false
		}
		c.i++
		v.n = dentro.n
	default:
		return v, false
	}
	if c.mira("%") != 0 {
		c.i++
		v = valorCalculo{n: v.n / 100, porCen: true}
	}
	return v, true
}
