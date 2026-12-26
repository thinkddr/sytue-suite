// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pyjson

import (
	"encoding/json"
	"math"
	"math/big"
	"testing"
)

// Los esperados son la salida literal de python3 -c 'import json; print(json.dumps(…))'.
func TestDumpsComoPython(t *testing.T) {
	casos := []struct {
		valor    any
		ordenar  bool
		esperado string
	}{
		{nil, false, `null`},
		{map[string]any{"b": 1, "a": []any{true, false, nil}}, false, `{"a": [true, false, null], "b": 1}`},
		{Objeto{{"status", "ok"}, {"jobDir", "/x"}, {"defaultPreserved", true}}, false, `{"status": "ok", "jobDir": "/x", "defaultPreserved": true}`},
		{Objeto{{"z", 1}, {"a", Objeto{{"y", 2}, {"b", 3}}}}, true, `{"a": {"b": 3, "y": 2}, "z": 1}`},
		// sort_keys llega también a los objetos dentro de un mapa.
		{map[string]any{"m": O("z", 1, "a", 2)}, true, `{"m": {"a": 2, "z": 1}}`},
		{"año «ñ» 😀\n\t\"\\\x01\x7f", false, `"a\u00f1o \u00ab\u00f1\u00bb \ud83d\ude00\n\t\"\\\u0001\u007f"`},
		{[]string{"a", "b"}, false, `["a", "b"]`},
		{json.Number("0"), false, `0`},
		{json.Number("0.0"), false, `0.0`},
		{json.Number("1e3"), false, `1000.0`},
		{1.5, false, `1.5`},
		{3.0, false, `3.0`},
		{1e16, false, `1e+16`},
		{0.00001, false, `1e-05`},
		{math.NaN(), false, `NaN`},
		{math.Inf(-1), false, `-Infinity`},
		{int64(-7), false, `-7`},
		{uint64(18446744073709551615), false, `18446744073709551615`},
		{[]map[string]any{{"b": 1, "a": 2}, {}}, false, `[{"a": 2, "b": 1}, {}]`},
		{[]Objeto{O("z", 1, "a", 2)}, true, `[{"a": 2, "z": 1}]`},
	}
	for _, c := range casos {
		obtenido, err := Codificar(c.valor, Opciones{Ordenar: c.ordenar})
		if err != nil {
			t.Fatalf("%#v: %v", c.valor, err)
		}
		if obtenido != c.esperado {
			t.Errorf("%#v: %s, no %s", c.valor, obtenido, c.esperado)
		}
	}
}

func TestDumpsRechazaTiposDesconocidos(t *testing.T) {
	if _, err := Dumps(struct{}{}); err == nil {
		t.Fatal("un tipo desconocido no puede codificarse en silencio")
	}
	if _, err := Codificar([]any{struct{}{}}, Opciones{Sangria: 2}); err == nil {
		t.Fatal("un tipo desconocido dentro de una lista no puede codificarse en silencio")
	}
}

// Los esperados son la salida de json.dumps / repr de Python 3.13.
func TestFloatEsElReprDePython(t *testing.T) {
	decima, dosDecimas := 0.1, 0.2 // variables: como constantes, Go suma sin redondear
	for f, quiero := range map[float64]string{
		0.5: "0.5", 0.3: "0.3", 1: "1.0", -2: "-2.0", 100000: "100000.0", 1e16: "1e+16",
		1.5e-5: "1.5e-05", 0.0001: "0.0001", 123456789012345680: "1.2345678901234568e+17",
		1234567890123456.7: "1234567890123456.8", decima + dosDecimas: "0.30000000000000004", 0: "0.0",
		2.5e-300: "2.5e-300",
	} {
		if got := Float(f); got != quiero {
			t.Errorf("Float(%v) = %q, quiero %q", f, got, quiero)
		}
	}
	if got := Float(math.NaN()); got != "nan" {
		t.Errorf("repr(nan) = %q", got)
	}
	if got := Float(math.Copysign(0, -1)); got != "-0.0" {
		t.Errorf("repr(-0.0) = %q", got)
	}
}

