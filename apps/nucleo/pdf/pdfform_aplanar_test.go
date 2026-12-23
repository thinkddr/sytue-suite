// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image"
	"strings"
	"testing"
)

// formularioDificilDeAplanar junta lo que hacía que un formulario aplanado no se
// viera como antes de aplanarlo, sacado de aplanar cada formulario del corpus:
//
//   - el /Contents de la página es una referencia a una matriz de flujos;
//   - el contenido acaba con un recorte sin cerrar (`re W n` fuera de q…Q);
//   - el /XObject de los recursos de la página es indirecto, y la página pinta
//     con él una imagen azul;
//   - un campo de firma tiene una apariencia sin /Subtype, que dibuja un
//     recuadro rojo (con /NeedAppearances, la firma es lo único que se queda
//     con su apariencia sin tener valor: PDFium redibuja vacío un campo de
//     texto, y el rojo no se vería);
//   - el formulario lleva /NeedAppearances y el otro campo, «abc» con una
//     apariencia vacía.
func formularioDificilDeAplanar(t *testing.T) []byte {
	t.Helper()
	flujo := func(dict, datos string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(datos), datos)
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [10 0 R 11 0 R] /NeedAppearances true ` +
			`/DA (/Helv 10 Tf 0 g) /DR << /Font << /Helv 12 0 R >> >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Contents 4 0 R /Resources << /XObject 7 0 R >> ` +
			`/Annots [10 0 R 11 0 R] >>`,
		`[5 0 R 6 0 R]`,
		flujo("", "q 20 0 0 20 10 10 cm /Im1 Do Q"),
		flujo("", "0 0 5 5 re W n"),
		`<< /Im1 8 0 R >>`,
		flujo("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceRGB /BitsPerComponent 8 "+
			"/Filter /ASCIIHexDecode", "0000FF>"),
		flujo("/BBox [0 0 40 20]", "1 0 0 rg 0 0 40 20 re f"),
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (texto) /V (abc) /Rect [100 50 190 70] /F 4 /P 3 0 R ` +
			`/DA (/Helv 10 Tf 0 g) /AP << /N 13 0 R >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Sig /T (marca) /Rect [100 10 140 30] /F 4 /P 3 0 R /AP << /N 9 0 R >> >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`,
		flujo("/Type /XObject /Subtype /Form /BBox [0 0 90 20]", "/Tx BMC EMC"),
	}
	return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
}

