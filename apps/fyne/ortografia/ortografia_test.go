// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package ortografia

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// conDiccionarios pone dos idiomas inventados, y vacía lo que hubiera leído.
func conDiccionarios(t *testing.T) {
	t.Helper()
	c := t.TempDir()
	t.Setenv("XDG_DATA_HOME", c)
	t.Setenv("XDG_DATA_DIRS", c)
	t.Setenv("XDG_CONFIG_HOME", c)
	olvidar(t)
	c = filepath.Join(c, "hunspell")
	if err := os.MkdirAll(c, 0o700); err != nil {
		t.Fatal(err)
	}
	for i, ps := range map[string]string{
		"qaa": "la\ncasa\nroja\nverde\nl'aigua\nbien\nhecho\nanglo\n",
		"qab": "the\nhouse\nred\nla\ngreen\n",
		"el":  "σπίτι\n",
	} {
		for ext, s := range map[string]string{".aff": "SET UTF-8\nTRY aeiours\nBREAK 1\nBREAK -\n", ".dic": "9\n" + ps} {
			if err := os.WriteFile(filepath.Join(c, i+ext), []byte(s), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func olvidar(t *testing.T) {
	t.Helper()
	vaciar := func() {
		muAbiertos.Lock()
		defer muAbiertos.Unlock()
		clear(abiertos)
	}
	vaciar()
	t.Cleanup(vaciar)
}

func malas(fs []Falta) []string {
	son := make([]string, 0, len(fs))
	for _, f := range fs {
		son = append(son, f.Palabra)
	}
	return son
}

func TestLasFaltasEstanDondeSeDice(t *testing.T) {
	conDiccionarios(t)
	const texto = "La csa «rroja», ñu verde.\nbien-echo l'aigua l’aigu; la casa verde"
	fs, idioma := Faltas(texto, []string{"qaa"})
	if s := malas(fs); idioma != "qaa" || !slices.Equal(s, []string{"csa", "rroja", "ñu", "echo", "l’aigu"}) {
		t.Fatalf("%s: %q", idioma, s)
	}
	for _, f := range fs {
		if s := string([]rune(texto)[f.Desde:f.Hasta]); s != f.Palabra {
			t.Errorf("%q está en %q", f.Palabra, s)
		}
	}
}

func TestSeEligeElIdiomaConMenosFaltas(t *testing.T) {
	conDiccionarios(t)
	for texto, es := range map[string]string{
		"la casa roja":        "qaa",
		"the red hause":       "qab",
		"la":                  "qaa", // a igualdad, el primero
		"σπίτι":               "el",
		"the red σπίτι house": "qab",
	} {
		fs, idioma := Faltas(texto, []string{"zz", "qaa", "qab", "el"})
		if idioma != es {
			t.Errorf("%q: %s (%q), se esperaba %s", texto, idioma, malas(fs), es)
		}
		if slices.Contains(malas(fs), "σπίτι") {
			t.Errorf("%q señala una palabra de otro alfabeto", texto)
		}
	}
	if fs, idioma := Faltas("la csa", []string{"zz"}); fs != nil || idioma != "" {
		t.Errorf("sin diccionario: %v %q", fs, idioma)
	}
}

func TestUnTextoEnOtroIdiomaNoSeSenala(t *testing.T) {
	conDiccionarios(t)
	for texto, son := range map[string][]string{
		"das Haus ist rot casa la":    nil, // cuatro de seis
		"das Haus ist casa la roja":   {"das", "Haus", "ist"},
		"das Haus ist rot":            {"das", "Haus", "ist", "rot"}, // aún es poco para decirlo
		"σπίτι σπίτι σπίτι σπίτι csa": nil,
	} {
		if fs, _ := Faltas(texto, []string{"qaa"}); !slices.Equal(malas(fs), son) {
			t.Errorf("%q señala %q, se esperaba %q", texto, malas(fs), son)
		}
	}
}

func TestLoQueNoEsUnaPalabra(t *testing.T) {
	for texto, son := range map[string]string{
		"ve a www.sytue.eu o https://sytue.eu/xx y yo@sytue.eu": "ve",
		`C:\notas informe.pdf una_variable #etiqueta ./ruta`:    "ruta",
		"A4 3D 12º B2B art12 IBAN DNI NIE AYUNTAMIENTO a y":     "AYUNTAMIENTO",
		"fin.Otra fin. Otra":                    "fin Otra",
		"col·lecció rock-n-roll 'cita' -menos-": "col·lecció rock-n-roll cita menos",
		"cafe\u0301 co\u00adsa (uno/dos)":       "cafe\u0301 co\u00adsa uno dos",
	} {
		if s := strings.Join(malas(palabrasDe(texto)), " "); s != son {
			t.Errorf("%q: %q, se esperaba %q", texto, s, son)
		}
	}
	if n := len(palabrasDe(strings.Repeat("uno ", maxLetras))); n != maxLetras/4 {
		t.Errorf("mira %d palabras de un texto larguísimo", n)
	}
}

func TestLosIdiomas(t *testing.T) {
	for _, c := range []struct{ con, son string }{
		{"es,en,es_MX.UTF-8", "es-MX en"},
		{"es-ES,es_MX", "es-ES"},
		{",C,POSIX,und,x-klingon,castellano", ""},
		{"zh-Hans-CN,sr_RS@latin,PT-br", "zh-CN sr-RS pt-BR"},
	} {
		if s := strings.Join(Idiomas(strings.Split(c.con, ",")...), " "); s != c.son {
			t.Errorf("%q: %q, se esperaba %q", c.con, s, c.son)
		}
	}
}

func TestSugerirYAprender(t *testing.T) {
	conDiccionarios(t)
	if s := Sugerencias("csa", "qaa"); len(s) == 0 || s[0] != "casa" {
		t.Fatalf("sugiere %q", s)
	}
	texto, idiomas := "Sytue sytue SYTUE trasto Trasto TRASTO tRasto", []string{"qaa"}
	Aprender("Sytue", "qaa")
	Aprender("trasto", "qaa")
	Aprender("trasto", "qaa")
	Aprender("dos palabras", "qaa")
	mira := func() {
		t.Helper()
		if fs, _ := Faltas(texto, idiomas); !slices.Equal(malas(fs), []string{"sytue", "tRasto"}) {
			t.Fatalf("tras aprender señala %q", malas(fs))
		}
	}
	mira()
	olvidar(t) // se acuerda la próxima vez que se abre
	mira()
	b, err := os.ReadFile(ficheroPropio())
	if err != nil || string(b) != "Sytue\ntrasto\n" {
		t.Fatalf("%q %v", b, err)
	}
}
