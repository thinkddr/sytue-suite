// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package appstore

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrClave es el error de toda credencial ilegible. Su texto es siempre una
// categoría fija de este fichero: nunca el valor, el nombre de otra variable ni
// una ruta, porque acaba en el log de un job.
type ErrClave struct{ Motivo string }

func (e *ErrClave) Error() string { return e.Motivo }

func malClave(motivo string) error { return &ErrClave{Motivo: motivo} }

// Entorno da el valor de una variable: os.LookupEnv en producción, un mapa en
// las pruebas.
type Entorno func(string) (string, bool)

// espacioPy es str.isspace de Python: unicode.IsSpace más los separadores de
// información \x1c–\x1f, que Python también cuenta como espacio.
func espacioPy(r rune) bool { return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f) }

func recortarPy(s string) string { return strings.TrimFunc(s, espacioPy) }

// sinEspacios es "".join(s.split()).
func sinEspacios(s string) string {
	return strings.Map(func(r rune) rune {
		if espacioPy(r) {
			return -1
		}
		return r
	}, s)
}

// saltos deja un PEM pegado en un secreto con saltos de verdad: quita el BOM y
// los espacios de los extremos y convierte los `\n` escritos a mano y los CR.
func saltos(texto string) string {
	texto = strings.TrimLeft(recortarPy(texto), "\ufeff")
	texto = strings.ReplaceAll(texto, `\r\n`, "\n")
	texto = strings.ReplaceAll(texto, `\n`, "\n")
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	texto = strings.ReplaceAll(texto, "\r", "\n")
	return recortarPy(texto)
}

var reBase64 = regexp.MustCompile(`^[A-Za-z0-9+/]*={0,2}$`)

// base64Estricto es base64.b64decode(s, validate=True): solo el alfabeto y el
// relleno final; un relleno incorrecto es un error.
func base64Estricto(s string) ([]byte, error) {
	if !reBase64.MatchString(s) {
		return nil, errors.New("base64 no válido")
	}
	return base64.StdEncoding.DecodeString(s)
}

// tipoDERPrivada clasifica DER sin cifrar: PKCS#1 RSA, SEC1 EC o PKCS#8.
func tipoDERPrivada(datos []byte) string {
	if len(datos) < 6 || datos[0] != 0x30 {
		return "PRIVATE KEY"
	}
	pos := 2
	if longitud := datos[1]; longitud&0x80 != 0 {
		n := int(longitud & 0x7f)
		if n == 0 || 2+n >= len(datos) {
			return "PRIVATE KEY"
		}
		pos = 2 + n
	}
	// PKCS#1 RSAPrivateKey y PKCS#8 PrivateKeyInfo empiezan por version INTEGER 0
	// (02 01 00): PKCS#1 sigue con modulus INTEGER (02), PKCS#8 con AlgorithmIdentifier SEQUENCE (30).
	if tieneEn(datos, pos, 0x02, 0x01, 0x00) && pos+3 < len(datos) && datos[pos+3] == 0x02 {
		return "RSA PRIVATE KEY"
	}
	// SEC1 ECPrivateKey empieza por version INTEGER 1 (02 01 01) seguido de OCTET STRING (04).
	if tieneEn(datos, pos, 0x02, 0x01, 0x01, 0x04) {
		return "EC PRIVATE KEY"
	}
	return "PRIVATE KEY"
}

func tieneEn(datos []byte, pos int, esperado ...byte) bool {
	return pos+len(esperado) <= len(datos) && bytes.Equal(datos[pos:pos+len(esperado)], esperado)
}

// pemDe escribe el bloque con el cuerpo en líneas de 64 columnas y un salto final.
func pemDe(tipo string, contenido []byte) string {
	cuerpo := base64.StdEncoding.EncodeToString(contenido)
	var lineas []string
	for i := 0; i < len(cuerpo); i += 64 {
		lineas = append(lineas, cuerpo[i:min(i+64, len(cuerpo))])
	}
	return "-----BEGIN " + tipo + "-----\n" + strings.Join(lineas, "\n") + "\n-----END " + tipo + "-----\n"
}

// bloquePEM es re.fullmatch(r"-----BEGIN (T)-----\s*([A-Za-z0-9+/=\s]+?)\s*-----END \1-----")
// con T uno de tipos: devuelve el tipo y el cuerpo sin espacios.
func bloquePEM(texto string, tipos ...string) (tipo, cuerpo string, ok bool) {
	for _, t := range tipos {
		inicio, fin := "-----BEGIN "+t+"-----", "-----END "+t+"-----"
		if len(texto) <= len(inicio)+len(fin) || !strings.HasPrefix(texto, inicio) || !strings.HasSuffix(texto, fin) {
			continue
		}
		medio := texto[len(inicio) : len(texto)-len(fin)]
		valido := true
		for _, r := range medio {
			if !espacioPy(r) && !strings.ContainsRune(alfabetoPEM, r) {
				valido = false
				break
			}
		}
		if valido {
			return t, sinEspacios(medio), true
		}
	}
	return "", "", false
}

const alfabetoPEM = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="

var reNombreVariable = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// expandirUsuario es os.path.expanduser para «~» y «~/…».
func expandirUsuario(ruta string, entorno Entorno) string {
	if ruta != "~" && !strings.HasPrefix(ruta, "~/") {
		return ruta
	}
	casa, _ := entorno("HOME")
	if casa == "" {
		if h, err := os.UserHomeDir(); err == nil {
			casa = h
		}
	}
	return filepath.Join(casa, strings.TrimPrefix(ruta, "~"))
}

