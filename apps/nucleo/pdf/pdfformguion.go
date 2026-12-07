// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Los cálculos ESCRITOS A MANO de un formulario.
//
// Además de lo que Acrobat genera desde sus diálogos (pdfformcalculo.go), muchos
// impresos calculan con cuatro líneas propias:
//
//	var uds = this.getField("uds").value;
//	var precio = Number(this.getField("precio").value);
//	if (uds > 0) event.value = uds * precio; else event.value = "";
//
// Esto NO es un motor de JavaScript ni quiere serlo. Es un evaluador de ese
// subconjunto —variables, if, bucles, aritmética, comparaciones, leer campos y
// asignar event.value— con dos propiedades que un motor entero no da gratis:
//
//   - NO PUEDE HACER NADA más que calcular: no hay objetos, ni funciones propias,
//     ni acceso a nada que no sea el valor de un campo. No hay «sandbox» que
//     vigilar porque no hay de qué escaparse.
//   - ESTÁ ACOTADO por construcción: un tope de pasos y otro de tamaño de cadena.
//     Un guion hostil se queda sin pasos; no hay bucle que cuelgue el servicio.
//
// Lo que se sale del subconjunto no se interpreta a medias: el guion entero se da
// por no reconocido y el campo conserva su valor, igual que antes.
package pdf

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

const (
	maxPasosGuion  = 50_000
	maxCadenaGuion = 4096
	maxFondoGuion  = 64
	maxFichasGuion = 20_000
)

var errGuion = errors.New("pdf: guion de cálculo no reconocido")

// --- Fichas ------------------------------------------------------------------

type fichaGuion struct {
	clase byte // 'n' número, 's' cadena, 'i' identificador, 'p' puntuación, 0 fin
	texto string
	num   float64
}

var puntuacionGuion = []string{
	"===", "!==", "==", "!=", "<=", ">=", "&&", "||", "++", "--", "+=", "-=", "*=", "/=",
	"+", "-", "*", "/", "%", "<", ">", "=", "!", "(", ")", "{", "}", ";", ",", ".", "?", ":",
}

