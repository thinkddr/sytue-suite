// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

const rutaVectoresFunciones = "../../frontend/packages/office/test/vectores/docus-funciones.json"

// La legibilidad y los caracteres dan lo mismo que en la web, con sus mismos casos
// (`packages/office/test/docs-funciones.test.ts`).
func TestLaLegibilidadYLosCaracteresSonLosDeLaWeb(t *testing.T) {
	datos, err := os.ReadFile(rutaVectoresFunciones)
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Legibilidad []struct {
			Idioma, Texto string
			Sale          *struct {
				Indice           int
				Banda            string
				PalabrasPorFrase float64 `json:"palabrasPorFrase"` //nolint:tagliatelle // el JSON es el de la web
			}
		}
		Silabas []struct {
			Idioma, Palabra string
			Sale            int
		}
		Caracteres       [][3]string
		BuscarCaracteres []struct{ Busca, Sale string } `json:"buscarCaracteres"` //nolint:tagliatelle // ídem
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Legibilidad {
		l, ok := LegibilidadDe(c.Texto, language.Make(c.Idioma))
		if ok != (c.Sale != nil) || ok && (l.Indice != c.Sale.Indice || l.Banda != c.Sale.Banda || l.PalabrasPorFrase != c.Sale.PalabrasPorFrase) {
			t.Errorf("%s %q: %+v %v, quiero %+v", c.Idioma, c.Texto, l, ok, c.Sale)
		}
	}
	for _, c := range v.Silabas {
		if got := silabas(c.Palabra, c.Idioma); got != c.Sale {
			t.Errorf("sílabas de %s en %s: %d, quiero %d", c.Palabra, c.Idioma, got, c.Sale)
		}
	}
	if len(v.Caracteres) != len(Caracteres) {
		t.Fatalf("%d caracteres, la web tiene %d", len(Caracteres), len(v.Caracteres))
	}
	for i, c := range v.Caracteres {
		if g := Caracteres[i]; g.C != c[0] || g.Grupo != c[1] || g.Cortos != c[2] {
			t.Errorf("el carácter %d es %+v, en la web %q", i, g, c)
		}
	}
	es, err := i18n.New("es", catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	tr := func(clave string) string { return es.T(clave, nil) }
	for _, c := range v.BuscarCaracteres {
		var got []string
		for _, x := range BuscarCaracteres(c.Busca, tr) {
			got = append(got, x.Codigo())
		}
		if s := strings.Join(got, " "); s != c.Sale {
			t.Errorf("buscar %q:\n  hay    %s\n  quiero %s", c.Busca, s, c.Sale)
		}
	}
}
