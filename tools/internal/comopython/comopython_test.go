// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package comopython

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

// Los valores esperados de este fichero los dio CPython 3.13 con las mismas
// entradas: son la referencia, no una opinión de cómo debería salir.

func TestCitarComoURLLibQuote(t *testing.T) {
	for _, c := range []struct{ entrada, seguros, quiero string }{
		{"a b/ñ@:+~", "", "a%20b%2F%C3%B1%40%3A%2B~"},
		{"/mi-bucket/carpeta/ñandú $&.txt", "/", "/mi-bucket/carpeta/%C3%B1and%C3%BA%20%24%26.txt"},
		{"3/HL+x=", "", "3%2FHL%2Bx%3D"},
		{"Producción_1-2.3", "/", "Producci%C3%B3n_1-2.3"},
		{"", "/", ""},
	} {
		if got := Citar(c.entrada, c.seguros); got != c.quiero {
			t.Errorf("Citar(%q, %q) = %q; Python da %q", c.entrada, c.seguros, got, c.quiero)
		}
	}
}

func TestLineasComoSplitlines(t *testing.T) {
	got := Lineas("a\nb\r\nc\rd\x0be\x0cf\x1cg\u0085h\u2028i\u2029j\n\nk\n")
	quiero := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "", "k"}
	if !reflect.DeepEqual(got, quiero) {
		t.Errorf("Lineas = %q; Python da %q", got, quiero)
	}
	if got := Lineas(""); len(got) != 0 {
		t.Errorf(`Lineas("") = %q; Python da []`, got)
	}
	if got := Lineas("sin salto"); !reflect.DeepEqual(got, []string{"sin salto"}) {
		t.Errorf("Lineas sin salto final = %q", got)
	}
}

func TestReprBytesComoRepr(t *testing.T) {
	for _, c := range []struct {
		entrada []byte
		quiero  string
	}{
		{[]byte("<?xml version=\"1.0\"?>\n<Error>\tx\x00\xff\\"), `b'<?xml version="1.0"?>\n<Error>\tx\x00\xff\\'`},
		{[]byte("it's"), `b"it's"`},
		{[]byte("both'\""), `b'both\'"'`},
		{nil, `b''`},
	} {
		if got := ReprBytes(c.entrada); got != c.quiero {
			t.Errorf("ReprBytes(%q) = %s; Python da %s", c.entrada, got, c.quiero)
		}
	}
}

func TestDecodificarUTF8ComoErrorsReplace(t *testing.T) {
	entrada := []byte("ok \xe2\x82 \xe2\x82\xac \xed\xa0\x80 \xf0\x9f\x98 \xc0\xaf \xff\xfe \xf4\x90\x80\x80 end\xe2")
	quiero := "ok \ufffd \u20ac \ufffd\ufffd\ufffd \ufffd \ufffd\ufffd \ufffd\ufffd \ufffd\ufffd\ufffd\ufffd end\ufffd"
	if got := DecodificarUTF8(entrada); got != quiero {
		t.Errorf("DecodificarUTF8 = %+q; Python da %+q", got, quiero)
	}
	if got := DecodificarUTF8([]byte("válido")); got != "válido" {
		t.Errorf("DecodificarUTF8 de UTF-8 válido = %q", got)
	}
}

func TestTextoYVerdaderoDeValoresJSON(t *testing.T) {
	for _, c := range []struct {
		v      any
		texto  string
		verdad bool
	}{
		{nil, "None", false},
		{true, "True", true},
		{false, "False", false},
		{json.Number("2"), "2", true},
		{json.Number("0"), "0", false},
		{json.Number("2.0"), "2.0", true},
		{"", "", false},
		{"main", "main", true},
		{[]any{}, "[]", false},
		{map[string]any{"a": 1}, "map[a:1]", true},
	} {
		if got := Texto(c.v); got != c.texto {
			t.Errorf("Texto(%#v) = %q; quiero %q", c.v, got, c.texto)
		}
		if got := Verdadero(c.v); got != c.verdad {
			t.Errorf("Verdadero(%#v) = %v; quiero %v", c.v, got, c.verdad)
		}
	}
}

func TestFilaCSVComoCSVWriter(t *testing.T) {
	var got string
	for _, fila := range [][]string{
		{"1.0.0.0", "1.0.0.255", "AU", "Australia", "South Brisbane"},
		{"a", " b", "c\td", "e,f", "g\"h", "i\nj", "k\rl", ""},
		{""},
		{`\.`},
	} {
		got += FilaCSV(fila)
	}
	quiero := "1.0.0.0,1.0.0.255,AU,Australia,South Brisbane\r\na, b,c\td,\"e,f\",\"g\"\"h\",\"i\nj\",\"k\rl\",\r\n\"\"\r\n\\.\r\n"
	if got != quiero {
		t.Errorf("FilaCSV =\n%q\nPython da\n%q", got, quiero)
	}
}

