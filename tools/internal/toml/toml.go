// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package toml lee TOML 1.0 a mapas de Go, como `tomllib.loads` de Python.
//
// POR QUÉ EXISTE. Los guiones de empaquetado que pasan de Python a Go leen los
// FyneApp.toml de cada app (el identificador, el esquema, los ajustes de
// [Development]), y Python los leía con `tomllib`, que viene con el intérprete. El
// go.mod raíz no tiene lector de TOML (BurntSushi/toml está solo en el de apps/fyne) y
// las herramientas de tools/ no suman dependencias; los ficheros son pequeños y la
// gramática cabe aquí.
//
// Devuelve lo mismo que `tomllib`: tablas como map[string]any, cadenas, enteros
// (int64), flotantes (float64), booleanos, listas ([]any) y fechas y horas como
// FechaHora (el texto tal cual). Y se niega a lo mismo: claves repetidas, tablas
// definidas dos veces, valores mal escritos. Un fichero que `tomllib` rechazaba no se da
// aquí por bueno, que es lo que hacía fallar el empaquetado a tiempo.
package toml

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// FechaHora es una fecha, una hora o las dos, con su zona si la lleva: el texto tal
// cual. Ninguna herramienta la interpreta todavía; se conserva para no perderla.
type FechaHora string

// Decodificar lee un documento TOML entero.
func Decodificar(texto string) (map[string]any, error) {
	if !utf8.ValidString(texto) {
		return nil, fmt.Errorf("toml: el documento no es UTF-8")
	}
	l := &lector{texto: texto, linea: 1, raiz: &tabla{claves: map[string]any{}}}
	l.actual = l.raiz
	if err := l.documento(); err != nil {
		return nil, fmt.Errorf("toml: línea %d: %w", l.linea, err)
	}
	return l.raiz.mapa(), nil
}

// origenTabla dice cómo nació una tabla, que es lo que decide si se puede volver a abrir.
type origenTabla int

const (
	implicita origenTabla = iota // creada de paso por una cabecera [a.b]
	definida                     // con su propia cabecera [a] o [[a]]
	porPuntos                    // creada por una clave con puntos: a.b = 1
	enLinea                      // { … }: cerrada en cuanto se escribe
)

// tabla es una tabla mientras se lee: sus valores son *tabla, *listaDeTablas, []any
// (una lista escrita con [ … ]) o un escalar.
type tabla struct {
	claves map[string]any
	origen origenTabla
}

// listaDeTablas es lo que van llenando las cabeceras [[a]].
type listaDeTablas struct{ elementos []*tabla }

func (t *tabla) mapa() map[string]any {
	m := make(map[string]any, len(t.claves))
	for k, v := range t.claves {
		m[k] = convertir(v)
	}
	return m
}

func convertir(v any) any {
	switch x := v.(type) {
	case *tabla:
		return x.mapa()
	case *listaDeTablas:
		lista := make([]any, len(x.elementos))
		for i, e := range x.elementos {
			lista[i] = e.mapa()
		}
		return lista
	case []any:
		lista := make([]any, len(x))
		for i, e := range x {
			lista[i] = convertir(e)
		}
		return lista
	default:
		return v
	}
}

type lector struct {
	texto  string
	pos    int
	linea  int
	raiz   *tabla
	actual *tabla
}

func (l *lector) documento() error {
	for {
		l.espacios()
		if l.fin() {
			return nil
		}
		switch l.mirar() {
		case '#':
			l.comentario()
		case '\n', '\r':
			if err := l.saltoDeLinea(); err != nil {
				return err
			}
			continue
		case '[':
			if err := l.cabecera(); err != nil {
				return err
			}
		default:
			if err := l.parClaveValor(l.actual); err != nil {
				return err
			}
		}
		if err := l.finDeLinea(); err != nil {
			return err
		}
	}
}

// --- lectura básica ------------------------------------------------------------

func (l *lector) fin() bool             { return l.pos >= len(l.texto) }
func (l *lector) mirar() byte           { return l.texto[l.pos] }
func (l *lector) empieza(s string) bool { return strings.HasPrefix(l.texto[l.pos:], s) }

