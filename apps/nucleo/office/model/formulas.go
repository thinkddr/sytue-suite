// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package model

import (
	"path"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Las FÓRMULAS de un fichero. El editor las guarda como Excel en inglés; un .xlsx pide además
// los nombres con su prefijo, la marca de matriz y lo que dan, y un .ods, las referencias entre
// corchetes y sus propios nombres y operadores.

// formulaXlsx es una fórmula del editor (sin su «=») como va en un .xlsx; tabla, la que contiene
// la celda, si está en una.
func formulaXlsx(f, tabla string) string {
	return formula.ParaExcel(separadorArgumentos(f, ','), tabla)
}

// formulaDeXlsx es lo contrario.
func formulaDeXlsx(f string) string { return formula.DeExcel(strings.TrimSpace(f)) }

// a1FormulaToODF convierte una fórmula estilo A1 (A1+SUM(B1:B3)) a OpenFormula
// (of:=[.A1]+SUM([.B1:.B3])).
func a1FormulaToODF(expr string) string { return "of:=" + a1AODF(expr, false) }

// separadorArgumentos escribe los argumentos de una fórmula del editor separados por `sep`: la
// celda puede traerlos con «,» (la de un .xlsx o la escrita en inglés) o con «;» (la de un .ods
// o la escrita en español), y el motor acepta los dos, pero OOXML solo entiende «,» y
// OpenFormula solo «;». Las cadenas, los nombres de hoja entre comillas simples y las
// referencias estructuradas («Tabla[[#Datos],[Ventas]]») no se tocan.
//
// Las matrices constantes se escriben con la sintaxis de cada formato: el editor y OOXML las
// llevan como Excel («{1,2;3,4}»: «,» entre columnas y «;» entre filas), y OpenFormula con
// «;» entre columnas y «|» entre filas («{1;2|3;4}»). Calc lee la de Excel en un .ods como
// una matriz de una sola fila (o como un error), así que con sep = «;» se traducen.
func separadorArgumentos(expr string, sep byte) string {
	b := []byte(expr)
	var cierre byte // la comilla de la cadena o del nombre en el que se está, o 0
	llaves, corchetes := 0, 0
	for i := 0; i < len(b); i++ {
		ch := b[i]
		switch {
		case cierre != 0:
			if ch == cierre {
				cierre = 0 // una comilla doblada cierra y vuelve a abrir: el resultado es el mismo
			}
		case corchetes > 0:
			// Dentro de una referencia estructurada «'» escapa el carácter siguiente y las
			// comillas no abren cadena.
			switch ch {
			case '\'':
				i++
			case '[':
				corchetes++
			case ']':
				corchetes--
			}
		case ch == '[':
			corchetes++
		case ch == '"' || ch == '\'':
			cierre = ch
		case ch == '{':
			llaves++
		case ch == '}' && llaves > 0:
			llaves--
		case (ch == ',' || ch == ';') && llaves == 0:
			b[i] = sep
		case sep == ';' && matrizODF[ch] != 0:
			b[i] = matrizODF[ch]
		}
	}
	return string(b)
}

// matrizODF es el separador de OpenFormula de cada uno del editor dentro de una matriz
// constante: «,» (columnas) pasa a «;» y «;» (filas) pasa a «|».
var matrizODF = [256]byte{',': ';', ';': '|'}

// a1AODF es a1FormulaToODF sin el «of:=». Con hojaAbs, la hoja de cada referencia va
// en absoluto («[$Datos.$A$1]»), que es lo que pide un nombre definido: Calc lee una
// hoja relativa dentro de un nombre como relativa a la celda que lo usa, y al guardar
// en .xlsx duplica el nombre en cada hoja (medido con LibreOffice 7.4).
func a1AODF(expr string, hojaAbs bool) string {
	texto := operadoresODF("=" + separadorArgumentos(expr, ';'))
	var b strings.Builder
	i := 1
	for _, r := range formula.ExtractRefs(texto) {
		if formula.EsDeOtroLibro(r.Hoja) || r.Inicio < i {
			continue
		}
		b.WriteString(formula.ParaODF(texto[i:r.Inicio]) + refODF(r, hojaAbs))
		i = r.Fin
	}
	return b.String() + formula.ParaODF(texto[i:])
}

// refODF es una referencia de OpenFormula: `[.A1:.B2]`, `['Mi hoja'.A1]`, `[$Ene.B5:$Mar.B5]`.
func refODF(r formula.Referencia, hojaAbs bool) string {
	a, z, rangoDos := strings.Cut(r.Texto[strings.LastIndexByte(r.Texto, '!')+1:], ":")
	primera, ultima, tramo := strings.Cut(r.Hoja, ":")
	hoja := func(h string) string {
		if h == "" {
			return ""
		}
		if h = hojaEditor(h); hojaAbs || tramo {
			h = "$" + h
		}
		return h
	}
	out := "[" + hoja(primera) + "." + a
	switch {
	case !tramo && rangoDos:
		out += ":." + z
	case tramo && rangoDos:
		out += ":" + hoja(ultima) + "." + z
	case tramo:
		out += ":" + hoja(ultima) + "." + a
	}
	return out + "]"
}

// operadoresODF cambia los dos operadores de referencia que OpenFormula escribe de otra manera:
// la unión («(A1:A3;C1)») es «~» y la intersección («B:B 3:3»), «!».
func operadoresODF(texto string) string {
	toks := formula.TokenizeFx(texto)
	b := []byte(texto)
	var llamadas []bool // por cada paréntesis abierto, si es el de una función
	for i, t := range toks {
		var antes *formula.TokFx
		if i > 0 {
			antes = &toks[i-1]
		}
		switch t.T { //nolint:exhaustive // solo miran a los paréntesis y a los separadores
		case formula.FxLParen:
			llamadas = append(llamadas, antes != nil && antes.T == formula.FxWord)
		case formula.FxRParen:
			llamadas = llamadas[:max(len(llamadas)-1, 0)]
		case formula.FxSep:
			if n := len(llamadas); n > 0 && !llamadas[n-1] && b[t.Inicio] == ';' {
				b[t.Inicio] = '~'
			}
		}
		if antes != nil && antes.Fin < t.Inicio && acabaRef(*antes) && empiezaRef(t) && strings.TrimLeft(texto[antes.Fin:t.Inicio], " ") == "" {
			b[antes.Fin] = '!'
		}
	}
	return string(b)
}

func acabaRef(t formula.TokFx) bool {
	return t.T == formula.FxWord || t.T == formula.FxNum || t.T == formula.FxRParen
}

func empiezaRef(t formula.TokFx) bool {
	return t.T == formula.FxWord || t.T == formula.FxNum || t.T == formula.FxQSheet
}

// odfFormulaToA1 convierte una fórmula OpenFormula (of:=[.A1]+SUM([.B1:.B3])) a
// estilo A1 (A1+SUM(B1:B3)). Reverso de a1FormulaToODF.
func odfFormulaToA1(f string) string {
	f = strings.TrimSpace(f)
	if x, ok := strings.CutPrefix(f, "msoxl:"); ok { // así las guardó Excel 2007 en un .ods
		return formulaDeXlsx(strings.TrimPrefix(x, "="))
	}
	f = strings.TrimPrefix(strings.TrimPrefix(f, "of:"), "oooc:")
	f = strings.TrimPrefix(f, "=")
	var b strings.Builder
	llaves := 0
	for i := 0; i < len(f); {
		switch c := f[i]; {
		case c == '"' || c == '\'':
			j := finDeCitaODF(f, i)
			b.WriteString(f[i:j])
			i = j
			continue
		case c == '[':
			j := i + 1
			for j < len(f) && f[j] != ']' {
				if f[j] == '\'' {
					j = finDeCitaODF(f, j)
				} else {
					j++
				}
			}
			b.WriteString(odfRangoToA1(f[i+1 : min(j, len(f))]))
			i = j + 1
			continue
		case c == '{':
			llaves++
			b.WriteByte(c)
		case c == '}':
			llaves--
			b.WriteByte(c)
		// En una matriz constante, «;» separa columnas y «|» filas; en el editor, «,» y «;».
		case llaves > 0 && c == ';', c == '~':
			b.WriteByte(',')
		case llaves > 0 && c == '|':
			b.WriteByte(';')
		case c == '!':
			b.WriteByte(' ')
		default:
			b.WriteByte(c)
		}
		i++
	}
	return formula.DeODF(b.String())
}

// finDeCitaODF es dónde acaba lo que va entre comillas y empieza en f[i]; dobladas, no cierran.
func finDeCitaODF(f string, i int) int {
	q := f[i]
	for i++; i < len(f); i++ {
		if f[i] != q {
			continue
		}
		if i+1 >= len(f) || f[i+1] != q {
			return i + 1
		}
		i++
	}
	return i
}

// odfRangoToA1 es lo de dentro de los corchetes de una referencia: una celda, un rango o un
// tramo de hojas (`$Ene.B5:$Mar.B5` es `Ene:Mar!B5`).
func odfRangoToA1(ref string) string {
	corte := -1
	for i := 0; i < len(ref) && corte < 0; {
		switch ref[i] {
		case '\'':
			i = finDeCitaODF(ref, i)
			continue
		case ':':
			corte = i
		}
		i++
	}
	if corte < 0 {
		return odfRefToA1(ref)
	}
	h1, a := partirRefODF(ref[:corte])
	h2, z := partirRefODF(ref[corte+1:])
	if h2 == "" || h2 == h1 {
		return prefijoDeHoja(h1) + a + ":" + z
	}
	if a != z {
		a += ":" + z
	}
	return prefijoDeHoja(h1+":"+h2) + a
}

// odfRefToA1 convierte una referencia OpenFormula (".A1", "Hoja.A1", "$Hoja.$A$1" o
// "$'Mi hoja'.A1") a A1 ("A1", "Hoja!A1", "Hoja!$A$1" o "'Mi hoja'!A1"). El «$» de la
// hoja (hoja absoluta) no tiene equivalente en A1 y se quita; las comillas se ponen
// como las lee el editor.
func odfRefToA1(ref string) string {
	hoja, celda := partirRefODF(ref)
	return prefijoDeHoja(hoja) + celda
}

func prefijoDeHoja(h string) string {
	if h == "" {
		return ""
	}
	return hojaEditor(h) + "!"
}

// partirRefODF separa la hoja (sin comillas) de la celda. La de otro libro
// (`'file:///x/Libro.ods'#$Hoja1.A1`) lleva su nombre como en Excel, `[Libro.ods]Hoja1`.
func partirRefODF(ref string) (hoja, celda string) {
	libro := ""
	if strings.HasPrefix(ref, "'") {
		if fin := finDeCitaODF(ref, 0); fin < len(ref) && ref[fin] == '#' {
			libro, ref = "["+path.Base(sinComillas(ref[:fin]))+"]", ref[fin+1:]
		}
	}
	punto := strings.LastIndexByte(ref, '.')
	if punto < 0 {
		return "", ref
	}
	return libro + sinComillas(strings.TrimPrefix(ref[:punto], "$")), ref[punto+1:]
}
