// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"maps"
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

// Cada página lleva las cajas que se le ponen, y sin decir cuál es la que se ve.
func TestPonerYQuitarLasCajas(t *testing.T) {
	t.Parallel()
	d := libroDePrueba(t, "uno", "es")
	papel := d.paginas[0].media
	for caja, clave := range map[string]pdfName{"": "CropBox", "recorte": "CropBox", "corte": "TrimBox", "sangrado": "BleedBox", "arte": "ArtBox"} {
		quiero := [4]float64{papel[0] + 10, papel[1] + 20, papel[2] - 30, papel[3] - 40}
		con := recortado(t, d, map[string]string{"margenes": "10,20,30,40", "caja": caja, "paginas": "2"})
		p := con.paginas[1]
		if c, _ := con.cajaDe(p.dict[clave]); c != quiero {
			t.Errorf("%q: %s es %v; quería %v", caja, clave, c, quiero)
		}
		if visible := clave == "CropBox"; (p.Caja == quiero) != visible || (p.Caja == papel) == visible {
			t.Errorf("%q: se ve %v", caja, p.Caja)
		}
		for _, k := range []pdfName{"CropBox", "TrimBox", "BleedBox", "ArtBox"} {
			if _, hay := con.cajaPuesta(p, k); hay != (k == clave) {
				t.Errorf("%q: %s puesta %v", caja, k, hay)
			}
			if _, hay := con.cajaPuesta(con.paginas[0], k); hay {
				t.Errorf("%q: %s también en la página 1", caja, k)
			}
		}
		nombre := caja
		if nombre == "" {
			nombre = "recorte"
		}
		if hojas := IndexPages(con, 9, 0); len(hojas[1].Cajas) != 1 || hojas[1].Cajas[nombre] != quiero || hojas[0].Cajas != nil {
			t.Errorf("%q: el índice de páginas dice %v y %v", caja, hojas[0].Cajas, hojas[1].Cajas)
		}
		sin := recortado(t, con, map[string]string{"margenes": "quitar", "caja": caja})
		if _, hay := sin.cajaPuesta(sin.paginas[1], clave); hay || sin.paginas[1].Caja != papel {
			t.Errorf("%q: quitada, sigue; se ve %v", caja, sin.paginas[1].Caja)
		}
		// Donde no la hay no se reescribe nada.
		falloDeRecorte(t, con, "pdf_crop_none", map[string]string{"margenes": "quitar", "caja": caja, "paginas": "1,3"})
	}
	falloDeRecorte(t, d, "", map[string]string{"margenes": "1,1,1,1", "caja": "papel"})
}

func falloDeRecorte(t *testing.T, d *PDFDoc, codigo string, campos map[string]string) {
	t.Helper()
	campos["op"] = "recortar"
	_, err := ApplyToolOperation(d, campos)
	if e, ok := errors.AsType[*InputError](err); !ok || e.Code != codigo {
		t.Errorf("%v: %v; quería el código %q", campos, err, codigo)
	}
}

// La izquierda es la que se ve, también en una página girada.
func TestLosMargenesSonLosQueSeVen(t *testing.T) {
	t.Parallel()
	for giro, quiero := range map[int][4]float64{
		0: {10, 20, 370, 560}, 90: {40, 10, 380, 570}, 180: {30, 40, 390, 580}, 270: {20, 30, 360, 590},
	} {
		d := reabrir(t, pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Rotate %d >>`, giro),
		}))
		if p := recortado(t, d, map[string]string{"margenes": "10,20,30,40"}).paginas[0]; p.Caja != quiero {
			t.Errorf("girada %d: se ve %v; quería %v", giro, p.Caja, quiero)
		}
	}
}

// Una caja heredada del árbol de páginas también se quita, y solo de las pedidas.
func TestQuitarUnaCajaHeredada(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 400 600] /CropBox [50 50 350 550] >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
		`<< /Type /Page /Parent 2 0 R /TrimBox [0 0 400 600] >>`,
	}))
	d = recortado(t, d, map[string]string{"margenes": "quitar", "paginas": "2"})
	if a, b := d.paginas[0].Ancho, d.paginas[1].Ancho; a != 300 || b != 400 {
		t.Errorf("miden %g y %g de ancho; quería 300 y 400", a, b)
	}
	// La del papel entero es como no decirla.
	falloDeRecorte(t, d, "pdf_crop_none", map[string]string{"margenes": "quitar", "caja": "corte"})
}

// El índice de páginas las lleva todas, sin lo que se salga del papel; la que cae fuera no cuenta.
func TestElIndiceLlevaLasCajas(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfMinimo(t, "<< /Size 4 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /CropBox [390 590 10 10] /TrimBox [20 20 380 700] /ArtBox [500 700 600 800] >>`,
	}))
	quiero := map[string][4]float64{"recorte": {10, 10, 390, 590}, "corte": {20, 20, 380, 600}}
	if hay := IndexPages(d, 1, 0)[0].Cajas; !maps.Equal(hay, quiero) {
		t.Errorf("lleva %v; quería %v", hay, quiero)
	}
}

// Con «auto», cualquiera de las cajas queda alrededor de lo dibujado.
func TestLaCajaDeArteDeLoDibujado(t *testing.T) {
	t.Parallel()
	d := docDePrueba(t, "con margenes")
	d = recortado(t, d, map[string]string{"margenes": "auto", "caja": "arte"})
	p := d.paginas[0]
	c, hay := d.cajaPuesta(p, "ArtBox")
	if !hay || p.Caja != p.media || c[2]-c[0] > (p.media[2]-p.media[0])/2 {
		t.Errorf("la de arte es %v (%v) y se ve %v", c, hay, p.Caja)
	}
}