func (l *lector) espacios() {
	for !l.fin() && (l.mirar() == ' ' || l.mirar() == '\t') {
		l.pos++
	}
}

func (l *lector) comentario() {
	for !l.fin() && l.mirar() != '\n' && !l.empieza("\r\n") {
		l.pos++
	}
}

func (l *lector) saltoDeLinea() error {
	switch {
	case l.empieza("\r\n"):
		l.pos += 2
	case l.empieza("\n"):
		l.pos++
	default:
		return fmt.Errorf("se esperaba un salto de línea")
	}
	l.linea++
	return nil
}

// finDeLinea: tras una clave o una cabecera solo caben un comentario y el salto.
func (l *lector) finDeLinea() error {
	l.espacios()
	if !l.fin() && l.mirar() == '#' {
		l.comentario()
	}
	if l.fin() {
		return nil
	}
	if err := l.saltoDeLinea(); err != nil {
		return fmt.Errorf("sobra texto al final de la línea")
	}
	return nil
}

// --- claves --------------------------------------------------------------------

var claveDesnuda = regexp.MustCompile(`^[A-Za-z0-9_-]+`)

// clave lee una clave, con puntos o sin ellos: a, "a b", 'a', a.b."c".
func (l *lector) clave() ([]string, error) {
	var partes []string
	for {
		l.espacios()
		if l.fin() {
			return nil, fmt.Errorf("falta una clave")
		}
		var parte string
		switch l.mirar() {
		case '"':
			s, err := l.cadenaBasica()
			if err != nil {
				return nil, err
			}
			parte = s
		case '\'':
			s, err := l.cadenaLiteral()
			if err != nil {
				return nil, err
			}
			parte = s
		default:
			m := claveDesnuda.FindString(l.texto[l.pos:])
			if m == "" {
				return nil, fmt.Errorf("clave no válida")
			}
			l.pos += len(m)
			parte = m
		}
		partes = append(partes, parte)
		l.espacios()
		if l.fin() || l.mirar() != '.' {
			return partes, nil
		}
		l.pos++
	}
}

func (l *lector) parClaveValor(t *tabla) error {
	clave, err := l.clave()
	if err != nil {
		return err
	}
	l.espacios()
	if l.fin() || l.mirar() != '=' {
		return fmt.Errorf("falta «=» tras la clave %q", strings.Join(clave, "."))
	}
	l.pos++
	l.espacios()
	valor, err := l.valor()
	if err != nil {
		return err
	}
	destino, err := bajarPorPuntos(t, clave[:len(clave)-1])
	if err != nil {
		return err
	}
	ultima := clave[len(clave)-1]
	if _, ya := destino.claves[ultima]; ya {
		return fmt.Errorf("la clave %q está repetida", strings.Join(clave, "."))
	}
	destino.claves[ultima] = valor
	return nil
}

// bajarPorPuntos recorre (y crea) las tablas de una clave con puntos dentro de `t`.
func bajarPorPuntos(t *tabla, ruta []string) (*tabla, error) {
	for _, parte := range ruta {
		hijo, ya := t.claves[parte]
		if !ya {
			nueva := &tabla{claves: map[string]any{}, origen: porPuntos}
			t.claves[parte] = nueva
			t = nueva
			continue
		}
		h, ok := hijo.(*tabla)
		if !ok {
			return nil, fmt.Errorf("%q ya es un valor, no una tabla", parte)
		}
		if h.origen == definida || h.origen == enLinea {
			return nil, fmt.Errorf("la tabla %q ya está cerrada", parte)
		}
		t = h
	}
	return t, nil
}

// --- cabeceras [a.b] y [[a.b]] -------------------------------------------------

func (l *lector) cabecera() error {
	cierre := "]"
	if l.empieza("[[") {
		cierre = "]]"
	}
	l.pos += len(cierre)
	ruta, err := l.clave()
	if err != nil {
		return err
	}
	l.espacios()
	if !l.empieza(cierre) {
		return fmt.Errorf("cabecera sin cerrar")
	}
	l.pos += len(cierre)
	padre, err := bajarPorCabecera(l.raiz, ruta[:len(ruta)-1])
	if err != nil {
		return err
	}
	nombre := ruta[len(ruta)-1]
	if cierre == "]]" {
		l.actual, err = abrirElemento(padre, nombre, ruta)
	} else {
		l.actual, err = abrirTabla(padre, nombre, ruta)
	}
	return err
}

