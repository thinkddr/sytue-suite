// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// A qué rango APUNTA un nodo: una referencia escrita, un nombre que es una, los operadores
// de referencia y las funciones que devuelven una. Es la parte de engine.ts que empieza en
// `hojaDe` y, abajo, `refs.ts`.

// hojaDe es el nombre de hoja tal como lo tiene el libro (sin distinguir mayúsculas). Si no
// existe, el escrito: al leerlo será #REF!.
func (e *Engine) hojaDe(escrita, defSheet string) string {
	if escrita == "" {
		return defSheet
	}
	if h := e.hojas[escrita]; h != "" {
		return h
	}
	if h := e.hojas[jsLower(escrita)]; h != "" {
		return h
	}
	return escrita
}

func (e *Engine) toRefRange(ref CellRef, defSheet string) RefRange {
	return RefRange{e.hojaDe(ref.Sheet, defSheet), ref.Col, ref.Row, ref.Col, ref.Row}
}

// tramoDeHojas son las hojas de un tramo «Ene:Dic», en el orden del libro; ninguna si falta
// alguna de las dos, y false si no es un tramo.
func (e *Engine) tramoDeHojas(sheet string) ([]string, bool) {
	a, b, ok := strings.Cut(sheet, ":")
	if !ok || e.hojas[sheet] != "" {
		return nil, false
	}
	i, j := slices.Index(e.names, e.hojaDe(a, "")), slices.Index(e.names, e.hojaDe(b, ""))
	if i < 0 || j < 0 {
		return nil, true
	}
	return e.names[min(i, j) : max(i, j)+1], true
}

// unirRangos es el rectángulo que abarca dos rangos de la misma hoja (el operador «:»).
func unirRangos(a, b RefRange) (*RefRange, Error) {
	if a.Sheet != b.Sheet {
		return nil, ErrValue
	}
	return &RefRange{a.Sheet, min(a.C1, b.C1), min(a.R1, b.R1), max(a.C2, b.C2), max(a.R2, b.R2)}, ""
}

// rectanguloFijo es el rango de `A1:A2:A5`, que se sabe sin evaluar nada; nil si algún
// extremo es calculado. Solo sirve para decidirlo, y por eso la hoja da igual.
func (e *Engine) rectanguloFijo(n *nodo) *RefRange {
	switch {
	case n.clase == nRef:
		rr := e.toRefRange(n.a, "")
		return &rr
	case n.clase == nRange:
		rr := e.rangeToRefRange(n, "")
		return &rr
	case n.clase == nRefOp && n.str == ":":
		a, b := e.rectanguloFijo(n.izq), e.rectanguloFijo(n.der)
		if a != nil && b != nil {
			u, _ := unirRangos(*a, *b)
			return u
		}
	}
	return nil
}

// evalRef es el rango al que apunta un nodo; un error si la referencia no existe, y nil si el
// nodo es un valor.
func (e *Engine) evalRef(n *nodo, env *entorno) (rr *RefRange, err Error) {
	switch n.clase {
	case nRef:
		x := e.toRefRange(n.a, env.hoja)
		return &x, ""
	case nRange:
		x := e.rangeToRefRange(n, env.hoja)
		return &x, ""
	case nStructured:
		return e.resolveTableRef(n, Here{env.hoja, env.col, env.fila})
	case nErr:
		return nil, n.err
	case nName:
		if circ := e.conNombre(n, env, func(ast *nodo, env *entorno) { rr, err = e.evalRef(ast, env) }); circ != "" {
			return nil, circ
		}
		return rr, err
	case nDerrame:
		return e.refDerrame(n.izq, env)
	case nImplicito:
		if rr, err = e.evalRef(n.izq, env); rr == nil {
			return nil, err
		}
		return interseccionImplicita(*rr, env)
	case nRefOp:
		return e.evalRefOp(n, env)
	case nCall:
		return e.refDeLlamada(n, env)
	default:
		return nil, ""
	}
}

