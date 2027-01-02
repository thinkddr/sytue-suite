// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package consulta son los datos externos de una hoja de Sytue Calcus: la definición que
// se guarda con la tabla, lo que contesta el origen y los pasos que lo transforman.
//
// Es el puerto de `dataquery.ts` y `sheets/querytransform.ts` de la web, con sus mismos
// casos de prueba: una tabla que se inserta en una app la actualiza la otra, así que las
// dos tienen que leer, escribir y calcular lo mismo. Aquí no hay red ni interfaz: las
// llamadas están en apps/nucleo/api (docs_conectores.go).
package consulta

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Columna es una columna del resultado: su nombre y su tipo lógico («number», «text»,
// «date», «boolean», o lo que diga el origen).
type Columna struct {
	Nombre string `json:"name"`
	Tipo   string `json:"type"`
}

// Tabla es lo que atraviesa los pasos. Un valor es string, float64, bool, nil o anidado.
// Todas las filas tienen tantos valores como columnas (LeerResultado las cuadra).
type Tabla struct {
	Columnas []Columna
	Filas    [][]any
}

// Resultado es lo que contesta el servicio al ejecutar una consulta.
type Resultado struct {
	Tabla
	// Procedencia la declara Sytue Bases; nil en los demás orígenes.
	Procedencia *Procedencia
}

// anidado es un objeto o una lista que venía dentro de una celda, ya en el texto que da
// `JSON.stringify`: es como se ve en la hoja.
type anidado string

// Texto es `cellText`: lo que se escribe en la hoja por un valor del origen. Los números
// van con punto decimal, como en JSON.
func Texto(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return ""
		}
		return formula.NumeroJS(x)
	case bool:
		if x {
			return "VERDADERO"
		}
		return "FALSO"
	case anidado:
		return string(x)
	}
	return ""
}

// Literal es `literalDeDato`: el dato como texto de celda. Un origen de datos no es de
// fiar —en Sytue Bases un registro puede venir de un formulario público—, así que lo que
// empieza por «=» se guarda con un apóstrofo: se ve y no se calcula nada.
func Literal(txt string) string {
	if strings.HasPrefix(strings.TrimSpace(txt), "=") {
		return "'" + txt
	}
	return txt
}

// Rejilla es `resultToGrid`: la cabecera y, debajo, una fila de textos por registro.
func (t Tabla) Rejilla() [][]string {
	out := make([][]string, 0, len(t.Filas)+1)
	cab := make([]string, len(t.Columnas))
	for i, c := range t.Columnas {
		cab[i] = c.Nombre
	}
	out = append(out, cab)
	for _, f := range t.Filas {
		fila := make([]string, len(cab))
		for i := range fila {
			fila[i] = Texto(valorEn(f, i))
		}
		out = append(out, fila)
	}
	return out
}

// DeRejilla es `gridToQueryTable`: lo que ya hay en la hoja como «la otra» tabla de un
// paso de anexar o combinar. Todo es texto; false si no hay ni cabecera.
func DeRejilla(rejilla [][]string) (Tabla, bool) {
	if len(rejilla) == 0 || len(rejilla[0]) == 0 {
		return Tabla{}, false
	}
	var t Tabla
	for i, n := range rejilla[0] {
		if strings.TrimSpace(n) == "" {
			n = "Columna " + strconv.Itoa(i+1)
		}
		t.Columnas = append(t.Columnas, Columna{Nombre: n, Tipo: "text"})
	}
	for _, r := range rejilla[1:] {
		fila := make([]any, len(t.Columnas))
		for i := range fila {
			fila[i] = ""
			if i < len(r) {
				fila[i] = r[i]
			}
		}
		t.Filas = append(t.Filas, fila)
	}
	return t, true
}

// valorEn es `fila[i]`, con nil donde la fila no llega.
func valorEn(fila []any, i int) any {
	if i < 0 || i >= len(fila) {
		return nil
	}
	return fila[i]
}

// LeerResultado es `parseExecuteResult`: las columnas y las filas de la respuesta; false
// si no es una tabla.
func LeerResultado(cuerpo []byte) (Resultado, bool) {
	o := objetoDe(cuerpo)
	cols, ok1 := listaDe(o["columns"])
	filas, ok2 := listaDe(o["rows"])
	if !ok1 || !ok2 {
		return Resultado{}, false
	}
	var r Resultado
	for _, c := range cols {
		co := objetoDe(c)
		nombre, ok := textoDe(co["name"])
		if !ok {
			return Resultado{}, false
		}
		tipo, _ := textoDe(co["type"])
		r.Columnas = append(r.Columnas, Columna{Nombre: nombre, Tipo: tipo})
	}
	r.Filas = make([][]any, 0, len(filas))
	for _, f := range filas {
		crudos, ok := listaDe(f)
		if !ok {
			return Resultado{}, false
		}
		fila := make([]any, len(r.Columnas))
		for i := range min(len(crudos), len(fila)) {
			fila[i] = valorDe(crudos[i])
		}
		r.Filas = append(r.Filas, fila)
	}
	r.Procedencia = SanearProcedencia(o["provenance"])
	return r, true
}

// ---- JSON crudo ----

// objetoDe son los campos de un objeto JSON, nil si no es un objeto.
func objetoDe(crudo json.RawMessage) map[string]json.RawMessage {
	var o map[string]json.RawMessage
	if json.Unmarshal(crudo, &o) != nil {
		return nil
	}
	return o
}

// listaDe es `Array.isArray`.
func listaDe(crudo json.RawMessage) ([]json.RawMessage, bool) {
	var l []json.RawMessage
	if len(crudo) == 0 || json.Unmarshal(crudo, &l) != nil || l == nil {
		return nil, false
	}
	return l, true
}