// bajarPorCabecera recorre los tramos intermedios de una cabecera: en una lista de
// tablas entra en su último elemento, como manda TOML.
func bajarPorCabecera(t *tabla, ruta []string) (*tabla, error) {
	for _, parte := range ruta {
		hijo, ya := t.claves[parte]
		if !ya {
			nueva := &tabla{claves: map[string]any{}, origen: implicita}
			t.claves[parte] = nueva
			t = nueva
			continue
		}
		switch h := hijo.(type) {
		case *tabla:
			if h.origen == enLinea {
				return nil, fmt.Errorf("la tabla en línea %q no se puede ampliar", parte)
			}
			t = h
		case *listaDeTablas:
			t = h.elementos[len(h.elementos)-1]
		default:
			return nil, fmt.Errorf("%q ya es un valor, no una tabla", parte)
		}
	}
	return t, nil
}

func abrirTabla(padre *tabla, nombre string, ruta []string) (*tabla, error) {
	hijo, ya := padre.claves[nombre]
	if !ya {
		nueva := &tabla{claves: map[string]any{}, origen: definida}
		padre.claves[nombre] = nueva
		return nueva, nil
	}
	if h, ok := hijo.(*tabla); ok && h.origen == implicita {
		h.origen = definida
		return h, nil
	}
	return nil, fmt.Errorf("la tabla [%s] está definida dos veces", strings.Join(ruta, "."))
}

func abrirElemento(padre *tabla, nombre string, ruta []string) (*tabla, error) {
	nueva := &tabla{claves: map[string]any{}, origen: definida}
	hijo, ya := padre.claves[nombre]
	if !ya {
		padre.claves[nombre] = &listaDeTablas{elementos: []*tabla{nueva}}
		return nueva, nil
	}
	lista, ok := hijo.(*listaDeTablas)
	if !ok {
		return nil, fmt.Errorf("[[%s]] choca con un valor que no es una lista de tablas", strings.Join(ruta, "."))
	}
	lista.elementos = append(lista.elementos, nueva)
	return nueva, nil
}

// --- valores -------------------------------------------------------------------

func (l *lector) valor() (any, error) {
	if l.fin() {
		return nil, fmt.Errorf("falta el valor")
	}
	switch c := l.mirar(); {
	case l.empieza(`"""`):
		return l.cadenaMultilinea(`"`, true)
	case c == '"':
		return l.cadenaBasica()
	case l.empieza(`'''`):
		return l.cadenaMultilinea(`'`, false)
	case c == '\'':
		return l.cadenaLiteral()
	case c == '[':
		return l.lista()
	case c == '{':
		return l.tablaEnLinea()
	default:
		return l.escalar()
	}
}

func (l *lector) cadenaBasica() (string, error) {
	l.pos++ // "
	var b strings.Builder
	for {
		if l.fin() || l.mirar() == '\n' {
			return "", fmt.Errorf("cadena sin cerrar")
		}
		switch c := l.mirar(); {
		case c == '"':
			l.pos++
			return b.String(), nil
		case c == '\\':
			if err := l.escape(&b); err != nil {
				return "", err
			}
		case esControl(c):
			return "", fmt.Errorf("carácter de control en una cadena")
		default:
			b.WriteByte(c)
			l.pos++
		}
	}
}

func (l *lector) cadenaLiteral() (string, error) {
	l.pos++ // '
	inicio := l.pos
	for {
		if l.fin() || l.mirar() == '\n' {
			return "", fmt.Errorf("cadena literal sin cerrar")
		}
		if c := l.mirar(); c == '\'' {
			s := l.texto[inicio:l.pos]
			l.pos++
			return s, nil
		} else if esControl(c) {
			return "", fmt.Errorf("carácter de control en una cadena")
		}
		l.pos++
	}
}