func esLetraGuion(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func esCifra(c byte) bool { return c >= '0' && c <= '9' }

func fichasDeGuion(s string) ([]fichaGuion, error) {
	var out []fichaGuion
	for i := 0; i < len(s); {
		if len(out) > maxFichasGuion {
			return nil, errGuion
		}
		if salto := blancoDeGuion(s[i:]); salto != 0 {
			if salto < 0 {
				return nil, errGuion
			}
			i += salto
			continue
		}
		ficha, largo, ok := fichaDeGuion(s, i)
		if !ok {
			return nil, errGuion
		}
		out = append(out, ficha)
		i += largo
	}
	return append(out, fichaGuion{}), nil
}

// blancoDeGuion dice cuánto ocupa el espacio o el comentario con el que empieza
// s: 0 si no empieza por ninguno y -1 si es un comentario sin cerrar.
func blancoDeGuion(s string) int {
	switch {
	case s[0] == ' ' || s[0] == '\t' || s[0] == '\r' || s[0] == '\n':
		return 1
	case strings.HasPrefix(s, "//"):
		if fin := strings.IndexByte(s, '\n'); fin >= 0 {
			return fin
		}
		return len(s)
	case strings.HasPrefix(s, "/*"):
		if fin := strings.Index(s[2:], "*/"); fin >= 0 {
			return fin + 4
		}
		return -1
	}
	return 0
}

// fichaDeGuion lee la ficha que empieza en s[i] y dice cuánto ocupa.
func fichaDeGuion(s string, i int) (fichaGuion, int, bool) {
	c := s[i]
	switch {
	case esCifra(c) || (c == '.' && i+1 < len(s) && esCifra(s[i+1])):
		j := i
		for j < len(s) && (esCifra(s[j]) || s[j] == '.') {
			j++
		}
		v, err := strconv.ParseFloat(s[i:j], 64)
		return fichaGuion{clase: 'n', num: v}, j - i, err == nil
	case c == '"' || c == '\'':
		texto, fin, ok := cadenaDeGuion(s, i)
		return fichaGuion{clase: 's', texto: texto}, fin - i, ok
	case esLetraGuion(c):
		j := i
		for j < len(s) && (esLetraGuion(s[j]) || esCifra(s[j])) {
			j++
		}
		return fichaGuion{clase: 'i', texto: s[i:j]}, j - i, true
	}
	for _, p := range puntuacionGuion {
		if strings.HasPrefix(s[i:], p) {
			return fichaGuion{clase: 'p', texto: p}, len(p), true
		}
	}
	return fichaGuion{}, 0, false
}

// cadenaDeGuion lee un literal entre comillas desde s[i] y devuelve dónde acaba.
func cadenaDeGuion(s string, i int) (string, int, bool) {
	comilla := s[i]
	var sb strings.Builder
	for j := i + 1; j < len(s); j++ {
		switch c := s[j]; {
		case c == comilla:
			return sb.String(), j + 1, true
		case c == '\n':
			return "", 0, false
		case c == '\\' && j+1 < len(s):
			j++
			switch s[j] {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case 'u', 'x':
				return "", 0, false // no hace falta para un nombre de campo; no se adivina
			default:
				sb.WriteByte(s[j])
			}
		default:
			sb.WriteByte(c)
		}
	}
	return "", 0, false
}

// --- Árbol -------------------------------------------------------------------

// nodoGuion es una pieza del guion ya entendida. `clase` dice cuál:
//
//	num, cad, id            literales e identificadores
//	un (op, a)  bin (op, a, b)  ter (a, b, c)
//	asig (op, destino, valor)   inc (op, destino; s="pre"|"post")
//	miembro (a, s=nombre)   llamada (a=quién, hijos[1:]=argumentos)
//	bloque, si (cond, entonces, sino), mientras (cond, cuerpo),
//	para (inicio, cond, paso, cuerpo), vars (pares id/valor), nada
type nodoGuion struct {
	clase string
	op, s string
	n     float64
	hijos []*nodoGuion
}

type analizadorGuion struct {
	f []fichaGuion
	i int
}

func (a *analizadorGuion) mira() fichaGuion { return a.f[a.i] }

func (a *analizadorGuion) es(p string) bool {
	return a.f[a.i].clase == 'p' && a.f[a.i].texto == p
}

func (a *analizadorGuion) palabra(p string) bool {
	return a.f[a.i].clase == 'i' && a.f[a.i].texto == p
}

func (a *analizadorGuion) come(p string) bool {
	if a.es(p) {
		a.i++
		return true
	}
	return false
}

func (a *analizadorGuion) exige(p string) error {
	if !a.come(p) {
		return errGuion
	}
	return nil
}

// analizarGuion entiende el guion entero o no entiende nada.
func analizarGuion(codigo string) (*nodoGuion, error) {
	if len(codigo) > maxCodigoJSCampo {
		return nil, errGuion
	}
	fichas, err := fichasDeGuion(codigo)
	if err != nil {
		return nil, err
	}
	a := &analizadorGuion{f: fichas}
	raiz := &nodoGuion{clase: "bloque"}
	for a.mira().clase != 0 {
		s, err := a.sentencia(0)
		if err != nil {
			return nil, err
		}
		raiz.hijos = append(raiz.hijos, s)
	}
	if !soloCalcula(raiz, 0) {
		return nil, errGuion
	}
	return raiz, nil
}

// funcionesDeGuion es TODO lo que un guion puede llamar.
var funcionesDeGuion = map[string]bool{
	"this.getField": true, "getField": true, "Number": true, "AFMakeNumber": true, "parseFloat": true,
	"parseInt": true, "String": true, "isNaN": true, "Math.round": true, "Math.floor": true, "Math.ceil": true,
	"Math.abs": true, "Math.sqrt": true, "Math.pow": true, "Math.min": true, "Math.max": true,
}

// soloCalcula comprueba, SIN ejecutar, que el guion no llama a nada de fuera de
// la lista ni nombra this, app o event más que para lo previsto. Es lo que hace
// que «app.alert(...); event.value = 1» no se dé por un cálculo que sepamos hacer.
func soloCalcula(n *nodoGuion, prof int) bool {
	if prof > 4*maxFondoGuion {
		return false
	}
	resto := n.hijos
	switch n.clase {
	case "id":
		switch n.s {
		case "this", "app", "event", "Math", "util", "console", "global", "eval":
			return false
		}
	case "miembro":
		if esValorDelEvento(n) {
			return true
		}
	case "llamada":
		quien := n.hijos[0]
		switch {
		case funcionesDeGuion[rutaDeGuion(quien)]:
			resto = n.hijos[1:]
		case quien.clase == "miembro" && (quien.s == "toFixed" || quien.s == "toString"):
			resto = append([]*nodoGuion{quien.hijos[0]}, n.hijos[1:]...)
		default:
			return false
		}
	}
	for _, h := range resto {
		if !soloCalcula(h, prof+1) {
			return false
		}
	}
	return true
}

func (a *analizadorGuion) sentencia(prof int) (*nodoGuion, error) {
	if prof > maxFondoGuion {
		return nil, errGuion
	}
	switch {
	case a.come(";"):
		return &nodoGuion{clase: "nada"}, nil
	case a.come("{"):
		b := &nodoGuion{clase: "bloque"}
		for !a.come("}") {
			if a.mira().clase == 0 {
				return nil, errGuion
			}
			s, err := a.sentencia(prof + 1)
			if err != nil {
				return nil, err
			}
			b.hijos = append(b.hijos, s)
		}
		return b, nil
	case a.palabra("var") || a.palabra("let") || a.palabra("const"):
		a.i++
		n, err := a.declaracion(prof)
		a.come(";")
		return n, err
	case a.palabra("if"):
		a.i++
		return a.condicional(prof)
	case a.palabra("while"):
		a.i++
		cond, err := a.entreParentesis(prof)
		if err != nil {
			return nil, err
		}
		cuerpo, err := a.sentencia(prof + 1)
		return &nodoGuion{clase: "mientras", hijos: []*nodoGuion{cond, cuerpo}}, err
	case a.palabra("for"):
		a.i++
		return a.bucle(prof)
	}
	e, err := a.expresion(prof + 1)
	a.come(";")
	return e, err
}

func (a *analizadorGuion) entreParentesis(prof int) (*nodoGuion, error) {
	if err := a.exige("("); err != nil {
		return nil, err
	}
	e, err := a.expresion(prof + 1)
	if err != nil {
		return nil, err
	}
	return e, a.exige(")")
}

func (a *analizadorGuion) declaracion(prof int) (*nodoGuion, error) {
	n := &nodoGuion{clase: "vars"}
	for {
		id := a.mira()
		if id.clase != 'i' || palabraReservada(id.texto) {
			return nil, errGuion
		}
		a.i++
		valor := &nodoGuion{clase: "nada"}
		if a.come("=") {
			var err error
			if valor, err = a.asignacion(prof + 1); err != nil {
				return nil, err
			}
		}
		n.hijos = append(n.hijos, &nodoGuion{clase: "id", s: id.texto}, valor)
		if !a.come(",") {
			return n, nil
		}
	}
}

func (a *analizadorGuion) condicional(prof int) (*nodoGuion, error) {
	cond, err := a.entreParentesis(prof)
	if err != nil {
		return nil, err
	}
	entonces, err := a.sentencia(prof + 1)
	if err != nil {
		return nil, err
	}
	sino := &nodoGuion{clase: "nada"}
	if a.palabra("else") {
		a.i++
		if sino, err = a.sentencia(prof + 1); err != nil {
			return nil, err
		}
	}
	return &nodoGuion{clase: "si", hijos: []*nodoGuion{cond, entonces, sino}}, nil
}

func (a *analizadorGuion) bucle(prof int) (*nodoGuion, error) {
	if err := a.exige("("); err != nil {
		return nil, err
	}
	partes := make([]*nodoGuion, 0, 4)
	for k, cierre := range []string{";", ";", ")"} {
		parte := &nodoGuion{clase: "nada"}
		if !a.es(cierre) {
			var err error
			if k == 0 && (a.palabra("var") || a.palabra("let")) {
				a.i++
				parte, err = a.declaracion(prof)
			} else {
				parte, err = a.expresion(prof + 1)
			}
			if err != nil {
				return nil, err
			}
		}
		if err := a.exige(cierre); err != nil {
			return nil, err
		}
		partes = append(partes, parte)
	}
	cuerpo, err := a.sentencia(prof + 1)
	return &nodoGuion{clase: "para", hijos: append(partes, cuerpo)}, err
}

// palabraReservada son las palabras de JavaScript que aquí no significan nada:
// verlas es salirse del subconjunto.
func palabraReservada(s string) bool {
	switch s {
	case "var", "let", "const", "if", "else", "for", "while", "do", "function", "return", "new", "delete",
		"typeof", "instanceof", "in", "of", "switch", "case", "default", "break", "continue", "try", "catch",
		"finally", "throw", "void", "with", "class", "yield", "async", "await", "import", "export":
		return true
	}
	return false
}

func (a *analizadorGuion) expresion(prof int) (*nodoGuion, error) { return a.asignacion(prof) }

func (a *analizadorGuion) asignacion(prof int) (*nodoGuion, error) {
	if prof > maxFondoGuion {
		return nil, errGuion
	}
	izq, err := a.ternario(prof + 1)
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"=", "+=", "-=", "*=", "/="} {
		if a.come(op) {
			if !esDestino(izq) {
				return nil, errGuion
			}
			der, err := a.asignacion(prof + 1)
			return &nodoGuion{clase: "asig", op: op, hijos: []*nodoGuion{izq, der}}, err
		}
	}
	return izq, nil
}