// evalRefOp es `A:B` y `A B` entre referencias. La unión no es un rectángulo: nil, y sus
// valores los da evalNodoRef.
func (e *Engine) evalRefOp(n *nodo, env *entorno) (*RefRange, Error) {
	if n.str == "," {
		return nil, ""
	}
	var lados [2]RefRange
	for i, x := range []*nodo{n.izq, n.der} {
		rr, err := e.evalRef(x, env)
		if err == "" && rr == nil {
			err = ErrValue
		}
		if err != "" {
			return nil, err
		}
		lados[i] = *rr
	}
	a, b := lados[0], lados[1]
	if n.str == ":" {
		return unirRangos(a, b)
	}
	x := RefRange{a.Sheet, max(a.C1, b.C1), max(a.R1, b.R1), min(a.C2, b.C2), min(a.R2, b.R2)}
	if a.Sheet != b.Sheet || x.C1 > x.C2 || x.R1 > x.R2 {
		return nil, ErrNull
	}
	return &x, ""
}

// evalNodoRef son los valores de un operador de referencia, de `@A1:A9` o de `A1#`.
func (e *Engine) evalNodoRef(n *nodo, env *entorno) Matrix {
	if n.clase == nRefOp && n.str == "," {
		// La unión son los valores de cada parte, uno debajo de otro.
		var out Matrix
		for _, x := range []*nodo{n.izq, n.der} {
			for _, fila := range e.evalNodeMatrix(x, env.enMatriz()) {
				for _, v := range fila {
					out = append(out, []Value{v})
				}
			}
		}
		return out
	}
	rr, err := e.evalRef(n, env)
	switch {
	case err != "":
		return uno(err)
	case rr != nil:
		return e.resolveRange(*rr)
	case n.clase == nImplicito: // `@` sobre un valor: el primero de los que haya
		return uno(en(e.evalNodeMatrix(n.izq, env), 0, 0, ErrValue))
	}
	return uno(ErrValue)
}

// esReferencia: ¿el nodo es, sin evaluarlo, una referencia? (Un nombre puede serlo o no.)
func esReferencia(n *nodo) bool {
	switch n.clase {
	case nRef, nRange, nStructured, nRefOp, nDerrame, nName:
		return true
	case nCall:
		return referenciales(n.str) != nil
	default:
		return false
	}
}

// areasDe son las áreas de una referencia: dos en `(A1:A3,C1)` (AREAS).
func areasDe(n *nodo) int {
	if n != nil && n.clase == nRefOp && n.str == "," {
		return areasDe(n.izq) + areasDe(n.der)
	}
	return 1
}

// referenciales son las que devuelven una referencia: el motor las resuelve a rango cuando
// hace falta uno. nil si `nombre` no es de ellas.
func referenciales(nombre string) func(c *FnCtx, args []*Arg) (*RefRange, Error) {
	switch strings.ToUpper(nombre) {
	case "OFFSET":
		return refDeOffset
	case "INDIRECT":
		return refDeIndirect
	case "INDEX":
		return refDeIndex
	}
	return nil
}

func (e *Engine) refDeLlamada(n *nodo, env *entorno) (*RefRange, Error) {
	if f := referenciales(n.str); f != nil {
		args := e.makeArgs(n.args, env)
		rr, err := f(env.ctx, args)
		if elevadosDe(args) > 0 {
			return nil, "" // `INDEX(A1:A9,{1,3})` no es un rango: son los valores que da la llamada
		}
		return rr, err
	}
	nombre := strings.ToUpper(n.str)
	if nombre != "IF" && nombre != "CHOOSE" || len(n.args) < 2 {
		return nil, ""
	}
	// Solo si lo que se elige es una referencia: si no, elegir ya habría evaluado de más.
	if slices.ContainsFunc(n.args[1:], func(a *nodo) bool { return !esReferencia(a) }) {
		return nil, ""
	}
	conds := e.evalNodeMatrix(n.args[0], env)
	if f, c := dims(conds); f > 1 || c > 1 {
		return nil, ""
	}
	cond := en(conds, 0, 0, Vacia{})
	if nombre == "IF" {
		b, err := CoerceBoolean(cond)
		switch {
		case err != "":
			return nil, err
		case b:
			return e.evalRef(n.args[1], env)
		case len(n.args) > 2:
			return e.evalRef(n.args[2], env)
		}
		return nil, ""
	}
	i, err := CoerceNumber(cond)
	if err != "" {
		return nil, err
	}
	if !(i >= 1) || i >= float64(len(n.args)) {
		return nil, ErrValue
	}
	return e.evalRef(n.args[int(i)], env)
}

