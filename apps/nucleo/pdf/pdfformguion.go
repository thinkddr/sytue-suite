// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Los guiones ESCRITOS A MANO de un formulario: cálculos, formatos, pulsaciones
// y validaciones.
//
// Además de lo que Acrobat genera desde sus diálogos (pdfformcalculo.go y
// pdfformreglas.go), muchos impresos calculan o validan con cuatro líneas propias:
//
//	var uds = this.getField("uds").value;
//	var precio = Number(this.getField("precio").value);
//	if (uds > 0) event.value = uds * precio; else event.value = "";
//
//	if (event.value != "" && (event.value < 1 || event.value > 10)) {
//	    app.alert("Entre 1 y 10, por favor");
//	    event.rc = false;
//	}
//
// Esto NO es un motor de JavaScript ni quiere serlo. Es un evaluador de ese
// subconjunto —variables, if, bucles, aritmética, comparaciones, unos pocos
// métodos de cadena y de fecha, leer campos, asignar event.value y, al validar,
// event.rc— con dos propiedades que un motor entero no da gratis:
//
//   - NO PUEDE HACER NADA más que calcular y decidir: no hay objetos, ni
//     funciones propias, ni acceso a nada que no sea el valor de un campo. Lo
//     único que «sale» es el texto de un app.alert al validar, y sale como dato.
//     No hay «sandbox» que vigilar porque no hay de qué escaparse.
//   - ESTÁ ACOTADO por construcción: un tope de pasos y otro de tamaño de cadena.
//     Un guion hostil se queda sin pasos; no hay bucle que cuelgue el servicio.
//
// Lo que se sale del subconjunto no se interpreta a medias: el guion entero se da
// por no reconocido y el campo conserva su valor, igual que antes; una
// validación que no se entiende no rechaza nada.
package pdf

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	maxPasosGuion  = 50_000
	maxCadenaGuion = 4096
	maxFondoGuion  = 64
	maxFichasGuion = 20_000
	// maxTecleoGuion: un valor más largo no se teclea letra a letra, solo se
	// confirma. Los guiones que filtran lo que se teclea son de campos cortos.
	maxTecleoGuion = 256
)

var (
	errGuion = errors.New("pdf: guion de formulario no reconocido")
	// errSinPasos es errGuion cuando lo que se acaba es el tope de pasos.
	errSinPasos = fmt.Errorf("%w: sin pasos", errGuion)
)

// usoDeGuion es para qué se ejecuta un guion. Cada uso deja tocar cosas
// distintas: un cálculo no puede rechazar nada ni avisar, y una validación no
// puede cambiar el valor.
type usoDeGuion int

const (
	// usoCalculo es /AA /C: lee campos y asigna event.value.
	usoCalculo usoDeGuion = iota
	// usoFormato es /AA /F: lo mismo, y lo asignado es lo que se dibuja.
	usoFormato
	// usoValidacion es /AA /K y /AA /V: lee event.value, event.change y
	// event.willCommit, decide event.rc y puede avisar con app.alert.
	usoValidacion
)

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
		// Acrobat separa las líneas de un guion con \r.
		if fin := strings.IndexAny(s, "\r\n\u2028\u2029"); fin >= 0 {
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
				r, largo, ok := escapeDeGuion(s[j:])
				if !ok {
					return "", 0, false
				}
				sb.WriteRune(r)
				j += largo - 1
			default:
				sb.WriteByte(s[j])
			}
		default:
			sb.WriteByte(c)
		}
	}
	return "", 0, false
}

// escapeDeGuion lee «\uXXXX» (con su pareja si es la mitad de un par sustituto)
// o «\xXX» desde la letra que sigue a la barra: el carácter y cuánto ocupa. Es
// como Acrobat escribe la moneda de un formato: "\u20AC".
func escapeDeGuion(s string) (rune, int, bool) {
	cifras := 4
	if s[0] == 'x' {
		cifras = 2
	}
	r, ok := hexadecimal(s[1:], cifras)
	if !ok {
		return 0, 0, false
	}
	largo := 1 + cifras
	if utf16.IsSurrogate(r) && strings.HasPrefix(s[largo:], `\u`) {
		if bajo, ok := hexadecimal(s[largo+2:], 4); ok && utf16.DecodeRune(r, bajo) != utf8RuneError {
			return utf16.DecodeRune(r, bajo), largo + 6, true
		}
	}
	return r, largo, true // un sustituto suelto lo escribe WriteRune como U+FFFD
}

