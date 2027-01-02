// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package formula

import (
	"bytes"
	"slices"
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Los nombres con los que las funciones van en un FICHERO, que no son los que se escriben. Un
// .xlsx lleva «_xlfn.» delante de las posteriores a Excel 2007, y sin él Excel abre la celda
// con #NAME?; un .ods tiene los suyos («COM.MICROSOFT.IFS», «LEGACY.FDIST»), y su FDIST no es el
// de Excel sino F.DIST.

// posterioresExcel son las funciones que un .xlsx escribe con «_xlfn.».
var posterioresExcel = conjunto(`ACOT ACOTH AGGREGATE ARABIC ARRAYTOTEXT BASE BETA.DIST BETA.INV BINOM.DIST BINOM.DIST.RANGE
	BINOM.INV BITAND BITLSHIFT BITOR BITRSHIFT BITXOR BYCOL BYROW CEILING.MATH CEILING.PRECISE CHISQ.DIST CHISQ.DIST.RT
	CHISQ.INV CHISQ.INV.RT CHISQ.TEST CHOOSECOLS CHOOSEROWS COMBINA CONCAT CONFIDENCE.NORM CONFIDENCE.T COT COTH
	COVARIANCE.P COVARIANCE.S CSC CSCH DAYS DECIMAL DROP ENCODEURL ERF.PRECISE ERFC.PRECISE EXPAND EXPON.DIST F.DIST
	F.DIST.RT F.INV F.INV.RT F.TEST FLOOR.MATH FLOOR.PRECISE FORECAST.ETS FORECAST.ETS.CONFINT FORECAST.ETS.SEASONALITY
	FORECAST.ETS.STAT FORECAST.LINEAR FORMULATEXT GAMMA GAMMA.DIST GAMMA.INV GAMMALN.PRECISE GAUSS GROUPBY HSTACK
	HYPGEOM.DIST IFNA IFS IMCOSH IMCOT IMCSC IMCSCH IMSEC IMSECH IMSINH IMTAN ISFORMULA ISOMITTED ISOWEEKNUM LAMBDA LET
	LOGNORM.DIST LOGNORM.INV MAKEARRAY MAP MAXIFS MINIFS MODE.MULT MODE.SNGL MUNIT NEGBINOM.DIST NORM.DIST NORM.INV
	NORM.S.DIST NORM.S.INV NUMBERVALUE PDURATION PERCENTILE.EXC PERCENTILE.INC PERCENTOF PERCENTRANK.EXC PERCENTRANK.INC
	PERMUTATIONA PHI PIVOTBY POISSON.DIST QUARTILE.EXC QUARTILE.INC RANDARRAY RANK.AVG RANK.EQ REDUCE REGEXEXTRACT
	REGEXREPLACE REGEXTEST RRI SCAN SEC SECH SEQUENCE SHEET SHEETS SKEW.P SORTBY STDEV.P STDEV.S SWITCH T.DIST T.DIST.2T
	T.DIST.RT T.INV T.INV.2T T.TEST TAKE TEXTAFTER TEXTBEFORE TEXTJOIN TEXTSPLIT TOCOL TOROW TRIMRANGE UNICHAR UNICODE
	UNIQUE VALUETOTEXT VAR.P VAR.S VSTACK WEIBULL.DIST WRAPCOLS WRAPROWS XLOOKUP XMATCH XOR Z.TEST`)

// propiosExcel son las que no siguen la regla de «_xlfn.».
var propiosExcel = map[string]string{
	"FILTER": "_xlfn._xlws.FILTER", "SORT": "_xlfn._xlws.SORT",
	"FORECAST.ETS.ADD": "_xlfn.FORECAST.ETS", "FORECAST.ETS.PI.ADD": "_xlfn.FORECAST.ETS.CONFINT", "FORECAST.ETS.STAT.ADD": "_xlfn.FORECAST.ETS.STAT",
	"FORECAST.ETS.MULT": "_xlfn.ORG.LIBREOFFICE.FORECAST.ETS.MULT", "FORECAST.ETS.PI.MULT": "_xlfn.ORG.LIBREOFFICE.FORECAST.ETS.PI.MULT",
	"FORECAST.ETS.STAT.MULT": "_xlfn.ORG.LIBREOFFICE.FORECAST.ETS.STAT.MULT",
}

// deMicrosoftODF son las que un .ods escribe con «COM.MICROSOFT.» delante. Lo dice Calc: es lo
// que escribe él, y lo que escriben sus versiones posteriores de las que esta no tiene.
var deMicrosoftODF = conjunto(`AGGREGATE ARRAYTOTEXT BAHTTEXT BETA.DIST BETA.INV BINOM.DIST BINOM.INV BYCOL BYROW CEILING CEILING.MATH
	CEILING.PRECISE CHISQ.DIST CHISQ.DIST.RT CHISQ.INV CHISQ.INV.RT CHISQ.TEST CHOOSECOLS CHOOSEROWS CONCAT CONFIDENCE.NORM
	CONFIDENCE.T COVARIANCE.P COVARIANCE.S DROP ENCODEURL ERF.PRECISE ERFC.PRECISE EXPAND EXPON.DIST F.DIST.RT F.INV.RT
	F.TEST FILTER FLOOR FLOOR.MATH FLOOR.PRECISE FORECAST.ETS FORECAST.ETS.CONFINT FORECAST.ETS.SEASONALITY
	FORECAST.ETS.STAT FORECAST.LINEAR GAMMA.DIST GAMMA.INV GAMMALN.PRECISE GROUPBY HSTACK HYPGEOM.DIST IFS ISO.CEILING
	LAMBDA LET LOGNORM.DIST LOGNORM.INV MAKEARRAY MAP MAXIFS MINIFS MODE.MULT MODE.SNGL NEGBINOM.DIST NETWORKDAYS.INTL
	NORM.DIST NORM.INV NORM.S.DIST NORM.S.INV PERCENTILE.EXC PERCENTILE.INC PERCENTOF PERCENTRANK.EXC PERCENTRANK.INC
	PIVOTBY POISSON.DIST QUARTILE.EXC QUARTILE.INC RANDARRAY RANK.AVG RANK.EQ REDUCE REGEXEXTRACT REGEXREPLACE REGEXTEST
	SCAN SEQUENCE SORT SORTBY STDEV.P STDEV.S SWITCH T.DIST T.DIST.2T T.DIST.RT T.INV T.INV.2T T.TEST TAKE TEXTAFTER
	TEXTBEFORE TEXTJOIN TEXTSPLIT TOCOL TOROW TRIMRANGE UNIQUE VALUETOTEXT VAR.P VAR.S VSTACK WEIBULL.DIST WORKDAY.INTL
	WRAPCOLS WRAPROWS XLOOKUP XMATCH Z.TEST`)

// propiosODF son las que en un .ods se llaman de otra manera.
var propiosODF = map[string]string{
	"BINOM.DIST.RANGE": "B", "CHIDIST": "LEGACY.CHIDIST", "CHIINV": "LEGACY.CHIINV", "CHITEST": "LEGACY.CHITEST",
	"F.DIST": "FDIST", "F.INV": "FINV", "FDIST": "LEGACY.FDIST", "FINV": "LEGACY.FINV", "FORMULATEXT": "FORMULA",
	"NORMSDIST": "LEGACY.NORMSDIST", "NORMSINV": "LEGACY.NORMSINV", "SKEW.P": "SKEWP", "TDIST": "LEGACY.TDIST",
	"FORECAST.ETS.ADD": "COM.MICROSOFT.FORECAST.ETS", "FORECAST.ETS.PI.ADD": "COM.MICROSOFT.FORECAST.ETS.CONFINT",
	"FORECAST.ETS.STAT.ADD": "COM.MICROSOFT.FORECAST.ETS.STAT", "FORECAST.ETS.MULT": "ORG.LIBREOFFICE.FORECAST.ETS.MULT",
	"FORECAST.ETS.PI.MULT": "ORG.LIBREOFFICE.FORECAST.ETS.PI.MULT", "FORECAST.ETS.STAT.MULT": "ORG.LIBREOFFICE.FORECAST.ETS.STAT.MULT",
}

// deODF es lo contrario de propiosODF; de los nombres repetidos manda el de Excel.
var deODF = func() map[string]string {
	out := map[string]string{}
	for aqui, alli := range propiosODF {
		if !strings.HasPrefix(alli, "COM.MICROSOFT.") {
			out[alli] = aqui
		}
	}
	return out
}()

// ParaExcel escribe una fórmula del editor (sin su «=») como va en un .xlsx. `tabla` es
// el nombre de la tabla en la que está la celda, o "": el fichero lo pide y el editor no.
func ParaExcel(f, tabla string) string {
	f = citarHojas(f)
	locales := nombresLocales(f)
	corchete := func(antes, spec string) string {
		q := ParseBracketSpec(spec)
		if antes == "" && !q.ThisRow && locales[strings.ToUpper(q.Column)] {
			return "_xlop." + q.Column // el parámetro opcional de un LAMBDA
		}
		if antes == "" {
			antes = tabla
		}
		return antes + "[" + especificadorExcel(q) + "]"
	}
	return cambiarPalabras(f, func(p string, llama bool) string {
		up := strings.ToUpper(p)
		switch {
		case locales[up]:
			return "_xlpm." + p
		case !llama:
			return p
		case propiosExcel[up] != "":
			return propiosExcel[up]
		case posterioresExcel[up]:
			return "_xlfn." + up
		}
		return p
	}, corchete)
}

// reHojaDudosa: un nombre de hoja que Excel escribe entre comillas porque se leería como una
// celda (de las de letra y número o de las de «F1C1») o como un booleano.
var reHojaDudosa = expresion.Perezosa(`(?i)^(?:[a-z]{1,3}\d{1,7}|r\d*(?:c\d*)?|c\d*|true|false)$`)

// HojaDudosa dice si un nombre de hoja sin nada raro necesita comillas igualmente.
func HojaDudosa(h string) bool { return reHojaDudosa.MatchString(h) }

// citarHojas pone las comillas a las hojas que Excel no lee sin ellas: `T1!B2` es `'T1'!B2`.
func citarHojas(f string) string {
	refs := ExtractRefs("=" + f)
	for i := len(refs) - 1; i >= 0; i-- {
		r := refs[i]
		if r.Hoja == "" || strings.HasPrefix(r.Texto, "'") || EsDeOtroLibro(r.Hoja) ||
			!slices.ContainsFunc(strings.Split(r.Hoja, ":"), HojaDudosa) {
			continue
		}
		ini, a1 := r.Inicio-1, r.Texto[strings.LastIndexByte(r.Texto, '!'):]
		f = f[:ini] + "'" + strings.ReplaceAll(r.Hoja, "'", "''") + "'" + a1 + f[r.Fin-1:]
	}
	return f
}

// especificadorExcel es lo de dentro de los corchetes de una tabla como va en un .xlsx: las
// áreas en inglés y la fila de la celda sin su «@».
func especificadorExcel(q TableQuery) string {
	var partes []string
	switch {
	case q.ThisRow:
		partes = []string{"[#This Row]"}
	case q.Area == AreaAll:
		partes = []string{"[#All]"}
	case q.Area == AreaHeaders:
		partes = []string{"[#Headers]"}
	case q.Area == AreaTotals:
		partes = []string{"[#Totals]"}
	case q.Area == AreaHeadersData:
		partes = []string{"[#Headers]", "[#Data]"}
	case q.Area == AreaDataTotals:
		partes = []string{"[#Data]", "[#Totals]"}
	case !q.HasColumn:
		partes = []string{"[#Data]"}
	}
	if q.HasColumn {
		c := "[" + escaparSpec.Replace(q.Column) + "]"
		if q.ColumnTo != "" {
			c += ":[" + escaparSpec.Replace(q.ColumnTo) + "]"
		}
		partes = append(partes, c)
	}
	if len(partes) == 1 && q.ColumnTo == "" {
		return strings.TrimSuffix(partes[0][1:], "]")
	}
	return strings.Join(partes, ",")
}

var escaparSpec = strings.NewReplacer("'", "''", "[", "'[", "]", "']", "#", "'#", "@", "'@")

// DeExcel es lo contrario: la fórmula de un .xlsx como se escribe en el editor.
func DeExcel(f string) string {
	if !strings.Contains(strings.ToLower(f), "_xl") {
		return f
	}
	f = sinEnvoltorio(f, "_xlfn.ANCHORARRAY(", "", "#")
	f = sinEnvoltorio(f, "_xlfn.SINGLE(", "@", "")
	return cambiarPalabras(f, func(p string, _ bool) string {
		if len(p) > 6 && strings.EqualFold(p[:6], "_xlop.") {
			return "[" + p[6:] + "]"
		}
		for {
			bajo, antes := strings.ToLower(p), p
			for _, pre := range []string{"_xlfn.", "_xlws.", "_xlpm.", "_xludf.", "org.libreoffice."} {
				if strings.HasPrefix(bajo, pre) {
					p = p[len(pre):]
					break
				}
			}
			if p == antes || p == "" {
				return p
			}
		}
	}, nil)
}

// ParaODF cambia los nombres de función por los de OpenFormula. Las referencias las
// traduce quien la llama.
func ParaODF(f string) string {
	return cambiarPalabras(f, func(p string, llama bool) string {
		up := strings.ToUpper(p)
		switch {
		case !llama:
			return p
		case propiosODF[up] != "":
			return propiosODF[up]
		case deMicrosoftODF[up]:
			return "COM.MICROSOFT." + up
		}
		return p
	}, nil)
}

// DeODF es lo contrario de ParaODF.
func DeODF(f string) string {
	return cambiarPalabras(f, func(p string, llama bool) string {
		up := strings.ToUpper(p)
		if !llama {
			return p
		}
		if n := deODF[up]; n != "" {
			return n
		}
		for _, pre := range []string{"COM.MICROSOFT.", "ORG.LIBREOFFICE.", "LEGACY.", "_XLFN._XLWS.", "_XLFN."} {
			if n, ok := strings.CutPrefix(up, pre); ok && esFuncion(n) {
				return n
			}
		}
		return p
	}, nil)
}

// esFuncion dice si el motor tiene una función con ese nombre, en mayúsculas.
func esFuncion(n string) bool {
	return registro[n] != nil || ordenSuperior[n] || agrupadoras[n] || n == "LET" || n == "LAMBDA" || n == "ISOMITTED"
}

// nombresLocales son, en mayúsculas, las variables de LET y los parámetros de LAMBDA de una
// fórmula.
func nombresLocales(f string) map[string]bool {
	if up := strings.ToUpper(f); !strings.Contains(up, "LET(") && !strings.Contains(up, "LAMBDA(") {
		return nil
	}
	ast, err := parseFormula(f)
	if err != nil {
		return nil
	}
	out := map[string]bool{}
	anotar := func(n *nodo) {
		if n.clase == nName {
			out[strings.ToUpper(n.str)] = true
		} else if n.clase == nStructured && n.tabla.Table == "" && !n.tabla.ThisRow {
			out[strings.ToUpper(n.tabla.Column)] = true
		}
	}
	recorrerNodos(ast, func(n *nodo) {
		if n.clase != nCall {
			return
		}
		switch strings.ToUpper(n.str) {
		case "LET":
			for i := 0; i+1 < len(n.args); i += 2 {
				anotar(n.args[i])
			}
		case "LAMBDA":
			for i := 0; i+1 < len(n.args); i++ {
				anotar(n.args[i])
			}
		}
	})
	return out
}

func recorrerNodos(n *nodo, f func(*nodo)) {
	if n == nil {
		return
	}
	f(n)
	recorrerNodos(n.izq, f)
	recorrerNodos(n.der, f)
	for _, a := range n.args {
		recorrerNodos(a, f)
	}
}

// saltarOpaco es dónde acaba lo que empieza en f[i] si no se mira por dentro: una cadena, una
// hoja entre comillas o los corchetes de una tabla. Igual a i si no es nada de eso.
func saltarOpaco(f string, i int) int {
	switch c := f[i]; c {
	case '"', '\'':
		_, j := entrecomillado(f, i, c)
		return j
	case '[':
		if _, j, err := corchete(f, i); err == nil {
			return j
		}
		return len(f)
	}
	return i
}

// cambiarPalabras pasa cada palabra de una fórmula —una función si `llama`, un nombre, una
// celda, una hoja— por `cambia`. Con `tabla` escribe para un .xlsx: le pasa cada `Tabla[…]` y
// envuelve «A1#» y «@A1».
func cambiarPalabras(f string, cambia func(p string, llama bool) string, tabla func(antes, spec string) string) string {
	r := reescritura{f: f, cambia: cambia, tabla: tabla}
	for i := 0; i < len(f); {
		i = r.paso(i)
	}
	return string(r.b)
}

type reescritura struct {
	f      string
	cambia func(p string, llama bool) string
	tabla  func(antes, spec string) string
	b      []byte
	ref    int // dónde empieza en b la última referencia, con su hoja
}

// paso escribe lo que hay en f[i] y dice dónde sigue.
func (r *reescritura) paso(i int) int {
	f := r.f
	switch c := f[i]; {
	case c == '\'' || c == '"' || c == '[':
		return r.opaco(i)
	case largoPalabra(f[i:]) > 0:
		return r.palabra(i)
	case c >= '0' && c <= '9':
		j := finDeNumero(f, i)
		r.b = append(r.b, f[i:j]...)
		return j
	case c == '#':
		if n := len(reErrorEscrito.FindString(f[i:])); n > 0 {
			r.b = append(r.b, f[i:i+n]...)
			return i + n
		}
		if r.tabla != nil && len(r.b) > r.ref {
			r.b = append(r.b[:r.ref], "_xlfn.ANCHORARRAY("+string(r.b[r.ref:])+")"...)
			return i + 1
		}
	case c == '@' && r.tabla != nil:
		fin := finDeOperando(f, i+1)
		r.b = append(r.b, "_xlfn.SINGLE("+cambiarPalabras(f[i+1:fin], r.cambia, r.tabla)+")"...)
		return fin
	}
	_, n := utf8.DecodeRuneInString(f[i:])
	r.b = append(r.b, f[i:i+n]...)
	return i + n
}

func (r *reescritura) opaco(i int) int {
	j := saltarOpaco(r.f, i)
	if r.f[i] == '\'' {
		r.ref = len(r.b)
	}
	if r.f[i] == '[' && r.tabla != nil && r.f[j-1] == ']' && !deOtroLibro(r.f[j:]) {
		r.b = append(r.b, r.tabla("", r.f[i+1:j-1])...)
	} else {
		r.b = append(r.b, r.f[i:j]...)
	}
	return j
}

func (r *reescritura) palabra(i int) int {
	if !bytes.HasSuffix(r.b, []byte("!")) {
		r.ref = len(r.b)
	}
	f, j := r.f, i+largoPalabra(r.f[i:])
	if r.tabla != nil && j < len(f) && f[j] == '[' {
		if fin := saltarOpaco(f, j); f[fin-1] == ']' {
			r.b = append(r.b, r.tabla(f[i:j], f[j+1:fin-1])...)
			return fin
		}
	}
	r.b = append(r.b, r.cambia(f[i:j], strings.HasPrefix(strings.TrimLeft(f[j:], " "), "("))...)
	return j
}

// finDeNumero es dónde acaba el número que empieza en f[i]: «1E5» lo es entero, y no una celda
// con un 1 delante.
func finDeNumero(f string, i int) int {
	cifra := func(j int) bool { return j < len(f) && f[j] >= '0' && f[j] <= '9' }
	for cifra(i) || i < len(f) && f[i] == '.' {
		i++
	}
	if i+1 < len(f) && (f[i] == 'e' || f[i] == 'E') && (cifra(i+1) || f[i+1] == '-' || f[i+1] == '+') {
		i++
	}
	return i
}

// deOtroLibro dice si lo que sigue a un corchete es una hoja: `[Libro.xlsx]Hoja!A1`.
func deOtroLibro(resto string) bool { return largoPalabra(resto) > 0 || strings.HasPrefix(resto, "'") }

// finDeOperando es dónde acaba la referencia o la llamada que empieza en f[i].
func finDeOperando(f string, i int) int {
	for i < len(f) {
		if j := saltarOpaco(f, i); j > i && f[i] != '"' {
			i = j
		} else if n := largoPalabra(f[i:]); n > 0 {
			i += n
		} else if c := f[i]; c == '!' || c == ':' || c == '#' || c >= '0' && c <= '9' {
			i++
		} else if c == '(' {
			if j := cierreDe(f, i+1); j > 0 {
				return j
			}
			return len(f)
		} else {
			return i
		}
	}
	return i
}

// cierreDe es dónde acaba el paréntesis cuyo contenido empieza en f[i], o -1 si no se cierra.
func cierreDe(f string, i int) int {
	for prof := 1; i < len(f); {
		if j := saltarOpaco(f, i); j > i {
			i = j
			continue
		}
		switch f[i] {
		case '(':
			prof++
		case ')':
			prof--
		}
		i++
		if prof == 0 {
			return i
		}
	}
	return -1
}

// sinEnvoltorio cambia `nombre(x)` por `pre x pos`.
func sinEnvoltorio(f, nombre, pre, pos string) string {
	for desde := 0; ; {
		i := strings.Index(strings.ToUpper(f[desde:]), strings.ToUpper(nombre))
		if i < 0 {
			return f
		}
		i += desde
		ini := i + len(nombre)
		fin := cierreDe(f, ini)
		if fin < 0 {
			return f // a medias: se deja como está
		}
		f = f[:i] + pre + f[ini:fin-1] + pos + f[fin:]
		desde = i + len(pre)
	}
}