// refDerrame es `A1#`: el rectángulo que derrama A1; #REF! si no derrama nada.
func (e *Engine) refDerrame(n *nodo, env *entorno) (*RefRange, Error) {
	rr, err := e.evalRef(n, env)
	if err != "" {
		return nil, err
	}
	if rr == nil || rr.C1 != rr.C2 || rr.R1 != rr.R2 {
		return nil, ErrRef
	}
	v := e.evalCell(rr.Sheet, rr.C1, rr.R1)
	if sp := e.spills[celdaK(rr.Sheet, rr.C1, rr.R1)]; sp != nil {
		return &RefRange{sp.hoja, sp.c1, sp.r1, sp.c2, sp.r2}, ""
	}
	if err, ok := v.(Error); ok {
		return nil, err
	}
	return nil, ErrRef
}

// interseccionImplicita es `@A1:A9`: la celda del rango que está en la fila (o en la columna)
// de la fórmula.
func interseccionImplicita(rr RefRange, env *entorno) (*RefRange, Error) {
	switch {
	case rr.C1 == rr.C2 && rr.R1 == rr.R2:
		return &rr, ""
	case rr.C1 == rr.C2 && env.fila >= rr.R1 && env.fila <= rr.R2:
		return &RefRange{rr.Sheet, rr.C1, env.fila, rr.C1, env.fila}, ""
	case rr.R1 == rr.R2 && env.col >= rr.C1 && env.col <= rr.C2:
		return &RefRange{rr.Sheet, env.col, rr.R1, env.col, rr.R1}, ""
	}
	return nil, ErrValue
}

/* ---------- OFFSET, INDIRECT e INDEX ---------- */

// Tope de filas y de columnas de una referencia calculada: más allá no hay hoja.
const (
	maxFilaRef = 1 << 21
	maxColRef  = 1 << 15
)

// refDeOffset es OFFSET(ref, filas, cols, [alto], [ancho]). Un alto o un ancho negativos
// cuentan hacia arriba o hacia la izquierda desde la celda desplazada, como en Excel.
func refDeOffset(_ *FnCtx, args []*Arg) (*RefRange, Error) {
	if len(args) < 3 || len(args) > 5 || args[0].Ref() == nil {
		return nil, ErrValue
	}
	base := args[0].Ref()
	v := [4]float64{0, 0, float64(base.R2 - base.R1 + 1), float64(base.C2 - base.C1 + 1)}
	for i := range v {
		if i >= 2 && i+1 < len(args) && args[i+1].Omitido() {
			continue
		}
		n, err := intOpc(args, i+1, v[i])
		if err != "" {
			return nil, err
		}
		v[i] = n
	}
	dr, dc, h, w := v[0], v[1], v[2], v[3]
	r1, c1 := float64(base.R1)+dr+math.Min(0, h+1), float64(base.C1)+dc+math.Min(0, w+1)
	if h == 0 || w == 0 || !(r1 >= 0) || !(c1 >= 0) || !(r1+math.Abs(h) <= maxFilaRef) || !(c1+math.Abs(w) <= maxColRef) {
		return nil, ErrRef
	}
	return &RefRange{base.Sheet, int(c1), int(r1), int(c1 + math.Abs(w) - 1), int(r1 + math.Abs(h) - 1)}, ""
}

var reR1C1 = expresion.Perezosa(`(?i)^(?:(.*)!)?R(\d{1,7}|\[-?\d{1,7}\])?C(\d{1,7}|\[-?\d{1,7}\])?(:R(\d{1,7}|\[-?\d{1,7}\])?C(\d{1,7}|\[-?\d{1,7}\])?)?$`)

