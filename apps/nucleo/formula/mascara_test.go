// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"encoding/json"
	"os"
	"testing"
)

// Las máscaras de formato dan lo mismo que en la web: testdata/mascaras.json es lo que
// contestó packages/formula/scripts/mascaras.ts, con los dos separadores y en los idiomas de
// una fecha.
func TestLasMascarasSonLasDeLaWeb(t *testing.T) {
	t.Parallel()
	crudo, err := os.ReadFile("testdata/mascaras.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Numeros []float64
		Textos  []string
		Casos   []struct {
			M  string
			En [][]string
			Es [][]string
			T  [][]string
		}
		Idiomas map[string][]string
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Casos) < 60 || len(v.Idiomas) < 26 {
		t.Fatalf("faltan casos: %d máscaras y %d idiomas", len(v.Casos), len(v.Idiomas))
	}
	par := func(texto, color string) [2]string { return [2]string{texto, color} }
	quiero := func(x []string) [2]string {
		if len(x) > 1 {
			return [2]string{x[0], x[1]}
		}
		return [2]string{x[0]}
	}
	es := Region{Decimal: ",", Miles: ".", Idioma: "es"}
	for _, c := range v.Casos {
		for i, n := range v.Numeros {
			if got := par(ConMascara(c.M, n, RegionCanonica)); got != quiero(c.En[i]) {
				t.Errorf("%q con %v: %q, y la web %q", c.M, n, got, c.En[i])
			}
			if got := par(ConMascara(c.M, n, es)); got != quiero(c.Es[i]) {
				t.Errorf("%q con %v en español: %q, y la web %q", c.M, n, got, c.Es[i])
			}
		}
		for i, s := range v.Textos {
			if got := par(TextoConMascara(c.M, s)); got != quiero(c.T[i]) {
				t.Errorf("%q con el texto %q: %q, y la web %q", c.M, s, got, c.T[i])
			}
		}
	}
	for idioma, textos := range v.Idiomas {
		r := es
		r.Idioma = idioma
		for i, s := range textos {
			if got, _ := ConMascara("ddd dddd d mmmm|[$]mmm|mmmmm", float64(45292+i*16), r); got != s {
				t.Errorf("%s: %q, y la web %q", idioma, got, s)
			}
		}
	}
}
