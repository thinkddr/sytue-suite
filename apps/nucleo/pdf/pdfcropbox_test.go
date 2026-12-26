// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"strings"
	"testing"
)

// paginaConCajas arma un documento de una página con los atributos de caja que
// se le den, en la página o en el nodo /Pages del que la hereda.
func paginaConCajas(t *testing.T, enPages, enPagina, contenido string) *PDFDoc {
	t.Helper()
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 ` + enPages + ` >>`,
		`<< /Type /Page /Parent 2 0 R /Contents 4 0 R ` + enPagina +
			` /Resources << /Font << /F1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

// Lo que se ve de una página es su /CropBox recortada al papel, como en
// Acrobat, Foxit y PDFium. Pintábamos la /MediaBox entera: en el corpus de
// PDFium eran la mayoría de las páginas de otro tamaño, y en un documento real
// eso saca a la vista las marcas de imprenta y lo que el autor recortó.
func TestPaginaEnsenaLaCropBox(t *testing.T) {
	t.Parallel()
	media := `/MediaBox [0 0 612 792]`
	for _, c := range []struct {
		nombre            string
		enPages, enPagina string
		caja              [4]float64
		ancho, alto       float64
	}{
		{"sin CropBox", "", media, [4]float64{0, 0, 612, 792}, 612, 792},
		{"dentro", "", media + ` /CropBox [100 100 400 500]`, [4]float64{100, 100, 400, 500}, 300, 400},
		{"esquinas al revés", "", media + ` /CropBox [400 500 100 100]`, [4]float64{100, 100, 400, 500}, 300, 400},
		{"heredada de /Pages", `/CropBox [100 100 400 500]`, media, [4]float64{100, 100, 400, 500}, 300, 400},
		{
			"la de la página manda", `/CropBox [0 0 50 50]`, media + ` /CropBox [100 100 400 500]`,
			[4]float64{100, 100, 400, 500},
			300, 400,
		},
		{"más grande que el papel", "", media + ` /CropBox [-50 -50 700 900]`, [4]float64{0, 0, 612, 792}, 612, 792},
		{"medio fuera", "", media + ` /CropBox [500 700 800 900]`, [4]float64{500, 700, 612, 792}, 112, 92},
		{"fuera del todo", "", media + ` /CropBox [700 800 900 1000]`, [4]float64{0, 0, 612, 792}, 612, 792},
		{"sin superficie", "", media + ` /CropBox [100 100 100 500]`, [4]float64{0, 0, 612, 792}, 612, 792},
		{"no es una caja", "", media + ` /CropBox [100 100 400]`, [4]float64{0, 0, 612, 792}, 612, 792},
		{"girada", "", media + ` /CropBox [100 100 400 500] /Rotate 90`, [4]float64{100, 100, 400, 500}, 400, 300},
		{"sin MediaBox", "", `/CropBox [0 0 300 300]`, [4]float64{0, 0, 300, 300}, 300, 300},
		{"MediaBox sin superficie", "", `/MediaBox [0 0 0 0]`, [4]float64{0, 0, 612, 792}, 612, 792},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p, err := paginaConCajas(t, c.enPages, c.enPagina, "").Pagina(0)
			if err != nil {
				t.Fatal(err)
			}
			if p.Caja != c.caja || p.Ancho != c.ancho || p.Alto != c.alto {
				t.Errorf("caja %v de %gx%g; quería %v de %gx%g", p.Caja, p.Ancho, p.Alto, c.caja, c.ancho, c.alto)
			}
		})
	}
}

// Y se pinta eso: la imagen mide la /CropBox y empieza en su esquina, y lo que
// queda fuera no sale.
func TestPintarLaCropBox(t *testing.T) {
	t.Parallel()
	// Negro dentro, en la esquina de la CropBox; rojo fuera, en la del papel.
	d := paginaConCajas(t, "", `/MediaBox [0 0 612 792] /CropBox [100 100 400 500]`,
		"0 0 0 rg 100 100 50 50 re f 1 0 0 rg 0 0 100 100 re f")
	raw, err := d.RenderizarPaginaPNG(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 300 || b.Dy() != 400 {
		t.Fatalf("la imagen mide %dx%d; quería 300x400", b.Dx(), b.Dy())
	}
	if n := oscuros(t, raw, image.Rect(0, 350, 50, 400)); n < 50*50 {
		t.Errorf("el cuadro negro no está en la esquina de abajo (%d píxeles oscuros)", n)
	}
	for y := 0; y < 400; y++ {
		for x := 0; x < 300; x++ {
			if r, g, _, _ := img.At(x, y).RGBA(); r > 0xc000 && g < 0x4000 {
				t.Fatalf("se ve rojo en (%d, %d), que está fuera de la CropBox", x, y)
			}
		}
	}
	svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, `viewBox="0 0 300 400"`) {
		t.Errorf("el SVG no mide la CropBox: %.200s", svg)
	}
}

