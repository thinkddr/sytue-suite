// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package comopython reúne lo que los guiones de operación que antes eran de
// Python hacían con la biblioteca estándar de Python y cuyo resultado se ve:
// cómo se codifica una ruta, cómo se parte un log en líneas, cómo se imprime un
// valor o unos bytes, cómo se lee y se escribe un CSV.
//
// POR QUÉ NO VALE LO DE GO SIN MÁS. Al pasar esos guiones a Go el contrato era
// no cambiar nada que alguien mire: los mensajes, las firmas, los datos que
// llegan a la base. Y en cada una de estas piezas Go hace OTRA cosa razonable:
// `url.PathEscape` deja `@` y `:` sin codificar (la firma SigV4 ya no casa),
// `encoding/csv` entrecomilla `\.` y los campos que empiezan por espacio, y
// convierte los saltos dentro de un campo en CRLF; `strings.ToValidUTF8` junta
// en un solo U+FFFD lo que Python reparte en varios. Aquí está el
// comportamiento de Python, con su nombre al lado, para que quien lea la
// herramienta sepa qué se está imitando.
package comopython

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Citar es `urllib.parse.quote(s, safe=seguros)`: codifica en %XX (mayúsculas)
// cada byte UTF-8 que no sea una letra ASCII, un dígito, `_.-~` o uno de
// `seguros`.
func Citar(s, seguros string) string {
	var b strings.Builder
	for i := range len(s) {
		c := s[i]
		if c < utf8.RuneSelf && (esNoReservado(c) || strings.IndexByte(seguros, c) >= 0) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func esNoReservado(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' ||
		c == '_' || c == '.' || c == '-' || c == '~'
}

// Lineas es `str.splitlines()`: corta en \n, \r, \r\n y también en \v, \f,
// \x1c-\x1e, U+0085, U+2028 y U+2029, sin dejar los separadores ni una línea
// vacía al final.
func Lineas(s string) []string {
	var lineas []string
	inicio := 0
	for i := 0; i < len(s); {
		r, ancho := utf8.DecodeRuneInString(s[i:])
		switch r {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
			lineas = append(lineas, s[inicio:i])
			i += ancho
			inicio = i
		case '\r':
			lineas = append(lineas, s[inicio:i])
			i += ancho
			if i < len(s) && s[i] == '\n' {
				i++
			}
			inicio = i
		default:
			i += ancho
		}
	}
	if inicio < len(s) {
		lineas = append(lineas, s[inicio:])
	}
	return lineas
}

// ReprBytes es `repr(b)` de unos bytes: `b'…'` (o `b"…"` si dentro hay comillas
// simples y no dobles), con \t, \n, \r y \\ escapados y el resto de lo no
// imprimible como \xNN.
func ReprBytes(b []byte) string {
	comilla := byte('\'')
	if bytes.IndexByte(b, '\'') >= 0 && bytes.IndexByte(b, '"') < 0 {
		comilla = '"'
	}
	var s strings.Builder
	s.WriteByte('b')
	s.WriteByte(comilla)
	for _, c := range b {
		switch {
		case c == comilla || c == '\\':
			s.WriteByte('\\')
			s.WriteByte(c)
		case c == '\t':
			s.WriteString(`\t`)
		case c == '\n':
			s.WriteString(`\n`)
		case c == '\r':
			s.WriteString(`\r`)
		case c < ' ' || c >= 0x7f:
			fmt.Fprintf(&s, `\x%02x`, c)
		default:
			s.WriteByte(c)
		}
	}
	s.WriteByte(comilla)
	return s.String()
}

// Repr es `repr(s)` de una cadena: entre comillas simples (dobles si dentro hay
// simples y no dobles), con \\, la comilla, \t, \n y \r escapados y lo no
// imprimible como \xNN, \uNNNN o \UNNNNNNNN. Un byte que no es UTF-8 sale como
// el sustituto \udcNN con el que Python lee los argumentos y las rutas.
func Repr(s string) string {
	comilla := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		comilla = `"`
	}
	var b strings.Builder
	b.WriteString(comilla)
	for i := 0; i < len(s); {
		r, ancho := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && ancho == 1:
			fmt.Fprintf(&b, `\udc%02x`, s[i])
		case r == '\\':
			b.WriteString(`\\`)
		case string(r) == comilla:
			b.WriteString(`\` + comilla)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == ' ' || unicode.IsPrint(r):
			b.WriteRune(r)
		case r < 0x100:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x10000:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
		i += ancho
	}
	b.WriteString(comilla)
	return b.String()
}

var reBase64 = regexp.MustCompile(`^[A-Za-z0-9+/]*={0,2}$`)

// Base64Estricto es `base64.b64decode(s, validate=True)`: solo el alfabeto y el
// relleno final, sin saltos de línea; un relleno incorrecto es un error.
func Base64Estricto(s string) ([]byte, error) {
	if !reBase64.MatchString(s) {
		return nil, errors.New("base64 no válido")
	}
	return base64.StdEncoding.DecodeString(s)
}

// Texto es `str(v)` de un valor que salió de `json.loads`, leído en Go con
// `UseNumber`: null es «None», los booleanos «True»/«False» y los números
// quedan como venían escritos.
func Texto(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return x
	case json.Number:
		return x.String()
	default:
		return fmt.Sprint(x)
	}
}

// Verdadero es la veracidad de Python para un valor de JSON o de una plist:
// falsos son null, false, 0, "", b"", [] y {}.
func Verdadero(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case json.Number:
		f, err := x.Float64()
		return err != nil || f != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	case float64:
		return x != 0
	case []byte:
		return len(x) > 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	case pyjson.Objeto:
		return len(x) > 0
	default:
		return true
	}
}

// DecodificarUTF8 es `b.decode("utf-8", errors="replace")`: cada «subparte
// maximal» de una secuencia mal formada se queda en UN U+FFFD, como manda
// Unicode y hace Python. Go, byte a byte, pondría uno por cada byte.
func DecodificarUTF8(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	var s strings.Builder
	s.Grow(len(b))
	for i := 0; i < len(b); {
		r, ancho := utf8.DecodeRune(b[i:])
		if r != utf8.RuneError || ancho > 1 {
			s.Write(b[i : i+ancho])
			i += ancho
			continue
		}
		s.WriteRune(utf8.RuneError)
		i += subparteMaximal(b[i:])
	}
	return s.String()
}

// subparteMaximal mide el tramo inválido que empieza en b[0]: el byte inicial
// más las continuaciones que todavía podían formar un carácter (Unicode, tabla
// 3-7). Siempre al menos uno.
func subparteMaximal(b []byte) int {
	var largo int
	// El segundo byte tiene rango propio tras E0, ED, F0 y F4; el resto, 80-BF.
	var lo, hi byte = 0x80, 0xBF
	switch c := b[0]; {
	case 0xC2 <= c && c <= 0xDF:
		largo = 2
	case c == 0xE0:
		largo, lo = 3, 0xA0
	case 0xE1 <= c && c <= 0xEC, c == 0xEE, c == 0xEF:
		largo = 3
	case c == 0xED:
		largo, hi = 3, 0x9F
	case c == 0xF0:
		largo, lo = 4, 0x90
	case 0xF1 <= c && c <= 0xF3:
		largo = 4
	case c == 0xF4:
		largo, hi = 4, 0x8F
	default:
		return 1
	}
	if len(b) < 2 || b[1] < lo || b[1] > hi {
		return 1
	}
	n := 2
	for n < largo && n < len(b) && 0x80 <= b[n] && b[n] <= 0xBF {
		n++
	}
	return n
}

// ErrorUTF8 es el UnicodeDecodeError de `b.decode("utf-8")`: dónde empieza y
// dónde acaba (sin incluirlo) el primer tramo mal formado, y el motivo con el
// que lo nombra Python. hay es falso si b es UTF-8 válido.
func ErrorUTF8(b []byte) (inicio, fin int, motivo string, hay bool) {
	for i := 0; i < len(b); {
		r, ancho := utf8.DecodeRune(b[i:])
		if r != utf8.RuneError || ancho > 1 {
			i += ancho
			continue
		}
		n := subparteMaximal(b[i:])
		switch c := b[i]; {
		case c < 0xC2 || c > 0xF4:
			return i, i + 1, "invalid start byte", true
		case i+n == len(b):
			return i, len(b), "unexpected end of data", true
		}
		return i, i + n, "invalid continuation byte", true
	}
	return 0, 0, "", false
}

// TextoErrorUTF8 es str() de ese UnicodeDecodeError, con las posiciones
// contadas desde base.
func TextoErrorUTF8(b []byte, inicio, fin, base int, motivo string) string {
	if fin == inicio+1 {
		return fmt.Sprintf("'utf-8' codec can't decode byte 0x%02x in position %d: %s", b[inicio], inicio-base, motivo)
	}
	return fmt.Sprintf("'utf-8' codec can't decode bytes in position %d-%d: %s", inicio-base, fin-1-base, motivo)
}
