// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package pyjson lee y escribe JSON exactamente como el módulo json de Python,
// para que los comandos de Go que sustituyen a guiones de Python impriman y
// dejen en disco lo mismo, byte a byte.
//
// POR QUÉ NO BASTA encoding/json. Los guiones imprimían líneas que leen personas,
// workflows y pruebas (`SYTUE_FIRMA_SONDA={...}`, `testFlight={...}` dentro de
// una frase, el recibo de `apple-llavero crear`) y dejaban en disco JSON
// versionado (`generar-xcode --comprobar` compara el árbol con lo que sale).
// `json.dumps` separa con `", "` y `": "`, escapa todo lo que no es ASCII
// imprimible (`ensure_ascii=True`), escribe 1.0 como `1.0` y, sin `sort_keys`,
// conserva el orden de inserción del diccionario. encoding/json no hace nada de
// eso y además escapa `<`, `>` y `&`.
//
// Tipos admitidos: nil, bool, string, int, int64, uint64, *big.Int (los enteros
// que no caben en 64 bits, que Python escribe igual), float64, json.Number,
// Objeto (en su orden, u ordenado con sort_keys), map[string]any (siempre con
// las claves ordenadas: un mapa de Go no tiene orden de inserción), []any,
// []string, []int, [][]int, []map[string]any y []Objeto. Cualquier otro es un
// error, no un valor inventado.
package pyjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Par es una entrada de un Objeto.
type Par struct {
	Clave string
	Valor any
}

// Objeto es un diccionario de Python: conserva el orden en que se añadieron
// las claves.
type Objeto []Par

// O construye un Objeto a partir de pares clave, valor: O("a", 1, "b", 2).
// Una clave que no es cadena o un número impar de argumentos es un fallo de
// programación.
func O(kv ...any) Objeto {
	if len(kv)%2 != 0 {
		panic("pyjson.O: número impar de argumentos")
	}
	o := make(Objeto, 0, len(kv)/2)
	for par := range slices.Chunk(kv, 2) {
		clave, ok := par[0].(string)
		if !ok {
			panic(fmt.Sprintf("pyjson.O: clave %v no es una cadena", par[0]))
		}
		o = append(o, Par{Clave: clave, Valor: par[1]})
	}
	return o
}

// Con devuelve una copia del objeto con la clave puesta: si ya estaba, en su
// sitio; si no, al final (como d[k] = v en un diccionario de Python).
func (o Objeto) Con(clave string, valor any) Objeto {
	r := slices.Clone(o)
	for i := range r {
		if r[i].Clave == clave {
			r[i].Valor = valor
			return r
		}
	}
	return append(r, Par{Clave: clave, Valor: valor})
}

// Valor es o[clave] y si estaba.
func (o Objeto) Valor(clave string) (any, bool) {
	for _, p := range o {
		if p.Clave == clave {
			return p.Valor, true
		}
	}
	return nil, false
}

// Fusionar es {**o, **otro}: las claves de otro pisan el valor sin cambiar de
// sitio y las nuevas se añaden al final.
func (o Objeto) Fusionar(otro Objeto) Objeto {
	r := slices.Clone(o)
	for _, p := range otro {
		if i := slices.IndexFunc(r, func(x Par) bool { return x.Clave == p.Clave }); i >= 0 {
			r[i].Valor = p.Valor
		} else {
			r = append(r, p)
		}
	}
	return r
}

// Opciones son las de json.dumps que usan los guiones. El valor cero es
// json.dumps sin argumentos.
type Opciones struct {
	// Sangria es `indent`; 0 es None (una sola línea). indent=0, que en Python
	// parte las líneas sin sangrar, no lo usa ningún guion.
	Sangria int
	// Unicode es `ensure_ascii=False`: deja el texto no ASCII tal cual.
	Unicode bool
	// Ordenar es `sort_keys=True`, a cualquier profundidad.
	Ordenar bool
	// Compacto es `separators=(",", ":")`: sin espacio tras la coma ni tras los dos
	// puntos (con sangría, tampoco tras los dos puntos).
	Compacto bool
}

// Linea es json.dumps sin argumentos: una línea, ensure_ascii, en su orden.
var Linea = Opciones{}

