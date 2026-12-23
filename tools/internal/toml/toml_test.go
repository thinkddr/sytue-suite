// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package toml

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Los FyneApp.toml de verdad se leen enteros, con sus comentarios, y dan lo que los
// guiones buscan en ellos.
func TestLosFyneAppDelRepositorioSeLeen(t *testing.T) {
	ficheros, err := filepath.Glob(filepath.Join("..", "..", "..", "apps", "fyne", "cmd*", "*", "FyneApp.toml"))
	if err != nil || len(ficheros) < 15 {
		t.Fatalf("sin FyneApp.toml que leer (%d): %v", len(ficheros), err)
	}
	for _, f := range ficheros {
		crudo, err := os.ReadFile(f) //nolint:gosec // G304: ficheros del repositorio.
		if err != nil {
			t.Fatal(err)
		}
		doc, err := Decodificar(string(crudo))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		detalles, ok := doc["Details"].(map[string]any)
		if !ok {
			t.Fatalf("%s: sin [Details]", f)
		}
		if id, ok := detalles["ID"].(string); !ok || !strings.HasPrefix(id, "eu.sytue.") {
			t.Fatalf("%s: ID %v", f, detalles["ID"])
		}
		if _, ok := detalles["Build"].(int64); !ok {
			t.Fatalf("%s: Build %T, no un entero", f, detalles["Build"])
		}
	}
}

func TestValoresComoTomllib(t *testing.T) {
	doc, err := Decodificar(`# cabecera
titulo = "Sytue \"Docs\"\t\u00e9\U0001F600" # comentario
literal = 'C:\ruta\sin\escapes'
"clave con espacios" = 1
a.b.c = true
numeros = [ 1_000, -17, +3, 0xff, 0o17, 0b101, 1.5, -2e3, 6.25E-1, inf, -inf ]
lista = [
  "uno", # comentario dentro
  'dos',
]
vacia = []
anidada = [[1, 2], ["a"]]
en_linea = { x = 1, y.z = "w" }
fecha = 1979-05-27T07:32:00Z
local = 1979-05-27 07:32:00
dia = 1979-05-27
hora = 07:32:00.5
multi = """
uno \
   dos
tres"""
literal_multi = '''
sin \n escapes'''
comillas = """a""b"""""

[Details]
  ID = "eu.sytue.docus"

[a.d]
e = 'f'

[[productos]]
nombre = "uno"
[productos.extra]
x = 1

[[productos]]
nombre = "dos"
`)
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]any{
		"titulo":             "Sytue \"Docs\"\té\U0001F600",
		"literal":            `C:\ruta\sin\escapes`,
		"clave con espacios": int64(1),
		"a":                  map[string]any{"b": map[string]any{"c": true}, "d": map[string]any{"e": "f"}},
		"lista":              []any{"uno", "dos"},
		"vacia":              []any{},
		"anidada":            []any{[]any{int64(1), int64(2)}, []any{"a"}},
		"en_linea":           map[string]any{"x": int64(1), "y": map[string]any{"z": "w"}},
		"fecha":              FechaHora("1979-05-27T07:32:00Z"),
		"local":              FechaHora("1979-05-27 07:32:00"),
		"dia":                FechaHora("1979-05-27"),
		"hora":               FechaHora("07:32:00.5"),
		"multi":              "uno dos\ntres",
		"literal_multi":      `sin \n escapes`,
		"comillas":           `a""b""`,
		"Details":            map[string]any{"ID": "eu.sytue.docus"},
		"productos": []any{
			map[string]any{"nombre": "uno", "extra": map[string]any{"x": int64(1)}},
			map[string]any{"nombre": "dos"},
		},
	}
	numeros := doc["numeros"]
	delete(doc, "numeros")
	if !reflect.DeepEqual(doc, quiero) {
		t.Fatalf("\n  leído %#v\nesperado %#v", doc, quiero)
	}
	if !reflect.DeepEqual(numeros, []any{int64(1000), int64(-17), int64(3), int64(255), int64(15), int64(5), 1.5, -2000.0, 0.625, math.Inf(1), math.Inf(-1)}) {
		t.Fatalf("números %#v", numeros)
	}
}

// El salto de Windows: el fichero entero y dentro de una cadena multilínea.
func TestFinalesDeLineaCRLF(t *testing.T) {
	doc, err := Decodificar("[Details]\r\nID = \"x\" # c\r\nm = \"\"\"\r\nuno\r\ndos\"\"\"\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(doc, map[string]any{"Details": map[string]any{"ID": "x", "m": "uno\ndos"}}) {
		t.Fatalf("%#v", doc)
	}
}

