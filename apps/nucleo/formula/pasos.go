// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"slices"
	"strings"
)

// Evaluar una fórmula paso a paso: la gemela de `packages/formula/src/pasos.ts`, con los
// mismos vectores (testdata/pasos.json). Allí está explicado.

// Paso es la fórmula antes de calcular una de sus partes, en tres trozos, y lo que da. Todo
// como se guarda: con los nombres en inglés y el punto decimal.
type Paso struct {
	Antes, Parte, Despues, Valor string
	// Celda es la que se lee, si el paso es leer una.
	Celda *CellRef
}

const (
	maxPasos          = 300 // de ahí en adelante, de una vez
	maxValoresDePasos = 40
)

var (
	// funcionesOpacas ligan nombres dentro de sus argumentos: por dentro no se pueden
	// calcular sueltas.
	funcionesOpacas = conjunto("LET LAMBDA MAP REDUCE SCAN BYROW BYCOL MAKEARRAY ISOMITTED GROUPBY PIVOTBY")
	// funcionesDeReferencia miran la referencia y no lo que hay en ella.
	funcionesDeReferencia = conjunto("ROW ROWS COLUMN COLUMNS OFFSET CELL FORMULATEXT ISFORMULA ISREF AREAS SHEET SHEETS SUBTOTAL AGGREGATE GETPIVOTDATA")
)

func comoSeEscribe(v Value) string {
	if s, ok := v.(string); ok {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	if v == nil {
		return `""`
	}
	return Display(v)
}

func comoSeEscriben(m Matrix) string {
	if v, ok := unico(m); ok {
		return comoSeEscribe(v)
	}
	quedan := maxValoresDePasos
	var filas []string
	for _, f := range m {
		if quedan <= 0 {
			break
		}
		celdas := make([]string, 0, len(f))
		for _, v := range f[:min(quedan, len(f))] {
			celdas = append(celdas, comoSeEscribe(v))
		}
		filas = append(filas, strings.Join(celdas, ","))
		quedan -= len(f)
	}
	out := "{" + strings.Join(filas, ";")
	if quedan < 0 || len(filas) < len(m) {
		out += "…"
	}
	return out + "}"
}

func unico(m Matrix) (Value, bool) {
	if len(m) == 1 && len(m[0]) == 1 {
		return m[0][0], true
	}
	return nil, false
}

// calculado es un tramo de la fórmula que ya se ha cambiado por su valor.
type calculado struct {
	ini, fin int
	valor    string
}

type evaluacion struct {
	valorDe func(formula string) Matrix
	src     string
	raiz    *nodo
	donde   map[*nodo][2]int
	pasos   []Paso
	hechos  []calculado // en orden y sin solaparse
}

// Pasos es `pasosDeFormula`: los de f como si estuviera en (col, row) de la hoja. nil si no se
// entiende o no hay nada que calcular (`=5`).
func (e *Engine) Pasos(sheet, f string, col, row int) []Paso {
	src := strings.TrimPrefix(f, "=")
	ast, donde, err := parseConTramos(src)
	if err != nil {
		return nil
	}
	x := &evaluacion{
		valorDe: func(f string) Matrix { return e.EvaluarMatriz(sheet, f, col, row) },
		src:     src, raiz: ast, donde: donde,
	}
	x.recorrer(ast)
	return x.pasos
}

func (x *evaluacion) texto(ini, fin int) string {
	var out strings.Builder
	i := ini
	for _, h := range x.hechos {
		if h.ini < ini || h.fin > fin {
			continue
		}
		out.WriteString(x.src[i:h.ini] + h.valor)
		i = h.fin
	}
	out.WriteString(x.src[i:fin])
	return out.String()
}

func (x *evaluacion) valor(n *nodo) Matrix {
	t := x.donde[n]
	return x.valorDe(x.src[t[0]:t[1]])
}

func (x *evaluacion) lleno(n *nodo) bool { return len(x.pasos) >= maxPasos && n != x.raiz }

func (x *evaluacion) paso(n *nodo) {
	if !x.lleno(n) {
		x.pasoCon(n, x.valor(n))
	}
}

func (x *evaluacion) pasoCon(n *nodo, m Matrix) {
	t := x.donde[n]
	p := Paso{Antes: x.texto(0, t[0]), Parte: x.texto(t[0], t[1]), Despues: x.texto(t[1], len(x.src)), Valor: comoSeEscriben(m)}
	if n.clase == nRef {
		p.Celda = &n.a
	}
	x.pasos = append(x.pasos, p)
	i := slices.IndexFunc(x.hechos, func(h calculado) bool { return h.ini >= t[0] })
	if i < 0 {
		i = len(x.hechos)
	}
	x.hechos = slices.DeleteFunc(x.hechos, func(h calculado) bool { return h.fin > t[0] && h.ini < t[1] })
	x.hechos = slices.Insert(x.hechos, i, calculado{t[0], t[1], p.Valor})
}

func (x *evaluacion) recorrer(n *nodo) {
	if x.lleno(n) {
		return
	}
	switch n.clase {
	case nRef, nImplicito, nApply:
		x.paso(n)
	case nName, nStructured:
		m := x.valor(n)
		if _, uno := unico(m); uno || n == x.raiz { // un rango se queda como está escrito
			x.pasoCon(n, m)
		}
	case nUnary, nPercent:
		if n.izq.clase == nNum { // -5 y 5% ya son un valor
			return
		}
		x.recorrer(n.izq)
		x.paso(n)
	case nBinary:
		x.recorrer(n.izq)
		x.recorrer(n.der)
		x.paso(n)
	case nCall:
		x.llamada(n)
		x.paso(n)
	case nRange, nRefOp, nDerrame:
		if n == x.raiz {
			x.paso(n)
		}
	default: // lo que ya es un valor
	}
}

// llamada recorre los argumentos que hay que calcular antes que la función.
func (x *evaluacion) llamada(n *nodo) {
	nombre := strings.ToUpper(n.str)
	if funcionesOpacas[nombre] || len(n.args) == 0 {
		return
	}
	primero := n.args[0]
	switch nombre {
	case "IF":
		x.recorrer(primero)
		rama := 2
		if v, ok := x.unicoDe(primero); !ok {
			return
		} else if si, err := CoerceBoolean(v); err != "" {
			return
		} else if si {
			rama = 1
		}
		if rama < len(n.args) {
			x.recorrer(n.args[rama])
		}
	case "IFERROR", "IFNA":
		x.recorrer(primero)
		v, _ := x.unicoDe(primero)
		if err, falla := v.(Error); falla && (nombre == "IFERROR" || err == ErrNA) && len(n.args) > 1 {
			x.recorrer(n.args[1])
		}
	case "IFS", "SWITCH", "CHOOSE": // solo lo que decide qué rama se toma
		x.recorrer(primero)
	default:
		for _, a := range n.args {
			if !funcionesDeReferencia[nombre] || a.clase != nRef && a.clase != nName && a.clase != nStructured {
				x.recorrer(a)
			}
		}
	}
}

func (x *evaluacion) unicoDe(n *nodo) (Value, bool) {
	if n.clase == nVacio {
		return nil, false
	}
	return unico(x.valor(n))
}