func TestCadenaEscapaComoPython(t *testing.T) {
	casos := []struct {
		entrada        string
		ascii, noASCII string
	}{
		{`a"b\c`, `"a\"b\\c"`, `"a\"b\\c"`},
		{"\n\t\r\b\f\x01\x1f", `"\n\t\r\b\f\u0001\u001f"`, `"\n\t\r\b\f\u0001\u001f"`},
		{"ñ €", `"\u00f1 \u20ac"`, `"ñ €"`},
		{"😀", `"\ud83d\ude00"`, `"😀"`},
		{"<&>/\x7f", `"<&>/\u007f"`, "\"<&>/\x7f\""},
		{"\u2028", `"\u2028"`, "\"\u2028\""},
	}
	for _, c := range casos {
		if got := Cadena(c.entrada, true); got != c.ascii {
			t.Errorf("Cadena(%q, ascii) = %s, quiero %s", c.entrada, got, c.ascii)
		}
		if got := Cadena(c.entrada, false); got != c.noASCII {
			t.Errorf("Cadena(%q, unicode) = %s, quiero %s", c.entrada, got, c.noASCII)
		}
	}
}

func TestCodificarRespetaOrdenYSeparadores(t *testing.T) {
	v := Objeto{}.Con("z", 1).Con("a", []any{true, nil, 0.5}).Con("m", Objeto{}).Con("l", []string{})
	if got := DebeCon(v, Linea); got != `{"z": 1, "a": [true, null, 0.5], "m": {}, "l": []}` {
		t.Errorf("línea: %s", got)
	}
	quiero := "{\n  \"z\": 1,\n  \"a\": [\n    true,\n    null,\n    0.5\n  ],\n  \"m\": {},\n  \"l\": []\n}"
	if got := DebeCon(v, Opciones{Sangria: 2}); got != quiero {
		t.Errorf("indent=2:\n%s\nquiero\n%s", got, quiero)
	}
	if got := DebeCon(map[string]any{"b": "x", "a": [][]int{{15, 0}}}, Linea); got != `{"a": [[15, 0]], "b": "x"}` {
		t.Errorf("mapa: %s", got)
	}
	// ensure_ascii=False en claves y valores.
	if got := DebeCon(O("año", "ñ"), Opciones{Unicode: true}); got != `{"año": "ñ"}` {
		t.Errorf("ensure_ascii=False: %s", got)
	}
	// Con es d[k] = v: la clave repetida no se duplica ni cambia de sitio.
	if got := Debe(O("a", 1, "b", 2).Con("a", 3), false); got != `{"a": 3, "b": 2}` {
		t.Errorf("d[k] = v: %s", got)
	}
}