// cadenaMultilinea lee """…""" (con escapes) o ”'…”' (literal). El salto que sigue a
// la apertura no cuenta, y hasta dos comillas pegadas al cierre son contenido.
func (l *lector) cadenaMultilinea(comilla string, escapes bool) (string, error) {
	cierre := strings.Repeat(comilla, 3)
	l.pos += 3
	if l.empieza("\r\n") || l.empieza("\n") {
		_ = l.saltoDeLinea()
	}
	var b strings.Builder
	for {
		if l.fin() {
			return "", fmt.Errorf("cadena multilínea sin cerrar")
		}
		if l.empieza(cierre) {
			extra := 0
			for extra < 2 && strings.HasPrefix(l.texto[l.pos+3+extra:], comilla) {
				extra++
			}
			b.WriteString(strings.Repeat(comilla, extra))
			l.pos += 3 + extra
			return b.String(), nil
		}
		switch c := l.mirar(); {
		case escapes && c == '\\':
			if l.barraFinal() {
				continue
			}
			if err := l.escape(&b); err != nil {
				return "", err
			}
		case c == '\n' || l.empieza("\r\n"):
			// Un CRLF queda en «\n», como en Python, que lee el fichero en modo texto.
			b.WriteByte('\n')
			_ = l.saltoDeLinea()
		case esControl(c):
			return "", fmt.Errorf("carácter de control en una cadena")
		default:
			b.WriteByte(c)
			l.pos++
		}
	}
}

// barraFinal: una «\» al final de la línea se come el salto y los blancos de después.
func (l *lector) barraFinal() bool {
	p := l.pos + 1
	for p < len(l.texto) && (l.texto[p] == ' ' || l.texto[p] == '\t') {
		p++
	}
	if !strings.HasPrefix(l.texto[p:], "\n") && !strings.HasPrefix(l.texto[p:], "\r\n") {
		return false
	}
	l.pos = p
	for !l.fin() {
		switch {
		case l.mirar() == ' ' || l.mirar() == '\t':
			l.pos++
		case l.mirar() == '\n' || l.empieza("\r\n"):
			_ = l.saltoDeLinea()
		default:
			return true
		}
	}
	return true
}

func (l *lector) escape(b *strings.Builder) error {
	if l.pos+1 >= len(l.texto) {
		return fmt.Errorf("escape sin terminar")
	}
	c := l.texto[l.pos+1]
	l.pos += 2
	if r, ok := map[byte]byte{'b': '\b', 't': '\t', 'n': '\n', 'f': '\f', 'r': '\r', '"': '"', '\\': '\\'}[c]; ok {
		b.WriteByte(r)
		return nil
	}
	n := map[byte]int{'u': 4, 'U': 8}[c]
	if n == 0 {
		return fmt.Errorf("escape \\%c desconocido", c)
	}
	if l.pos+n > len(l.texto) {
		return fmt.Errorf("escape \\%c incompleto", c)
	}
	cifras := l.texto[l.pos : l.pos+n]
	v, err := strconv.ParseUint(cifras, 16, 32)
	if err != nil || v > unicode.MaxRune || !utf8.ValidRune(rune(v)) { //nolint:gosec // G115: no pasa de MaxRune.
		return fmt.Errorf("escape \\%c%s no es un carácter", c, cifras)
	}
	b.WriteRune(rune(v)) //nolint:gosec // G115: no pasa de MaxRune.
	l.pos += n
	return nil
}

// esControl: lo que TOML no deja en una cadena sin escapar (el tabulador sí).
func esControl(c byte) bool { return (c < 0x20 && c != '\t') || c == 0x7f }

// blancosYComentarios: dentro de una lista caben saltos de línea y comentarios.
func (l *lector) blancosYComentarios() error {
	for {
		l.espacios()
		if l.fin() {
			return nil
		}
		switch l.mirar() {
		case '#':
			l.comentario()
		case '\n', '\r':
			if err := l.saltoDeLinea(); err != nil {
				return err
			}
		default:
			return nil
		}
	}
}