func TestRecorrerCSVComoCSVReader(t *testing.T) {
	texto := "a,\"b\"c,d\"e\"\n\n x , \"y\nz\",w\n\"multi\nlinea\",\"\"\"citado\"\"\",fin\n,,\n\"unterminated"
	quiero := [][]string{{"a", "bc", "d\"e\""}, {}, {" x ", " \"y"}, {"z\"", "w"}, {"multi\nlinea", "\"citado\"", "fin"}, {"", "", ""}, {"unterminated"}}
	var got [][]string
	if err := RecorrerCSV(texto, func(f []string) bool { got = append(got, f); return true }); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, quiero) {
		t.Errorf("RecorrerCSV =\n%q\nPython da\n%q", got, quiero)
	}

	// Como un generador: parar pronto no lee lo de detrás (que aquí fallaría).
	var primeras int
	err := RecorrerCSV("a,b\nc,d\n\""+string(make([]byte, LimiteCampoCSV+1))+"\"\n", func([]string) bool {
		primeras++
		return primeras < 2
	})
	if err != nil || primeras != 2 {
		t.Errorf("parar en la segunda fila: %d filas, error %v", primeras, err)
	}
	if err := RecorrerCSV("\""+string(make([]byte, LimiteCampoCSV+1))+"\"\n", func([]string) bool { return true }); err == nil {
		t.Error("un campo por encima de field_size_limit tiene que fallar, como en Python")
	}
}

func TestSaltosUniversales(t *testing.T) {
	if got := SaltosUniversales("a\r\nb\rc\nd"); got != "a\nb\nc\nd" {
		t.Errorf("SaltosUniversales = %q", got)
	}
}

// Los casos los dio fnmatch.fnmatchcase de CPython 3.13 con todos los nombres
// de la lista contra cada patrón: cada patrón casa exactamente los que lleva.
func TestFnmatchCaseComoPython(t *testing.T) {
	nombres := []string{"", "a", "b", "c", "d", "e", "-", "x", "z", "]", "!", "[", "\\", "^", "ax", "dx", "abc", "aXc", "VHC5QW7BZ3.eu.sytue.suite", "VHC5QW7BZ3.", "XHC5QW7BZ3.eu", "a/b", "a.b", "a\nb", "aXbYc", "ab", "a[b", "]a", "a]"}
	casan := map[string][]string{
		"*":                         {"", "a", "b", "c", "d", "e", "-", "x", "z", "]", "!", "[", "\\", "^", "ax", "dx", "abc", "aXc", "VHC5QW7BZ3.eu.sytue.suite", "VHC5QW7BZ3.", "XHC5QW7BZ3.eu", "a/b", "a.b", "a\nb", "aXbYc", "ab", "a[b", "]a", "a]"},
		"VHC5QW7BZ3.*":              {"VHC5QW7BZ3.eu.sytue.suite", "VHC5QW7BZ3."},
		"VHC5QW7BZ3.eu.sytue.suite": {"VHC5QW7BZ3.eu.sytue.suite"},
		"a?c":                       {"abc", "aXc"},
		"[abc]x":                    {"ax"},
		"[!abc]x":                   {"dx"},
		"[a-c]":                     {"a", "b", "c"},
		"[!a-c]":                    {"d", "e", "-", "x", "z", "]", "!", "[", "\\", "^"},
		"[z-a]":                     {},
		"[!b-a]":                    {"a", "b", "c", "d", "e", "-", "x", "z", "]", "!", "[", "\\", "^"},
		"[a-c-e]":                   {"a", "b", "c", "e", "-"},
		"[-a]":                      {"a", "-"},
		"[a-]":                      {"a", "-"},
		"[!-]":                      {"a", "b", "c", "d", "e", "x", "z", "]", "!", "[", "\\", "^"},
		"[]a]":                      {"a", "]"},
		"[!]a]":                     {"b", "c", "d", "e", "-", "x", "z", "!", "[", "\\", "^"},
		"[":                         {"["},
		"[!":                        {},
		"a[b":                       {"a[b"},
		"*.*":                       {"VHC5QW7BZ3.eu.sytue.suite", "VHC5QW7BZ3.", "XHC5QW7BZ3.eu", "a.b"},
		"**a":                       {"a", "]a"},
		"a*b*c":                     {"abc", "aXbYc"},
		"[a-cx-z]":                  {"a", "b", "c", "x", "z"},
		"[\\]":                      {"\\"},
		"[^a]":                      {"a", "^"},
		"[[]":                       {"["},
		"x*":                        {"x"},
		"*/*":                       {"a/b"},
		"[a-c-b]":                   {"a", "b", "c", "-"},
		"[b-a-c]":                   {"c", "-"},
	}
	for patron, quiero := range casan {
		for _, nombre := range nombres {
			if got := FnmatchCase(nombre, patron); got != slices.Contains(quiero, nombre) {
				t.Errorf("FnmatchCase(%q, %q) = %v; Python da %v", nombre, patron, got, !got)
			}
		}
	}
}

func TestStripComoPython(t *testing.T) {
	if got := Strip("\x1c\t subject=C=US \u00a0\n\x1f"); got != "subject=C=US" {
		t.Errorf("Strip = %q", got)
	}
}