// refR1C1 es «R2C3», «R[-1]C» o «Hoja!R1C1:R3C1», respecto a la celda que lo evalúa.
func refR1C1(c *FnCtx, texto string) *RefRange {
	m := reR1C1.FindStringSubmatch(texto)
	if m == nil {
		return nil
	}
	eje := func(t string, aqui int) int {
		n, _ := strconv.Atoi(strings.Trim(t, "[]"))
		switch {
		case t == "":
			return aqui
		case t[0] == '[':
			return aqui + n
		}
		return n - 1
	}
	f1, c1 := eje(m[2], c.Here.Row), eje(m[3], c.Here.Col)
	f2, c2 := f1, c1
	if m[4] != "" {
		f2, c2 = eje(m[5], c.Here.Row), eje(m[6], c.Here.Col)
	}
	if min(f1, f2, c1, c2) < 0 || max(f1, f2) >= maxFilaRef || max(c1, c2) >= maxColRef {
		return nil
	}
	sheet := c.Here.Sheet
	if i := strings.LastIndexByte(texto, '!'); i >= 0 {
		// La hoja la lee el parser de siempre, con sus comillas.
		rr := c.ParseRef(texto[:i] + "!A1")
		if rr == nil {
			return nil
		}
		sheet = rr.Sheet
	}
	return &RefRange{sheet, min(c1, c2), min(f1, f2), max(c1, c2), max(f1, f2)}
}

// refDeIndirect es INDIRECT(texto, [a1=TRUE]): la referencia que dice el texto, en A1 o en
// R1C1.
func refDeIndirect(c *FnCtx, args []*Arg) (*RefRange, Error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, ErrValue
	}
	t, err := CoerceText(args[0].Value())
	if err != "" {
		return nil, err
	}
	a1 := true
	if len(args) == 2 && !args[1].Omitido() {
		if a1, err = CoerceBoolean(args[1].Value()); err != "" {
			return nil, err
		}
	}
	var rr *RefRange
	if a1 {
		rr = c.ParseRef(jsTrim(t))
	} else {
		rr = refR1C1(c, jsTrim(t))
	}
	if rr == nil {
		return nil, ErrRef
	}
	return rr, ""
}

// celdaDeIndex son la fila y la columna que pide INDEX (1-based; 0 es «toda»), sobre
// filas × cols.
func celdaDeIndex(args []*Arg, filas, cols int) (ri, ci int, err Error) {
	r, err := intOpc(args, 1, 0)
	if err != "" {
		return 0, 0, err
	}
	c := 0.0 // 2D con la columna omitida: la fila entera
	switch {
	case len(args) == 3:
		if c, err = intOpc(args, 2, 0); err != "" {
			return 0, 0, err
		}
	case filas == 1:
		c, r = r, 1 // fila única: el índice es la columna
	case cols == 1:
		c = 1
	}
	switch {
	case r < 0 || c < 0 || math.IsNaN(r+c):
		return 0, 0, ErrValue
	case r > float64(filas) || c > float64(cols):
		return 0, 0, ErrRef
	}
	return int(r), int(c), ""
}

// refDeIndex: INDEX sobre una referencia es una referencia, `SUM(A1:INDEX(A:A,9))`. nil si el
// primer argumento es una matriz de valores.
func refDeIndex(_ *FnCtx, args []*Arg) (*RefRange, Error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, ErrValue
	}
	ref := args[0].Ref()
	if ref == nil {
		return nil, ""
	}
	filas, cols := ref.R2-ref.R1+1, ref.C2-ref.C1+1
	if filas <= 0 || cols <= 0 {
		return nil, ErrRef
	}
	ri, ci, err := celdaDeIndex(args, filas, cols)
	if err != "" {
		return nil, err
	}
	out := *ref
	if ri > 0 {
		out.R1, out.R2 = ref.R1+ri-1, ref.R1+ri-1
	}
	if ci > 0 {
		out.C1, out.C2 = ref.C1+ci-1, ref.C1+ci-1
	}
	return &out, ""
}

// leerRef es la función que lee lo que `f` dice.
func leerRef(f func(c *FnCtx, args []*Arg) (*RefRange, Error)) fn {
	return func(c *FnCtx, args []*Arg) any {
		rr, err := f(c, args)
		if err != "" {
			return err
		}
		return c.Resolve(*rr)
	}
}
