// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import (
	"strings"
	"testing"
)

// Una palabra que no cabe se parte por sus sílabas si el texto se divide, por un guion escrito siempre y por
// uno opcional también; y el que se enseña no es del texto.
func TestLasPalabrasSeDividen(t *testing.T) {
	d := Nuevo(Opciones{})
	const tam = 12
	medida := func(s string) float64 {
		return d.romper(d.piezas([]Fragmento{{Texto: s}}, tam, nil), tam, 1e6)[0].ancho + 0.1
	}
	for nombre, c := range map[string]struct {
		f      Fragmento
		cabe   string
		quiero []string
	}{
		"sin dividir":            {Fragmento{Texto: "la importancia"}, "la importan-", []string{"la", "importancia"}},
		"en español":             {Fragmento{Texto: "la importancia", Guiones: "es"}, "la importan-", []string{"la importan-", "cia"}},
		"con el guion no cabe":   {Fragmento{Texto: "la importancia", Guiones: "es"}, "la importan", []string{"la impor-", "tancia"}},
		"más ancha que el sitio": {Fragmento{Texto: "importancia", Guiones: "es"}, "impor-", []string{"impor-", "tancia"}},
		"un guion escrito":       {Fragmento{Texto: "un franco-alemán"}, "un franco-", []string{"un franco-", "alemán"}},
		"uno que no parte":       {Fragmento{Texto: "unas cosas franco\u2011alemán"}, "unas cosas franco-", []string{"unas cosas", "franco\u2011alemán"}},
		"uno opcional":           {Fragmento{Texto: "un impor\u00adtancia"}, "un impor-", []string{"un impor-", "tancia"}},
		"uno opcional que cabe":  {Fragmento{Texto: "un impor\u00adtancia"}, "un importancia", []string{"un importancia"}},
	} {
		got := d.Renglones(c.f, tam, medida(c.cabe))
		if strings.Join(got, "|") != strings.Join(c.quiero, "|") {
			t.Errorf("%s: %q y no %q", nombre, got, c.quiero)
		}
	}
	if len(d.Avisos()) > 0 {
		t.Errorf("avisos %v", d.Avisos())
	}
	d.Parrafo(Parrafo{Fragmentos: []Fragmento{{Texto: strings.Repeat("importancia ", 60), Guiones: "es"}}})
	if s := d.cur.contenido.String(); !strings.Contains(s, "/Span <</ActualText <FEFF00AD>>> BDC ") {
		t.Error("el guion que se enseña no lleva lo que es")
	}
}
