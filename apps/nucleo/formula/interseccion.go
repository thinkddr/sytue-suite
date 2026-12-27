// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package formula

import (
	"strconv"
	"strings"
)

// Una fórmula que da varias celdas en el editor, en un fichero puede dar una sola: la de una
// celda que no es de matriz lee, de cada rango donde cabe un valor, el de su fila (la
// intersección implícita de Excel, «@»). `=BUSCARV(A1:A9;Datos!B:C;2;0)` es eso, y sin el «@»
// derramaría nueve celdas.

// PideMatriz dice, sin calcularla, si una fórmula (sin su «=») puede hacer algo elemento a
// elemento o dar varias celdas.
func PideMatriz(f string) bool {
	ast, err := parseFormula(f)
	if err != nil {
		return false
	}
	pide := mightSpill(ast)
	recorrerNodos(ast, func(n *nodo) {
		if n.clase == nBinary || n.clase == nUnary || n.clase == nPercent || n.clase == nCall || n.clase == nApply {
			pide = pide || mightSpill(n)
		}
	})
	return pide
}

// SinMatriz es la fórmula de una celda (con su «=») con los «@» que hacen falta para que dé un
// solo valor, y ninguno más; la misma si ya lo da. La celda queda en el motor con ella.
func (e *Engine) SinMatriz(hoja string, col, fila int, f string) string {
	una := func(texto string) bool {
		e.SetCellAt(hoja, col, fila, texto)
		_, _, matriz := e.Extension(hoja, col, fila)
		return !matriz && e.ValueAt(hoja, col, fila) != Value(ErrSpill)
	}
	if una(f) {
		return f
	}
	if ast, err := parseFormula(f); err == nil && ast.clase == nCall && funcionesArray[strings.ToUpper(ast.str)] {
		if envuelta := "=@" + f[1:]; una(envuelta) { // `=FILTRAR(…)`: el primero de los suyos
			return envuelta
		}
	}
	inicios := iniciosDeRango(f)
	if len(inicios) > 0 && len(inicios) <= 32 {
		con := make([]bool, len(inicios))
		for i := range con {
			con[i] = true
		}
		if una(conArrobas(f, inicios, con)) {
			for i := range con {
				con[i] = false
				if !una(conArrobas(f, inicios, con)) {
					con[i] = true
				}
			}
			f = conArrobas(f, inicios, con)
			una(f)
			return f
		}
	}
	una(f)
	return f
}

// iniciosDeRango es dónde empieza cada cosa de una fórmula que puede tener varias celdas: un
// rango, una tabla o un nombre.
func iniciosDeRango(f string) []int {
	var out []int
	toks := TokenizeFx(f)
	fin := 0 // lo de antes ya es de una referencia
	refs := ExtractRefs(f)
	for i, t := range toks {
		if t.Inicio < fin || (i > 0 && f[t.Inicio-1] == '@') {
			continue
		}
		if len(refs) > 0 && refs[0].Inicio <= t.Inicio {
			r := refs[0]
			refs, fin = refs[1:], r.Fin
			if strings.ContainsRune(r.Texto, ':') || strings.HasPrefix(f[r.Fin:], "#") {
				out = append(out, r.Inicio)
			}
			continue
		}
		if t.T != FxWord {
			continue
		}
		resto := f[t.Fin:]
		if strings.HasPrefix(resto, "[") {
			fin = saltarOpaco(f, t.Fin)
		}
		up := strings.ToUpper(t.V)
		if !strings.HasPrefix(strings.TrimLeft(resto, " "), "(") && !strings.HasPrefix(resto, "!") && up != "TRUE" && up != "FALSE" {
			out = append(out, t.Inicio)
		}
	}
	return out
}

func conArrobas(f string, inicios []int, con []bool) string {
	var b strings.Builder
	desde := 0
	for i, ini := range inicios {
		b.WriteString(f[desde:ini])
		if con[i] {
			b.WriteByte('@')
		}
		desde = ini
	}
	b.WriteString(f[desde:])
	return b.String()
}

// SinArrobas quita de la fórmula de una celda (con su «=») los «@» que en una celda que no es de
// matriz ya van implícitos, que es como lo escriben los ficheros: `=@A1:A9*2` es `=A1:A9*2`,
// pero `=SUMA(@A1:A9)` no es `=SUMA(A1:A9)`.
func (e *Engine) SinArrobas(hoja string, col, fila int, f string) string {
	original := f
	for i := len(f) - 1; i > 0; i-- {
		if f[i] != '@' || dentroDeTexto(f, i) {
			continue
		}
		sin := f[:i] + f[i+1:]
		e.SetCellAt(hoja, col, fila, sin)
		if _, _, matriz := e.Extension(hoja, col, fila); matriz || e.ValueAt(hoja, col, fila) == Value(ErrSpill) {
			f = sin
		}
	}
	e.SetCellAt(hoja, col, fila, original)
	return f
}

// dentroDeTexto dice si f[i] está en una cadena, en una hoja entre comillas o en los corchetes
// de una tabla.
func dentroDeTexto(f string, i int) bool {
	for j := 0; j <= i; {
		if fin := saltarOpaco(f, j); fin > j {
			if fin > i {
				return true
			}
			j = fin
			continue
		}
		j++
	}
	return false
}

// ConRangos escribe como rangos lo que solo Excel sabe nombrar de otra manera: `Tabla[Col]` y
// `A1#`. Es la fórmula de la celda dada, con su «=».
func (e *Engine) ConRangos(hoja string, col, fila int, f string) string {
	if !strings.ContainsAny(f, "[#") {
		return f
	}
	refs := ExtractRefsCon(f, func(q TableQuery) (string, Rect, bool) {
		if e.tableResolver == nil {
			return "", Rect{}, false
		}
		r, err := e.tableResolver(q, Here{hoja, col, fila})
		if err != "" || r == nil {
			return "", Rect{}, false
		}
		return r.Sheet, Rect{r.C1, r.R1, r.C2, r.R2}, true
	})
	for i := len(refs) - 1; i >= 0; i-- {
		r := refs[i]
		tabla := strings.HasSuffix(r.Texto, "]")
		derrame := strings.HasPrefix(f[r.Fin:], "#")
		if EsDeOtroLibro(r.Hoja) || !tabla && !derrame {
			continue
		}
		rect, fin := r.Rect, r.Fin
		de := r.Hoja
		if de == "" {
			de = hoja
		}
		if derrame {
			cols, filas, _ := e.Extension(de, rect.C1, rect.R1)
			rect.C2, rect.R2, fin = rect.C1+cols-1, rect.R1+filas-1, fin+1
		}
		texto := "$" + NumToCol(rect.C1) + "$" + strconv.Itoa(rect.R1+1)
		if rect.C1 != rect.C2 || rect.R1 != rect.R2 {
			texto += ":$" + NumToCol(rect.C2) + "$" + strconv.Itoa(rect.R2+1)
		}
		if !strings.EqualFold(de, hoja) {
			texto = PrefijoHoja(de) + texto
		}
		f = f[:r.Inicio] + texto + f[fin:]
	}
	return f
}