// Lo que tomllib rechaza no se da por bueno: un FyneApp.toml roto tiene que parar el
// empaquetado, no pasar con un valor a medias.
func TestLoMalEscritoSeRechaza(t *testing.T) {
	for nombre, texto := range map[string]string{
		"clave repetida":               "a = 1\na = 2\n",
		"clave repetida por puntos":    "a.b = 1\na.b = 2\n",
		"tabla dos veces":              "[a]\nx = 1\n[a]\ny = 2\n",
		"tabla sobre un valor":         "a = 1\n[a]\n",
		"tabla definida por puntos":    "[f]\napple.color = 1\n[f.apple]\n",
		"puntos en tabla con cabecera": "[a.b]\nx = 1\n[a]\nb.y = 2\n",
		"tabla en línea ampliada":      "a = { x = 1 }\n[a.b]\n",
		"tabla en línea por puntos":    "a = { x = 1 }\na.y = 2\n",
		"lista fija ampliada":          "a = [1]\n[[a]]\n",
		"lista de tablas como tabla":   "[[a]]\n[a]\n",
		"cadena sin cerrar":            "a = \"abc\n",
		"literal sin cerrar":           "a = 'abc\n",
		"multilínea sin cerrar":        "a = \"\"\"abc\n",
		"escape desconocido":           `a = "\q"` + "\n",
		"escape incompleto":            `a = "\u12"` + "\n",
		"surrogate":                    `a = "\uD800"` + "\n",
		"control en cadena":            "a = \"a\x01b\"\n",
		"sin valor":                    "a =\n",
		"sin igual":                    "a 1\n",
		"dos pares en una línea":       "a = 1 b = 2\n",
		"texto tras la cabecera":       "[a] x = 1\n",
		"cabecera sin cerrar":          "[a\n",
		"cero a la izquierda":          "a = 01\n",
		"guion bajo al final":          "a = 1_\n",
		"signo con base":               "a = +0x1\n",
		"flotante sin cifras":          "a = 1.\n",
		"palabra suelta":               "a = verdadero\n",
		"lista sin cerrar":             "a = [1, 2\n",
		"lista sin coma":               "a = [1 2]\n",
		"coma final en línea":          "a = { x = 1, }\n",
		"salto en tabla en línea":      "a = { x = 1,\n y = 2 }\n",
		"retorno de carro suelto":      "a = 1\r",
		"no es UTF-8":                  "a = \"\xff\"\n",
	} {
		if _, err := Decodificar(texto); err == nil {
			t.Errorf("%s: se da por bueno %q", nombre, texto)
		}
	}
}

// Lo que TOML sí permite y un lector demasiado estricto rechazaría.
func TestLoPermitidoSeAcepta(t *testing.T) {
	for nombre, texto := range map[string]string{
		"tabla implícita luego definida": "[a.b.c]\n[a]\nx = 1\n",
		"subtabla de tabla por puntos":   "[f]\napple.color = 1\n[f.apple.texture]\nsmooth = true\n",
		"puntos repartidos":              "a.b = 1\na.c = 2\n",
		"documento vacío":                "",
		"solo comentarios":               "# uno\n\n   # dos\n",
		"espacios en la cabecera":        "[ a . \"b c\" ]\n",
		"clave numérica":                 "1234 = 'x'\n",
		"tabla en línea vacía":           "a = {}\n",
		"listas de tipos mezclados":      "a = [1, 'x', [true], {y = 2}]\n",
		"sin salto final":                "a = 1",
		"tabla implícita y luego puntos": "[a.b.c]\n[a]\nb.d = 1\n",
		"puntos y luego subtabla":        "a.b.c = 1\n[a.b.d]\n",
	} {
		if _, err := Decodificar(texto); err != nil {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

// El error dice en qué línea está, que es lo que hace falta para arreglarlo.
func TestElErrorDiceLaLinea(t *testing.T) {
	_, err := Decodificar("[Details]\nID = \"a\"\nID = \"b\"\n")
	if err == nil || !strings.Contains(err.Error(), "línea 3") || !strings.Contains(err.Error(), `"ID"`) {
		t.Fatalf("error %v", err)
	}
}

// La única diferencia a sabiendas con tomllib: Python no pone tope a los enteros y aquí
// son int64. Ningún FyneApp.toml se acerca; si alguno llegara, falla en vez de truncar.
func TestEnteroFueraDeInt64EsUnError(t *testing.T) {
	if _, err := Decodificar("a = 9223372036854775808\n"); err == nil || !strings.Contains(err.Error(), "fuera de rango") {
		t.Fatalf("error %v", err)
	}
}
