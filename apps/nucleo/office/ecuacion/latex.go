// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"slices"
	"strings"
	"unicode"
)

// Topes de lo que se lee: el LaTeX viene de un documento compartido.
const (
	MaxLatex = 4000 // runas
	maxHondo = 40
)

// Leer lee una ecuación en LaTeX corriente. No falla: lo que no entiende se queda como texto y vuelve
// en `raro`, para decirlo; una llave sin cerrar se cierra al final.
func Leer(latex string) (n *Nodo, raro string) {
	r := []rune(latex)
	if len(r) > MaxLatex {
		return &Nodo{Tipo: Letrero, Texto: string(r[:MaxLatex])}, "…"
	}
	l := &lector{r: r}
	out := make([]*Nodo, 0, 8)
	for {
		out = append(out, l.fila(0).Hijos...)
		if l.i >= len(l.r) {
			return recoger(out), l.raro
		}
		// Un cierre que no abre nada: se salta.
		l.anotar(l.pieza())
	}
}

type lector struct {
	r    []rune
	i    int
	raro string
}

func (l *lector) anotar(s string) {
	if l.raro == "" {
		l.raro = s
	}
}

func (l *lector) blancos() {
	for l.i < len(l.r) && unicode.IsSpace(l.r[l.i]) {
		l.i++
	}
}

// mira es la siguiente pieza sin cogerla: una orden («\frac»), un carácter o, al final, "".
func (l *lector) mira() string {
	l.blancos()
	if l.i >= len(l.r) {
		return ""
	}
	if l.r[l.i] != '\\' || l.i+1 >= len(l.r) {
		return string(l.r[l.i])
	}
	fin := l.i + 1
	for fin < len(l.r) && esLetraDeOrden(l.r[fin]) {
		fin++
	}
	if fin == l.i+1 {
		fin++ // «\{», «\,»
	}
	return string(l.r[l.i:fin])
}

func esLetraDeOrden(r rune) bool { return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }

func (l *lector) pieza() string {
	p := l.mira()
	l.i += len([]rune(p))
	return p
}

// coge se lleva la siguiente pieza si es esa.
func (l *lector) coge(p string) bool {
	if l.mira() != p {
		return false
	}
	l.pieza()
	return true
}

// cierran son las piezas que acaban una fila: las lee quien la abrió.
var cierran = []string{"", "}", "&", `\\`, `\right`, `\end`}

// fila lee hasta algo que la cierre.
func (l *lector) fila(hondo int) *Nodo {
	out := fila()
	for !slices.Contains(cierran, l.mira()) {
		n := l.atomo(hondo)
		if n = l.conIndices(n, hondo); n == nil {
			continue
		}
		if n.Tipo == Fila {
			out.Hijos = append(out.Hijos, n.Hijos...)
		} else {
			out.Hijos = append(out.Hijos, n)
		}
	}
	return out
}

// conIndices le pone a un nodo los «_», «^» y «'» que lleve detrás.
func (l *lector) conIndices(base *Nodo, hondo int) *Nodo {
	var sub, sup *Nodo
	for {
		switch l.mira() {
		case "_":
			l.pieza()
			sub = recoger([]*Nodo{sub, l.argumento(hondo)})
		case "^":
			l.pieza()
			sup = recoger([]*Nodo{sup, l.argumento(hondo)})
		case "'":
			l.pieza()
			sup = recoger([]*Nodo{sup, {Tipo: ID, Texto: "′"}})
		default:
			if sub == nil && sup == nil {
				return base
			}
			if base == nil {
				base = fila()
			}
			return &Nodo{Tipo: Indices, Hijos: []*Nodo{base, sub, sup}}
		}
	}
}

