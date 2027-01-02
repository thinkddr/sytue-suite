// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Tokenizador y analizador de descenso recursivo de lo que va tras el «=». Es
// parser.ts línea a línea: misma precedencia ECMA-376 (la negación unaria liga más
// fuerte que «^», por eso -2^2 = 4), mismos tokens, mismos casos de error.

// CellRef es una referencia a una celda. Col y Row son 0-based; Sheet vacío = sin
// cualificar, y puede ser un tramo de hojas («Ene:Dic»).
type CellRef struct {
	Sheet  string
	Col    int
	Row    int
	ColAbs bool
	RowAbs bool
}

type clase uint8

const (
	nNum clase = iota
	nStr
	nBool
	nRef
	nRange
	nName
	nStructured
	nUnary
	nPercent
	nBinary
	nCall
	// nVacio es un argumento OMITIDO entre separadores: IF(A1,,2), GROUPBY(A:A,B:B,SUM,,0).
	nVacio
	// nArray es una constante matricial {1,2;3,4}: filas con «;», columnas con «,», solo literales.
	nArray
	// nErr es un error escrito en la fórmula: `=IF(A1="",#N/A,A1)`, o el `#REF!` que deja un borrado.
	nErr
	// nRefOp es un operador de REFERENCIA: «:» con un extremo calculado (`A1:INDEX(B:B,3)`),
	// « » (la intersección, `B:B 3:3`) y «,» (la unión, entre paréntesis: `SUM((A1:A3,C1))`).
	nRefOp
	// nImplicito es `@A1:A9`: el valor de su fila. nDerrame es `A1#`: todo lo que derrama A1.
	nImplicito
	nDerrame
	// nApply es la invocación inmediata de una expresión que devuelve un LAMBDA:
	// `LAMBDA(x, x*2)(5)`, `LAMBDA(x, LAMBDA(y, x+y))(2)(3)` o `IF(c, LAMBDA(…), LAMBDA(…))(5)`.
	nApply
)

// Eje de un rango de eje entero (A:A, 1:1).
const (
	ejeNinguno = 0
	ejeCol     = 1
	ejeFila    = 2
)

// nodo es el AST. Un solo struct con los campos de todas las clases: es lo que el
// original expresa con una unión discriminada, y evita una interfaz por clase.
type nodo struct {
	clase  clase
	num    float64
	str    string // nStr: el texto; nName y nCall: el nombre; nBinary, nUnary y nRefOp: el operador
	err    Error  // nErr
	b      bool
	a, z   CellRef // nRef usa a; nRange usa a y z
	eje    int     // nRange: ejeNinguno, ejeCol o ejeFila
	hoja   string  // nName: hoja que lo cualifica
	tabla  TableQuery
	izq    *nodo // nBinary y nRefOp; nUnary, nPercent, nImplicito y nDerrame guardan aquí su operando
	der    *nodo
	args   []*nodo
	matriz Matrix // nArray: sus valores
}

// ErrSintaxis es el ParseError del original: la fórmula no se entiende.
var ErrSintaxis = errors.New("formula: sintaxis")

func errSintaxis(msg string) error { return &errorSintaxis{msg} }

type errorSintaxis struct{ msg string }

func (e *errorSintaxis) Error() string   { return "formula: " + e.msg }
func (e *errorSintaxis) Is(t error) bool { return t == ErrSintaxis }

/* ---------- Coordenadas A1 ---------- */

