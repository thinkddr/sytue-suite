// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// # Los campos calculados y los filtros por rótulo de una tabla dinámica en Excel
//
// Un campo calculado es en Excel un campo más de la caché, sin columna en el origen
// (`databaseField="0"`) y con su `formula`, que cita los otros por su nombre. En Sytue es un valor con
// su fórmula, y uno que cita a otro la lleva dentro. Un filtro por rótulo es un `<filter>` de los
// `caption…`.
//
// ponytail: Calc no tiene ninguno de los dos. En un .ods los campos calculados viajan en la extensión
// de Sytue y con las celdas ya calculadas, y el filtro por rótulo, como sus elementos ocultos.

// maxCalculo es lo que puede medir la fórmula de un campo calculado, el tope de una de Excel.
const maxCalculo = 8192

// conLosQue es la tabla con los valores que cumplen algo.
func (p pivotSpec) conLosQue(si func(pivotValueSpec) bool) pivotSpec {
	var quedan []int
	for i, v := range p.Values {
		if si(v) {
			quedan = append(quedan, i)
		}
	}
	return p.conValores(quedan)
}

// nombreEnExcel es el de un campo en la fórmula de otro: entre comillas si no es una palabra o si se
// leería como una celda.
func nombreEnExcel(n string) string {
	if formula.HojaDudosa(n) {
		return "'" + strings.ReplaceAll(n, "'", "''") + "'"
	}
	return analisis.NombreEnFormula(n)
}

// calculoXlsx es la fórmula de un campo calculado como la escribe Excel.
func calculoXlsx(f string, names []string) (string, bool) {
	return calculoCitado(f, names, func(k int) string { return nombreEnExcel(names[k]) }, funcionXlsx)
}

// funcionXlsx es el nombre de una función como lo escribe Excel, quizá con el prefijo de las nuevas.
func funcionXlsx(f string) string { return strings.TrimSuffix(formula.ParaExcel(f+"()", ""), "()") }

// calculoCitado es una fórmula que solo cita esos nombres, con cada cita y cada función como digan
// `citar` y `funcion`. false si no se entiende: Excel no abriría el fichero.
func calculoCitado(f string, names []string, citar func(k int) string, funcion func(string) string) (string, bool) {
	if !analisis.CalculoVale(f, names) {
		return "", false
	}
	trozos, ok := analisis.CitasDeCalculo(f, func(n string) (any, bool) {
		k := slices.IndexFunc(names, func(x string) bool { return strings.EqualFold(strings.TrimSpace(x), n) })
		if k < 0 {
			return nil, false
		}
		return campoCitado(citar(k)), true
	})
	var b strings.Builder
	for _, t := range trozos {
		switch t := t.(type) {
		case campoCitado:
			b.WriteString(string(t))
		case string:
			if r := []rune(t); unicode.IsLetter(r[0]) {
				t = funcion(t)
			}
			b.WriteString(t)
		}
	}
	return b.String(), ok
}

type campoCitado string

// conCalculados pone en la caché los campos calculados de la tabla, uno por fórmula.
func conCalculados(p pivotSpec, campos []campoXlsx, names []string) (pivotSpec, []campoXlsx) {
	p.Values = slices.Clone(p.Values)
	sitio := map[string]int{}
	for i := range p.Values {
		v := &p.Values[i]
		if v.Formula == "" {
			continue
		}
		f, _ := calculoXlsx(v.Formula, names)
		n, ya := sitio[f]
		if !ya {
			nombre := strings.TrimSpace(v.Name)
			if nombre == "" {
				nombre = "Campo"
			}
			n = len(campos)
			sitio[f] = n
			campos = append(campos, campoXlsx{nombre: nombreLibre(nombre, campos), base: -1, formula: f})
		}
		v.Field = n
	}
	return p, campos
}

// calculos son las fórmulas de Sytue de los campos calculados de una caché, por su sitio en ella.
// Falta la que no se entiende.
func (c xlsxCacheXML) calculos() map[int]string {
	hechas, vistos := map[int]string{}, map[int]bool{}
	var resolver func(f int) (string, bool)
	resolver = func(f int) (string, bool) {
		if vistos[f] { // ya hecha, o una que se cita a sí misma
			return hechas[f], hechas[f] != ""
		}
		vistos[f] = true
		texto := formula.DeExcel(c.Fields[f].Formula)
		if len(texto) > maxCalculo {
			return "", false
		}
		largo := 0
		trozos, ok := analisis.CitasDeCalculo(texto, func(n string) (any, bool) {
			k := -1
			for i, x := range c.Fields {
				if strings.EqualFold(strings.TrimSpace(x.Name), n) {
					k = i
					break
				}
			}
			switch {
			case k < 0:
				return nil, false
			case c.delOrigen(k) >= 0:
				return analisis.NombreEnFormula(strings.TrimSpace(c.Fields[k].Name)), true
			case c.Fields[k].Formula == "":
				return nil, false
			}
			s, ok := resolver(k)
			largo += len(s)
			return "(" + strings.TrimPrefix(s, "=") + ")", ok && largo <= maxCalculo
		})
		if !ok {
			return "", false
		}
		var b strings.Builder
		b.WriteByte('=')
		for _, t := range trozos {
			s, _ := t.(string)
			b.WriteString(s)
		}
		if b.Len() > maxCalculo {
			return "", false
		}
		hechas[f] = b.String()
		return hechas[f], true
	}
	for f, x := range c.Fields {
		if x.Formula != "" && x.Database == "0" {
			_, _ = resolver(f)
		}
	}
	return hechas
}