// textoDe es `typeof v === 'string'`.
func textoDe(crudo json.RawMessage) (string, bool) {
	var s *string
	if len(crudo) == 0 || json.Unmarshal(crudo, &s) != nil || s == nil {
		return "", false
	}
	return *s, true
}

// esObjeto es `v && typeof v === 'object'`: un objeto o una lista, no null.
func esObjeto(crudo json.RawMessage) bool {
	c := bytes.TrimSpace(crudo)
	return len(c) > 0 && (c[0] == '{' || c[0] == '[')
}

// valorDe es una celda de la respuesta.
func valorDe(crudo json.RawMessage) any {
	if esObjeto(crudo) {
		d := json.NewDecoder(bytes.NewReader(crudo))
		d.UseNumber()
		var b strings.Builder
		escribirJS(d, &b)
		return anidado(b.String())
	}
	var v any
	if json.Unmarshal(crudo, &v) != nil { // un número que no cabe en un float64
		return nil
	}
	return v
}

// escribirJS copia el siguiente valor tal y como lo daría `JSON.stringify`: sin espacios,
// los números como los escribe JavaScript y las claves en su orden, con las que son un
// número entero delante. Con `any` se perdería ese orden, y la hoja diría otra cosa.
func escribirJS(d *json.Decoder, b *strings.Builder) {
	tk, err := d.Token()
	if err != nil {
		return
	}
	switch x := tk.(type) {
	case json.Delim:
		if x == '[' {
			b.WriteByte('[')
			for i := 0; d.More(); i++ {
				if i > 0 {
					b.WriteByte(',')
				}
				escribirJS(d, b)
			}
			b.WriteByte(']')
		} else {
			escribirObjetoJS(d, b)
		}
		_, _ = d.Token() // el cierre
	case string:
		b.WriteString(entreComillasJS(x))
	case json.Number:
		n, err := x.Float64()
		if err != nil {
			b.WriteString("null") // no cabe: en JavaScript es Infinity
			return
		}
		b.WriteString(formula.NumeroJS(n))
	case bool:
		b.WriteString(strconv.FormatBool(x))
	default:
		b.WriteString("null")
	}
}

func escribirObjetoJS(d *json.Decoder, b *strings.Builder) {
	var claves []string
	valores := map[string]string{}
	for d.More() {
		tk, err := d.Token()
		clave, ok := tk.(string)
		if err != nil || !ok {
			return
		}
		var v strings.Builder
		escribirJS(d, &v)
		if _, ya := valores[clave]; !ya {
			claves = append(claves, clave)
		}
		valores[clave] = v.String()
	}
	indice := func(c string) uint64 { // el orden que JavaScript da a las claves enteras
		n, err := strconv.ParseUint(c, 10, 32)
		if err != nil || strconv.FormatUint(n, 10) != c || n == math.MaxUint32 {
			return math.MaxUint64
		}
		return n
	}
	slices.SortStableFunc(claves, func(a, c string) int { return cmp.Compare(indice(a), indice(c)) })
	b.WriteByte('{')
	for i, c := range claves {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(entreComillasJS(c))
		b.WriteByte(':')
		b.WriteString(valores[c])
	}
	b.WriteByte('}')
}

// entreComillasJS es `JSON.stringify` de un texto. encoding/json escapa además U+2028 y
// U+2029, que en la hoja se leerían como «\u2028».
func entreComillasJS(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// ---- números y fechas tecleados ----

var (
	reNoNumerico = expresion.Perezosa(`[^0-9.,-]`)
	reNumSuelto  = expresion.Perezosa(`^[-+]?\d+(?:[.,]\d+)?$`)
	reFechaES    = expresion.Perezosa(`^(\d{1,4})[/.-](\d{1,2})[/.-](\d{1,4})$`)
)

// Numero es `parseEsNumber`: el número que hay en un texto, con la coma o el punto que
// tenga el último de decimal. Es tolerante a propósito: «12,50 €» es 12,5.
func Numero(texto string) (float64, bool) {
	limpio := reNoNumerico.ReplaceAllString(texto, "")
	if limpio == "" || limpio == "-" {
		return 0, false
	}
	if strings.LastIndex(limpio, ",") > strings.LastIndex(limpio, ".") {
		limpio = strings.ReplaceAll(strings.ReplaceAll(limpio, ".", ""), ",", ".")
	} else {
		limpio = strings.ReplaceAll(limpio, ",", "")
	}
	n, err := strconv.ParseFloat(limpio, 64)
	if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return 0, false
	}
	return n, true
}

// Fecha es `parseEsDate`: el serial de una fecha escrita dd/mm/aaaa o aaaa-mm-dd, o el de
// un número suelto, que ya lo es.
func Fecha(texto string) (float64, bool) {
	t := strings.TrimSpace(texto)
	if t == "" {
		return 0, false
	}
	if reNumSuelto.MatchString(t) {
		return Numero(t)
	}
	m := reFechaES.FindStringSubmatch(t)
	if m == nil {
		return 0, false
	}
	n := func(s string) int { x, _ := strconv.Atoi(s); return x }
	a, d := n(m[3]), n(m[1])
	if len(m[1]) == 4 {
		a, d = n(m[1]), n(m[3])
	}
	mes := n(m[2])
	if a < 1900 || a > 9999 || mes < 1 || mes > 12 || d < 1 || d > 31 {
		return 0, false
	}
	f := time.Date(a, time.Month(mes), d, 0, 0, 0, 0, time.UTC)
	if f.Year() != a || int(f.Month()) != mes || f.Day() != d {
		return 0, false // el 31 de febrero no existe
	}
	return float64(formula.SerialDeFecha(a, mes, d)), true
}
