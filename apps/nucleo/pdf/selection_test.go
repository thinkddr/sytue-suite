// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"slices"
	"testing"
)

// Detrás de las páginas se dice con cuáles quedarse. La tercera es apaisada por estar girada, y
// la cuarta, que ya lo era, deja de serlo.
func TestPaginasPedidas(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfMinimo(t, "<< /Size 8 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R 6 0 R 7 0 R] /Count 5 /MediaBox [0 0 400 600] >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 400] >>`,
		`<< /Type /Page /Parent 2 0 R /Rotate 90 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 400] /Rotate 270 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 500 500] >>`,
	}))
	const conHuecos = " 2 - 5 : impares "
	for spec, quiero := range map[string][]int{
		"":               {0, 1, 2, 3, 4},
		"5,1-2":          {4, 0, 1},
		":pares":         {1, 3},
		":impares":       {0, 2, 4},
		"4-1:pares":      {3, 1},
		conHuecos:        {2, 4},
		":apaisadas":     {1, 2},
		"1-4:verticales": {0, 3},
		":verticales":    {0, 3, 4},
	} {
		if hay, err := d.PaginasPedidas(spec); err != nil || !slices.Equal(hay, quiero) {
			t.Errorf("%q: %v (%v); quería %v", spec, hay, err, quiero)
		}
	}
	for spec, codigo := range map[string]string{"1,3:pares": "pdf_pages_none", "9:pares": "pdf_page_missing", ":primas": "", "1:": ""} {
		_, err := d.PaginasPedidas(spec)
		if e, ok := errors.AsType[*InputError](err); !ok || e.Code != codigo {
			t.Errorf("%q: %v; quería el código %q", spec, err, codigo)
		}
	}
	// Sin saber cómo son las hojas, no se quita ninguna por su forma.
	for spec, quiero := range map[string][]int{"1-3:apaisadas": {0, 1, 2}, ":verticales": {0, 1, 2, 3}, ":pares": {1, 3}} {
		if hay, err := PaginasDe(spec, 4, nil); err != nil || !slices.Equal(hay, quiero) {
			t.Errorf("sin hojas, %q: %v (%v); quería %v", spec, hay, err, quiero)
		}
	}
	// Al girar valen, y extraer sigue sin adivinar cuáles.
	datos, err := ApplyPageOperation("rotar", ":impares", "90", d)
	if err != nil {
		t.Fatal(err)
	}
	if g := reabrir(t, datos); g.paginas[0].Rotacion != 90 || g.paginas[1].Rotacion != 0 || g.paginas[2].Rotacion != 180 {
		t.Errorf("giradas: %d, %d y %d", g.paginas[0].Rotacion, g.paginas[1].Rotacion, g.paginas[2].Rotacion)
	}
	if _, err := ApplyPageOperation("extraer", " ", "", d); err == nil {
		t.Error("se extraen páginas sin decir cuáles")
	}
}
