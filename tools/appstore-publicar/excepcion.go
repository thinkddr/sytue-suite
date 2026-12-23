// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
)

// El guion de Python se apoyaba en excepciones: un dato que falta en la
// respuesta de Apple (KeyError), un `next()` sin candidato (StopIteration) o un
// RuntimeError propio cortaban la app en curso, y cada modo decidía cuáles
// atrapar y cómo imprimirlas. Para conservar exactamente esos cortes y esos
// mensajes, aquí se lanzan como pánicos de tipo *excepcion y se recogen con
// atrapar en los mismos sitios que el original.

// Tipos de excepción que se distinguen.
const (
	errRuntime   = "RuntimeError"
	errClave     = "KeyError"
	errTipo      = "TypeError"
	errIteracion = "StopIteration"
	errValor     = "ValueError"
)

// excepcion es una excepción de Python: tipo y str(e).
type excepcion struct {
	tipo string
	msg  string
}

func (e *excepcion) Error() string { return e.msg }

// repr es el repr(e) de Python, que es lo que el guion imprimía para todo lo
// que no fuera RuntimeError.
func (e *excepcion) repr() string {
	switch e.tipo {
	case errClave:
		return "KeyError(" + e.msg + ")"
	case errIteracion:
		return "StopIteration()"
	case errURL:
		if strings.HasPrefix(e.msg, "HTTP Error ") {
			codigo, motivo, _ := strings.Cut(strings.TrimPrefix(e.msg, "HTTP Error "), ": ")
			return "<HTTPError " + codigo + ": " + reprCadena(motivo) + ">"
		}
	}
	return e.tipo + "(" + reprCadena(e.msg) + ")"
}

// salir es el sys.exit(mensaje) de Python: se imprime en stderr y sale con 1.
type salir struct{ msg string }

func lanzar(formato string, args ...any) {
	panic(&excepcion{errRuntime, fmt.Sprintf(formato, args...)})
}

// lanzarError convierte un error del cliente en la excepción que daba Python.
func lanzarError(err error) {
	var e *excepcion
	if errors.As(err, &e) {
		panic(e)
	}
	if errors.Is(err, appstore.ErrClaveES256) {
		// Python salía con sys.exit desde la firma del token. No se vuelca el
		// detalle: una credencial mal formada tampoco debe acabar en el log.
		panic(salir{"::error::APP_STORE_CONNECT_PRIVATE_KEY no contiene una clave privada EC P-256 legible: revisa el .p8 completo del secreto de GitHub Actions APP_STORE_CONNECT_PRIVATE_KEY"})
	}
	panic(&excepcion{errRuntime, err.Error()})
}

// atrapar ejecuta f y devuelve la excepción de uno de los tipos dados; las
// demás siguen su camino, como un `except (A, B) as e`.
func atrapar(f func(), tipos ...string) (atrapada *excepcion) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*excepcion)
			if !ok || !slices.Contains(tipos, e.tipo) {
				panic(r)
			}
			atrapada = e
		}
	}()
	f()
	return nil
}

// reprCadena es el repr() de Python de una cadena.
func reprCadena(s string) string {
	comilla := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		comilla = `"`
	}
	var b strings.Builder
	b.WriteString(comilla)
	for _, r := range s {
		switch {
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
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString(comilla)
	return b.String()
}

// --- Acceso a las respuestas, con los errores de Python ----------------------

// k es v[clave] de Python: KeyError si falta y TypeError si v no es un dict.
func k(v any, clave string) any {
	m, ok := v.(map[string]any)
	if !ok {
		if v == nil {
			panic(&excepcion{errTipo, "'NoneType' object is not subscriptable"})
		}
		panic(&excepcion{errTipo, fmt.Sprintf("%T no es un dict", v)})
	}
	x, ok := m[clave]
	if !ok {
		panic(&excepcion{errClave, reprCadena(clave)})
	}
	return x
}

// kk baja por varias claves con k.
func kk(v any, claves ...string) any {
	for _, c := range claves {
		v = k(v, c)
	}
	return v
}

// ks es k como cadena.
func ks(v any, claves ...string) string { return appstore.Str(kk(v, claves...)) }

// km es k como mapa.
func km(v any, claves ...string) map[string]any { return appstore.Map(kk(v, claves...)) }

// g es el .get() encadenado de Python (sin errores) y gs, gm sus formas tipadas.
func g(v any, claves ...string) any             { return appstore.Get(v, claves...) }
func gm(v any, claves ...string) map[string]any { return appstore.Map(appstore.Get(v, claves...)) }
func verdad(v any, claves ...string) bool       { return appstore.Verdad(appstore.Get(v, claves...)) }
func objetos(v any) []map[string]any            { return aMapas(appstore.Arr(v)) }
func aMapas(lista []any) []map[string]any {
	r := make([]map[string]any, 0, len(lista))
	for _, x := range lista {
		r = append(r, appstore.Map(x))
	}
	return r
}

// siguiente es next(...) sin valor por defecto: StopIteration si no hay ninguno.
func siguiente[T any](lista []T, cumple func(T) bool) T {
	for _, x := range lista {
		if cumple(x) {
			return x
		}
	}
	panic(&excepcion{errIteracion, ""})
}

// primero es next(..., None): el primero que cumple, o nil.
func primero(lista []map[string]any, cumple func(map[string]any) bool) map[string]any {
	for _, x := range lista {
		if cumple(x) {
			return x
		}
	}
	return nil
}