// esDestino: solo se asigna a una variable o a event.value.
func esDestino(n *nodoGuion) bool {
	return n.clase == "id" || esValorDelEvento(n)
}

func esValorDelEvento(n *nodoGuion) bool {
	return n.clase == "miembro" && n.s == "value" && n.hijos[0].clase == "id" && n.hijos[0].s == "event"
}

func (a *analizadorGuion) ternario(prof int) (*nodoGuion, error) {
	cond, err := a.binario(prof+1, 0)
	if err != nil || !a.come("?") {
		return cond, err
	}
	si, err := a.asignacion(prof + 1)
	if err != nil {
		return nil, err
	}
	if err := a.exige(":"); err != nil {
		return nil, err
	}
	no, err := a.asignacion(prof + 1)
	return &nodoGuion{clase: "ter", hijos: []*nodoGuion{cond, si, no}}, err
}

// nivelesGuion son los operadores binarios, del que menos ata al que más.
var nivelesGuion = [][]string{
	{"||"}, {"&&"}, {"===", "!==", "==", "!="}, {"<=", ">=", "<", ">"}, {"+", "-"}, {"*", "/", "%"},
}

func (a *analizadorGuion) binario(prof, nivel int) (*nodoGuion, error) {
	if nivel == len(nivelesGuion) {
		return a.unario(prof)
	}
	izq, err := a.binario(prof, nivel+1)
	for err == nil {
		op := ""
		for _, o := range nivelesGuion[nivel] {
			if a.come(o) {
				op = o
				break
			}
		}
		if op == "" {
			break
		}
		var der *nodoGuion
		der, err = a.binario(prof, nivel+1)
		izq = &nodoGuion{clase: "bin", op: op, hijos: []*nodoGuion{izq, der}}
	}
	return izq, err
}