// TestAplanarSeVeComoAntes: lo fundido en la página es lo que se estaba viendo.
func TestAplanarSeVeComoAntes(t *testing.T) {
	d, err := LeerPDF(formularioDificilDeAplanar(t))
	if err != nil {
		t.Fatal(err)
	}
	plano, err := AplanarFormularioPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(plano)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(d2.CamposDelFormulario()); n != 0 {
		t.Fatalf("quedan %d campos", n)
	}
	for i, d := range []*PDFDoc{d, d2} {
		png, err := d.RenderizarPaginaPNG(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		img := decodificarPNG(t, png)
		que := []string{"original", "aplanado"}[i]
		// La imagen de la página: el contenido y sus recursos siguen ahí.
		if r, g, b := rgb8(img, 20, 80); r > 60 || g > 60 || b < 200 {
			t.Errorf("%s: la imagen de la página no se ve: (%d,%d,%d)", que, r, g, b)
		}
		// El campo de la apariencia sin /Subtype, fuera del recorte que dejó abierto
		// el contenido.
		if r, g, b := rgb8(img, 120, 80); r < 200 || g > 60 || b > 60 {
			t.Errorf("%s: el recuadro rojo del campo no se ve: (%d,%d,%d)", que, r, g, b)
		}
	}
	// El valor que /NeedAppearances pedía redibujar.
	frags, err := d2.TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	var texto strings.Builder
	for _, f := range frags {
		texto.WriteString(f.Texto)
	}
	if !strings.Contains(texto.String(), "abc") {
		t.Errorf("el valor redibujado no quedó en la página: %q", texto.String())
	}
}

func rgb8(img image.Image, x, y int) (r, g, b uint32) {
	r, g, b, _ = img.At(x, y).RGBA()
	return r >> 8, g >> 8, b >> 8
}

// Una apariencia con la /BBox lejos del origen, girada por su /Matrix y encogida
// para caber en /Rect (el sello CONFIDENTIAL de AnnotationSampleStandard.pdf de
// iText): con la escala del `cm` a tres decimales, las esquinas acababan casi
// dos décimas de punto fuera de su sitio, que al 400 % es casi un píxel de borde.
func TestAplanarAparienciaGiradaSinCorrerse(t *testing.T) {
	distintos := pixelesQueCambiaAplanar(t, "[390 270 580 380]",
		"/Subtype /Stamp /Rect [406.41326 288.01124 563.58674 365.98876]",
		"/BBox [179.075 374.062 424.453 438.592] /Matrix [0.96593 0.25882 -0.25882 0.96593 0 0]",
		"0.9 0.2 0.1 rg 179.075 374.062 245.378 64.53 re f", 4)
	if distintos > 0 {
		t.Errorf("el sello aplanado no cae donde estaba: %d píxeles distintos al 400 %%", distintos)
	}
}

// Un campo de 30 puntos que acaba justo en x = 190 con una plantilla de 131.302
// (8.10.1-t02-fail-a.pdf de veraPDF): la escala, 0.2284809, con seis decimales
// es 0.228481, y el borde caía en 190,00001 y se llevaba la columna 190. Al
// pintarlo como anotación lo recorta su /BBox, y aplanado lo recorta /Rect.
func TestAplanarRecortaASuRect(t *testing.T) {
	distintos := pixelesQueCambiaAplanar(t, "[100 600 300 700]",
		"/Subtype /Widget /FT /Tx /T (c) /Rect [160 641.701 190 655.249]",
		"/BBox [0 0 131.302 13.548]", "0.6 0.6 0 rg 0 0 131.302 13.548 re f", 1)
	if distintos > 0 {
		t.Errorf("el campo aplanado ocupa otros píxeles: %d distintos", distintos)
	}
}

// pixelesQueCambiaAplanar pinta una página con una sola anotación antes y
// después de aplanarla, y cuenta los píxeles que cambian.
func pixelesQueCambiaAplanar(t *testing.T, caja, anotacion, apariencia, dibujo string, escala float64) int {
	t.Helper()
	flujo := func(dict, datos string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(datos), datos)
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox ` + caja + ` /Contents 4 0 R /Annots [5 0 R] >>`,
		flujo("", ""),
		`<< /Type /Annot ` + anotacion + ` /F 4 /P 3 0 R /AP << /N 6 0 R >> >>`,
		flujo("/Type /XObject /Subtype /Form "+apariencia, dibujo),
	}
	d, err := LeerPDF(pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	if err != nil {
		t.Fatal(err)
	}
	plano, err := AplanarAnotacionesPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(plano)
	if err != nil {
		t.Fatal(err)
	}
	var imgs [2]image.Image
	for i, d := range []*PDFDoc{d, d2} {
		png, err := d.RenderizarPaginaPNG(0, OpcionesRender{Escala: escala})
		if err != nil {
			t.Fatal(err)
		}
		imgs[i] = decodificarPNG(t, png)
	}
	if imgs[0].Bounds() != imgs[1].Bounds() {
		t.Fatalf("tamaños distintos: %v y %v", imgs[0].Bounds(), imgs[1].Bounds())
	}
	distintos := 0
	r := imgs[0].Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1 := rgb8(imgs[0], x, y)
			r2, g2, b2 := rgb8(imgs[1], x, y)
			if max(absDif(r1, r2), absDif(g1, g2), absDif(b1, b2)) > 48 {
				distintos++
			}
		}
	}
	return distintos
}

func absDif(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

// Al aplanar, lo que el lector redibuja con letras que WinAnsi no tiene —un
// campo con /NeedAppearances, un /FreeText sin /AP— va con la Liberation
// incrustada: con la Helvetica sin incrustar, PDFium no pintaba la «ą», la «π»
// ni la «Ж» y Poppler las amontonaba sin anchura, aunque antes de aplanar se
// vieran. Lo que cabe en WinAnsi sigue sin incrustar.
//
// VISTO EN ROJO: sin incrustar no había /FontFile2 en el aplanado; y sin
// escribir el subconjunto, la letra seguía siendo la Helvetica, con los glifos
// de la Liberation leídos como WinAnsi. Y con la vista en Helvetica, que se
// pinta con TeX Gyre Heros, el campo difería en 1081 píxeles del aplanado.
func TestAplanarIncrustaLoQueWinAnsiNoTiene(t *testing.T) {
	hex := func(s string) string { return fmt.Sprintf("<%X>", string(cadenaUTF16(s))) }
	for _, c := range []struct {
		nombre, campo, valor string
		anotacion            bool
		incrustada           bool
	}{
		{"campo", "/FT /Tx /V", "Załącznik πβ Жж", false, true},
		{"campo en WinAnsi", "/FT /Tx /V", "Señal ¿sí?", false, false},
		{"lista sin elegir", "/FT /Ch /Opt [", "πβ", false, true},
		{"texto libre", "", "Załącznik πβ Жж", true, true},
		{"texto libre en WinAnsi", "", "Señal ¿sí?", true, false},
		// El salto de línea no es una letra que falte.
		{"texto libre de varias líneas", "", "uno\ndos", true, false},
	} {
		valor := hex(c.valor)
		if strings.HasSuffix(c.campo, "[") {
			valor += "]"
		}
		anot := "<< /Type /Annot /Subtype /Widget /T (c) /F 4 /Rect [2 40 98 60] /DA (/Helv 8 Tf 0 g) " + c.campo + " " + valor + " >>"
		if c.anotacion {
			anot = "<< /Type /Annot /Subtype /FreeText /F 4 /Rect [2 40 98 60] /DA (0 g /Helv 8 Tf) /Contents " + hex(c.valor) + " >>"
		}
		d, err := LeerPDF(pdfConCatalogo(t, "/AcroForm << /Fields [5 0 R] /NeedAppearances true /DR << /Font << /Helv 6 0 R >> >> >>",
			"", "/Annots [5 0 R]", anot, helveticaDR))
		if err != nil {
			t.Fatal(err)
		}
		aplanar := AplanarFormularioPDF
		if c.anotacion {
			aplanar = AplanarAnotacionesPDF
		}
		plano, err := aplanar(d)
		if err != nil {
			t.Fatal(err)
		}
		if hay := strings.Contains(string(plano), "/FontFile2"); hay != c.incrustada {
			t.Errorf("%s: incrustada = %v", c.nombre, hay)
		}
		d2, err := LeerPDF(plano)
		if err != nil {
			t.Fatal(err)
		}
		frags, err := d2.TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		var texto strings.Builder
		for _, f := range frags {
			texto.WriteString(f.Texto + " ")
		}
		if got, quiero := strings.Join(strings.Fields(texto.String()), " "), strings.ReplaceAll(c.valor, "\n", " "); got != quiero {
			t.Errorf("%s: texto del aplanado %q; quería %q", c.nombre, got, quiero)
		}
		antes, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 3})
		if err != nil {
			t.Fatal(err)
		}
		despues, err := d2.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 3})
		if err != nil {
			t.Fatal(err)
		}
		if n := pixelesDistintos(antes, despues); n != 0 {
			t.Errorf("%s: el aplanado difiere en %d píxeles de lo que se veía", c.nombre, n)
		}
	}
}
