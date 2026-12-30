// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package formula lee las fórmulas de los filtros de Photos y las hace en cada píxel.
//
// Una fórmula son líneas `nombre = cuenta`. Cada una puede usar lo que se le da —x, y, r…— y
// lo de las de antes; la que no lleva nombre no sirve de nada y es un error. No hay bucles ni
// saltos: lo que tarda depende solo de lo que mide el texto, que lo tiene acotado la receta.
package formula

import (
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
)

// Error dice dónde deja de entenderse, contando desde uno.
type Error struct{ Linea, Columna int }

func (e *Error) Error() string {
	return "la fórmula no se entiende en " + strconv.Itoa(e.Linea) + ":" + strconv.Itoa(e.Columna)
}

// Programa es una fórmula ya leída. Se puede usar desde varios sitios a la vez, cada uno con
// su [Programa.Memoria].
type Programa struct {
	ordenes  []orden
	nombres  []string
	escritos map[string]bool
	hondo    int
}

// orden hace una cosa con lo último de la pila.
type orden struct {
	que  uint8
	cual int     // la variable
	n    float64 // la constante
	f    *funcion
}

const (
	ponConstante uint8 = iota
	ponVariable
	guarda
	llama
)

type funcion struct {
	n  int
	en func(a []float64) float64
}

func de1(f func(float64) float64) *funcion {
	return &funcion{1, func(a []float64) float64 { return f(a[0]) }}
}

func de2(f func(a, b float64) float64) *funcion {
	return &funcion{2, func(a []float64) float64 { return f(a[0], a[1]) }}
}