func (a *analizadorGuion) unario(prof int) (*nodoGuion, error) {
	if prof > maxFondoGuion {
		return nil, errGuion
	}
	for _, op := range []string{"-", "+", "!"} {
		if a.come(op) {
			x, err := a.unario(prof + 1)
			return &nodoGuion{clase: "un", op: op, hijos: []*nodoGuion{x}}, err
		}
	}
	for _, op := range []string{"++", "--"} {
		if a.come(op) {
			x, err := a.unario(prof + 1)
			if err == nil && x.clase != "id" {
				err = errGuion
			}
			return &nodoGuion{clase: "inc", op: op, s: "pre", hijos: []*nodoGuion{x}}, err
		}
	}
	x, err := a.sufijos(prof + 1)
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"++", "--"} {
		if a.come(op) {
			if x.clase != "id" {
				return nil, errGuion
			}
			return &nodoGuion{clase: "inc", op: op, s: "post", hijos: []*nodoGuion{x}}, nil
		}
	}
	return x, nil
}

func (a *analizadorGuion) sufijos(prof int) (*nodoGuion, error) {
	x, err := a.primario(prof)
	for err == nil {
		switch {
		case a.come("."):
			id := a.mira()
			if id.clase != 'i' {
				return nil, errGuion
			}
			a.i++
			x = &nodoGuion{clase: "miembro", s: id.texto, hijos: []*nodoGuion{x}}
		case a.come("("):
			llamada := &nodoGuion{clase: "llamada", hijos: []*nodoGuion{x}}
			for !a.come(")") {
				if len(llamada.hijos) > 1 {
					if err := a.exige(","); err != nil {
						return nil, err
					}
				}
				arg, err := a.asignacion(prof + 1)
				if err != nil {
					return nil, err
				}
				llamada.hijos = append(llamada.hijos, arg)
			}
			x = llamada
		default:
			return x, nil
		}
	}
	return x, err
}

