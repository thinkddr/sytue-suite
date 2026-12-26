// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package capacidades

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Excepcion es la excepción de Python con la que cortaba el guion: su tipo
// (RuntimeError, KeyError, TypeError o ValueError) y str(e). Cada llamador decide,
// como el `except` del original, cuáles atrapa.
type Excepcion struct {
	Tipo    string
	Mensaje string
}

func (e *Excepcion) Error() string { return e.Mensaje }

// Tipos de Excepcion.
const (
	ErrRuntime = "RuntimeError"
	ErrClave   = "KeyError"
	ErrTipo    = "TypeError"
	ErrValor   = "ValueError"
)

// EsExcepcion dice si err es una Excepcion de alguno de esos tipos.
func EsExcepcion(err error, tipos ...string) bool {
	var e *Excepcion
	if !errors.As(err, &e) {
		return false
	}
	for _, t := range tipos {
		if e.Tipo == t {
			return true
		}
	}
	return false
}

// Lanzar corta con una Excepcion; Atrapar la devuelve como error.
func Lanzar(tipo, formato string, args ...any) {
	panic(&Excepcion{tipo, fmt.Sprintf(formato, args...)})
}

// errAPI lleva un error de la API (ErrorHTTP, ErrorRed, ErrorJSON, la clave) tal
// cual hasta Atrapar.
type errAPI struct{ err error }

// Debe corta con el error de la API, si lo hay.
func Debe[T any](v T, err error) T {
	if err != nil {
		panic(errAPI{err})
	}
	return v
}

// Atrapar ejecuta f y devuelve como error lo que la cortó: una *Excepcion o el
// error de la API; cualquier otro pánico sigue su camino.
func Atrapar(f func()) (err error) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case *Excepcion:
			err = r
		case errAPI:
			err = r.err
		default:
			panic(r)
		}
	}()
	f()
	return nil
}

// Dict exige un diccionario: lo demás es el AttributeError/TypeError de usarlo.
func Dict(v any) pyjson.Objeto {
	o, ok := v.(pyjson.Objeto)
	if !ok {
		Lanzar(ErrTipo, "'%s' object has no attribute 'get'", NombreTipo(v))
	}
	return o
}

// Get es d.get(clave, defecto) de un diccionario.
func Get(d any, clave string, defecto any) any {
	if v, hay := Dict(d).Valor(clave); hay {
		return v
	}
	return defecto
}

// Item es d[clave]: sin la clave, el KeyError de Python (str: 'clave').
func Item(d any, clave string) any {
	o, ok := d.(pyjson.Objeto)
	if !ok {
		Lanzar(ErrTipo, "'%s' object is not subscriptable", NombreTipo(d))
	}
	v, hay := o.Valor(clave)
	if !hay {
		Lanzar(ErrClave, "'%s'", clave)
	}
	return v
}

// Igual es == entre valores de JSON.
func Igual(a, b any) bool { return reflect.DeepEqual(a, b) }

// Verdadero es la veracidad de Python.
func Verdadero(v any) bool { return comopython.Verdadero(v) }

// EsEntero dice si un número de JSON lo leía Python como int.
func EsEntero(n json.Number) bool { return !strings.ContainsAny(string(n), ".eE") }

// NombreTipo es type(v).__name__ de un valor de json.loads.
func NombreTipo(v any) string {
	switch x := v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case string:
		return "str"
	case json.Number:
		if EsEntero(x) {
			return "int"
		}
		return "float"
	case pyjson.Objeto:
		return "dict"
	case []any:
		return "list"
	}
	return fmt.Sprintf("%T", v)
}

// Texto es str(v) de un valor de JSON.
func Texto(v any) string { return comopython.Texto(v) }