// Codificar es `json.dumps(v, …)` con las opciones dadas.
func Codificar(v any, o Opciones) (string, error) {
	var b strings.Builder
	if err := escribir(&b, v, o, 0); err != nil {
		return "", err
	}
	return b.String(), nil
}

// Dumps es `json.dumps(v)`.
func Dumps(v any) (string, error) { return Codificar(v, Opciones{}) }

// DumpsOrdenado es `json.dumps(v, sort_keys=True)`.
func DumpsOrdenado(v any) (string, error) { return Codificar(v, Opciones{Ordenar: true}) }

// Debe es Dumps (o DumpsOrdenado) para valores construidos en el propio
// programa, que siempre son codificables: un error ahí es un fallo de
// programación.
func Debe(v any, ordenar bool) string { return DebeCon(v, Opciones{Ordenar: ordenar}) }

// DebeCon es Debe con cualquier combinación de opciones.
func DebeCon(v any, o Opciones) string {
	s, err := Codificar(v, o)
	if err != nil {
		panic(err)
	}
	return s
}

func escribir(b *strings.Builder, v any, o Opciones, nivel int) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		b.WriteString(Cadena(x, !o.Unicode))
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case uint64:
		b.WriteString(strconv.FormatUint(x, 10))
	case *big.Int:
		b.WriteString(x.String())
	case float64:
		b.WriteString(flotanteJSON(x))
	case json.Number:
		b.WriteString(numero(x))
	case Objeto:
		return escribirObjeto(b, x, o, nivel)
	case map[string]any:
		return escribirObjeto(b, ordenado(x), o, nivel)
	case []any:
		return escribirLista(b, x, o, nivel)
	case []string:
		return escribirLista(b, x, o, nivel)
	case []int:
		return escribirLista(b, x, o, nivel)
	case [][]int:
		return escribirLista(b, x, o, nivel)
	case []map[string]any:
		return escribirLista(b, x, o, nivel)
	case []Objeto:
		return escribirLista(b, x, o, nivel)
	default:
		return fmt.Errorf("pyjson: tipo no admitido %T", v)
	}
	return nil
}

// ordenado es el mapa como objeto con las claves en orden: un dict de Go no
// tiene orden de inserción que conservar.
func ordenado(x map[string]any) Objeto {
	pares := make(Objeto, 0, len(x))
	for _, k := range slices.Sorted(maps.Keys(x)) {
		pares = append(pares, Par{k, x[k]})
	}
	return pares
}

// salto escribe el fin de línea y la sangría de `nivel`, o nada sin sangría.
func salto(b *strings.Builder, o Opciones, nivel int) {
	if o.Sangria <= 0 {
		return
	}
	b.WriteByte('\n')
	b.WriteString(strings.Repeat(" ", o.Sangria*nivel))
}

// separador: con sangría, json.dumps usa "," (el salto de línea hace de espacio),
// y también con los separadores compactos.
func separador(b *strings.Builder, o Opciones) {
	if o.Sangria <= 0 && !o.Compacto {
		b.WriteString(", ")
	} else {
		b.WriteByte(',')
	}
}

func escribirObjeto(b *strings.Builder, obj Objeto, o Opciones, nivel int) error {
	if len(obj) == 0 {
		b.WriteString("{}")
		return nil
	}
	if o.Ordenar {
		obj = slices.Clone(obj)
		slices.SortStableFunc(obj, func(a, c Par) int { return strings.Compare(a.Clave, c.Clave) })
	}
	b.WriteByte('{')
	for i, p := range obj {
		if i > 0 {
			separador(b, o)
		}
		salto(b, o, nivel+1)
		b.WriteString(Cadena(p.Clave, !o.Unicode))
		if o.Compacto {
			b.WriteByte(':')
		} else {
			b.WriteString(": ")
		}
		if err := escribir(b, p.Valor, o, nivel+1); err != nil {
			return err
		}
	}
	salto(b, o, nivel)
	b.WriteByte('}')
	return nil
}

func escribirLista[T any](b *strings.Builder, x []T, o Opciones, nivel int) error {
	if len(x) == 0 {
		b.WriteString("[]")
		return nil
	}
	b.WriteByte('[')
	for i, e := range x {
		if i > 0 {
			separador(b, o)
		}
		salto(b, o, nivel+1)
		if err := escribir(b, e, o, nivel+1); err != nil {
			return err
		}
	}
	salto(b, o, nivel)
	b.WriteByte(']')
	return nil
}