// utf8RuneError es lo que da utf16.DecodeRune con una pareja que no lo es.
const utf8RuneError = '\uFFFD'

// hexadecimal lee exactamente n cifras hexadecimales.
func hexadecimal(s string, n int) (rune, bool) {
	if len(s) < n {
		return 0, false
	}
	var r rune
	for _, c := range s[:n] {
		switch {
		case c >= '0' && c <= '9':
			r = r*16 + c - '0'
		case c >= 'a' && c <= 'f':
			r = r*16 + c - 'a' + 10
		case c >= 'A' && c <= 'F':
			r = r*16 + c - 'A' + 10
		default:
			return 0, false
		}
	}
	return r, true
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

// analizarGuion entiende el guion entero, para ese uso, o no entiende nada.
func analizarGuion(codigo string, uso usoDeGuion) (*nodoGuion, error) {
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
	if !dentroDelSubconjunto(raiz, uso, 0) {
		return nil, errGuion
	}
	return raiz, nil
}

// funcionesDeGuion es TODO lo que un guion puede llamar, además de los métodos
// de metodosDeGuion y, al validar, app.alert y AFMergeChange.
var funcionesDeGuion = map[string]bool{
	"this.getField": true, "getField": true, "Number": true, "AFMakeNumber": true, "parseFloat": true,
	"parseInt": true, "String": true, "isNaN": true, "Math.round": true, "Math.floor": true, "Math.ceil": true,
	"Math.abs": true, "Math.sqrt": true, "Math.pow": true, "Math.min": true, "Math.max": true,
	"util.printd": true, "util.scand": true,
}

// metodosDeGuion son los métodos de un valor que se pueden llamar: los de número
// que se usan al calcular, unos pocos de cadena y los de leer una fecha.
var metodosDeGuion = map[string]bool{
	"toFixed": true, "toString": true,
	"substr": true, "substring": true, "indexOf": true, "charAt": true, "toUpperCase": true,
	"toLowerCase": true, "replace": true, "trim": true,
	"getTime": true, "getFullYear": true, "getMonth": true, "getDate": true, "getDay": true,
	"getHours": true, "getMinutes": true,
}

// dentroDelSubconjunto comprueba, SIN ejecutar, que el guion no llama a nada de
// fuera de las listas ni nombra this, app, util o event más que para lo previsto
// en ese uso. Es lo que hace que «app.alert(...); event.value = 1» no se dé por
// un cálculo que sepamos hacer, y que una validación no pueda cambiar el valor.
func dentroDelSubconjunto(n *nodoGuion, uso usoDeGuion, prof int) bool {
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
		if p := propiedadDelEvento(n); p != "" {
			return propiedadPermitida(p, uso)
		}
	case "asig":
		if uso == usoValidacion && esValorDelEvento(n.hijos[0]) {
			return false
		}
	case "llamada":
		var ok bool
		if resto, ok = llamadaPermitida(n, uso); !ok {
			return false
		}
	}
	for _, h := range resto {
		if !dentroDelSubconjunto(h, uso, prof+1) {
			return false
		}
	}
	return true
}

// llamadaPermitida dice si una llamada está en las listas para ese uso, y qué
// hijos suyos quedan por comprobar.
func llamadaPermitida(n *nodoGuion, uso usoDeGuion) ([]*nodoGuion, bool) {
	quien := n.hijos[0]
	switch ruta := rutaDeGuion(quien); {
	case funcionesDeGuion[ruta]:
		return n.hijos[1:], true
	case ruta == "app.alert":
		return nil, uso == usoValidacion && avisoSencillo(n, uso)
	case ruta == "AFMergeChange":
		esEvento := len(n.hijos) == 2 && n.hijos[1].clase == "id" && n.hijos[1].s == "event"
		return nil, uso == usoValidacion && esEvento
	case quien.clase == "miembro" && metodosDeGuion[quien.s]:
		return append([]*nodoGuion{quien.hijos[0]}, n.hijos[1:]...), true
	}
	return nil, false
}

