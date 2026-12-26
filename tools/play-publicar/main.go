// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command play-publicar es lo que apps/fyne/scripts/play-publicar.sh no hace en bash:
//
//	play-publicar largo <fichero>
//	play-publicar huellas <generatedApks.json> <paquete> <versionCode>
//
// `largo` escribe, sin salto de línea, cuántos caracteres (no bytes: Play cuenta
// caracteres) tiene un texto de la ficha en UTF-8, sin los saltos de línea del final;
// \r\n y \r cuentan como \n. `huellas` lee la respuesta de generatedApks.list de la API
// de Google Play y escribe en una línea el JSON del catálogo de certificados finales de
// esa versión: {"package_name":…,"version_code":…,"certificate_sha256":[…]}, con cada
// huella en hexadecimal, ordenadas y sin repetir. Play las da en hexadecimal (con o sin
// «:») o en base64 (estándar o de URL, con o sin el «=» final); una que no sea de 32
// bytes, o una respuesta sin APK, sale con «play-publicar: certificados finales
// inválidos para <paquete>: <motivo>» y 1.
//
// Era Python dentro del guion: el guion la compila una vez por ejecución (solo en los
// modos que validan la ficha y en --huellas) y la llama por cada fichero.
package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

const uso = "uso: play-publicar largo <fichero> | huellas <generatedApks.json> <paquete> <versionCode>"

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

func ejecutar(args []string, salida, errores io.Writer) int {
	var err error
	switch {
	case len(args) == 2 && args[0] == "largo":
		var n int
		if n, err = largo(args[1]); err == nil {
			fmt.Fprint(salida, n)
		}
	case len(args) == 4 && args[0] == "huellas":
		var linea string
		if linea, err = huellas(args[1], args[2], args[3]); err == nil {
			fmt.Fprintln(salida, linea)
		}
	default:
		fmt.Fprintln(errores, uso)
		return 2
	}
	if err != nil {
		fmt.Fprintln(errores, "play-publicar:", err)
		return 1
	}
	return 0
}

// largo son los caracteres del texto de ruta sin los saltos de línea del final.
func largo(ruta string) (int, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: un texto de la ficha de Play.
	if err != nil {
		return 0, err
	}
	if !utf8.Valid(datos) {
		return 0, fmt.Errorf("%s no es UTF-8", ruta)
	}
	return utf8.RuneCountInString(strings.TrimRight(comopython.SaltosUniversales(string(datos)), "\n")), nil
}

var (
	reHex    = regexp.MustCompile(`^(?:[a-fA-F0-9]{64}|(?:[a-fA-F0-9]{2}:){31}[a-fA-F0-9]{2})$`)
	reBase64 = regexp.MustCompile(`^[A-Za-z0-9+/_-]{43}=?$`)
)

// huella es una huella SHA-256 en hexadecimal, de cualquiera de las formas que da Play.
func huella(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", errors.New("falta la huella")
	}
	var datos []byte
	var err error
	switch {
	case reHex.MatchString(s):
		datos, err = hex.DecodeString(strings.ReplaceAll(s, ":", ""))
	case reBase64.MatchString(s):
		// La de URL pasa a estándar, y con un solo «=» al final: 43 caracteres son 32 bytes.
		estandar := strings.NewReplacer("-", "+", "_", "/").Replace(strings.TrimRight(s, "="))
		datos, err = base64.StdEncoding.DecodeString(estandar + "=")
	default:
		return "", errors.New("formato de huella no admitido")
	}
	if err != nil {
		return "", err
	}
	if len(datos) != 32 {
		return "", errors.New("la huella no tiene 32 bytes")
	}
	return hex.EncodeToString(datos), nil
}

// huellas es el catálogo de certificados finales de paquete en su versión.
func huellas(ruta, paquete, version string) (string, error) {
	certificados, err := certificadosDe(ruta)
	if err != nil {
		return "", fmt.Errorf("certificados finales inválidos para %s: %w", paquete, err)
	}
	codigo, ok := new(big.Int).SetString(strings.TrimSpace(version), 10)
	if !ok {
		return "", fmt.Errorf("versionCode inválido: %s", comopython.Repr(version))
	}
	return pyjson.Codificar(pyjson.Objeto{}.Con("package_name", paquete).Con("version_code", codigo).
		Con("certificate_sha256", certificados), pyjson.Opciones{Compacto: true})
}

func certificadosDe(ruta string) ([]string, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: la respuesta de la API que guardó el guion.
	if err != nil {
		return nil, err
	}
	respuesta, err := pyjson.LeerOrdenado(datos)
	if err != nil {
		return nil, err
	}
	grupos, err := indice(respuesta, "generatedApks")
	if err != nil {
		return nil, err
	}
	lista, ok := grupos.([]any)
	if !ok || len(lista) == 0 {
		return nil, errors.New("Play no ha generado APK de esta versión") //nolint:staticcheck // ST1005: «Play» es un nombre propio.
	}
	vistas := map[string]bool{}
	for _, g := range lista {
		v, err := indice(g, "certificateSha256Hash")
		if err != nil {
			return nil, err
		}
		h, err := huella(v)
		if err != nil {
			return nil, err
		}
		vistas[h] = true
	}
	salida := make([]string, 0, len(vistas))
	for h := range vistas {
		salida = append(salida, h)
	}
	sort.Strings(salida)
	return salida, nil
}

// indice es `v[clave]` de Python sobre un JSON, con su KeyError o su TypeError.
func indice(v any, clave string) (any, error) {
	switch x := v.(type) {
	case pyjson.Objeto:
		if valor, ok := x.Valor(clave); ok {
			return valor, nil
		}
		return nil, errors.New(comopython.Repr(clave))
	case []any:
		return nil, errors.New("list indices must be integers or slices, not str")
	case string:
		return nil, errors.New("string indices must be integers, not 'str'")
	}
	return nil, fmt.Errorf("'%s' object is not subscriptable", tipoPython(v))
}

func tipoPython(v any) string {
	switch x := v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case json.Number:
		// json.loads lee como float lo que lleva punto o exponente.
		if strings.ContainsAny(string(x), ".eE") {
			return "float"
		}
	}
	return "int"
}