// Cadena es `json.dumps(s)` (soloASCII) o `json.dumps(s, ensure_ascii=False)`:
// con soloASCII, todo lo que no es ASCII imprimible (también DEL) sale como
// \uXXXX en minúsculas y lo de fuera del plano básico como par sustituto. Una
// secuencia UTF-8 inválida ya llega como U+FFFD.
func Cadena(s string, soloASCII bool) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			switch {
			case r < 0x20, soloASCII && r > 0x7e && r <= 0xffff:
				if r == utf8.RuneError {
					r = 0xfffd
				}
				fmt.Fprintf(&b, `\u%04x`, r)
			case soloASCII && r > 0xffff:
				a, c := utf16.EncodeRune(r)
				fmt.Fprintf(&b, `\u%04x\u%04x`, a, c)
			default:
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// flotanteJSON es lo que escribe json.dumps de un float: repr(), salvo los no
// finitos, que salen como NaN e Infinity (allow_nan=True).
func flotanteJSON(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	return Float(f)
}

// Float es `repr(f)` de Python: el número más corto que vuelve al mismo float, en
// notación fija con al menos un decimal si el exponente está entre -4 y 15, y en
// notación científica (exponente de al menos dos cifras) si no.
func Float(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	if f == 0 {
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	cientifica := strconv.FormatFloat(f, 'e', -1, 64) // -d.ddde±xx
	signo := ""
	if cientifica[0] == '-' {
		signo, cientifica = "-", cientifica[1:]
	}
	mantisa, exponente, _ := strings.Cut(cientifica, "e")
	exp, _ := strconv.Atoi(exponente)
	digitos := strings.Replace(mantisa, ".", "", 1)
	if exp < -4 || exp >= 16 {
		cuerpo := digitos[:1]
		if len(digitos) > 1 {
			cuerpo += "." + digitos[1:]
		}
		e := strconv.Itoa(max(exp, -exp))
		if len(e) < 2 {
			e = "0" + e
		}
		if exp < 0 {
			return signo + cuerpo + "e-" + e
		}
		return signo + cuerpo + "e+" + e
	}
	if exp < 0 {
		return signo + "0." + strings.Repeat("0", -exp-1) + digitos
	}
	if len(digitos) <= exp+1 {
		return signo + digitos + strings.Repeat("0", exp+1-len(digitos)) + ".0"
	}
	return signo + digitos[:exp+1] + "." + digitos[exp+1:]
}

// numero escribe un json.Number como json.dumps(json.loads(literal)): un entero
// con su literal (JSON no admite ceros a la izquierda, así que solo -0 cambia: es
// el int 0) y lo que lleva punto o exponente como el float que habría leído
// Python, también fuera de rango (1e400 es inf).
func numero(n json.Number) string {
	s := string(n)
	if !strings.ContainsAny(s, ".eE") {
		if s == "-0" {
			return "0"
		}
		return s
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return s
	}
	return flotanteJSON(f)
}

// LeerOrdenado decodifica JSON conservando el orden de las claves, como
// json.loads de Python: los objetos salen como Objeto, los números como
// json.Number y el resto como []any, string, bool o nil.
func LeerOrdenado(datos []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.UseNumber()
	v, err := leerValor(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("pyjson: datos tras el valor JSON")
	}
	return v, nil
}

func leerValor(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if t, ok := tok.(json.Delim); ok {
		switch t {
		case '{':
			o := Objeto{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				clave, _ := k.(string)
				v, err := leerValor(dec)
				if err != nil {
					return nil, err
				}
				// Como un dict: la clave repetida se queda en su sitio con el último valor.
				if i := slices.IndexFunc(o, func(p Par) bool { return p.Clave == clave }); i >= 0 {
					o[i].Valor = v
				} else {
					o = append(o, Par{clave, v})
				}
			}
			_, err := dec.Token()
			return o, err
		case '[':
			l := []any{}
			for dec.More() {
				v, err := leerValor(dec)
				if err != nil {
					return nil, err
				}
				l = append(l, v)
			}
			_, err := dec.Token()
			return l, err
		}
		return nil, fmt.Errorf("pyjson: delimitador %v inesperado", t)
	}
	return tok, nil
}
