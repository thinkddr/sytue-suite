// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func correr(args ...string) (int, string, string) {
	var salida, errores bytes.Buffer
	codigo := ejecutar(args, &salida, &errores)
	return codigo, salida.String(), errores.String()
}

func escribir(t *testing.T, texto string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// TestLargoCuentaComoPlay: los mismos números que el `len(open(…).read().rstrip("\n"))`
// de Python que había en el guion, con estos textos.
func TestLargoCuentaComoPlay(t *testing.T) {
	for texto, quiero := range map[string]string{
		"Sytue Mail\n":                      "10",
		"Añadir ñandú — ok\n\n\n":           "17",
		"a\r\nb\r\n\r\n":                    "3",
		"a\rb\r\r":                          "3",
		"\ufeffhola":                        "5",
		"🙂👍🏽\n":                             "3",
		"":                                  "0",
		"\n\n":                              "0",
		"  x  \n ":                          "7",
		"a\x00b":                            "3",
		"a\u2028\n":                         "2",
		"Sytue Mail con un nombre largo.\n": "31",
	} {
		codigo, salida, errores := correr("largo", escribir(t, texto))
		if codigo != 0 || salida != quiero || errores != "" {
			t.Errorf("largo de %q: %d %q %q, quiero %s", texto, codigo, salida, errores, quiero)
		}
	}
	for _, malo := range []string{"\xff\xfe", "\xed\xa0\x80"} {
		ruta := escribir(t, malo)
		codigo, salida, errores := correr("largo", ruta)
		if codigo != 1 || salida != "" || errores != "play-publicar: "+ruta+" no es UTF-8\n" {
			t.Errorf("largo de %q: %d %q %q", malo, codigo, salida, errores)
		}
	}
}

// TestHuellasComoElGuion: la salida, los errores y el código de cada respuesta son los
// del Python que había en el guion (comprobados uno a uno con él).
func TestHuellasComoElGuion(t *testing.T) {
	ff := strings.Repeat("f", 64)
	bien := func(huellas ...string) string {
		return `{"package_name":"eu.sytue.mail","version_code":123,"certificate_sha256":["` + strings.Join(huellas, `","`) + `"]}` + "\n"
	}
	mal := func(motivo string) string {
		return "play-publicar: certificados finales inválidos para eu.sytue.mail: " + motivo + "\n"
	}
	for _, c := range []struct{ respuesta, salida, error string }{
		{`{"generatedApks":[{"certificateSha256Hash":"` + strings.Repeat("AB", 32) + `"},{"certificateSha256Hash":"` + strings.Repeat("ab", 32) + `"}]}`, bien(strings.Repeat("ab", 32)), ""},
		{`{"generatedApks":[{"certificateSha256Hash":"` + strings.TrimSuffix(strings.Repeat("fF:", 32), ":") + `"}]}`, bien(ff), ""},
		{`{"generatedApks":[{"certificateSha256Hash":"//////////////////////////////////////////8="},{"certificateSha256Hash":"__________________________________________8"}]}`, bien(ff), ""},
		// Base64 con los bits sobrantes sin poner a cero: Python lo aceptaba.
		{`{"generatedApks":[{"certificateSha256Hash":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAB"}]}`, bien(strings.Repeat("0", 64)), ""},
		{`{"generatedApks":[{"certificateSha256Hash":"` + strings.Repeat("01", 32) + `"},{"certificateSha256Hash":"` + strings.Repeat("00", 32) + `","otro":1},{"certificateSha256Hash":"` + strings.Repeat("01", 32) + `"}]}`, bien(strings.Repeat("0", 64), strings.Repeat("01", 32)), ""},
		// Una clave repetida vale lo último, como en un dict.
		{`{"generatedApks":[],"generatedApks":[{"certificateSha256Hash":"` + strings.Repeat("cd", 32) + `"}]}`, bien(strings.Repeat("cd", 32)), ""},
		{`{"generatedApks":[]}`, "", mal("Play no ha generado APK de esta versión")},
		{`{"generatedApks":{"a":1}}`, "", mal("Play no ha generado APK de esta versión")},
		{`{"generatedApks":null}`, "", mal("Play no ha generado APK de esta versión")},
		{`{"otra":[]}`, "", mal("'generatedApks'")},
		{`[1,2]`, "", mal("list indices must be integers or slices, not str")},
		{`"x"`, "", mal("string indices must be integers, not 'str'")},
		{`3`, "", mal("'int' object is not subscriptable")},
		{`3.5`, "", mal("'float' object is not subscriptable")},
		{`null`, "", mal("'NoneType' object is not subscriptable")},
		{`true`, "", mal("'bool' object is not subscriptable")},
		{`{"generatedApks":[{"x":1}]}`, "", mal("'certificateSha256Hash'")},
		{`{"generatedApks":["abc"]}`, "", mal("string indices must be integers, not 'str'")},
		{`{"generatedApks":[[1]]}`, "", mal("list indices must be integers or slices, not str")},
		{`{"generatedApks":[null]}`, "", mal("'NoneType' object is not subscriptable")},
		{`{"generatedApks":[7]}`, "", mal("'int' object is not subscriptable")},
		{`{"generatedApks":[{"certificateSha256Hash":12}]}`, "", mal("falta la huella")},
		{`{"generatedApks":[{"certificateSha256Hash":null}]}`, "", mal("falta la huella")},
		{`{"generatedApks":[{"certificateSha256Hash":"no-es-un-certificado"}]}`, "", mal("formato de huella no admitido")},
		{`{"generatedApks":[{"certificateSha256Hash":"` + strings.Repeat("ab", 31) + `"}]}`, "", mal("formato de huella no admitido")},
		{`{"generatedApks":[{"certificateSha256Hash":"` + strings.Repeat("ab", 32) + `\n"}]}`, "", mal("formato de huella no admitido")},
		{`{"generatedApks":[{"certificateSha256Hash":"` + strings.Repeat("A", 42) + `=="}]}`, "", mal("formato de huella no admitido")},
		{`{"generatedApks":[{"certificateSha256Hash":"` + strings.Repeat("A", 44) + `"}]}`, "", mal("formato de huella no admitido")},
	} {
		codigo, salida, errores := correr("huellas", escribir(t, c.respuesta), "eu.sytue.mail", "0123")
		quiero := 0
		if c.error != "" {
			quiero = 1
		}
		if codigo != quiero || salida != c.salida || errores != c.error {
			t.Errorf("%s:\n %d %q %q\n quiero %d %q %q", c.respuesta, codigo, salida, errores, quiero, c.salida, c.error)
		}
	}
}

func TestUnaOrdenMalEscritaSaleCon2(t *testing.T) {
	for _, args := range [][]string{nil, {"largo"}, {"huellas", "a", "b"}, {"otra", "x"}} {
		if codigo, _, errores := correr(args...); codigo != 2 || errores != uso+"\n" {
			t.Errorf("%q: %d %q", args, codigo, errores)
		}
	}
}
