// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// verdadero es la veracidad de Python de un valor de plist: falsos son None, False,
// 0, 0.0, "", b"", [] y {}.
func verdadero(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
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
	case plist.Ordenado:
		return len(x) > 0
	}
	return true // un datetime
}

// texto es `str(v)` de un valor de plist; lo que se ve son cadenas.
func texto(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return pyjson.Float(x)
	case time.Time:
		return isoformat(x, " ")
	}
	return fmt.Sprint(v)
}

// esTrue y esFalse son `v is True` y `v is False`: el booleano, no un 1 ni un 0.
func esTrue(v any) bool  { b, ok := v.(bool); return ok && b }
func esFalse(v any) bool { b, ok := v.(bool); return ok && !b }

// contiene es `elemento in contenedor` con lo que puede haber en un plist: las
// claves de un dict, los elementos de una lista o un trozo de una cadena. Con otro
// tipo Python lanzaba TypeError.
func contiene(contenedor any, elemento string) (bool, error) {
	switch x := contenedor.(type) {
	case map[string]any:
		_, ok := x[elemento]
		return ok, nil
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok && s == elemento {
				return true, nil
			}
		}
		return false, nil
	case string:
		return strings.Contains(x, elemento), nil
	}
	return false, fmt.Errorf("argument of type '%T' is not iterable", contenedor)
}

// obtener es d.get(clave, defecto).
func obtener(d map[string]any, clave string, defecto any) any {
	if v, ok := d[clave]; ok {
		return v
	}
	return defecto
}

// comoDict es el dict que se espera (por ejemplo, `perfil.get("Entitlements", {})`):
// otra cosa hacía fallar el `.get` siguiente con AttributeError.
func comoDict(v any, que string) (map[string]any, error) {
	d, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s es %T, no un dict", que, v)
	}
	return d, nil
}

// espacioPy es str.isspace() de un carácter.
func espacioPy(r rune) bool {
	switch {
	case r >= '\t' && r <= '\r', r >= 0x1c && r <= 0x20, r == 0x85, r == 0xa0, r == 0x1680,
		r >= 0x2000 && r <= 0x200a, r == 0x2028, r == 0x2029, r == 0x202f, r == 0x205f, r == 0x3000:
		return true
	}
	return false
}

// camposPy es str.split() sin separador.
func camposPy(s string) []string { return strings.FieldsFunc(s, espacioPy) }

// isoformat es datetime.isoformat(separador) de una fecha ingenua (con " " es su
// str()): con microsegundos solo si los tiene.
func isoformat(t time.Time, separador string) string {
	s := t.Format("2006-01-02") + separador + t.Format("15:04:05")
	if us := t.Nanosecond() / 1000; us != 0 {
		s += fmt.Sprintf(".%06d", us)
	}
	return s
}

// leerDict es plistlib.loads(Path(ruta).read_bytes()) de un plist cuya raíz es un dict.
func leerDict(ruta string) (map[string]any, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: rutas que pasan los guiones de Apple.
	if err != nil {
		return nil, err
	}
	return plist.Dict(datos)
}

// escribirFichero es Path.write_bytes / open(…, "w"): trunca o crea con 0666 menos
// la umask, sin cambiar el modo de un fichero que ya existe.
func escribirFichero(ruta string, datos []byte) error {
	return os.WriteFile(ruta, datos, 0o666) //nolint:gosec // G306: el mismo modo que daba Python.
}

// escribirPlist es Path(ruta).write_bytes(plistlib.dumps(v)).
func escribirPlist(ruta string, v any) error {
	datos, err := plist.Escribir(v)
	if err != nil {
		return err
	}
	return escribirFichero(ruta, datos)
}