// NormalizarClave devuelve el PEM (PKCS#8 o SEC1) de la clave de la API de App
// Store Connect, sea cual sea la forma en que se pegó en el secreto: el PEM del
// .p8, con los saltos escapados, en base64 (del PEM o del DER) o como
// referencia @file:/@env: de codemagic-cli-tools. Nunca muestra valores ni rutas.
//
// El contrato de PrivateKeyArgument admite @file:/@env:, no solo el PEM:
// github.com/codemagic-ci-cd/cli-tools/blob/master/docs/app-store-connect/README.md.
func NormalizarClave(valor string, entorno Entorno) (string, error) {
	if entorno == nil {
		entorno = os.LookupEnv
	}
	vistas := map[string]bool{}
	resuelta := false
	for range 8 {
		referencia := strings.TrimLeft(recortarPy(valor), "\ufeff")
		if !strings.HasPrefix(referencia, "@file:") && !strings.HasPrefix(referencia, "@env:") {
			resuelta = true
			break
		}
		if vistas[referencia] {
			return "", malClave("referencia circular de clave")
		}
		vistas[referencia] = true
		if nombre, ok := strings.CutPrefix(referencia, "@env:"); ok {
			v, _ := entorno(nombre)
			if !reNombreVariable.MatchString(nombre) || v == "" {
				return "", malClave("referencia @env sin una variable válida")
			}
			valor = v
			continue
		}
		v, err := leerClaveDeArchivo(expandirUsuario(referencia[len("@file:"):], entorno))
		if err != nil {
			return "", malClave("referencia @file sin un archivo de clave legible")
		}
		valor = v
	}
	if !resuelta {
		return "", malClave("demasiadas referencias de clave")
	}

	texto := saltos(valor)
	if !strings.HasPrefix(texto, "-----BEGIN ") {
		contenido, err := base64Estricto(sinEspacios(texto))
		if err != nil {
			return "", malClave("formato de clave no reconocido")
		}
		// El cuerpo base64 de un .p8 también es una copia válida de su DER.
		if len(contenido) > 0 && contenido[0] == 0x30 {
			tipo := tipoDERPrivada(contenido)
			texto = "-----BEGIN " + tipo + "-----\n" + base64.StdEncoding.EncodeToString(contenido) + "\n-----END " + tipo + "-----"
		} else {
			if !utf8.Valid(contenido) {
				return "", malClave("formato de clave no reconocido")
			}
			texto = saltos(string(contenido))
		}
	}
	tipo, cuerpo, ok := bloquePEM(texto, "PRIVATE KEY", "EC PRIVATE KEY")
	if !ok {
		return "", malClave("formato de clave no reconocido")
	}
	contenido, err := base64Estricto(cuerpo)
	if err != nil {
		return "", malClave("cuerpo PEM no reconocido")
	}
	if len(contenido) == 0 {
		return "", malClave("cuerpo PEM vacío")
	}
	return pemDe(tipo, contenido), nil
}

// leerClaveDeArchivo lee como mucho 65536 caracteres UTF-8; uno más es «demasiado
// grande», y lo que no es texto, ilegible. Como el open() de Python en modo
// texto, los finales de línea \r\n y \r llegan como \n.
func leerClaveDeArchivo(ruta string) (string, error) {
	f, err := os.Open(ruta) //nolint:gosec // G304: la ruta es la referencia @file: que el propio secreto nombra.
	if err != nil {
		return "", err
	}
	defer f.Close() //nolint:errcheck // solo lectura.
	// 65537 caracteres de hasta cuatro bytes: lo justo para saber si sobra uno.
	datos, err := io.ReadAll(io.LimitReader(f, 4*65537))
	if err != nil {
		return "", err
	}
	if !utf8.Valid(datos) || utf8.RuneCount(datos) > 65536 {
		return "", errors.New("archivo de clave ilegible o demasiado grande")
	}
	texto := strings.ReplaceAll(string(datos), "\r\n", "\n")
	return strings.ReplaceAll(texto, "\r", "\n"), nil
}

// NormalizarClaveFirma devuelve el PEM de la clave privada de NUESTROS
// certificados (CERTIFICATE_PRIVATE_KEY). Es material de firma en memoria: a
// diferencia de NormalizarClave, una referencia @file:/@env: (también una
// escondida en base64) se rechaza sin abrir nada.
func NormalizarClaveFirma(valor string) (string, error) {
	n := utf8.RuneCountInString(valor)
	if n == 0 || n > 65536 {
		return "", malClave("contenido de clave de firma inválido")
	}
	texto := saltos(valor)
	if strings.HasPrefix(texto, "@") {
		return "", malClave("referencia de clave de firma no permitida")
	}
	if !strings.HasPrefix(texto, "-----BEGIN ") {
		datos, err := base64Estricto(sinEspacios(texto))
		if err != nil {
			return "", malClave("contenido de clave de firma inválido")
		}
		if len(datos) > 0 && datos[0] == 0x30 {
			return pemDe(tipoDERPrivada(datos), datos), nil
		}
		if !utf8.Valid(datos) {
			return "", malClave("contenido de clave de firma inválido")
		}
		texto = saltos(string(datos))
		if strings.HasPrefix(texto, "@") {
			return "", malClave("referencia de clave de firma no permitida")
		}
	}
	if _, cuerpo, ok := bloquePEM(texto, "RSA PRIVATE KEY"); ok {
		datos, err := base64Estricto(cuerpo)
		if err != nil || len(datos) == 0 {
			return "", malClave("contenido de clave de firma inválido")
		}
		return pemDe("RSA PRIVATE KEY", datos), nil
	}
	return NormalizarClave(texto, func(string) (string, bool) { return "", false })
}