func (l *lector) lista() (any, error) {
	l.pos++ // [
	lista := []any{}
	for {
		if err := l.blancosYComentarios(); err != nil {
			return nil, err
		}
		if !l.fin() && l.mirar() == ']' {
			l.pos++
			return lista, nil
		}
		v, err := l.valor()
		if err != nil {
			return nil, err
		}
		lista = append(lista, v)
		if err := l.blancosYComentarios(); err != nil {
			return nil, err
		}
		if l.fin() {
			return nil, fmt.Errorf("lista sin cerrar")
		}
		switch l.mirar() {
		case ',':
			l.pos++
		case ']':
			l.pos++
			return lista, nil
		default:
			return nil, fmt.Errorf("se esperaba «,» o «]» en la lista")
		}
	}
}

func (l *lector) tablaEnLinea() (any, error) {
	l.pos++ // {
	t := &tabla{claves: map[string]any{}, origen: porPuntos}
	l.espacios()
	if !l.fin() && l.mirar() == '}' {
		l.pos++
		cerrar(t)
		return t, nil
	}
	for {
		if err := l.parClaveValor(t); err != nil {
			return nil, err
		}
		l.espacios()
		if l.fin() {
			return nil, fmt.Errorf("tabla en línea sin cerrar")
		}
		switch l.mirar() {
		case ',':
			l.pos++
		case '}':
			l.pos++
			cerrar(t)
			return t, nil
		default:
			return nil, fmt.Errorf("se esperaba «,» o «}» en la tabla en línea")
		}
	}
}

// cerrar marca como en línea la tabla y las que se crearon dentro con claves con
// puntos: nada de fuera puede ampliarlas.
func cerrar(t *tabla) {
	t.origen = enLinea
	for _, v := range t.claves {
		if h, ok := v.(*tabla); ok && h.origen == porPuntos {
			cerrar(h)
		}
	}
}

// --- booleanos, números, fechas y horas ----------------------------------------

var (
	reFecha  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([Tt ]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})?)?`)
	reHora   = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}(\.\d+)?`)
	reEntero = regexp.MustCompile(`^[+-]?(0|[1-9](_?\d)*)$`)
	reBase   = regexp.MustCompile(`^0(x[0-9A-Fa-f](_?[0-9A-Fa-f])*|o[0-7](_?[0-7])*|b[01](_?[01])*)$`)
	reFlot   = regexp.MustCompile(`^[+-]?(0|[1-9](_?\d)*)(\.\d(_?\d)*)?([eE][+-]?\d(_?\d)*)?$`)
)

func (l *lector) escalar() (any, error) {
	resto := l.texto[l.pos:]
	if m := reFecha.FindString(resto); m != "" {
		l.pos += len(m)
		return FechaHora(m), nil
	}
	if m := reHora.FindString(resto); m != "" {
		l.pos += len(m)
		return FechaHora(m), nil
	}
	fin := strings.IndexAny(resto, " \t\r\n#,]}")
	if fin < 0 {
		fin = len(resto)
	}
	token := resto[:fin]
	l.pos += fin
	switch token {
	case "":
		return nil, fmt.Errorf("falta el valor")
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return numero(token)
}

func numero(token string) (any, error) {
	switch token {
	case "inf", "+inf":
		return math.Inf(1), nil
	case "-inf":
		return math.Inf(-1), nil
	case "nan", "+nan", "-nan":
		return math.NaN(), nil
	}
	limpio := strings.ReplaceAll(token, "_", "")
	switch {
	case reBase.MatchString(token):
		base := map[byte]int{'x': 16, 'o': 8, 'b': 2}[token[1]]
		v, err := strconv.ParseInt(limpio[2:], base, 64)
		if err != nil {
			return nil, fmt.Errorf("entero fuera de rango: %s", token)
		}
		return v, nil
	case reEntero.MatchString(token):
		v, err := strconv.ParseInt(limpio, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("entero fuera de rango: %s", token)
		}
		return v, nil
	case reFlot.MatchString(token) && strings.ContainsAny(token, ".eE"):
		v, err := strconv.ParseFloat(limpio, 64)
		if err != nil {
			return nil, fmt.Errorf("número no válido: %s", token)
		}
		return v, nil
	}
	return nil, fmt.Errorf("valor no válido: %s", token)
}