func (a *analizadorGuion) primario(prof int) (*nodoGuion, error) {
	f := a.mira()
	if f.clase == 0 {
		return nil, errGuion // el guion se acaba a media expresión; la ficha de fin no se consume
	}
	a.i++
	switch {
	case f.clase == 'n':
		return &nodoGuion{clase: "num", n: f.num}, nil
	case f.clase == 's':
		return &nodoGuion{clase: "cad", s: f.texto}, nil
	case f.clase == 'i' && !palabraReservada(f.texto):
		return &nodoGuion{clase: "id", s: f.texto}, nil
	case f.clase == 'p' && f.texto == "(":
		e, err := a.expresion(prof + 1)
		if err != nil {
			return nil, err
		}
		return e, a.exige(")")
	}
	return nil, errGuion
}

// --- Evaluación --------------------------------------------------------------

// campoDeGuion es lo que devuelve getField: solo sirve para pedirle su valor.
type campoDeGuion struct{ nombre string }

type maquinaGuion struct {
	pasos     int
	variables map[string]any
	// valorDe da el valor de un campo, y falso si no existe.
	valorDe func(nombre string) (string, bool)
	// propio es event.value: entra con el valor del campo y sale con el calculado.
	propio   any
	asignado bool
}

// valorDeCampoJS es field.value: un número si lo parece, y si no la cadena.
func valorDeCampoJS(s string) any {
	if v, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && strings.TrimSpace(s) != "" {
		return v
	}
	return s
}

func aNumero(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case bool:
		if x {
			return 1
		}
		return 0
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return 0
		}
		if n, err := strconv.ParseFloat(s, 64); err == nil {
			return n
		}
		return math.NaN()
	case nil:
		return 0
	}
	return math.NaN()
}

func aCadena(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		switch {
		case math.IsNaN(x):
			return "NaN"
		case math.IsInf(x, 0):
			return "Infinity"
		case x == 0:
			return "0"
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return ""
}

func aBooleano(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0 && !math.IsNaN(x)
	case string:
		return x != ""
	}
	return false
}

func (m *maquinaGuion) paso() error {
	m.pasos++
	if m.pasos > maxPasosGuion {
		return errGuion
	}
	return nil
}

func (m *maquinaGuion) ejecutar(n *nodoGuion) error {
	if err := m.paso(); err != nil {
		return err
	}
	switch n.clase {
	case "nada":
	case "bloque":
		for _, h := range n.hijos {
			if err := m.ejecutar(h); err != nil {
				return err
			}
		}
	case "vars":
		for i := 0; i+1 < len(n.hijos); i += 2 {
			var v any
			if n.hijos[i+1].clase != "nada" {
				var err error
				if v, err = m.valor(n.hijos[i+1]); err != nil {
					return err
				}
			}
			m.variables[n.hijos[i].s] = v
		}
	case "si":
		cond, err := m.valor(n.hijos[0])
		if err != nil {
			return err
		}
		if aBooleano(cond) {
			return m.ejecutar(n.hijos[1])
		}
		return m.ejecutar(n.hijos[2])
	case "mientras", "para":
		return m.bucle(n)
	default:
		_, err := m.valor(n)
		return err
	}
	return nil
}

