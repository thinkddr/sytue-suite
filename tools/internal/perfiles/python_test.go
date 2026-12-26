// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// enProceso son los resultados de las funciones de Python grabados en
// testdata/enproceso.json: vigente(), pathlib y el texto de los errores.
type enProceso struct {
	Vigente [][2]any    `json:"vigente"`
	Pathlib [][4]string `json:"pathlib"`
	Errores []string    `json:"errores"`
}

func leerEnProceso(t *testing.T) enProceso {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join("testdata", "enproceso.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g enProceso
	if err := json.Unmarshal(datos, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

// vigente() lee la fecha como datetime.fromisoformat (CPython 3.11+, en C):
// semanas ISO, formato básico, fracciones de hora y zonas sin dos puntos.
func TestApplePerfilesVigenteComoFromisoformat(t *testing.T) {
	ahora := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range leerEnProceso(t).Vigente {
		fecha := c[0]
		if n, ok := fecha.(float64); ok { // los números llegan de pyjson como json.Number
			fecha = json.Number(strconv.FormatFloat(n, 'f', -1, 64))
		}
		if v := vigente(fecha, ahora); v != c[1] {
			t.Errorf("vigente(%#v) = %v; Python %v", c[0], v, c[1])
		}
	}
}

func TestApplePerfilesLasRutasComoPathlib(t *testing.T) {
	for _, c := range leerEnProceso(t).Pathlib {
		if r := RutaPathlib(c[0]); r != c[1] {
			t.Errorf("Path(%q) = %q; Python %q", c[0], r, c[1])
		}
		if r := padrePathlib(c[0]); r != c[2] {
			t.Errorf("Path(%q).parent = %q; Python %q", c[0], r, c[2])
		}
		if r := unirPathlib(c[0], "f"); r != c[3] {
			t.Errorf("Path(%q) / 'f' = %q; Python %q", c[0], r, c[3])
		}
	}
}

func TestApplePerfilesLosErroresDeSistemaComoOSError(t *testing.T) {
	quiere := leerEnProceso(t).Errores
	_, err := os.Open("/no/existe/x")
	_, errFalse := Ordenar([]string{"false", "a'b", `c"d`, "e\nf", "ñ"}, nil)
	_, errFalta := Ordenar([]string{"no-existe-orden-x"}, nil)
	for i, err := range []error{err, errFalse, errFalta} {
		if s := TextoError(err); s != quiere[i] {
			t.Errorf("str(error) = %q; Python %q", s, quiere[i])
		}
	}
}
