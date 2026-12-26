// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"slices"
	"sort"
	"strings"
	"time"
)

// RefRange es un rango resuelto: rectángulo [C1..C2] × [R1..R2] de una hoja, 0-based.
type RefRange struct {
	Sheet          string
	C1, R1, C2, R2 int
}

// Here es la celda que se está evaluando (0-based).
type Here struct {
	Sheet    string
	Col, Row int
}

// TableResolver es el resolutor INYECTABLE de tablas (lo provee el editor, dueño del
// mapa tabla→rango). Devuelve el rango, o un error concreto (#VALUE! si `@` cae fuera,
// #REF! si la columna no existe), o (nil, "") y el motor asume #REF!.
type TableResolver func(q TableQuery, here Here) (*RefRange, Error)

// Arg es un argumento de función, PEREZOSO: el motor no lo evalúa hasta que la función
// lo pide, y eso es lo que permite el cortocircuito de IF/AND/OR.
type Arg struct {
	e   *Engine
	n   *nodo
	env *entorno

	mv      Matrix // entera: lo que pide quien lee una matriz
	uv      Matrix // para quien pide un solo valor
	limpia  Matrix // mv con las vacías como texto vacío
	ref     *RefRange
	mvOK    bool
	uvOK    bool
	limpOK  bool
	refOK   bool
	elevado bool // se le pidió un valor y son varios: ver llamar
}

// Value da el argumento como escalar: un rango 1×1 colapsa a su valor. Con uno de varias
// celdas, la función se llama una vez por elemento (llamar). Memorizado.
func (a *Arg) Value() Value { return sinVacia(a.valor()) }

// valor es Value distinguiendo la celda vacía, que es Vacia y no un texto vacío. Lo usan las
// funciones que devuelven lo que leen (IF, INDEX, SORT).
func (a *Arg) valor() Value {
	if !a.uvOK {
		if a.env.matricial || !llevaEje(a.n) {
			a.uv, a.uvOK = a.cruda(), true
		} else {
			a.uv, a.uvOK = a.e.evalNodeMatrix(a.n, a.env), true
		}
	}
	if f, c := dims(a.uv); f > 1 || c > 1 {
		a.elevado = true
	}
	return collapse(a.uv)
}

// Matrix da el argumento como matriz; un escalar se envuelve en 1×1. Memorizado.
func (a *Arg) Matrix() Matrix {
	if !a.limpOK {
		a.limpia, a.limpOK = sinVacias(a.cruda()), true
	}
	return a.limpia
}

// cruda es Matrix con las celdas vacías como Vacia.
func (a *Arg) cruda() Matrix {
	if a.mvOK {
		return a.mv
	}
	// Una llamada que devuelve una referencia se evalúa una vez: con RANDBETWEEN dentro de
	// OFFSET, el rango que se mide y el que se lee tienen que ser el mismo.
	rr := a.ref
	if a.n.clase == nCall && referenciales(a.n.str) != nil {
		rr = a.Ref()
	}
	if a.mvOK {
		return a.mv // no era un rango, sino un error
	}
	if rr != nil {
		a.mv = a.e.resolveRange(*rr)
	} else {
		a.mv = a.e.evalNodeMatrix(a.n, a.env.enMatriz())
	}
	a.mvOK = true
	if !a.uvOK && (a.env.matricial || !llevaEje(a.n)) {
		a.uv, a.uvOK = a.mv, true
	}
	return a.mv
}

// suelto dice si es un solo valor que no sale de una celda. Es donde SUM, MIN o COUNT cuentan
// un VERDADERO o un texto numérico; en un rango o en una matriz los ignoran, y por eso
// `MIN(IF(A1:A9="Ana",B1:B9))` no ve los FALSO de quien no es Ana.
func (a *Arg) suelto() bool {
	if a.Ref() != nil {
		return false
	}
	f, c := dims(a.Matrix())
	return f == 1 && c == 1
}

// Literal dice si el argumento es un VALOR escrito en la fórmula —un texto entre comillas o
// el resultado de un operador— y no una referencia ni una llamada: es lo que Excel convierte
// a número en SUM, AVERAGE, COUNT… (Arg.literal de registry.ts).
func (a *Arg) Literal() bool {
	if a.n == nil {
		return false
	}
	c := a.n.clase
	return c == nStr || c == nBinary || c == nUnary || c == nPercent
}

// numeroDeLiteral es el número de un texto escrito como argumento: como CoerceNumber, pero
// el texto vacío no es un cero sino #VALUE!.
func numeroDeLiteral(s string) (float64, Error) {
	if jsTrim(s) == "" {
		return 0, ErrValue
	}
	return CoerceNumber(s)
}

// Ref da el rango si el argumento es una referencia —escrita, un nombre que lo es, o lo que
// devuelven OFFSET, INDIRECT, INDEX, IF y CHOOSE—, y nil si es un valor.
func (a *Arg) Ref() *RefRange {
	if a.refOK {
		return a.ref
	}
	a.refOK = true
	if a.n == nil {
		return nil
	}
	rr, err := a.e.evalRef(a.n, a.env)
	if err != "" {
		a.mv, a.mvOK = uno(err), true
		a.uv, a.uvOK = a.mv, true
		return nil
	}
	a.ref = rr
	return rr
}

// Omitido dice si falta entre dos separadores: `OFFSET(A1,1,0,,2)`.
func (a *Arg) Omitido() bool { return a.n != nil && a.n.clase == nVacio }

