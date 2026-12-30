// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

// TestLosDegradadosSonLosDeLaWeb: se leen, se escriben y se pintan —en SVG y en PDF— igual.
func TestLosDegradadosSonLosDeLaWeb(t *testing.T) {
	datos, err := os.ReadFile("testdata/degradados.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Buenos   []struct{ V, Texto, Medio, Pintura, Defs, Pdf string }
		Malos    []string
		Orientar []struct{ Relleno, Hacia, Sale string }
		Extremos [][2]string
		Escena   json.RawMessage
		Svg      string
		Pagina   string
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	igual := func(que, de, tengo, quiero string) {
		t.Helper()
		if tengo != quiero {
			t.Errorf("%s de %s:\n  %s\ny la web da\n  %s", que, de, tengo, quiero)
		}
	}
	for _, b := range v.Buenos {
		d, ok := LeerDegradado(b.V)
		if !ok {
			t.Errorf("%s no se lee", b.V)
			continue
		}
		igual("texto", b.V, d.String(), b.Texto)
		igual("medio", b.V, ColorMedio(b.V), b.Medio)
		igual("pintura", b.V, PinturaDe(b.V), b.Pintura)
		igual("defs", b.V, DefsDegradado(b.V), b.Defs)
		igual("pdf", b.V, d.SombreadoPDF(), b.Pdf)
	}
	for _, m := range v.Malos {
		if SanearDegradado(m) != "" || DefsDegradado(m) != "" || PinturaDe(m) != m || ColorMedio(m) != m {
			t.Errorf("%q no es un degradado y pasa por uno", m)
		}
	}
	for _, o := range v.Orientar {
		giro, _ := strconv.Atoi(o.Hacia)
		igual("hacia "+o.Hacia, o.Relleno, OrientarDegradado(o.Relleno, o.Hacia == "radial", giro), o.Sale)
	}
	for i, e := range v.Extremos {
		igual("primer color", v.Buenos[i].V, ConExtremo(v.Buenos[i].V, false, "#abcdef"), e[0])
		igual("último color", v.Buenos[i].V, ConExtremo(v.Buenos[i].V, true, "#abcdef"), e[1])
	}
	e, err := Leer(string(v.Escena))
	if err != nil {
		t.Fatal(err)
	}
	igual("svg", "la escena", SVG(e, Opciones{Marcas: true}), v.Svg)
	pagina := make([]rune, 0, len(v.Pagina))
	for _, b := range PDF(e) {
		pagina = append(pagina, rune(b))
	}
	igual("pdf", "la escena", string(pagina), v.Pagina)
}
