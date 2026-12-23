// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func recortado(t *testing.T, d *PDFDoc, campos map[string]string) *PDFDoc {
	t.Helper()
	campos["op"] = "recortar"
	r, err := ApplyToolOperation(d, campos)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, r.Data)
}

func TestRecortarSoloLasPedidas(t *testing.T) {
	t.Parallel()
	d := recortado(t, libroDePrueba(t, "uno", "es"), map[string]string{"margenes": "10,20,30,40", "paginas": "2,4"})
	for i, ancho := range []float64{200, 160, 200, 160} {
		if p, _ := d.Pagina(i); p.Ancho != ancho {
			t.Errorf("página %d de %g de ancho; quería %g", i+1, p.Ancho, ancho)
		}
	}
}

// Los márgenes blancos se buscan en el dibujo, también en una página girada; una en blanco
// se queda como está.
func TestQuitarLosMargenesBlancos(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90, 180, 270} {
		trazo := "0 0 0 rg 100 200 50 80 re f"
		d := reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", []string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
			fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Rotate %d /Contents 5 0 R >>`, giro),
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(trazo), trazo),
		}))
		d = recortado(t, d, map[string]string{"margenes": "auto"})
		p, err := d.Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		for k, quiere := range [4]float64{94, 194, 156, 286} {
			if math.Abs(p.Caja[k]-quiere) > 1.5 {
				t.Errorf("giro %d: caja %v; quería [94 194 156 286]", giro, p.Caja)
				break
			}
		}
		if p, _ := d.Pagina(1); p.Ancho != 400 || p.Alto != 600 {
			t.Errorf("la página en blanco ha quedado de %gx%g", p.Ancho, p.Alto)
		}
	}
}

// Pintar cientos de páginas no cabe en el plazo de una petición: se dice antes de empezar.
func TestSinMargenesTieneTope(t *testing.T) {
	t.Parallel()
	_, err := QuitarMargenesBlancosPDF(libroDePrueba(t, "uno", "es"), make([]int, MaxPaginasSinMargenes+1))
	if _, ok := errors.AsType[*InputError](err); !ok {
		t.Errorf("con %d páginas: %v; quería un error de entrada", MaxPaginasSinMargenes+1, err)
	}
}