func si(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func modulo(a, b float64) float64 { return a - b*math.Floor(a/b) }

func entre(x, a, b float64) float64 { return min(b, max(a, x)) }

var funciones = map[string]*funcion{
	"sin": de1(math.Sin), "cos": de1(math.Cos), "tan": de1(math.Tan),
	"asin": de1(math.Asin), "acos": de1(math.Acos), "atan": de1(math.Atan), "atan2": de2(math.Atan2),
	"sinh": de1(math.Sinh), "cosh": de1(math.Cosh), "tanh": de1(math.Tanh),
	"sqrt": de1(math.Sqrt), "cbrt": de1(math.Cbrt), "pow": de2(math.Pow), "exp": de1(math.Exp),
	"log": de1(math.Log), "log2": de1(math.Log2), "log10": de1(math.Log10),
	"abs": de1(math.Abs), "sign": de1(func(x float64) float64 { return si(x > 0) - si(x < 0) }),
	"floor": de1(math.Floor), "ceil": de1(math.Ceil), "round": de1(func(x float64) float64 { return math.Floor(x + 0.5) }),
	"fract": de1(func(x float64) float64 { return x - math.Floor(x) }),
	"mod":   de2(modulo), "min": de2(math.Min), "max": de2(math.Max), "hypot": de2(math.Hypot),
	"clamp": {3, func(a []float64) float64 { return entre(a[0], a[1], a[2]) }},
	"mix":   {3, func(a []float64) float64 { return a[0] + (a[1]-a[0])*a[2] }},
	"step":  de2(func(borde, x float64) float64 { return si(x >= borde) }),
	"smoothstep": {3, func(a []float64) float64 {
		t := entre((a[2]-a[0])/(a[1]-a[0]), 0, 1)
		return t * t * (3 - 2*t)
	}},
	"if":    {3, func(a []float64) float64 { return a[1]*si(a[0] != 0) + a[2]*si(a[0] == 0) }},
	"noise": de2(perlin),
	"random": de2(func(x, y float64) float64 {
		if !cabe(x) || !cabe(y) {
			return 0
		}
		return azar.En(int(math.Floor(x)), int(math.Floor(y)), 0)
	}),
}

// cabe: fuera de aquí, pasar a entero da lo que quiera cada máquina.
func cabe(x float64) bool { return math.Abs(x) < 1<<30 }

func perlin(x, y float64) float64 {
	if !cabe(x) || !cabe(y) {
		return 0
	}
	return azar.Perlin(x, y, 0)
}

// Las cuentas de dos, por lo que atan; la flecha de elevar ata más y al revés.
var operadores = []map[string]*funcion{
	{"||": de2(func(a, b float64) float64 { return si(a != 0 || b != 0) })},
	{"&&": de2(func(a, b float64) float64 { return si(a != 0 && b != 0) })},
	{
		"==": de2(func(a, b float64) float64 { return si(a == b) }), "!=": de2(func(a, b float64) float64 { return si(a != b) }),
		"<=": de2(func(a, b float64) float64 { return si(a <= b) }), ">=": de2(func(a, b float64) float64 { return si(a >= b) }),
		"<": de2(func(a, b float64) float64 { return si(a < b) }), ">": de2(func(a, b float64) float64 { return si(a > b) }),
	},
	{"+": de2(func(a, b float64) float64 { return a + b }), "-": de2(func(a, b float64) float64 { return a - b })},
	{
		"*": de2(func(a, b float64) float64 { return a * b }), "/": de2(func(a, b float64) float64 { return a / b }),
		"%": de2(modulo),
	},
}

var (
	elevar  = de2(math.Pow)
	negar   = de1(func(x float64) float64 { return -x })
	alReves = de1(func(x float64) float64 { return si(x == 0) })
)

var constantes = map[string]float64{"pi": math.Pi, "tau": 2 * math.Pi, "e": math.E}

// Nombres son las constantes y las funciones que se pueden usar en todas.
func Nombres() []string {
	return append(slices.Sorted(maps.Keys(constantes)), slices.Sorted(maps.Keys(funciones))...)
}

// Leer entiende una fórmula que puede usar esas variables. El error, si lo hay, es un *[Error].
func Leer(texto string, variables ...string) (*Programa, error) {
	l := &lector{p: &Programa{nombres: slices.Clone(variables), escritos: map[string]bool{}}}
	for i, linea := range strings.Split(strings.ToLower(texto), "\n") {
		l.s, l.i, l.mal = []rune(linea), 0, 0
		for l.blancos(); l.mal == 0 && l.i < len(l.s); l.blancos() {
			l.linea()
			l.hay(";")
		}
		if l.mal > 0 {
			return nil, &Error{Linea: i + 1, Columna: l.mal}
		}
	}
	if len(l.p.escritos) == 0 {
		return nil, &Error{Linea: 1, Columna: 1}
	}
	return l.p, nil
}

// Da dice si la fórmula calcula ese nombre.
func (p *Programa) Da(nombre string) bool { return p.escritos[nombre] }

// Cual es el sitio de una variable en la memoria.
func (p *Programa) Cual(nombre string) int { return slices.Index(p.nombres, nombre) }

// Memoria es donde se hacen las cuentas: primero las variables, en su orden, y luego la pila.
func (p *Programa) Memoria() []float64 { return make([]float64, len(p.nombres)+p.hondo+1) }

// Hacer hace las cuentas sobre lo que haya en las variables, y deja en ellas lo que da.
func (p *Programa) Hacer(m []float64) {
	t := len(p.nombres) // lo siguiente libre
	for i := range p.ordenes {
		o := &p.ordenes[i]
		switch o.que {
		case ponConstante:
			m[t] = o.n
			t++
		case ponVariable:
			m[t] = m[o.cual]
			t++
		case guarda:
			t--
			m[o.cual] = m[t]
		default:
			t -= o.f.n
			m[t] = o.f.en(m[t : t+o.f.n])
			t++
		}
	}
}

// lector lee una línea. El primer error deja en `mal` su columna y se queda sin nada que leer:
// lo demás termina solo.
type lector struct {
	p     *Programa
	s     []rune
	i     int
	mal   int
	pila  int
	hondo int
}

func (l *lector) blancos() {
	for l.i < len(l.s) && unicode.IsSpace(l.s[l.i]) {
		l.i++
	}
}

// hay consume ese signo, si es lo que viene.
func (l *lector) hay(signo string) bool {
	l.blancos()
	r := []rune(signo)
	if l.i+len(r) > len(l.s) || !slices.Equal(l.s[l.i:l.i+len(r)], r) {
		return false
	}
	l.i += len(r)
	return true
}

func (l *lector) pide(signo string) {
	if !l.hay(signo) {
		l.fallo()
	}
}

func (l *lector) fallo() {
	if l.mal == 0 {
		l.mal, l.s = l.i+1, l.s[:l.i]
	}
}

func (l *lector) nombre() string {
	l.blancos()
	i := l.i
	for i < len(l.s) && (unicode.IsLetter(l.s[i]) || l.s[i] == '_' || i > l.i && unicode.IsDigit(l.s[i])) {
		i++
	}
	n := string(l.s[l.i:i])
	l.i = i
	return n
}

func (l *lector) poner(o orden) {
	l.p.ordenes = append(l.p.ordenes, o)
	switch o.que {
	case ponConstante, ponVariable:
		l.pila++
	case guarda:
		l.pila--
	default:
		l.pila -= o.f.n - 1
	}
	l.p.hondo = max(l.p.hondo, l.pila)
}

func (l *lector) linea() {
	n := l.nombre()
	if n == "" || constantes[n] != 0 || funciones[n] != nil {
		l.fallo()
		return
	}
	l.pide("=")
	l.eleccion()
	l.blancos()
	if l.i < len(l.s) && l.s[l.i] != ';' {
		l.fallo()
	}
	if l.mal > 0 {
		return
	}
	cual := l.p.Cual(n)
	if cual < 0 {
		cual = len(l.p.nombres)
		l.p.nombres = append(l.p.nombres, n)
	}
	l.p.escritos[n] = true
	l.poner(orden{que: guarda, cual: cual})
}

// eleccion es `a ? b : c`. Las dos ramas se calculan siempre.
func (l *lector) eleccion() {
	l.hondo++
	if l.hondo > 100 {
		l.fallo()
	}
	defer func() { l.hondo-- }()
	if l.mal > 0 {
		return
	}
	l.cuenta(0)
	if l.hay("?") {
		l.eleccion()
		l.pide(":")
		l.eleccion()
		l.poner(orden{que: llama, f: funciones["if"]})
	}
}

func (l *lector) cuenta(nivel int) {
	if nivel == len(operadores) {
		l.signo()
		return
	}
	l.cuenta(nivel + 1)
	for l.mal == 0 {
		f := l.operador(operadores[nivel])
		if f == nil {
			return
		}
		l.cuenta(nivel + 1)
		l.poner(orden{que: llama, f: f})
	}
}

// operador consume el que venga de esa familia; de dos signos antes que de uno.
func (l *lector) operador(familia map[string]*funcion) *funcion {
	for _, signos := range [...]int{2, 1} {
		for signo, f := range familia {
			if len(signo) == signos && l.hay(signo) {
				return f
			}
		}
	}
	return nil
}

func (l *lector) signo() {
	switch {
	case l.mal > 0:
	case l.hay("-"):
		l.anidado(l.signo)
		l.poner(orden{que: llama, f: negar})
	case l.hay("!"):
		l.anidado(l.signo)
		l.poner(orden{que: llama, f: alReves})
	case l.hay("+"):
		l.anidado(l.signo)
	default:
		l.valor()
		if l.hay("^") {
			l.anidado(l.signo)
			l.poner(orden{que: llama, f: elevar})
		}
	}
}

// anidado cuenta los signos seguidos, que también se llaman unos a otros.
func (l *lector) anidado(f func()) {
	l.hondo++
	if l.hondo > 100 {
		l.fallo()
	} else {
		f()
	}
	l.hondo--
}

func (l *lector) valor() {
	l.blancos()
	if l.hay("(") {
		l.eleccion()
		l.pide(")")
		return
	}
	if l.i < len(l.s) && (unicode.IsDigit(l.s[l.i]) || l.s[l.i] == '.') {
		l.constante()
		return
	}
	antes := l.i
	n := l.nombre()
	if f := funciones[n]; f != nil {
		l.pide("(")
		for i := range f.n {
			if i > 0 {
				l.pide(",")
			}
			l.eleccion()
		}
		l.pide(")")
		l.poner(orden{que: llama, f: f})
		return
	}
	if v, hay := constantes[n]; hay && l.p.Cual(n) < 0 {
		l.poner(orden{que: ponConstante, n: v})
		return
	}
	cual := l.p.Cual(n)
	if n == "" || cual < 0 {
		l.i = antes // el nombre que no existe, y no lo que lo sigue
		l.fallo()
		return
	}
	l.poner(orden{que: ponVariable, cual: cual})
}

func (l *lector) constante() {
	i := l.i
	for i < len(l.s) && (l.s[i] >= '0' && l.s[i] <= '9' || l.s[i] == '.') {
		i++
	}
	v, err := strconv.ParseFloat(string(l.s[l.i:i]), 64)
	if err != nil {
		l.fallo()
		return
	}
	l.i = i
	l.poner(orden{que: ponConstante, n: v})
}
