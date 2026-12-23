// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"math"
	"testing"
)

// Se ponen a unas páginas, se leen iguales, y una vacía las quita sin dejar nada.
func TestPonerYQuitarTransiciones(t *testing.T) {
	t.Parallel()
	antes := paginasDePrueba(t, 3)
	d := antes
	for _, tr := range []Transicion{
		{Estilo: "Split", Segundos: 0.5, Vertical: true, HaciaFuera: true, Espera: 4.5},
		{Estilo: "Glitter", Segundos: 2, Grados: 315},
		{Estilo: "Fly", Segundos: 1, Grados: -1, Escala: 0.25, HaciaFuera: true},
		{Estilo: "Fade"},
		{Espera: 10},
	} {
		out, err := CambiarTransicionesPDF(d, []int{0, 2}, tr)
		if err != nil {
			t.Fatal(tr, err)
		}
		if !bytes.HasPrefix(out, d.buf) {
			t.Error("no se anexa")
		}
		d = reabrir(t, out)
		for i, quiero := range []*Transicion{&tr, nil, &tr} {
			if v := d.transicionDe(i); (v == nil) != (quiero == nil) || v != nil && *v != *quiero {
				t.Errorf("página %d: %+v, y se pidió %+v", i+1, v, quiero)
			}
		}
	}
	out, err := CambiarTransicionesPDF(d, []int{0, 1, 2}, Transicion{})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	for i := range 3 {
		if dict := d.paginas[i].dict; dict["Trans"] != nil || dict["Dur"] != nil || dict["MediaBox"] == nil {
			t.Errorf("página %d: %v", i+1, dict)
		}
	}
}

func TestUnaTransicionQueNoVale(t *testing.T) {
	t.Parallel()
	d := paginasDePrueba(t, 1)
	for _, tr := range []Transicion{
		{Estilo: "Morph"},
		{Estilo: "Wipe", Grados: 45},
		{Estilo: "Push", Grados: -1},
		{Estilo: "Fade", Segundos: -1},
		{Estilo: "Fade", Segundos: math.NaN()},
		{Espera: 1e9},
		{Estilo: "Fly", Escala: 11},
	} {
		if _, err := CambiarTransicionesPDF(d, []int{0}, tr); err == nil {
			t.Errorf("%+v se escribe", tr)
		}
	}
	for _, paginas := range [][]int{nil, {1}, {-1}} {
		if _, err := CambiarTransicionesPDF(d, paginas, Transicion{Estilo: "Fade"}); err == nil {
			t.Errorf("en las páginas %v", paginas)
		}
	}
}

// Lo de otros programas: con los valores que da la norma a lo que no se dice, y sin que un
// número disparatado deje la presentación parada.
func TestLeerTransicionesAjenas(t *testing.T) {
	t.Parallel()
	for dict, quiero := range map[string]*Transicion{
		"/Trans << /S /Wipe >>": {Estilo: "Wipe", Segundos: 1},
		"/Trans << /S /Wipe /Di 90 /D 1000000000 /Dm /V /M /O /SS 2 >>": {Estilo: "Wipe", Segundos: maxSegundosDeTransicion, Grados: 90},
		"/Trans << /S /Blinds /Dm /V /D 0 >> /Dur 1000000000000":        {Estilo: "Blinds", Vertical: true, Espera: maxEspera},
		"/Trans << /S /Fly /Di /None /SS 0.5 >>":                        {Estilo: "Fly", Segundos: 1, Grados: -1, Escala: 0.5},
		"/Trans << /S /Push /Di 90 /D -3 >>":                            {Estilo: "Push", Segundos: 1},
		"/Trans << /S /R >>":                                            nil,
		"/Trans << /S /Desconocida /D 3 >> /Dur -1":                     nil,
		"/Trans << /D 3 >>":                                             nil,
		"":                                                              nil,
	} {
		d := reabrir(t, []byte("%PDF-1.7\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n"+
			"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 100 100] >>\nendobj\n"+
			"3 0 obj\n<< /Type /Page /Parent 2 0 R "+dict+" >>\nendobj\ntrailer\n<< /Root 1 0 R >>"))
		if v := d.transicionDe(0); (v == nil) != (quiero == nil) || v != nil && *v != *quiero {
			t.Errorf("%s: %+v, y se esperaba %+v", dict, v, quiero)
		}
	}
}

// Sin decir páginas van todas, se cuentan en lo que se lee del documento, y en un firmado se
// pregunta antes.
func TestLaOperacionDeTransiciones(t *testing.T) {
	t.Parallel()
	d := paginasDePrueba(t, 3)
	for paginas, quiero := range map[string][3]bool{"": {true, true, true}, "2-3": {false, true, true}} {
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{
			"op": "transiciones", "paginas": paginas, "transicion": `{"estilo":"Wipe","segundos":1.5,"grados":90}`,
		}})
		if err != nil {
			t.Fatal(err)
		}
		for i, p := range IndexPages(reabrir(t, r.Data), 3, 0) {
			if (p.Transicion != nil) != quiero[i] || p.Transicion != nil && *p.Transicion != (Transicion{Estilo: "Wipe", Segundos: 1.5, Grados: 90}) {
				t.Errorf("%q, página %d: %+v", paginas, i+1, p.Transicion)
			}
		}
	}
	for _, fields := range []map[string]string{{"transicion": `{"estilo":"Wipe"}`, "paginas": "9"}, {"transicion": "no"}, {}} {
		fields["op"] = "transiciones"
		if _, err := ApplyEditOperation(d, EditOperationInput{Fields: fields}); err == nil {
			t.Errorf("se hace %v", fields)
		}
	}
	if _, err := ApplyEditOperation(reabrir(t, firmadoConFormulario(t)), EditOperationInput{Fields: map[string]string{"op": "transiciones"}}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Error("en un firmado:", err)
	}
}