// argumento es lo que va entre llaves o, sin ellas, la siguiente pieza. Nunca es nil.
func (l *lector) argumento(hondo int) *Nodo {
	if slices.Contains(cierran, l.mira()) || l.mira() == "^" || l.mira() == "_" {
		return fila()
	}
	if l.mira() != "{" && !strings.HasPrefix(l.mira(), `\`) {
		if n := suelto(inicial(l.pieza())); n != nil { // «x^12» es x¹2
			return n
		}
		return fila()
	}
	if n := l.atomo(hondo + 1); n != nil {
		return n
	}
	return fila()
}

func (l *lector) atomo(hondo int) *Nodo {
	p := l.pieza()
	if hondo > maxHondo {
		l.anotar(p)
		return nil
	}
	switch {
	case p == "{":
		n := l.fila(hondo + 1)
		if !l.coge("}") {
			l.anotar("{")
		}
		return recoger(n.Hijos)
	case p == "^" || p == "_" || p == "'":
		l.i-- // sin nada delante: un índice de nada
		return nil
	case p == `\`:
		l.anotar(p)
		return nil
	case strings.HasPrefix(p, `\`):
		return l.orden(p[1:], hondo)
	}
	n := suelto(inicial(p))
	if n != nil && n.Tipo == Num {
		l.numero(n)
	}
	return n
}

// numero sigue leyendo cifras, con su punto si tiene otra detrás.
func (l *lector) numero(n *Nodo) {
	for l.i < len(l.r) {
		r := l.r[l.i]
		if !unicode.IsDigit(r) && (r != '.' || l.i+1 >= len(l.r) || !unicode.IsDigit(l.r[l.i+1])) {
			return
		}
		n.Texto += string(r)
		l.i++
	}
}

var espacios = map[string]float64{",": 0.167, ":": 0.222, ";": 0.278, "!": -0.167, " ": 0.333, "quad": 1, "qquad": 2}

// rectas son las órdenes que ponen un nombre en letra recta.
var rectas = []string{"mathrm", "mathsf", "mathtt"}

func (l *lector) orden(o string, hondo int) *Nodo {
	if s, ok := ordenes[o]; ok {
		return &Nodo{Tipo: s.tipo, Texto: s.texto}
	}
	if d, ok := Datos.Delimitadores[o]; ok {
		return &Nodo{Tipo: Op, Texto: d}
	}
	if w, ok := espacios[o]; ok {
		return &Nodo{Tipo: Espacio, Ancho: w}
	}
	if esFuncion(o) {
		return &Nodo{Tipo: Funcion, Texto: o}
	}
	if i := slices.IndexFunc(Datos.Acentos, func(a [2]string) bool { return a[0] == o }); i >= 0 {
		return &Nodo{Tipo: Acento, Texto: Datos.Acentos[i][1], Hijos: []*Nodo{l.argumento(hondo)}}
	}
	if _, ok := letras[o]; ok {
		return enLetra(o, l.argumento(hondo))
	}
	switch o {
	case "frac", "dfrac", "tfrac", "binom":
		return &Nodo{Tipo: Fraccion, SinRaya: o == "binom", Hijos: []*Nodo{l.argumento(hondo), l.argumento(hondo)}}
	case "sqrt":
		return l.raiz(hondo)
	case "left":
		return l.grupo(hondo)
	case "begin":
		return l.matriz(hondo)
	case "overline", "underline", "overbrace", "underbrace":
		return &Nodo{Tipo: Raya, Texto: o, Hijos: []*Nodo{l.argumento(hondo)}}
	case "text", "textrm", "mbox":
		return &Nodo{Tipo: Letrero, Texto: l.literal()}
	case "operatorname":
		return &Nodo{Tipo: Funcion, Texto: strings.Join(strings.Fields(l.literal()), " ")}
	case "limits", "nolimits", "displaystyle", "textstyle", "right", "middle":
		return nil // no cambian lo que se lee
	case "%", "$", "#", "&", "_":
		return &Nodo{Tipo: Op, Texto: o}
	}
	if slices.Contains(rectas, o) {
		return &Nodo{Tipo: ID, Recta: true, Texto: strings.Join(strings.Fields(l.literal()), "")}
	}
	l.anotar(`\` + o)
	return &Nodo{Tipo: Letrero, Texto: `\` + o}
}

func esFuncion(s string) bool {
	return slices.Contains(Datos.Funciones, s) || slices.Contains(Datos.Limites, s)
}

// raiz es \sqrt[índice]{radicando}.
func (l *lector) raiz(hondo int) *Nodo {
	var indice *Nodo
	if l.coge("[") {
		var hs []*Nodo
		for m := l.mira(); m != "]" && !slices.Contains(cierran, m); m = l.mira() {
			hs = append(hs, l.conIndices(l.atomo(hondo+1), hondo+1))
		}
		if !l.coge("]") {
			l.anotar("[")
		}
		indice = recoger(hs)
	}
	return &Nodo{Tipo: Raiz, Hijos: []*Nodo{l.argumento(hondo), indice}}
}

// delimitador es lo que va detrás de \left o \right: un punto es que no hay.
func (l *lector) delimitador() string {
	p := l.pieza()
	if d, ok := Datos.Delimitadores[strings.TrimPrefix(p, `\`)]; ok && strings.HasPrefix(p, `\`) {
		return d
	}
	switch p {
	case ".":
		return ""
	case "(", ")", "[", "]", "|", "/", "⟨", "⟩", "⌊", "⌋", "⌈", "⌉", "‖":
		return p
	}
	l.anotar(`\left` + p)
	return ""
}

func (l *lector) grupo(hondo int) *Nodo {
	n := &Nodo{Tipo: Grupo, Texto: l.delimitador()}
	n.Hijos = []*Nodo{recoger(l.fila(hondo + 1).Hijos)}
	if l.coge(`\right`) {
		n.Cierre = l.delimitador()
	} else {
		l.anotar(`\left`)
	}
	return n
}

// matriz es un entorno de filas y celdas.
func (l *lector) matriz(hondo int) *Nodo {
	entorno := l.literal()
	if _, ok := Datos.Entornos[entorno]; !ok {
		l.anotar(`\begin{` + entorno + "}")
		entorno = "matrix"
	}
	filas := [][]*Nodo{nil}
	for {
		ult := &filas[len(filas)-1]
		*ult = append(*ult, recoger(l.fila(hondo+1).Hijos))
		if l.coge("&") {
			continue
		}
		if !l.coge(`\\`) {
			break
		}
		filas = append(filas, nil)
	}
	if l.coge(`\end`) {
		l.literal()
	} else {
		l.anotar(`\begin{` + entorno + "}")
	}
	if u := filas[len(filas)-1]; len(filas) > 1 && len(u) == 1 && u[0].vacio() {
		filas = filas[:len(filas)-1] // «\\» al final no abre otra fila
	}
	return nuevaMatriz(entorno, filas)
}

// nuevaMatriz iguala las filas a la más larga.
func nuevaMatriz(entorno string, filas [][]*Nodo) *Nodo {
	n := &Nodo{Tipo: Matriz, Texto: entorno}
	for _, f := range filas {
		n.Cols = max(n.Cols, len(f))
	}
	for _, f := range filas {
		for i := range n.Cols {
			c := fila()
			if i < len(f) {
				c = f[i]
			}
			n.Hijos = append(n.Hijos, c)
		}
	}
	return n
}

// literal es lo que hay entre llaves tal cual, con las suyas emparejadas.
func (l *lector) literal() string {
	if !l.coge("{") {
		return ""
	}
	var b strings.Builder
	for abiertas := 1; l.i < len(l.r); l.i++ {
		switch r := l.r[l.i]; {
		case r == '\\' && l.i+1 < len(l.r) && strings.ContainsRune(`{}%$#&_\`, l.r[l.i+1]):
			l.i++
			b.WriteRune(l.r[l.i])
			continue
		case r == '{':
			abiertas++
		case r == '}':
			abiertas--
			if abiertas == 0 {
				l.i++
				return b.String()
			}
		}
		b.WriteRune(l.r[l.i])
	}
	l.anotar("{")
	return b.String()
}

// letras son las variantes que Unicode da a las letras: dónde empiezan las mayúsculas, las minúsculas
// y las cifras, y las que se quedaron en su sitio de antes.
var letras = map[string]struct {
	mayus, minus, cifras rune
	aparte               map[rune]rune
}{
	"mathbf":   {'𝐀', '𝐚', '𝟎', nil},
	"mathbb":   {'𝔸', '𝕒', '𝟘', map[rune]rune{'C': 'ℂ', 'H': 'ℍ', 'N': 'ℕ', 'P': 'ℙ', 'Q': 'ℚ', 'R': 'ℝ', 'Z': 'ℤ'}},
	"mathcal":  {'𝒜', '𝒶', 0, map[rune]rune{'B': 'ℬ', 'E': 'ℰ', 'F': 'ℱ', 'H': 'ℋ', 'I': 'ℐ', 'L': 'ℒ', 'M': 'ℳ', 'R': 'ℛ', 'e': 'ℯ', 'g': 'ℊ', 'o': 'ℴ'}},
	"mathfrak": {'𝔄', '𝔞', 0, map[rune]rune{'C': 'ℭ', 'H': 'ℌ', 'I': 'ℑ', 'R': 'ℜ', 'Z': 'ℨ'}},
}

// variantes son las órdenes de variante, en su orden.
var variantes = []string{"mathbf", "mathbb", "mathcal", "mathfrak"}

// enVariante es la letra r en una variante, o r si no la tiene.
func enVariante(o string, r rune) rune {
	v := letras[o]
	if a, ok := v.aparte[r]; ok {
		return a
	}
	switch {
	case r >= 'A' && r <= 'Z':
		return v.mayus + r - 'A'
	case r >= 'a' && r <= 'z':
		return v.minus + r - 'a'
	case r >= '0' && r <= '9' && v.cifras != 0:
		return v.cifras + r - '0'
	}
	return r
}

// deVariante es la variante y la letra corriente de un carácter, o "".
func deVariante(r rune) (string, rune) {
	if r < 'ℂ' {
		return "", r
	}
	for _, o := range variantes {
		for c := '0'; c <= 'z'; c++ {
			if v := enVariante(o, c); v == r && v != c {
				return o, c
			}
		}
	}
	return "", r
}

// enLetra pone en una variante las letras y los números de un nodo.
func enLetra(o string, n *Nodo) *Nodo {
	if n == nil {
		return nil
	}
	c := *n
	if n.Tipo == ID || n.Tipo == Num {
		c.Texto = strings.Map(func(r rune) rune { return enVariante(o, r) }, n.Texto)
		c.Recta = c.Recta || n.Tipo == ID
	}
	c.Hijos = make([]*Nodo, len(n.Hijos))
	for i, h := range n.Hijos {
		c.Hijos[i] = enLetra(o, h)
	}
	if c.Tipo == Num && c.Texto != n.Texto {
		c.Tipo, c.Recta = ID, true
	}
	return &c
}

// ---- de vuelta a LaTeX ----

// LaTeX es la ecuación escrita: Leer la vuelve a dar igual.
func (n *Nodo) LaTeX() string {
	var e escritor
	e.nodo(n)
	return strings.TrimSpace(e.b.String())
}

type escritor struct {
	b    strings.Builder
	pega bool // lo último es una orden: una letra detrás se le pegaría
}

func (e *escritor) pon(s string) {
	if strings.HasSuffix(e.b.String(), " ") {
		s = strings.TrimLeft(s, " ")
	}
	if s == "" {
		return
	}
	if e.pega && esLetraDeOrden(inicial(s)) {
		e.b.WriteByte(' ')
	}
	e.b.WriteString(s)
	r := []rune(s)
	i := len(r) - 1
	for i >= 0 && esLetraDeOrden(r[i]) {
		i--
	}
	e.pega = i >= 0 && i < len(r)-1 && r[i] == '\\'
}

func (e *escritor) entre(n *Nodo) {
	e.pon("{")
	e.nodo(n)
	e.pon("}")
}

func (e *escritor) simbolo(s string) {
	if o, ok := nombres[s]; ok {
		e.pon(`\` + o)
		return
	}
	switch s {
	case "{", "}", "%", "$", "#", "&", "_":
		e.pon(`\` + s)
	case "‖":
		e.pon(`\|`)
	case "⟨", "⟩", "⌊", "⌋", "⌈", "⌉":
		for _, o := range []string{"langle", "rangle", "lfloor", "rfloor", "lceil", "rceil"} {
			if Datos.Delimitadores[o] == s {
				e.pon(`\` + o)
			}
		}
	default:
		e.pon(s)
	}
}

//nolint:gocyclo // una rama por clase de nodo: la ramificación ES la tabla
func (e *escritor) nodo(n *Nodo) {
	if n == nil {
		return
	}
	switch n.Tipo {
	case Fila:
		for _, h := range n.Hijos {
			e.nodo(h)
		}
	case ID:
		e.id(n)
	case Num:
		e.pon(n.Texto)
	case Nario:
		e.simbolo(n.Texto)
	case Op:
		if binarios[n.Texto] || relacion[n.Texto] {
			e.pon(" ")
			e.simbolo(n.Texto)
			e.pon(" ")
			return
		}
		e.simbolo(n.Texto)
	case Letrero:
		e.pon(`\text{` + escaparLlaves.Replace(n.Texto) + "}")
	case Espacio:
		e.pon(`\` + ordenEspacio(n.Ancho))
	case Funcion:
		if !esFuncion(n.Texto) {
			e.pon(`\operatorname{` + escaparLlaves.Replace(n.Texto) + "}")
			return
		}
		e.pon(`\` + n.Texto)
	case Fraccion:
		e.pon(map[bool]string{false: `\frac`, true: `\binom`}[n.SinRaya])
		e.entre(n.hijo(0))
		e.entre(n.hijo(1))
	case Raiz:
		e.pon(`\sqrt`)
		if i := n.hijo(1); i != nil {
			e.pon("[")
			e.nodo(i)
			e.pon("]")
		}
		e.entre(n.hijo(0))
	case Indices:
		e.indices(n)
	case Grupo:
		e.pon(`\left`)
		e.delimitador(n.Texto)
		e.pon(" ")
		e.nodo(n.hijo(0))
		e.pon(` \right`)
		e.delimitador(n.Cierre)
	case Matriz:
		e.matriz(n)
	case Acento:
		for _, a := range Datos.Acentos {
			if a[1] == n.Texto {
				e.pon(`\` + a[0])
			}
		}
		e.entre(n.hijo(0))
	case Raya:
		e.pon(`\` + n.Texto)
		e.entre(n.hijo(0))
	}
}

func (e *escritor) id(n *Nodo) {
	if v, _ := deVariante(inicial(n.Texto)); v != "" {
		e.pon(`\` + v + "{" + strings.Map(func(r rune) rune { _, c := deVariante(r); return c }, n.Texto) + "}")
		return
	}
	if n.Recta {
		e.pon(`\mathrm{` + n.Texto + "}")
		return
	}
	e.simbolo(n.Texto)
}

func (e *escritor) delimitador(d string) {
	if d == "" {
		d = "."
	}
	e.simbolo(d)
}

// indices escribe la base entre llaves si es más de una pieza.
func (e *escritor) indices(n *Nodo) {
	if b := n.hijo(0); b.vacio() || b.Tipo == Fila || b.Tipo == Indices {
		e.entre(b)
	} else {
		e.nodo(b)
	}
	for i, signo := range []string{"_", "^"} {
		if h := n.hijo(i + 1); h != nil {
			e.pon(signo)
			e.entre(h)
		}
	}
	if b := n.hijo(0); b != nil && (b.Tipo == Nario || b.Tipo == Funcion) {
		e.pon(" ")
	}
}

func (e *escritor) matriz(n *Nodo) {
	e.pon(`\begin{` + n.Texto + "} ")
	for i, c := range n.Hijos {
		switch {
		case i == 0:
		case i%n.Cols == 0:
			e.pon(` \\ `)
		default:
			e.pon(" & ")
		}
		e.nodo(c)
	}
	e.pon(` \end{` + n.Texto + "}")
}

var escaparLlaves = strings.NewReplacer(`\`, `\\`, "{", `\{`, "}", `\}`)

// ordenEspacio es la orden del espacio más parecido.
func ordenEspacio(em float64) string {
	mejor, dist := ",", 9.0
	for _, o := range []string{"!", ",", ":", ";", " ", "quad", "qquad"} {
		if d := max(espacios[o]-em, em-espacios[o]); d < dist {
			mejor, dist = o, d
		}
	}
	return mejor
}