// propiedadPermitida: event.value siempre; lo demás del evento, solo al validar.
func propiedadPermitida(p string, uso usoDeGuion) bool {
	switch p {
	case "value":
		return true
	case "rc", "change", "willCommit", "selStart", "selEnd":
		return uso == usoValidacion
	}
	return false
}

// avisoSencillo: app.alert solo con un texto hecho de literales, variables y
// valores de campos unidos con «+», y como mucho el número de su icono. Lo
// demás de app (preguntar, abrir, imprimir) sigue fuera.
func avisoSencillo(n *nodoGuion, uso usoDeGuion) bool {
	args := n.hijos[1:]
	if len(args) == 0 || len(args) > 2 || (len(args) == 2 && args[1].clase != "num") {
		return false
	}
	return textoSencillo(args[0], uso, 0)
}

func textoSencillo(n *nodoGuion, uso usoDeGuion, prof int) bool {
	switch {
	case prof > maxFondoGuion:
		return false
	case n.clase == "bin" && n.op == "+":
		return textoSencillo(n.hijos[0], uso, prof+1) && textoSencillo(n.hijos[1], uso, prof+1)
	case n.clase == "cad" || n.clase == "num" || n.clase == "id" || n.clase == "miembro":
		return dentroDelSubconjunto(n, uso, prof)
	}
	return false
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

// esDestino: solo se asigna a una variable, a event.value o a event.rc.
func esDestino(n *nodoGuion) bool {
	p := propiedadDelEvento(n)
	return n.clase == "id" || p == "value" || p == "rc"
}

// propiedadDelEvento es «value» en «event.value», o "" si n no es del evento.
func propiedadDelEvento(n *nodoGuion) string {
	if n.clase == "miembro" && n.hijos[0].clase == "id" && n.hijos[0].s == "event" {
		return n.s
	}
	return ""
}

func esValorDelEvento(n *nodoGuion) bool { return propiedadDelEvento(n) == "value" }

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

// fechaDeGuion es lo que devuelve util.scand: una fecha que se escribe con
// util.printd, se compara como número (sus milisegundos) y se lee con getDate y
// los demás métodos de metodoDeFecha.
type fechaDeGuion struct{ t time.Time }

// eventoGuion es el `event` de una pulsación o de una validación.
type eventoGuion struct {
	cambio         string // event.change: lo que se teclea
	confirma       bool   // event.willCommit: el valor entero, al salir del campo
	selIni, selFin int    // event.selStart y event.selEnd
	rc             any    // event.rc: entra en true, y false rechaza
	aviso          string // lo último que se dijo con app.alert
}

type maquinaGuion struct {
	pasos     int
	variables map[string]any
	// valorDe da el valor de un campo, y falso si no existe.
	valorDe func(nombre string) (string, bool)
	// propio es event.value: entra con el valor del campo y sale con el calculado.
	propio   any
	asignado bool
	// evento es el de una pulsación o una validación; nil al calcular o formatear.
	evento *eventoGuion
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
	case fechaDeGuion:
		return float64(x.t.UnixMilli())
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
	case fechaDeGuion:
		return x.t.Format("Mon Jan 02 2006 15:04:05")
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
	case fechaDeGuion:
		return true
	}
	return false
}