func (m *maquinaGuion) bucle(n *nodoGuion) error {
	cond, cuerpo := n.hijos[0], n.hijos[1]
	paso := &nodoGuion{clase: "nada"}
	if n.clase == "para" {
		if err := m.ejecutar(n.hijos[0]); err != nil {
			return err
		}
		cond, paso, cuerpo = n.hijos[1], n.hijos[2], n.hijos[3]
	}
	for {
		if cond.clase != "nada" {
			v, err := m.valor(cond)
			if err != nil {
				return err
			}
			if !aBooleano(v) {
				return nil
			}
		}
		if err := m.ejecutar(cuerpo); err != nil {
			return err
		}
		if err := m.ejecutar(paso); err != nil { // sin condición, lo paran los pasos
			return err
		}
	}
}

func (m *maquinaGuion) valor(n *nodoGuion) (any, error) {
	if err := m.paso(); err != nil {
		return nil, err
	}
	switch n.clase {
	case "num":
		return n.n, nil
	case "cad":
		return n.s, nil
	case "id":
		return m.identificador(n.s)
	case "un":
		x, err := m.valor(n.hijos[0])
		if err != nil {
			return nil, err
		}
		switch n.op {
		case "-":
			return -aNumero(x), nil
		case "+":
			return aNumero(x), nil
		}
		return !aBooleano(x), nil
	case "ter":
		cond, err := m.valor(n.hijos[0])
		if err != nil {
			return nil, err
		}
		if aBooleano(cond) {
			return m.valor(n.hijos[1])
		}
		return m.valor(n.hijos[2])
	case "bin":
		return m.binario(n)
	case "asig":
		return m.asignar(n)
	case "inc":
		return m.incrementar(n)
	case "miembro":
		return m.miembro(n)
	case "llamada":
		return m.llamar(n)
	}
	return nil, errGuion
}

func (m *maquinaGuion) identificador(nombre string) (any, error) {
	switch nombre {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null", "undefined":
		return nil, nil //nolint:nilnil // el valor nulo del guion ES nil; no es una ausencia de resultado
	case "NaN":
		return math.NaN(), nil
	}
	if v, hay := m.variables[nombre]; hay {
		return v, nil
	}
	return nil, errGuion // ni this, ni app, ni nada que no se haya declarado
}

func (m *maquinaGuion) binario(n *nodoGuion) (any, error) {
	a, err := m.valor(n.hijos[0])
	if err != nil {
		return nil, err
	}
	// Los lógicos cortan: el lado derecho no se evalúa si no hace falta.
	switch n.op {
	case "&&":
		if !aBooleano(a) {
			return a, nil
		}
		return m.valor(n.hijos[1])
	case "||":
		if aBooleano(a) {
			return a, nil
		}
		return m.valor(n.hijos[1])
	}
	b, err := m.valor(n.hijos[1])
	if err != nil {
		return nil, err
	}
	if _, es := a.(campoDeGuion); es {
		return nil, errGuion
	}
	if _, es := b.(campoDeGuion); es {
		return nil, errGuion
	}
	return operarGuion(n.op, a, b)
}

func operarGuion(op string, a, b any) (any, error) {
	_, aEsCadena := a.(string)
	_, bEsCadena := b.(string)
	switch op {
	case "+":
		if aEsCadena || bEsCadena {
			junta := aCadena(a) + aCadena(b)
			if len(junta) > maxCadenaGuion {
				return nil, errGuion
			}
			return junta, nil
		}
		return aNumero(a) + aNumero(b), nil
	case "-":
		return aNumero(a) - aNumero(b), nil
	case "*":
		return aNumero(a) * aNumero(b), nil
	case "/":
		return aNumero(a) / aNumero(b), nil
	case "%":
		return math.Mod(aNumero(a), aNumero(b)), nil
	case "===", "!==":
		iguales := a == b // misma clase y mismo valor; NaN no es igual a nada
		return iguales == (op == "==="), nil
	case "==", "!=":
		return igualesEnGuion(a, b) == (op == "=="), nil
	}
	return compararGuion(op, a, b)
}

