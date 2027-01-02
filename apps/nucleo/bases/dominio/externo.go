// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"encoding/json"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Lo que contesta un origen de datos externo, convertido en los campos y los valores de una
// tabla (ADR 0103). Aquí solo está el tipado: a dónde se va a leer y cómo se guarda es cosa
// del servicio.

// ColumnaDeOrigen es una columna de la respuesta: su nombre y el tipo lógico que declara el
// origen (number, boolean, date, timestamp; cualquier otro se trata como texto).
type ColumnaDeOrigen struct{ Name, Type string }

// ColumnaAlimentada une una columna del origen con el campo que la guarda.
type ColumnaAlimentada struct {
	Name  string `json:"name"`
	Field string `json:"field"`
}

// NombresDeColumnas da a cada columna un nombre que vale para un campo, sin repetidos.
func NombresDeColumnas(cols []ColumnaDeOrigen) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = strings.ToValidUTF8(c.Name, "")
	}
	return nombresUnicos(out)
}

// TipoDeColumna elige el tipo de campo de la columna `j`. `adivinar` es para los orígenes
// sin esquema (una API, un CSV), donde un número o una fecha pueden venir como texto; en una
// base de datos, lo que está declarado como texto se queda en texto: un código postal no es
// un número.
func TipoDeColumna(c ColumnaDeOrigen, filas [][]any, j int, adivinar bool) Tipo {
	switch c.Type {
	case "number":
		return TipoNumero
	case "boolean":
		return TipoCasilla
	case "date", "timestamp":
		return TipoFecha
	}
	if !adivinar {
		return TipoTexto
	}
	visto := conjetura{num: true, fecha: true, casilla: true}
	for _, f := range filas {
		if j >= len(f) {
			continue
		}
		if s, clase := escalar(f[j]); clase != claseVacio && !visto.mirar(s, clase) {
			return TipoTexto
		}
	}
	return visto.tipo()
}

// conjetura es lo que todavía puede ser una columna sin esquema, según lo visto.
//
// Una coma puede separar decimales o miles, y 03/04 puede ser marzo o abril: solo se toman por
// decimal y por día/mes si algún valor de la columna no admite duda.
type conjetura struct {
	hay, num, fecha, casilla           bool
	coma, comaClara, barra, barraClara bool
}

// mirar cuenta con un valor más; false, que ya solo puede ser texto.
func (c *conjetura) mirar(s string, clase claseEscalar) bool {
	c.hay = true
	_, okNum := numeroDeOrigen(s)
	c.num = c.num && okNum && clase != claseBooleano
	_, okFecha := fechaDeOrigen(s)
	c.fecha = c.fecha && okFecha
	_, okCasilla := leerCasilla(s)
	c.casilla = c.casilla && okCasilla
	if _, dec, ok := strings.Cut(s, ","); ok {
		c.coma, c.comaClara = true, c.comaClara || len(dec) != 3
	}
	if okFecha && s[2] == '/' {
		c.barra, c.barraClara = true, c.barraClara || s[:2] > "12"
	}
	return c.num || c.fecha || c.casilla
}

func (c *conjetura) tipo() Tipo {
	switch {
	case !c.hay:
	case c.num && (!c.coma || c.comaClara):
		return TipoNumero
	case c.fecha && (!c.barra || c.barraClara):
		return TipoFecha
	case c.casilla && !c.num:
		return TipoCasilla
	}
	return TipoTexto
}

// CeldaDeOrigen convierte un valor del origen en el de un campo de tipo `t` (texto, número,
// fecha o casilla). nil es vacío; ok=false, que había algo y no cabe en ese tipo.
func CeldaDeOrigen(t Tipo, v any) (valor json.RawMessage, ok bool) {
	s, clase := escalar(v)
	if clase == claseVacio {
		return nil, true
	}
	var out any
	switch t { //nolint:exhaustive // un campo alimentado nace con uno de estos cuatro
	case TipoNumero:
		out, ok = numeroDeOrigen(s)
		ok = ok && clase != claseBooleano
	case TipoFecha:
		out, ok = fechaDeOrigen(s)
	case TipoCasilla:
		out, ok = leerCasilla(s)
	case TipoTexto:
		out, ok = s, utf8.RuneCountInString(s) <= MaxLongTexto
	}
	if !ok {
		return nil, false
	}
	b, err := json.Marshal(out)
	return b, err == nil
}

// AjustarRegistro quita los valores más largos hasta que el registro cabe, y dice cuántos.
func AjustarRegistro(data map[string]json.RawMessage) int {
	n := 0
	for TamanoDatos(data) != nil {
		largo := ""
		for k, v := range data {
			if largo == "" || len(v) > len(data[largo]) || (len(v) == len(data[largo]) && k < largo) {
				largo = k
			}
		}
		delete(data, largo)
		n++
	}
	return n
}

type claseEscalar int

const (
	claseVacio claseEscalar = iota
	claseTexto
	claseNumero
	claseBooleano
)

// escalar reduce un valor de la respuesta a su texto y dice qué era. Lo anidado (una lista,
// un objeto) es su JSON, como texto.
func escalar(v any) (string, claseEscalar) {
	switch x := v.(type) {
	case nil:
		return "", claseVacio
	case string:
		return textoDeOrigen(x)
	case bool:
		if x {
			return "true", claseBooleano
		}
		return "false", claseBooleano
	case json.Number:
		return x.String(), claseNumero
	}
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 {
		return "", claseVacio
	}
	switch b[0] {
	case 'n':
		return "", claseVacio
	case 't', 'f':
		return string(b), claseBooleano
	case '"':
		var s string
		_ = json.Unmarshal(b, &s)
		return textoDeOrigen(s)
	case '{', '[':
		return textoDeOrigen(string(b))
	}
	return string(b), claseNumero
}

func textoDeOrigen(s string) (string, claseEscalar) {
	// PostgreSQL no guarda el carácter nulo.
	s = strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(s, "\uFFFD"), "\x00", ""))
	if s == "" {
		return "", claseVacio
	}
	return s, claseTexto
}

// reDecimalComa es «1.234,50» o «1234,5»: como escribe los números una hoja en español.
var reDecimalComa = regexp.MustCompile(`^-?(\d{1,3}(\.\d{3})+|\d+),\d+$`)

func numeroDeOrigen(s string) (float64, bool) {
	if reDecimalComa.MatchString(s) {
		s = strings.Replace(strings.ReplaceAll(s, ".", ""), ",", ".", 1)
	}
	// «00123» es un código, no el número 123.
	if d := strings.TrimPrefix(s, "-"); len(d) > 1 && d[0] == '0' && d[1] >= '0' && d[1] <= '9' {
		return 0, false
	}
	f, ok := leerNumero(s)
	return f, ok && !math.IsInf(f, 0)
}

// fechaDeOrigen lee AAAA-MM-DD, con hora detrás o sin ella, y DD/MM/AAAA.
func fechaDeOrigen(s string) (string, bool) {
	if len(s) == 10 && s[2] == '/' {
		d, err := time.Parse("02/01/2006", s)
		return d.Format(time.DateOnly), err == nil
	}
	if len(s) > 10 && s[10] != 'T' && s[10] != ' ' {
		return "", false
	}
	d, err := time.Parse(time.DateOnly, s[:min(10, len(s))])
	return d.Format(time.DateOnly), err == nil
}