func (m *maquinaGuion) paso() error {
	m.pasos++
	if m.pasos > maxPasosGuion {
		return errSinPasos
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
	switch propiedadDelEvento(destino) {
	case "value":
		m.propio, m.asignado = v, true
		return v, nil
	case "rc":
		if m.evento == nil {
			return nil, errGuion
		}
		m.evento.rc = v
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
	if p := propiedadDelEvento(n); p != "" {
		return m.delEvento(p)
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

// delEvento es lo que vale una propiedad del evento.
func (m *maquinaGuion) delEvento(p string) (any, error) {
	if p == "value" {
		return m.propio, nil
	}
	ev := m.evento
	if ev == nil {
		return nil, errGuion
	}
	switch p {
	case "rc":
		return ev.rc, nil
	case "change":
		return ev.cambio, nil
	case "willCommit":
		return ev.confirma, nil
	case "selStart":
		return float64(ev.selIni), nil
	case "selEnd":
		return float64(ev.selFin), nil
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
	"Number":     func(x float64) float64 { return x },
	"Math.round": func(x float64) float64 { return math.Floor(x + 0.5) },
	"Math.floor": math.Floor, "Math.ceil": math.Ceil, "Math.abs": math.Abs, "Math.sqrt": math.Sqrt,
}

func (m *maquinaGuion) llamar(n *nodoGuion) (any, error) {
	ruta := rutaDeGuion(n.hijos[0])
	if ruta == "AFMergeChange" {
		// Su argumento es `event`, que no es un valor: se responde sin evaluarlo.
		return m.cambioUnido()
	}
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
	if f, hay := matematicasDeGuion[ruta]; hay {
		return f(numeroDeArgumento(args, 0)), nil
	}
	if v, hecha, err := m.funcion(ruta, args); hecha {
		return v, err
	}
	return m.metodo(n.hijos[0], args)
}

func numeroDeArgumento(args []any, i int) float64 {
	if i < len(args) {
		return aNumero(args[i])
	}
	return math.NaN()
}

// funcion ejecuta las funciones de funcionesDeGuion que no son de un número, y
// app.alert. Falso si `ruta` no es ninguna de ellas.
func (m *maquinaGuion) funcion(ruta string, args []any) (any, bool, error) {
	switch ruta {
	case "this.getField", "getField":
		if nombre, ok := args0(args).(string); ok && len(args) == 1 {
			return campoDeGuion{nombre: nombre}, true, nil
		}
		return nil, true, errGuion
	case "AFMakeNumber":
		return numeroDeAcrobat(args0(args)), true, nil
	case "parseFloat":
		return aNumero(aCadena(args0(args))), true, nil
	case "parseInt":
		return math.Trunc(aNumero(aCadena(args0(args)))), true, nil
	case "String":
		return aCadena(args0(args)), true, nil
	case "isNaN":
		return math.IsNaN(numeroDeArgumento(args, 0)), true, nil
	case "Math.pow":
		return math.Pow(numeroDeArgumento(args, 0), numeroDeArgumento(args, 1)), true, nil
	case "Math.min", "Math.max":
		if len(args) == 0 {
			return nil, true, errGuion
		}
		r := numeroDeArgumento(args, 0)
		for i := range args {
			if ruta == "Math.min" {
				r = math.Min(r, numeroDeArgumento(args, i))
			} else {
				r = math.Max(r, numeroDeArgumento(args, i))
			}
		}
		return r, true, nil
	case "util.printd", "util.scand", "app.alert":
		v, err := m.utilidad(ruta, args)
		return v, true, err
	}
	return nil, false, nil
}

// numeroDeAcrobat es AFMakeNumber: un número, o null si no lo es. La coma
// decimal vale como punto.
func numeroDeAcrobat(x any) any {
	switch v := x.(type) {
	case float64:
		return v
	case string:
		if n, ok := numeroEstricto(v); ok {
			return n
		}
	}
	return nil
}

// utilidad son util.printd, util.scand y app.alert.
func (m *maquinaGuion) utilidad(ruta string, args []any) (any, error) {
	if len(args) == 0 {
		return nil, errGuion
	}
	patron, esTexto := args[0].(string)
	switch ruta {
	case "util.printd":
		if len(args) == 2 {
			if f, esFecha := args[1].(fechaDeGuion); esTexto && esFecha {
				return escribirFecha(patron, f.t), nil
			}
		}
	case "util.scand":
		if esTexto && len(args) == 2 {
			if t, ok := leerFecha(patron, aCadena(args[1])); ok {
				return fechaDeGuion{t: t}, nil
			}
			return nil, nil //nolint:nilnil // util.scand da null si no lee una fecha: nil ES el valor
		}
	case "app.alert":
		if m.evento != nil {
			m.evento.aviso = aCadena(args[0])
			return 1.0, nil // el botón «Aceptar»
		}
	}
	return nil, errGuion
}

// cambioUnido es AFMergeChange(event): el valor tal y como quedaría con lo que
// se teclea, o el entero al confirmar.
func (m *maquinaGuion) cambioUnido() (any, error) {
	ev := m.evento
	if ev == nil {
		return nil, errGuion
	}
	valor := aCadena(m.propio)
	if ev.confirma {
		return valor, nil
	}
	letras := []rune(valor)
	ini, fin := min(max(ev.selIni, 0), len(letras)), min(max(ev.selFin, 0), len(letras))
	return string(letras[:ini]) + ev.cambio + string(letras[max(ini, fin):]), nil
}

func args0(args []any) any {
	if len(args) == 0 {
		return nil
	}
	return args[0]
}

// metodo son los métodos de valor: toFixed y toString al calcular, y los de
// cadena y de fecha de metodosDeGuion.
func (m *maquinaGuion) metodo(quien *nodoGuion, args []any) (any, error) {
	if quien.clase != "miembro" {
		return nil, errGuion
	}
	x, err := m.valor(quien.hijos[0])
	if err != nil {
		return nil, err
	}
	switch v := x.(type) {
	case string:
		if r, hecho, err := metodoDeCadena(v, quien.s, args); hecho {
			return r, err
		}
	case fechaDeGuion:
		return metodoDeFecha(v.t, quien.s)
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

// metodoDeCadena son los de String.prototype que se admiten. Las posiciones van
// por caracteres, no por bytes. Falso si `nombre` no es uno de ellos.
func metodoDeCadena(s, nombre string, args []any) (any, bool, error) {
	letras := []rune(s)
	n := len(letras)
	switch nombre {
	case "toUpperCase":
		return strings.ToUpper(s), true, nil
	case "toLowerCase":
		return strings.ToLower(s), true, nil
	case "trim":
		return strings.TrimSpace(s), true, nil
	case "charAt":
		if i := posicion(args, 0, 0); i >= 0 && i < n {
			return string(letras[i]), true, nil
		}
		return "", true, nil
	case "indexOf":
		desde := min(max(posicion(args, 1, 0), 0), n)
		return float64(buscarLetras(letras, []rune(aCadena(args0(args))), desde)), true, nil
	case "substr":
		ini := posicion(args, 0, 0)
		if ini < 0 {
			ini = max(n+ini, 0)
		}
		ini = min(ini, n)
		largo := min(max(posicion(args, 1, n-ini), 0), n-ini)
		return string(letras[ini : ini+largo]), true, nil
	case "substring":
		a, b := min(max(posicion(args, 0, 0), 0), n), min(max(posicion(args, 1, n), 0), n)
		return string(letras[min(a, b):max(a, b)]), true, nil
	case "replace":
		return reemplazarEnGuion(s, args)
	}
	return nil, false, nil
}

// reemplazarEnGuion es replace con dos cadenas: la primera vez que aparece, como
// en JavaScript. Ni expresiones regulares ni «$&» en lo que se pone: no se adivina.
func reemplazarEnGuion(s string, args []any) (any, bool, error) {
	if len(args) != 2 {
		return nil, true, errGuion
	}
	patron, ok1 := args[0].(string)
	con, ok2 := args[1].(string)
	if !ok1 || !ok2 || strings.Contains(con, "$") {
		return nil, true, errGuion
	}
	if r := strings.Replace(s, patron, con, 1); len(r) <= maxCadenaGuion {
		return r, true, nil
	}
	return nil, true, errGuion
}

// posicion es el argumento i como posición entera; `def` si no viene (o es
// undefined).
func posicion(args []any, i, def int) int {
	if i >= len(args) || args[i] == nil {
		return def
	}
	v := aNumero(args[i])
	if math.IsNaN(v) {
		return 0
	}
	return int(math.Max(-1e9, math.Min(1e9, math.Trunc(v))))
}

// buscarLetras es indexOf: dónde empieza `aguja` desde `desde`, o -1.
func buscarLetras(pajar, aguja []rune, desde int) int {
	for i := desde; i+len(aguja) <= len(pajar); i++ {
		if string(pajar[i:i+len(aguja)]) == string(aguja) {
			return i
		}
	}
	return -1
}

// metodoDeFecha son los de leer una fecha; el mes, como en JavaScript, de 0 a 11.
func metodoDeFecha(t time.Time, nombre string) (any, error) {
	switch nombre {
	case "getTime":
		return float64(t.UnixMilli()), nil
	case "getFullYear":
		return float64(t.Year()), nil
	case "getMonth":
		return float64(t.Month() - 1), nil
	case "getDate":
		return float64(t.Day()), nil
	case "getDay":
		return float64(t.Weekday()), nil
	case "getHours":
		return float64(t.Hour()), nil
	case "getMinutes":
		return float64(t.Minute()), nil
	}
	return nil, errGuion
}

// calcularConGuion ejecuta un cálculo escrito a mano. Falso si el guion se sale
// del subconjunto, no asigna event.value, se queda sin pasos o da algo que no es
// un valor (NaN, infinito).
func calcularConGuion(codigo, propio string, valorDe func(string) (string, bool)) (string, bool) {
	return asignarConGuion(codigo, propio, usoCalculo, valorDe)
}

// formatearConGuion ejecuta un guion de formato escrito a mano: lo que deja en
// event.value es lo que se dibuja. No ve otros campos: el formato es del suyo.
func formatearConGuion(codigo, valor string) (string, bool) {
	return asignarConGuion(codigo, valor, usoFormato, func(string) (string, bool) { return "", false })
}

func asignarConGuion(codigo, propio string, uso usoDeGuion, valorDe func(string) (string, bool)) (string, bool) {
	if !strings.Contains(codigo, "event") {
		return "", false
	}
	arbol, err := analizarGuion(codigo, uso)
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
	case campoDeGuion, fechaDeGuion:
		return "", false
	}
	return aCadena(m.propio), true
}

// veredictoGuion es lo que dice de un valor un guion de pulsaciones o de
// validación: si lo admite y, si avisó con app.alert, con qué palabras.
type veredictoGuion struct {
	acepta bool
	aviso  string
}

// validarConGuion ejecuta un guion de pulsaciones (`tecleo`) o de validación
// escrito a mano sobre un valor entero. Las pulsaciones se simulan como en
// Acrobat: letra a letra, con event.change y el valor de antes, y luego al
// confirmar con event.willCommit. Lo primero que pone event.rc a false rechaza.
// Falso si no se entiende: entonces no decide nada.
func validarConGuion(codigo, valor string, tecleo bool, valorDe func(string) (string, bool)) (veredictoGuion, bool) {
	if !strings.Contains(codigo, "event") {
		return veredictoGuion{}, false
	}
	arbol, err := analizarGuion(codigo, usoValidacion)
	if err != nil {
		return veredictoGuion{}, false
	}
	letras := []rune(valor)
	if tecleo && len(letras) <= maxTecleoGuion {
		pasos := 0
		for i, r := range letras {
			ev := eventoGuion{cambio: string(r), selIni: i, selFin: i}
			v, err := ejecutarEvento(arbol, &pasos, valorDe, string(letras[:i]), ev)
			if errors.Is(err, errSinPasos) {
				break // sin pasos para teclearlo entero: decide la confirmación
			}
			if err != nil {
				return veredictoGuion{}, false
			}
			if !v.acepta {
				return v, true
			}
		}
	}
	pasos := 0
	ev := eventoGuion{confirma: true, selIni: len(letras), selFin: len(letras)}
	v, err := ejecutarEvento(arbol, &pasos, valorDe, valor, ev)
	return v, err == nil
}

// ejecutarEvento ejecuta el guion para UN evento, con los pasos que quedan.
func ejecutarEvento(arbol *nodoGuion, pasos *int, valorDe func(string) (string, bool), valor string, ev eventoGuion) (veredictoGuion, error) {
	ev.rc = true
	m := &maquinaGuion{pasos: *pasos, variables: map[string]any{}, valorDe: valorDe, propio: valor, evento: &ev}
	err := m.ejecutar(arbol)
	*pasos = m.pasos
	if err != nil {
		return veredictoGuion{}, err
	}
	return veredictoGuion{acepta: aBooleano(ev.rc), aviso: ev.aviso}, nil
}

// esGuionDeCalculo dice si el guion es de los que este evaluador sabe ejecutar:
// se entiende entero y asigna event.value. No lo ejecuta.
func esGuionDeCalculo(codigo string) bool {
	if codigo == "" || !strings.Contains(codigo, "event") {
		return false
	}
	arbol, err := analizarGuion(codigo, usoCalculo)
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