// Areas son las que tiene la referencia: dos en `(A1:A3,C1)` (AREAS).
func (a *Arg) Areas() int { return areasDe(a.n) }

// FnCtx es el contexto que el motor pasa a cada función.
type FnCtx struct {
	e    *Engine
	Here Here
}

// Now es el reloj inyectable (NOW/TODAY).
func (c *FnCtx) Now() time.Time { return c.e.clock() }

// Random es la fuente de azar inyectable (RAND/RANDBETWEEN).
func (c *FnCtx) Random() float64 { return c.e.rng() }

// Resolve lee un rango como matriz de valores.
func (c *FnCtx) Resolve(rr RefRange) Matrix { return c.e.resolveRange(rr) }

// ParseRef es el rango que nombra un texto —«A1:B2», «Hoja1!A:A», un nombre definido,
// `Tabla[Col]`— (INDIRECT); nil si no es una referencia.
func (c *FnCtx) ParseRef(text string) *RefRange {
	n, err := parseFormula(text)
	if err != nil || n.clase == nCall { // INDIRECT no ejecuta fórmulas
		return nil
	}
	rr, fallo := c.e.evalRef(n, &entorno{hoja: c.Here.Sheet, col: c.Here.Col, fila: c.Here.Row, ctx: c})
	if fallo != "" {
		return nil
	}
	return rr
}

// IsFormula dice si la celda superior izquierda del rango es una fórmula.
func (c *FnCtx) IsFormula(rr RefRange) bool {
	cel := c.e.cells[celdaK(rr.Sheet, rr.C1, rr.R1)]
	return cel != nil && (cel.ast != nil || cel.rota)
}

// FormulaText es el texto de la fórmula de la celda superior izquierda del rango, tal como
// se escribió, o false si no es una fórmula (FORMULATEXT).
func (c *FnCtx) FormulaText(rr RefRange) (string, bool) {
	cel := c.e.cells[celdaK(rr.Sheet, rr.C1, rr.R1)]
	if cel == nil || (cel.ast == nil && !cel.rota) {
		return "", false
	}
	return cel.raw, true
}

// SheetNames son los nombres de las hojas del libro, en orden (SHEET, SHEETS).
func (c *FnCtx) SheetNames() []string { return c.e.SheetNames() }

// ResolveTable resuelve una referencia estructurada anclada en la celda actual.
func (c *FnCtx) ResolveTable(q TableQuery) (*RefRange, Error) {
	if c.e.tableResolver == nil {
		return nil, ""
	}
	return c.e.tableResolver(q, c.Here)
}

// SubtotalCell dice si la celda es un SUBTOTAL o un AGGREGATE, o los lleva dentro: lo
// que esas dos funciones se saltan para no contar dos veces lo que ya resume otra.
func (c *FnCtx) SubtotalCell(sheet string, col, row int) bool {
	cel := c.e.cells[celdaK(sheet, col, row)]
	if cel == nil || cel.ast == nil {
		return false
	}
	if cel.sub == 0 {
		cel.sub = 2
		if llevaResumen(cel.ast) {
			cel.sub = 1
		}
	}
	return cel.sub == 1
}

// RowHidden es cómo está la fila: 0 se ve, 1 oculta a mano (un grupo contraído) y 2
// oculta por el filtro.
func (c *FnCtx) RowHidden(sheet string, row int) uint8 { return c.e.ocultas[sheet][row] }

// llevaResumen dice si el árbol llama a SUBTOTAL o a AGGREGATE en algún punto.
func llevaResumen(n *nodo) bool {
	if n == nil {
		return false
	}
	if n.clase == nCall && (strings.EqualFold(n.str, "SUBTOTAL") || strings.EqualFold(n.str, "AGGREGATE")) {
		return true
	}
	if llevaResumen(n.izq) || llevaResumen(n.der) {
		return true
	}
	return slices.ContainsFunc(n.args, llevaResumen)
}

// fn es la firma de TODA función de librería: devuelve un Value o una Matrix.
type fn = func(c *FnCtx, args []*Arg) any

// registro es la tabla nombre→implementación, en mayúsculas.
var registro = map[string]fn{}

// registrar fusiona una familia de funciones. Lo llaman los init() de cada fichero.
func registrar(tabla map[string]fn) {
	for nombre, f := range tabla {
		registro[strings.ToUpper(nombre)] = f
	}
}

// funcionesDelMotor son las que despacha el motor y no el registro: reciben el AST (un
// LAMBDA o un nombre) o necesitan el entorno (los parámetros del LAMBDA en curso). Es
// FUNCIONES_DEL_MOTOR de catalogo.ts.
var funcionesDelMotor = []string{
	"LET", "LAMBDA", "MAP", "REDUCE", "SCAN", "MAKEARRAY", "BYROW", "BYCOL",
	"ISOMITTED", "GROUPBY", "PIVOTBY",
}

// FunctionNames son los nombres (en mayúsculas) de todas las funciones que se pueden
// escribir en una fórmula —las del registro y las del motor—, ordenados. Para el
// autocompletado del editor (es nombresDeFunciones de catalogo.ts).
func FunctionNames() []string {
	out := make([]string, 0, len(registro)+len(funcionesDelMotor))
	for n := range registro {
		out = append(out, n)
	}
	out = append(out, funcionesDelMotor...)
	sort.Strings(out)
	return out
}