// ColToNum: «A»→0, «Z»→25, «AA»→26….
func ColToNum(letras string) int {
	n := 0
	for i := 0; i < len(letras); i++ {
		c := letras[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		n = n*26 + int(c-64)
	}
	return n - 1
}

// NumToCol: 0→«A», 25→«Z», 26→«AA»….
func NumToCol(col int) string {
	n := col + 1
	out := ""
	for n > 0 {
		r := (n - 1) % 26
		out = string(rune('A'+r)) + out
		n = (n - 1) / 26
	}
	return out
}

var (
	reCelda = expresion.Perezosa(`^(\$?)([A-Za-z]{1,3})(\$?)(\d+)$`)
	reCol   = expresion.Perezosa(`^(\$?)([A-Za-z]{1,3})$`)
	reFila  = expresion.Perezosa(`^(\$?)(\d{1,7})$`)
)

// filaDe es `Number(txt) - 1` para una fila. ponytail: una fila con más cifras de las
// que caben en un int se queda en el tope; ninguna hoja llega ahí.
func filaDe(txt string) int {
	n, err := strconv.Atoi(txt)
	if err != nil {
		return 1<<31 - 2
	}
	return n - 1
}

// ParseCellWord parsea «A1», «$A$1», «B$3»… Falla si no encaja.
func ParseCellWord(w, sheet string) (CellRef, error) {
	m := reCelda.FindStringSubmatch(w)
	if m == nil {
		return CellRef{}, errSintaxis("referencia inválida: " + w)
	}
	return CellRef{Sheet: sheet, Col: ColToNum(m[2]), Row: filaDe(m[4]), ColAbs: m[1] == "$", RowAbs: m[3] == "$"}, nil
}

// Clase de extremo de una referencia.
const (
	extremoCelda = iota
	extremoCol
	extremoFila
)

type extremo struct {
	clase  int
	col    int
	fila   int
	colAbs bool
	rowAbs bool
}

// parseRefEnd clasifica una palabra como celda (A1), columna entera (A) o fila entera
// (1). Es la ÚNICA fuente de verdad del reconocimiento de referencias.
func parseRefEnd(w string) (extremo, bool) {
	if m := reCelda.FindStringSubmatch(w); m != nil {
		return extremo{extremoCelda, ColToNum(m[2]), filaDe(m[4]), m[1] == "$", m[3] == "$"}, true
	}
	if m := reCol.FindStringSubmatch(w); m != nil {
		return extremo{extremoCol, ColToNum(m[2]), 0, m[1] == "$", false}, true
	}
	if m := reFila.FindStringSubmatch(w); m != nil {
		return extremo{extremoFila, 0, filaDe(m[2]), false, m[1] == "$"}, true
	}
	return extremo{}, false
}

func (e extremo) ref(sheet string) CellRef {
	return CellRef{Sheet: sheet, Col: e.col, Row: e.fila, ColAbs: e.colAbs, RowAbs: e.rowAbs}
}

/* ---------- Tokenizador ---------- */

type tipoTok uint8

const (
	tNum tipoTok = iota
	tStr
	tWord
	tQSheet
	tOp
	tLParen
	tRParen
	tSep
	tColon
	tBang
	tPercent
	tBracket
	tArray // el interior crudo de una constante matricial, sin las llaves
	tErr
	tAlmohadilla
	tArroba
)

type tok struct {
	t tipoTok
	v string // en tBracket: el texto interior crudo, sin los corchetes exteriores
	// esp: hay un espacio delante. Entre dos referencias, es el operador de intersección.
	esp bool
}

func esDigito(c byte) bool { return c >= '0' && c <= '9' }

// largoPalabra es lo que ocupa la palabra que empieza en s (cero si no empieza ninguna):
// una función, una celda, un nombre o una hoja. Letras de cualquier alfabeto, como en
// Excel: con solo las inglesas, `=España!A1` y `=año*2` no se entendían.
func largoPalabra(s string) int {
	for i, r := range s {
		if unicode.IsLetter(r) || r == '_' || r == '$' ||
			i > 0 && (r == '.' || unicode.Is(unicode.M, r) || unicode.Is(unicode.Nd, r)) {
			continue
		}
		return i
	}
	return len(s)
}

// reErrorEscrito es un error escrito en la fórmula. Se admiten también los que escribe el
// Excel español y el «#¡REF!» que dejaban las versiones anteriores al borrar una fila.
var reErrorEscrito = expresion.Perezosa(`(?i)^#(?:DIV/0!|¡DIV/0!|VALUE!|¡VALOR!|NAME\?|¿NOMBRE\?|REF!|¡REF!|N/A|N/D|NUM!|¡NUM!|NULL!|¡NULO!|SPILL!|¡DESBORDAMIENTO!|CALC!|¡CALC!|CIRC!)`)

// entrecomillado lee desde s[i] (la comilla de apertura) hasta la de cierre; la
// comilla doblada es una comilla literal.
func entrecomillado(s string, i int, comilla byte) (string, int) {
	var out strings.Builder
	j := i + 1
	for j < len(s) {
		if s[j] == comilla {
			if j+1 < len(s) && s[j+1] == comilla {
				out.WriteByte(comilla)
				j += 2
				continue
			}
			j++
			break
		}
		out.WriteByte(s[j])
		j++
	}
	return out.String(), j
}

// corchete captura la zona balanceada de `Tabla[…]` como un solo token. El apóstrofo
// escapa el siguiente carácter.
func corchete(s string, i int) (string, int, error) {
	var out strings.Builder
	depth, j := 1, i+1
	for j < len(s) && depth > 0 {
		ch := s[j]
		if ch == '\'' {
			out.WriteByte(ch)
			if j+1 < len(s) {
				out.WriteByte(s[j+1])
			}
			j += 2
			continue
		}
		if ch == '[' {
			depth++
		} else if ch == ']' {
			depth--
			if depth == 0 {
				j++
				break
			}
		}
		out.WriteByte(ch)
		j++
	}
	if depth != 0 {
		return "", 0, errSintaxis("falta «]» en la referencia de tabla")
	}
	return out.String(), j, nil
}

func numero(s string, i int) int {
	n, j := len(s), i+1
	for j < n && (esDigito(s[j]) || s[j] == '.') {
		j++
	}
	if j < n && (s[j] == 'e' || s[j] == 'E') {
		j++
		if j < n && (s[j] == '+' || s[j] == '-') {
			j++
		}
		for j < n && esDigito(s[j]) {
			j++
		}
	}
	return j
}

var simples = map[byte]tipoTok{'(': tLParen, ')': tRParen, ',': tSep, ';': tSep, ':': tColon, '!': tBang, '%': tPercent}

// lexLiteral lee un número, un texto entre comillas o una hoja entre apóstrofos.
func lexLiteral(s string, i, n int) (tok, int, bool) {
	switch c := s[i]; {
	case esDigito(c) || (c == '.' && i+1 < n && esDigito(s[i+1])):
		j := numero(s, i)
		return tok{t: tNum, v: s[i:j]}, j, true
	case c == '"':
		v, j := entrecomillado(s, i, '"')
		return tok{t: tStr, v: v}, j, true
	case c == '\'':
		v, j := entrecomillado(s, i, '\'')
		return tok{t: tQSheet, v: v}, j, true
	}
	return tok{}, i, false
}

// lexOperador lee «<=», «>=», «<>» y los operadores de un solo carácter.
func lexOperador(s string, i, n int) (tok, int, bool) {
	if i+1 < n && (s[i:i+2] == "<=" || s[i:i+2] == ">=" || s[i:i+2] == "<>") {
		return tok{t: tOp, v: s[i : i+2]}, i + 2, true
	}
	if strings.IndexByte("+-*/^&=<>", s[i]) >= 0 {
		return tok{t: tOp, v: s[i : i+1]}, i + 1, true
	}
	return tok{}, i, false
}

// lexMatriz lee una constante matricial desde s[i] (la llave de apertura) hasta su cierre,
// respetando los textos entre comillas: devuelve su interior crudo y dónde sigue.
func lexMatriz(s string, i int) (string, int, error) {
	j, enTexto := i+1, false
	for j < len(s) && (enTexto || s[j] != '}') {
		if s[j] == '"' {
			enTexto = !enTexto
		}
		j++
	}
	if j >= len(s) {
		return "", 0, errSintaxis("falta «}» en la constante matricial")
	}
	return s[i+1 : j], j + 1, nil
}

// largoEspacio es lo que ocupa un espacio en s[i], o cero. El duro entra pegado desde una
// página: es un espacio más.
func largoEspacio(s string, i int) int {
	switch s[i] {
	case ' ', '\t', '\n', '\r':
		return 1
	}
	if strings.HasPrefix(s[i:], "\u00a0") {
		return len("\u00a0")
	}
	return 0
}

// lex parte la expresión en piezas. Con `tramos`, apunta dónde empieza y acaba cada una.
func lex(s string, tramos *[][2]int) ([]tok, error) {
	var toks []tok
	esp := false
	for i := 0; i < len(s); {
		if n := largoEspacio(s, i); n > 0 {
			i += n
			esp = true
			continue
		}
		t, j, err := lexUno(s, i)
		if err != nil {
			return nil, err
		}
		t.esp = esp
		if tramos != nil {
			*tramos = append(*tramos, [2]int{i, j})
		}
		toks, i, esp = append(toks, t), j, false
	}
	return toks, nil
}

// lexUno lee la pieza que empieza en s[i] y dice dónde sigue.
func lexUno(s string, i int) (tok, int, error) {
	if t, j, ok := lexLiteral(s, i, len(s)); ok {
		return t, j, nil
	}
	if t, j, ok := lexOperador(s, i, len(s)); ok {
		return t, j, nil
	}
	switch s[i] {
	case '{':
		v, j, err := lexMatriz(s, i)
		return tok{t: tArray, v: v}, j, err
	case '[':
		v, j, err := corchete(s, i)
		return tok{t: tBracket, v: v}, j, err
	case '#':
		if e := reErrorEscrito.FindString(s[i:]); e != "" {
			return tok{t: tErr, v: e}, i + len(e), nil
		}
		return tok{t: tAlmohadilla, v: "#"}, i + 1, nil
	case '@':
		return tok{t: tArroba, v: "@"}, i + 1, nil
	}
	if n := largoPalabra(s[i:]); n > 0 {
		return tok{t: tWord, v: s[i : i+n]}, i + n, nil
	}
	t, ok := simples[s[i]]
	if !ok {
		return tok{}, i, errSintaxis("carácter inesperado")
	}
	return tok{t: t, v: s[i : i+1]}, i + 1, nil
}

/* ---------- Analizador ---------- */

type analizador struct {
	toks []tok
	p    int
	// prof es cuánto se ha anidado: paréntesis, «^» y signos pasan todos por unary.
	prof int
	// tramos es dónde está cada pieza, y donde, cada nodo; nil si nadie lo pide.
	tramos [][2]int
	donde  map[*nodo][2]int
}

// marca apunta que n va desde la pieza `desde` hasta la última leída.
func (a *analizador) marca(n *nodo, desde int) *nodo {
	if a.donde != nil && n != nil {
		a.donde[n] = [2]int{a.tramos[desde][0], a.tramos[a.p-1][1]}
	}
	return n
}

// maxAnidamiento acota la recursión del analizador (FYE-02). Sin él, una celda con
// cientos de miles de «(» desbordaba la pila al CARGAR la hoja —un error fatal de
// Go, sin recover posible— y una cadena de «-» se evaluaba en tiempo cuadrático.
// Excel admite 64 niveles de funciones anidadas; 256 de lo que sea sobra.
const maxAnidamiento = 256

var finTok = tok{t: 255}

func (a *analizador) peek() tok { return a.tras(0) }

// tras es el token que va n más allá del siguiente.
func (a *analizador) tras(n int) tok {
	if a.p+n < len(a.toks) {
		return a.toks[a.p+n]
	}
	return finTok
}

// esReferible: ¿puede el nodo ser una referencia, y no un valor? Es lo que admiten «:», « »,
// «#» y «@».
func esReferible(n *nodo) bool {
	switch n.clase {
	case nRef, nRange, nName, nStructured, nRefOp, nDerrame, nCall, nErr:
		return true
	default:
		return false
	}
}

func (a *analizador) next() (tok, error) {
	if a.p >= len(a.toks) {
		return tok{}, errSintaxis("fin de expresión inesperado")
	}
	a.p++
	return a.toks[a.p-1], nil
}

func (a *analizador) esOp(ops ...string) bool {
	t := a.peek()
	if t.t != tOp {
		return false
	}
	return slices.Contains(ops, t.v)
}

// nivel es un escalón de precedencia de operadores binarios asociativos por la
// izquierda: comparación, «&», suma y producto comparten este cuerpo.
func (a *analizador) nivel(ops []string, siguiente func() (*nodo, error)) (*nodo, error) {
	desde := a.p
	izq, err := siguiente()
	if err != nil {
		return nil, err
	}
	for a.esOp(ops...) {
		o, _ := a.next()
		der, err := siguiente()
		if err != nil {
			return nil, err
		}
		izq = a.marca(&nodo{clase: nBinary, str: o.v, izq: izq, der: der}, desde)
	}
	return izq, nil
}

var (
	opsComparar = []string{"=", "<>", "<", ">", "<=", ">="}
	opsConcat   = []string{"&"}
	opsSuma     = []string{"+", "-"}
	opsProducto = []string{"*", "/"}
	opsPotencia = []string{"^"}
)

func (a *analizador) compare() (*nodo, error) { return a.nivel(opsComparar, a.concat) }
func (a *analizador) concat() (*nodo, error)  { return a.nivel(opsConcat, a.addSub) }
func (a *analizador) addSub() (*nodo, error)  { return a.nivel(opsSuma, a.mulDiv) }
func (a *analizador) mulDiv() (*nodo, error)  { return a.nivel(opsProducto, a.power) }

// power asocia por la IZQUIERDA, como Excel: 2^3^2 es 64, no 512.
func (a *analizador) power() (*nodo, error) { return a.nivel(opsPotencia, a.unary) }

func (a *analizador) unary() (*nodo, error) {
	a.prof++
	defer func() { a.prof-- }()
	if a.prof > maxAnidamiento {
		return nil, errSintaxis("la fórmula anida demasiado")
	}
	if a.esOp("-", "+") {
		desde := a.p
		o, _ := a.next()
		operando, err := a.unary()
		if err != nil {
			return nil, err
		}
		return a.marca(&nodo{clase: nUnary, str: o.v, izq: operando}, desde), nil
	}
	return a.postfix()
}

func (a *analizador) postfix() (*nodo, error) {
	desde := a.p
	n, err := a.interseccion()
	if err != nil {
		return nil, err
	}
	for a.peek().t == tPercent {
		a.p++
		n = a.marca(&nodo{clase: nPercent, izq: n}, desde)
	}
	return n, nil
}

// interseccion es «B:B 3:3»: dos referencias separadas solo por un espacio.
func (a *analizador) interseccion() (*nodo, error) {
	desde := a.p
	if a.peek().t == tArroba {
		a.p++
		a.prof++
		defer func() { a.prof-- }()
		if a.prof > maxAnidamiento {
			return nil, errSintaxis("la fórmula anida demasiado")
		}
		n, err := a.interseccion()
		if err != nil {
			return nil, err
		}
		return a.marca(&nodo{clase: nImplicito, izq: n}, desde), nil
	}
	izq, err := a.rango()
	if err != nil {
		return nil, err
	}
	for {
		t := a.peek()
		abre := t.t == tWord || t.t == tQSheet || t.t == tLParen ||
			t.t == tNum && a.tras(1).t == tColon // una fila: «3:3»
		if !abre || !t.esp || !esReferible(izq) {
			return izq, nil
		}
		der, err := a.rango()
		if err != nil {
			return nil, err
		}
		if !esReferible(der) {
			return nil, errSintaxis("la intersección pide dos referencias")
		}
		izq = a.marca(&nodo{clase: nRefOp, str: " ", izq: izq, der: der}, desde)
	}
}

// rango es «A1:INDEX(…)»: con algún extremo que no es una celda escrita (los demás los
// cierra finishRange), y detrás el «#» de lo derramado.
func (a *analizador) rango() (*nodo, error) {
	desde := a.p
	izq, err := a.derramado()
	if err != nil {
		return nil, err
	}
	for a.peek().t == tColon {
		if !esReferible(izq) {
			return nil, errSintaxis("«:» une dos referencias")
		}
		a.p++
		der, err := a.derramado()
		if err != nil {
			return nil, err
		}
		if !esReferible(der) {
			return nil, errSintaxis("se esperaba una referencia tras «:»")
		}
		izq = a.marca(&nodo{clase: nRefOp, str: ":", izq: izq, der: der}, desde)
	}
	return izq, nil
}

// esInvocable: ¿puede el nodo devolver un LAMBDA y recibir una lista de argumentos «(…)» detrás?
func esInvocable(n *nodo) bool {
	switch n.clase {
	case nCall, nApply, nName:
		return true
	default:
		return false
	}
}

func (a *analizador) derramado() (*nodo, error) {
	desde := a.p
	n, err := a.aplicacion()
	if t := a.peek(); err != nil || t.t != tAlmohadilla || t.esp || !esReferible(n) {
		return n, err
	}
	a.p++
	return a.marca(&nodo{clase: nDerrame, izq: n}, desde), nil
}

// aplicacion lee las llamadas inmediatas encadenadas tras un primario: `LAMBDA(x,x*2)(5)`,
// `LAMBDA(x,LAMBDA(y,x+y))(2)(3)` o `(LAMBDA(x,x*2))(5)`. Con un espacio delante de «(» solo
// aplica sobre LAMBDA, para no chocar con el operador de intersección (`INDEX(…) (A1:B2)`).
func (a *analizador) aplicacion() (*nodo, error) {
	desde := a.p
	n, err := a.primary()
	if err != nil {
		return nil, err
	}
	a.marca(n, desde) // con sus paréntesis, si los lleva
	llamadas := 0
	defer func() { a.prof -= llamadas }()
	for t := a.peek(); t.t == tLParen && esInvocable(n) && (!t.esp || esLambda(n)); t = a.peek() {
		a.prof++
		llamadas++
		if a.prof > maxAnidamiento {
			return nil, errSintaxis("la fórmula anida demasiado")
		}
		args, err := a.argumentos()
		if err != nil {
			return nil, err
		}
		n = a.marca(&nodo{clase: nApply, izq: n, args: args}, desde)
	}
	return n, nil
}

// parentesis es lo que va entre unos que no son de una función: ahí el separador es la UNIÓN.
func (a *analizador) parentesis() (*nodo, error) {
	e, err := a.compare()
	for err == nil && a.peek().t == tSep {
		a.p++
		var der *nodo
		if der, err = a.compare(); err != nil {
			break
		}
		if !esReferible(e) || !esReferible(der) {
			return nil, errSintaxis("la unión pide referencias")
		}
		e = &nodo{clase: nRefOp, str: ",", izq: e, der: der}
	}
	if err != nil {
		return nil, err
	}
	if c, err := a.next(); err != nil || c.t != tRParen {
		return nil, errSintaxis("falta «)»")
	}
	return e, nil
}

// errorEscrito es un error escrito en la fórmula. Al borrar una hoja, Excel deja `#REF!A1`
// (o `#REF!$A$1:B2`): la dirección que sigue ya no dice nada, y todo ello vale `#REF!`.
func (a *analizador) errorEscrito(t tok) (*nodo, error) {
	n := &nodo{clase: nErr, err: erroresLiterales[strings.ToUpper(t.v)]}
	if n.err != ErrRef {
		return n, nil
	}
	pegada := func() bool {
		w := a.peek()
		_, ok := parseRefEnd(w.v)
		return ok && !w.esp && (w.t == tWord || w.t == tNum)
	}
	if !pegada() {
		return n, nil
	}
	a.p++
	if a.peek().t == tColon {
		a.p++
		if !pegada() {
			return nil, errSintaxis("se esperaba una referencia tras «:»")
		}
		a.p++
	}
	return n, nil
}

func (a *analizador) primary() (*nodo, error) {
	t, err := a.next()
	if err != nil {
		return nil, err
	}
	switch t.t {
	case tNum:
		// Fila desnuda como extremo izquierdo de un rango de filas enteras: «3:5».
		if a.peek().t == tColon {
			if e, ok := parseRefEnd(t.v); ok && e.clase == extremoFila {
				a.p++
				return a.finishRange(e, "")
			}
		}
		return &nodo{clase: nNum, num: jsNumber(t.v)}, nil
	case tStr:
		return &nodo{clase: nStr, str: t.v}, nil
	case tArray:
		m, err := parseArrayLiteral(t.v)
		if err != nil {
			return nil, err
		}
		return &nodo{clase: nArray, matriz: m}, nil
	case tLParen:
		return a.parentesis()
	case tErr:
		return a.errorEscrito(t)
	case tWord, tQSheet:
		return a.reference(t)
	case tBracket:
		// Corchete suelto `[@Columna]`: referencia estructurada de la tabla implícita.
		return structuredNode("", t.v), nil
	default: // un operador o un cierre no abren una expresión
	}
	return nil, errSintaxis("token inesperado: «" + t.v + "»")
}

func (a *analizador) llamada(nombre string) (*nodo, error) {
	args, err := a.argumentos()
	if err != nil {
		return nil, err
	}
	return &nodo{clase: nCall, str: nombre, args: args}, nil
}

// argumentos lee «(arg1, arg2, …)», admitiendo argumentos omitidos entre separadores.
func (a *analizador) argumentos() ([]*nodo, error) {
	a.p++ // «(»
	var args []*nodo
	// Un argumento puede faltar entre dos separadores o antes del «)» tras un «,»; «F()»
	// sin nada sigue siendo cero argumentos.
	argumento := func() (*nodo, error) {
		if t := a.peek().t; t == tSep || t == tRParen {
			return &nodo{clase: nVacio}, nil
		}
		return a.compare()
	}
	if a.peek().t != tRParen {
		for {
			arg, err := argumento()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if a.peek().t != tSep {
				break
			}
			a.p++
		}
	}
	if c, err := a.next(); err != nil || c.t != tRParen {
		return nil, errSintaxis("falta «)» en la llamada")
	}
	return args, nil
}

// tramo une «Ene:Dic!B5», un tramo de hojas sin comillas, en una sola hoja «Ene:Dic». Con
// ellas ya llega en una pieza. `A1:Hoja2!B9` no lo es: «A1» no puede ser una hoja.
func (a *analizador) tramo(head tok) tok {
	if head.t != tWord || a.peek().t != tColon || a.tras(1).t != tWord || a.tras(2).t != tBang {
		return head
	}
	if e, ok := parseRefEnd(head.v); ok && e.clase == extremoCelda {
		return head
	}
	otra := a.tras(1).v
	a.p += 2
	return tok{t: tQSheet, v: head.v + ":" + otra}
}

// cierraRango: ¿lo que sigue al «:» es el otro extremo escrito de un rango (y no una llamada,
// otra hoja o un nombre)?
func (a *analizador) cierraRango(clase int) bool {
	b := a.tras(1)
	if (b.t != tWord && b.t != tNum) || a.tras(2).t == tLParen || a.tras(2).t == tBang {
		return false
	}
	_, ok := parseRefEnd(b.v)
	return ok || clase != extremoCelda
}

// reference resuelve una palabra (o hoja) en ref, rango, llamada, booleano o nombre.
func (a *analizador) reference(head tok) (*nodo, error) {
	head = a.tramo(head)
	sheet, conHoja, word := "", false, head
	if a.peek().t == tBang {
		a.p++
		sheet, conHoja = head.v, true
		ref, err := a.next()
		if err == nil && ref.t == tErr {
			return a.errorEscrito(ref) // `Hoja1!#REF!`
		}
		// Tras «!» va una referencia: palabra (A1, A, $1…) o número (fila desnuda).
		if err != nil || (ref.t != tWord && ref.t != tNum) {
			return nil, errSintaxis("se esperaba una referencia tras «!»")
		}
		word = ref
	}
	// El original pregunta `!sheet`: una hoja de nombre vacío (''!A1) cuenta como sin
	// cualificar. ponytail: aquí además resuelve a la hoja en curso y no a una hoja «»,
	// porque Sheet vacío ES «sin cualificar»; nadie llama «» a una hoja.
	sinHoja := !conHoja || sheet == ""
	if sinHoja && a.peek().t == tBracket {
		b, _ := a.next()
		return structuredNode(word.v, b.v), nil
	}
	if sinHoja && a.peek().t == tLParen {
		return a.llamada(word.v)
	}
	if sinHoja {
		switch strings.ToUpper(word.v) {
		case "TRUE":
			return &nodo{clase: nBool, b: true}, nil
		case "FALSE":
			return &nodo{clase: nBool, b: false}, nil
		}
	}
	if e, ok := parseRefEnd(word.v); ok {
		if a.peek().t == tColon && a.cierraRango(e.clase) {
			a.p++
			return a.finishRange(e, sheet)
		}
		// Solo una CELDA suelta es referencia; una columna o fila sola cae a nombre.
		if e.clase == extremoCelda {
			return &nodo{clase: nRef, a: e.ref(sheet)}, nil
		}
	}
	return &nodo{clase: nName, str: word.v, hoja: sheet}, nil
}

// finishRange cierra un rango tras el «:»: exige extremos de la MISMA clase y
// normaliza los de eje entero invertidos (C:A → A:C).
func (a *analizador) finishRange(ini extremo, sheet string) (*nodo, error) {
	bt, err := a.next()
	if err != nil {
		return nil, err
	}
	fin, ok := extremo{}, false
	if bt.t == tWord || bt.t == tNum {
		fin, ok = parseRefEnd(bt.v)
	}
	if !ok {
		return nil, errSintaxis("se esperaba una referencia tras «:»")
	}
	if ini.clase != fin.clase {
		return nil, errSintaxis("extremos de rango incompatibles")
	}
	if ini.clase == extremoCelda {
		return &nodo{clase: nRange, a: ini.ref(sheet), z: fin.ref(sheet)}, nil
	}
	eje, invertir := ejeCol, ini.col > fin.col
	if ini.clase == extremoFila {
		eje, invertir = ejeFila, ini.fila > fin.fila
	}
	if invertir {
		ini, fin = fin, ini
	}
	return &nodo{clase: nRange, a: ini.ref(sheet), z: fin.ref(sheet), eje: eje}, nil
}

/* ---------- Referencias estructuradas de tabla ---------- */

// TableArea es el área de una referencia estructurada.
type TableArea string

// Las áreas de una tabla.
const (
	AreaData    TableArea = "data"
	AreaAll     TableArea = "all"
	AreaHeaders TableArea = "headers"
	AreaTotals  TableArea = "totals"
	// Dos a la vez: `[#Encabezados],[#Datos]` y `[#Datos],[#Totales]`.
	AreaHeadersData TableArea = "headersData"
	AreaDataTotals  TableArea = "dataTotals"
)

// TableQuery es la petición de resolución de `Tabla[Columna]`. Table vacío = tabla
// implícita (la que contiene la celda); HasColumn falso = solo se pide un área.
type TableQuery struct {
	Table     string
	Column    string
	HasColumn bool
	// ColumnTo es la última columna de un tramo, `Tabla[[Ene]:[Mar]]`; "" si es una sola.
	ColumnTo string
	Area     TableArea
	ThisRow  bool
}

func structuredNode(tabla, interior string) *nodo {
	q := ParseBracketSpec(interior)
	q.Table = tabla
	return &nodo{clase: nStructured, tabla: q}
}

var reEscape = expresion.Perezosa(`'([\[\]#'@])`)

func unescapeSpec(s string) string { return reEscape.ReplaceAllString(s, "$1") }

// sinEspacios quita lo que `\s` de JavaScript considera espacio (no solo el ASCII).
func sinEspacios(r rune) rune {
	if jsEspacio(r) {
		return -1
	}
	return r
}

var areas = map[string]TableArea{
	"todo": AreaAll, "all": AreaAll,
	"datos": AreaData, "data": AreaData,
	"cabeceras": AreaHeaders, "encabezados": AreaHeaders, "headers": AreaHeaders, "header": AreaHeaders,
	"totales": AreaTotals, "totals": AreaTotals, "total": AreaTotals,
}

// clasificar dice qué es un especificador simple: `#Área`, `@Columna`, `@` o un nombre de
// columna. El prefijo se mira SIN desescapar: `['@Total]` es una columna. Un área que no existe
// se pide como columna, que tampoco: #REF!, y no los datos.
func clasificar(crudo string) (columna string, conColumna bool, area TableArea, fila bool) {
	t := jsTrim(crudo)
	switch {
	case strings.HasPrefix(t, "#"):
		clave := jsLower(strings.Map(sinEspacios, t[1:]))
		if clave == "estafila" || clave == "thisrow" {
			return "", false, "", true
		}
		if a, ok := areas[clave]; ok {
			return "", false, a, false
		}
		return t, true, "", false
	case strings.HasPrefix(t, "@"):
		resto := jsTrim(t[1:])
		return unescapeSpec(resto), resto != "", "", true
	}
	return unescapeSpec(t), true, "", false
}

// grupoCorchete es un `[…]` de un especificador; tramo, si lleva «:» delante.
type grupoCorchete struct {
	texto string
	tramo bool
}

// bracketGroups extrae los grupos `[…]` de `[#Datos],[Columna]`.
func bracketGroups(inner string) []grupoCorchete {
	var partes []grupoCorchete
	tramo := false
	for i := 0; i < len(inner); {
		if inner[i] != '[' {
			tramo = tramo || inner[i] == ':'
			i++
			continue
		}
		depth, j := 1, i+1
		for j < len(inner) && depth > 0 {
			switch inner[j] {
			case '\'':
				j++ // el escape lo deshace clasificar
			case '[':
				depth++
			case ']':
				depth--
			}
			j++
		}
		fin := min(j, len(inner))
		if depth == 0 {
			fin--
		}
		partes = append(partes, grupoCorchete{inner[i+1 : fin], tramo})
		tramo, i = false, j
	}
	return partes
}

// areaDe junta las áreas pedidas: dos a la vez son `[#Encabezados],[#Datos]` y
// `[#Datos],[#Totales]`; otra pareja es todo.
func areaDe(pedidas map[TableArea]bool) TableArea {
	switch {
	case len(pedidas) == 0:
		return AreaData
	case len(pedidas) == 1:
		for a := range pedidas {
			return a
		}
	case len(pedidas) == 2 && pedidas[AreaData] && pedidas[AreaHeaders]:
		return AreaHeadersData
	case len(pedidas) == 2 && pedidas[AreaData] && pedidas[AreaTotals]:
		return AreaDataTotals
	}
	return AreaAll
}

// ParseBracketSpec interpreta el interior de un corchete estructurado. Función pura.
func ParseBracketSpec(inner string) TableQuery {
	var q TableQuery
	t := jsTrim(inner)
	if resto, ok := strings.CutPrefix(t, "@"); ok && strings.HasPrefix(jsTrim(resto), "[") {
		q.ThisRow, t = true, jsTrim(resto)
	}
	partes := []grupoCorchete{{texto: t}}
	if strings.HasPrefix(t, "[") {
		partes = bracketGroups(t)
	}
	pedidas := map[TableArea]bool{}
	for _, p := range partes {
		columna, conColumna, area, fila := clasificar(p.texto)
		if area != "" {
			pedidas[area] = true
		}
		q.ThisRow = q.ThisRow || fila
		switch {
		case !conColumna:
		case p.tramo && q.HasColumn:
			q.ColumnTo = columna
		default:
			q.Column, q.HasColumn = columna, true
		}
	}
	q.Area = areaDe(pedidas)
	return q
}

// parseFormula parsea una expresión; acepta un «=» inicial opcional.
func parseFormula(input string) (*nodo, error) {
	toks, err := lex(strings.TrimPrefix(input, "="), nil)
	if err != nil {
		return nil, err
	}
	return (&analizador{toks: toks}).todo()
}

// parseConTramos es parseFormula de una expresión SIN su «=», y dónde está cada nodo en ella
// (los argumentos omitidos, no).
func parseConTramos(src string) (*nodo, map[*nodo][2]int, error) {
	a := &analizador{donde: map[*nodo][2]int{}}
	var err error
	if a.toks, err = lex(src, &a.tramos); err != nil {
		return nil, nil, err
	}
	n, err := a.todo()
	return n, a.donde, err
}

func (a *analizador) todo() (*nodo, error) {
	n, err := a.compare()
	if err != nil {
		return nil, err
	}
	if a.p < len(a.toks) {
		return nil, errSintaxis("sobra «" + a.peek().v + "» tras la expresión")
	}
	return n, nil
}

// erroresLiterales son los errores que se pueden escribir en una fórmula, sueltos o como
// elemento de una constante matricial.
var erroresLiterales = map[string]Error{
	"#DIV/0!": ErrDiv0, "#VALUE!": ErrValue, "#NAME?": ErrName, "#REF!": ErrRef,
	"#N/A": ErrNA, "#NUM!": ErrNum, "#NULL!": ErrNull, "#SPILL!": ErrSpill, "#CALC!": ErrCalc, "#CIRC!": ErrCirc,
	"#¡DIV/0!": ErrDiv0, "#¡VALOR!": ErrValue, "#¿NOMBRE?": ErrName, "#¡REF!": ErrRef,
	"#N/D": ErrNA, "#¡NUM!": ErrNum, "#¡NULO!": ErrNull, "#¡DESBORDAMIENTO!": ErrSpill, "#¡CALC!": ErrCalc,
}

var reNumeroLiteral = expresion.Perezosa(`^[-+]?(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?$`)

// parseArrayLiteral es el interior de una constante matricial («1,2;3,4») como filas de
// valores: números con signo, textos entre comillas, VERDADERO/FALSO, errores y huecos. Todas
// las filas con las mismas columnas, como en Excel. Es `parseArrayLiteral` de parser.ts.
func parseArrayLiteral(inner string) (Matrix, error) {
	rows := Matrix{{}}
	var cur strings.Builder
	enTexto, eraTexto := false, false
	cierra := func() error {
		v, err := elementoLiteral(strings.TrimSpace(cur.String()), eraTexto)
		if err != nil {
			return err
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], v)
		cur.Reset()
		eraTexto = false
		return nil
	}
	for _, c := range inner {
		switch {
		case c == '"':
			enTexto, eraTexto = !enTexto, true
			cur.WriteRune(c)
		case !enTexto && c == ',':
			if err := cierra(); err != nil {
				return nil, err
			}
		case !enTexto && c == ';':
			if err := cierra(); err != nil {
				return nil, err
			}
			rows = append(rows, []Value{})
		default:
			cur.WriteRune(c)
		}
	}
	if err := cierra(); err != nil {
		return nil, err
	}
	for _, r := range rows {
		if len(r) != len(rows[0]) {
			return nil, errSintaxis("las filas de una constante matricial deben tener las mismas columnas")
		}
	}
	return rows, nil
}

// elementoLiteral lee un elemento de una constante matricial; `entrecomillado` dice que llevaba
// comillas («""» es un texto vacío y no un hueco).
func elementoLiteral(t string, entrecomillado bool) (Value, error) {
	switch {
	case entrecomillado:
		if len(t) < 2 || t[0] != '"' || t[len(t)-1] != '"' || strings.Contains(strings.ReplaceAll(t[1:len(t)-1], `""`, ""), `"`) {
			return nil, errSintaxis("elemento de constante matricial no válido")
		}
		return strings.ReplaceAll(t[1:len(t)-1], `""`, `"`), nil
	case t == "":
		return "", nil
	case strings.EqualFold(t, "TRUE") || strings.EqualFold(t, "VERDADERO"):
		return true, nil
	case strings.EqualFold(t, "FALSE") || strings.EqualFold(t, "FALSO"):
		return false, nil
	case erroresLiterales[strings.ToUpper(t)] != "":
		return erroresLiterales[strings.ToUpper(t)], nil
	case reNumeroLiteral.MatchString(t):
		return jsNumber(t), nil
	}
	return nil, errSintaxis("elemento de constante matricial no válido: «" + t + "»")
}