// igualesEnGuion es el == laxo: dos cadenas como cadenas, nulo solo con nulo y
// lo demás como números.
func igualesEnGuion(a, b any) bool {
	sa, aEsCadena := a.(string)
	sb, bEsCadena := b.(string)
	switch {
	case aEsCadena && bEsCadena:
		return sa == sb
	case a == nil || b == nil:
		return a == nil && b == nil
	}
	return aNumero(a) == aNumero(b)
}

// compararGuion son los relacionales: dos cadenas se comparan como cadenas; lo
// demás, como números, y con un NaN de por medio nada es cierto.
func compararGuion(op string, a, b any) (any, error) {
	sa, aEsCadena := a.(string)
	sb, bEsCadena := b.(string)
	menor, igual := aNumero(a) < aNumero(b), aNumero(a) == aNumero(b)
	if aEsCadena && bEsCadena {
		menor, igual = sa < sb, sa == sb
	} else if math.IsNaN(aNumero(a)) || math.IsNaN(aNumero(b)) {
		return false, nil
	}
	switch op {
	case "<":
		return menor, nil
	case "<=":
		return menor || igual, nil
	case ">":
		return !menor && !igual, nil
	case ">=":
		return !menor, nil
	}
	return nil, errGuion
}

func (m *maquinaGuion) asignar(n *nodoGuion) (any, error) {
	destino := n.hijos[0]
	v, err := m.valor(n.hijos[1])
	if err != nil {
		return nil, err
	}
	if _, es := v.(campoDeGuion); es {
		return nil, errGuion
	}
	if n.op != "=" {
		actual, err := m.valor(destino)
		if err != nil {
			return nil, err
		}
		if v, err = operarGuion(strings.TrimSuffix(n.op, "="), actual, v); err != nil {
			return nil, err
		}
	}
	if esValorDelEvento(destino) {
		m.propio, m.asignado = v, true
		return v, nil
	}
	if _, declarada := m.variables[destino.s]; !declarada && len(m.variables) >= 256 {
		return nil, errGuion
	}
	m.variables[destino.s] = v
	return v, nil
}

func (m *maquinaGuion) incrementar(n *nodoGuion) (any, error) {
	nombre := n.hijos[0].s
	actual, hay := m.variables[nombre]
	if !hay {
		return nil, errGuion
	}
	antes := aNumero(actual)
	despues := antes + 1
	if n.op == "--" {
		despues = antes - 1
	}
	m.variables[nombre] = despues
	if n.s == "pre" {
		return despues, nil
	}
	return antes, nil
}

func (m *maquinaGuion) miembro(n *nodoGuion) (any, error) {
	if esValorDelEvento(n) {
		return m.propio, nil
	}
	x, err := m.valor(n.hijos[0])
	if err != nil {
		return nil, err
	}
	switch v := x.(type) {
	case campoDeGuion:
		s, hay := m.valorDe(v.nombre)
		if !hay {
			return nil, errGuion
		}
		switch n.s {
		case "value":
			return valorDeCampoJS(s), nil
		case "valueAsString":
			return s, nil
		}
	case string:
		if n.s == "length" {
			return float64(len([]rune(v))), nil
		}
	}
	return nil, errGuion
}

// rutaDeGuion es el nombre con puntos de lo que se llama: «this.getField»,
// «Math.round». "" si no es una cadena de identificadores.
func rutaDeGuion(n *nodoGuion) string {
	switch n.clase {
	case "id":
		return n.s
	case "miembro":
		if base := rutaDeGuion(n.hijos[0]); base != "" {
			return base + "." + n.s
		}
	}
	return ""
}

// matematicasDeGuion son las funciones de un argumento numérico.
var matematicasDeGuion = map[string]func(float64) float64{
	"Number": func(x float64) float64 { return x }, "AFMakeNumber": func(x float64) float64 { return x },
	"Math.round": func(x float64) float64 { return math.Floor(x + 0.5) },
	"Math.floor": math.Floor, "Math.ceil": math.Ceil, "Math.abs": math.Abs, "Math.sqrt": math.Sqrt,
}