func TestLeerOrdenadoConservaElOrden(t *testing.T) {
	v, err := LeerOrdenado([]byte(`{"z": 1, "a": {"y": [true, null, "x"], "b": 2.50}, "z": 3}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := Debe(v, false); got != `{"z": 3, "a": {"y": [true, null, "x"], "b": 2.5}}` {
		t.Fatalf("leído %s", got)
	}
	o, _ := v.(Objeto)
	a, _ := o.Valor("a")
	f := a.(Objeto).Fusionar(O("b", 9, "c", 1))
	if got := Debe(f, false); got != `{"y": [true, null, "x"], "b": 9, "c": 1}` {
		t.Fatalf("fusión %s", got)
	}
	for _, malo := range []string{`{"a": `, `[1] [2]`, `}`} {
		if _, err := LeerOrdenado([]byte(malo)); err == nil {
			t.Errorf("%q se aceptó", malo)
		}
	}
}

// Cada caso: el JSON leído y lo que escribía Python 3.13 con json.loads y
// json.dumps(…, ensure_ascii=False, separators=(",", ":")), con json.dumps(…) y con
// json.dumps(…, ensure_ascii=False, indent=1, separators=(",", ":")).
var releerCasos = [][4]string{
	{"{\"b\": 1, \"a\": [1, 2.5, -0, 1e400, 1E2, 123456789012345678901234567890, true, false, null], \"b\": {\"x\": \"ñ \\u00e9 \\n \\\"q\\\" <&> \\u2028 \\ud83d\\ude00\", \"y\": {}}, \"c\": []}", "{\"b\":{\"x\":\"ñ é \\n \\\"q\\\" <&> \u2028 😀\",\"y\":{}},\"a\":[1,2.5,0,Infinity,100.0,123456789012345678901234567890,true,false,null],\"c\":[]}", "{\"b\": {\"x\": \"\\u00f1 \\u00e9 \\n \\\"q\\\" <&> \\u2028 \\ud83d\\ude00\", \"y\": {}}, \"a\": [1, 2.5, 0, Infinity, 100.0, 123456789012345678901234567890, true, false, null], \"c\": []}", "{\n \"b\":{\n  \"x\":\"ñ é \\n \\\"q\\\" <&> \u2028 😀\",\n  \"y\":{}\n },\n \"a\":[\n  1,\n  2.5,\n  0,\n  Infinity,\n  100.0,\n  123456789012345678901234567890,\n  true,\n  false,\n  null\n ],\n \"c\":[]\n}"},
	{"\"solo\"", "\"solo\"", "\"solo\"", "\"solo\""},
	{"  [ ]  ", "[]", "[]", "[]"},
	{"-0.0", "-0.0", "-0.0", "-0.0"},
	{"1.5e-7", "1.5e-07", "1.5e-07", "1.5e-07"},
	{"-1e400", "-Infinity", "-Infinity", "-Infinity"},
	{"{\"k\": 12345678901234567890}", "{\"k\":12345678901234567890}", "{\"k\": 12345678901234567890}", "{\n \"k\":12345678901234567890\n}"},
}

func TestLeerYVolverAEscribirComoPython(t *testing.T) {
	t.Parallel()
	for _, c := range releerCasos {
		v, err := LeerOrdenado([]byte(c[0]))
		if err != nil {
			t.Fatalf("%q: %v", c[0], err)
		}
		for i, o := range []Opciones{{Unicode: true, Compacto: true}, Linea, {Sangria: 1, Unicode: true, Compacto: true}} {
			got, err := Codificar(v, o)
			if err != nil {
				t.Fatal(err)
			}
			if got != c[i+1] {
				t.Errorf("%q con %+v:\n%s\nPython:\n%s", c[0], o, got, c[i+1])
			}
		}
	}
}

func TestLeerOrdenadoRechazaLoQueNoEsJSON(t *testing.T) {
	t.Parallel()
	for _, mal := range []string{"", "{", `{"a" 1}`, "[1,]", "1 2", "NaN", `{"a":1}x`, "\ufeff{}"} {
		if _, err := LeerOrdenado([]byte(mal)); err == nil {
			t.Errorf("%q se lee sin error", mal)
		}
	}
}

// separators=(",", ":") con ensure_ascii, y los enteros que no caben en 64 bits.
func TestCompactoYEnterosGrandesComoPython(t *testing.T) {
	t.Parallel()
	grande, _ := new(big.Int).SetString("-123456789012345678901234567890", 10)
	v := O("version_code", grande, "certificate_sha256", []string{"ab", "ñ"}, "vacio", Objeto{})
	if got := DebeCon(v, Opciones{Compacto: true}); got != `{"version_code":-123456789012345678901234567890,"certificate_sha256":["ab","\u00f1"],"vacio":{}}` {
		t.Errorf("compacto: %s", got)
	}
	if got := DebeCon(v, Linea); got != `{"version_code": -123456789012345678901234567890, "certificate_sha256": ["ab", "\u00f1"], "vacio": {}}` {
		t.Errorf("por defecto: %s", got)
	}
}