// ---- los filtros por rótulo ----

// patronRotulo es un filtro por rótulo como un texto con comodines: si pide que no lo cumpla, y si
// admite algo delante y detrás.
type patronRotulo struct{ no, antes, despues bool }

var (
	patronesRotulo = map[string]patronRotulo{
		"is": {}, "begins": {despues: true}, "ends": {antes: true}, "contains": {antes: true, despues: true},
		"isNot": {no: true}, "notBegins": {no: true, despues: true}, "notEnds": {no: true, antes: true},
		"notContains": {no: true, antes: true, despues: true},
	}
	rotulosXlsx = map[string]string{
		"is": "captionEqual", "isNot": "captionNotEqual", "begins": "captionBeginsWith", "notBegins": "captionNotBeginsWith",
		"ends": "captionEndsWith", "notEnds": "captionNotEndsWith", "contains": "captionContains", "notContains": "captionNotContains",
	}
	sinComodines = strings.NewReplacer("~", "~~", "*", "~*", "?", "~?")
)

// rotuloXlsx son los atributos y la condición de un filtro por rótulo.
func rotuloXlsx(f analisis.FiltroDeRotulo) (attrs, condicion string) {
	p, texto, op := patronesRotulo[f.Op], sinComodines.Replace(f.V), ""
	attrs = ` type="` + rotulosXlsx[f.Op] + `" stringValue1="` + xmlEscape(texto) + `"`
	if p.antes {
		texto = "*" + texto
	}
	if p.despues {
		texto += "*"
	}
	if p.no {
		op = "notEqual"
	}
	return attrs, `<customFilters>` + clienteXlsx(op, texto) + `</customFilters>`
}

// leerComodines parte un texto con comodines en lo que dice y si admite algo delante y detrás. false
// si los lleva en medio, que aquí no se puede decir, o si no dice nada.
func leerComodines(s string) (texto string, p patronRotulo, ok bool) {
	var b strings.Builder
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		c := r[i]
		switch {
		case c == '~' && i+1 < len(r) && strings.ContainsRune("~*?", r[i+1]):
			i++
			c = r[i]
		case c == '?':
			return "", p, false
		case c == '*' && b.Len() == 0:
			p.antes = true
			continue
		case c == '*':
			p.despues = true
			continue
		}
		if p.despues {
			return "", p, false
		}
		b.WriteRune(c)
	}
	return b.String(), p, b.Len() > 0
}

// porRotulo es un `<filter>` por rótulo; nil si es de otra clase o no se puede decir aquí.
func (f filtroDinamicaXML) porRotulo() *analisis.FiltroDeRotulo {
	for op, tipo := range rotulosXlsx {
		if tipo != f.Type {
			continue
		}
		quiere := patronesRotulo[op]
		texto, p, ok := leerComodines(f.Texto)
		p = patronRotulo{no: quiere.no, antes: p.antes || quiere.antes, despues: p.despues || quiere.despues}
		for k, x := range patronesRotulo { // «es igual a nor*» es «empieza por nor»
			if ok && x == p {
				return &analisis.FiltroDeRotulo{Op: k, V: texto}
			}
		}
		return nil
	}
	return nil
}

// rotulosOcultos pasa los filtros por rótulo de una tabla a elementos ocultos, que es lo que sabe
// Calc. El de un campo de fechas se deja: aquí no se sabe cómo se leen.
func (p pivotSpec) rotulosOcultos(cols [][]pivotItem) pivotSpec {
	for _, l := range []*[]pivotFieldSpec{&p.Rows, &p.Cols} {
		*l = slices.Clone(*l)
		for i := range *l {
			f := &(*l)[i]
			if f.Text == nil || f.Date != "" || f.Bin != nil || slices.ContainsFunc(cols[f.Field], func(it pivotItem) bool { return it.fecha }) {
				continue
			}
			f.Hidden = slices.Clone(f.Hidden)
			_, claves := distinctItems(cols[f.Field])
			for _, k := range claves {
				rotulo := k
				if g := slices.IndexFunc(f.Groups, func(g analisis.GrupoDinamica) bool { return slices.Contains(g.Items, k) }); g >= 0 {
					rotulo = f.Groups[g].Name
					k = "g:" + rotulo
				}
				if !f.Text.Pasa(rotulo) && !slices.Contains(f.Hidden, k) {
					f.Hidden = append(f.Hidden, k)
				}
			}
		}
	}
	return p
}

// filtroXlsx es un `<filter>` de la tabla.
func filtroXlsx(campo, id int, attrs, condicion string) string {
	return `<filter fld="` + strconv.Itoa(campo) + `"` + attrs + ` evalOrder="-1" id="` + strconv.Itoa(id) +
		`"><autoFilter ref="A1"><filterColumn colId="0">` + condicion + `</filterColumn></autoFilter></filter>`
}