func (m *maquinaGuion) llamar(n *nodoGuion) (any, error) {
	args := make([]any, 0, len(n.hijos)-1)
	for _, h := range n.hijos[1:] {
		v, err := m.valor(h)
		if err != nil {
			return nil, err
		}
		if _, es := v.(campoDeGuion); es {
			return nil, errGuion
		}
		args = append(args, v)
	}
	num := func(i int) float64 {
		if i < len(args) {
			return aNumero(args[i])
		}
		return math.NaN()
	}
	ruta := rutaDeGuion(n.hijos[0])
	if f, hay := matematicasDeGuion[ruta]; hay {
		return f(num(0)), nil
	}
	switch ruta {
	case "this.getField", "getField":
		if nombre, ok := args0(args).(string); ok && len(args) == 1 {
			return campoDeGuion{nombre: nombre}, nil
		}
		return nil, errGuion
	case "parseFloat":
		return aNumero(aCadena(args0(args))), nil
	case "parseInt":
		return math.Trunc(aNumero(aCadena(args0(args)))), nil
	case "String":
		return aCadena(args0(args)), nil
	case "isNaN":
		return math.IsNaN(num(0)), nil
	case "Math.pow":
		return math.Pow(num(0), num(1)), nil
	case "Math.min", "Math.max":
		if len(args) == 0 {
			return nil, errGuion
		}
		r := num(0)
		for i := range args {
			if ruta == "Math.min" {
				r = math.Min(r, num(i))
			} else {
				r = math.Max(r, num(i))
			}
		}
		return r, nil
	}
	return m.metodo(n.hijos[0], args)
}

func args0(args []any) any {
	if len(args) == 0 {
		return nil
	}
	return args[0]
}

// metodo son los dos métodos de valor que se usan al calcular: toFixed y toString.
func (m *maquinaGuion) metodo(quien *nodoGuion, args []any) (any, error) {
	if quien.clase != "miembro" {
		return nil, errGuion
	}
	x, err := m.valor(quien.hijos[0])
	if err != nil {
		return nil, err
	}
	switch quien.s {
	case "toFixed":
		v, esNumero := x.(float64)
		dec := 0.0
		if len(args) > 0 {
			dec = aNumero(args[0])
		}
		if !esNumero || math.IsNaN(v) || math.IsInf(v, 0) || dec < 0 || dec > 20 || dec != math.Trunc(dec) {
			return nil, errGuion
		}
		escala := math.Pow(10, dec)
		return strconv.FormatFloat(math.Round(v*escala)/escala, 'f', int(dec), 64), nil
	case "toString":
		if _, es := x.(campoDeGuion); !es && len(args) == 0 {
			return aCadena(x), nil
		}
	}
	return nil, errGuion
}

// calcularConGuion ejecuta un cálculo escrito a mano. Falso si el guion se sale
// del subconjunto, no asigna event.value, se queda sin pasos o da algo que no es
// un valor (NaN, infinito).
func calcularConGuion(codigo, propio string, valorDe func(string) (string, bool)) (string, bool) {
	if !strings.Contains(codigo, "event") {
		return "", false
	}
	arbol, err := analizarGuion(codigo)
	if err != nil {
		return "", false
	}
	m := &maquinaGuion{variables: map[string]any{}, valorDe: valorDe, propio: valorDeCampoJS(propio)}
	if err := m.ejecutar(arbol); err != nil || !m.asignado {
		return "", false
	}
	switch v := m.propio.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", false
		}
	case campoDeGuion:
		return "", false
	}
	return aCadena(m.propio), true
}

// esGuionDeCalculo dice si el guion es de los que este evaluador sabe ejecutar:
// se entiende entero y asigna event.value. No lo ejecuta.
func esGuionDeCalculo(codigo string) bool {
	if codigo == "" || !strings.Contains(codigo, "event") {
		return false
	}
	arbol, err := analizarGuion(codigo)
	return err == nil && asignaAlEvento(arbol, 0)
}

func asignaAlEvento(n *nodoGuion, prof int) bool {
	if prof > 4*maxFondoGuion {
		return false
	}
	if n.clase == "asig" && esValorDelEvento(n.hijos[0]) {
		return true
	}
	for _, h := range n.hijos {
		if asignaAlEvento(h, prof+1) {
			return true
		}
	}
	return false
}