// Al censurar se limpia el papel entero: lo que la /CropBox esconde sigue en
// el fichero y basta cambiar la caja, o abrirlo con otro programa, para verlo.
func TestCensuraFueraDeLaCropBox(t *testing.T) {
	t.Parallel()
	d := paginaConCajas(t, "", `/MediaBox [0 0 612 792] /CropBox [100 100 400 500]`,
		"BT /F1 12 Tf 20 20 Td (OCULTO) Tj ET BT /F1 12 Tf 150 300 Td (VISIBLE) Tj ET")
	out, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 10, Y1: 10, X2: 200, Y2: 40}})
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := reabrir(t, out).TextoPlano(0); strings.Contains(s, "OCULTO") || !strings.Contains(s, "VISIBLE") {
		t.Errorf("texto tras censurar: %q", s)
	}

	// Un degradado pinta todo lo que deja el recorte, y el recorte de partida
	// es el papel: si fuera la CropBox, uno que cubre la página no tocaría una
	// zona de fuera, y sus muestras se quedarían en el fichero.
	muestras := []byte{0xC1, 0x5A, 0x3B, 0x7E, 0x21, 0xD4, 0x99, 0x0F, 0x66, 0xE2, 0x48, 0xB7}
	fn := flujoPDF(`/FunctionType 0 /Domain [0 1 0 1] /Range [0 1 0 1 0 1] /Size [2 2] /BitsPerSample 8`, muestras)
	orig := pdfDe200(t, "/Sh0 sh\n", `/Shading << /Sh0 << /ShadingType 1 /ColorSpace /DeviceRGB `+
		`/Domain [0 1 0 1] /Matrix [200 0 0 200 0 0] /Function 5 0 R >> >>`, `/CropBox [100 100 200 200]`, fn)
	out = redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 10, Y1: 10, X2: 60, Y2: 60})
	if bytes.Contains(todoElFichero(t, out), muestras) {
		t.Error("las muestras del degradado siguen en el fichero")
	}
}

// Recortar quita los márgenes de lo que se ve, no del papel: en una página que
// ya tenía /CropBox, contar desde la /MediaBox volvía a enseñar lo escondido.
func TestRecortarUnaPaginaYaRecortada(t *testing.T) {
	t.Parallel()
	d := paginaConCajas(t, "", `/MediaBox [0 0 612 792] /CropBox [100 100 400 500]`, "")
	out, err := RecortarPDF(d, [4]float64{10, 20, 30, 40})
	if err != nil {
		t.Fatal(err)
	}
	p, err := reabrir(t, out).Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	if p.Caja != [4]float64{110, 120, 370, 460} {
		t.Errorf("caja tras recortar %v; quería [110 120 370 460]", p.Caja)
	}
}

// Copiar una página sin /MediaBox le pone el papel por defecto, no el tamaño
// de su /CropBox: la caja visible no es el papel.
func TestCopiarPaginaSinMediaBoxConCropBox(t *testing.T) {
	t.Parallel()
	d := paginaConCajas(t, "", `/CropBox [0 0 300 300]`, "")
	e := NuevoEnsambladorPDF()
	if err := e.AnadirPagina(d, 0, 0); err != nil {
		t.Fatal(err)
	}
	out, err := e.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	p, err := reabrir(t, out).Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	if p.media != [4]float64{0, 0, 612, 792} || p.Caja != [4]float64{0, 0, 300, 300} {
		t.Errorf("papel %v y caja %v; quería el papel por defecto y la CropBox", p.media, p.Caja)
	}
}
