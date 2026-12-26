// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// campoParaRedibujar es una página con un solo campo (objeto 4) en un
// formulario con /NeedAppearances, y `fuente` como /F1 de su /DR (objeto 5).
// El campo es de texto si `widget` no dice otra cosa con /FT.
func campoParaRedibujar(t *testing.T, widget, fuente string) (*lienzo, pdfDict) {
	t.Helper()
	if !strings.Contains(widget, "/FT") {
		widget = "/FT /Tx " + widget
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R] /NeedAppearances true /DR << /Font << /F1 5 0 R >> >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 300] /Annots [4 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /F 4 /T (a) ` + widget + ` >>`,
		fuente,
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	ad, _ := d.resolver(pdfRef{Num: 4}).(pdfDict)
	return &lienzo{d: d, fuentes: map[string]*fuentePDF{}}, ad
}

var reTmTj = regexp.MustCompile(`1 0 0 1 (-?[0-9.]+) (-?[0-9.]+) Tm (\S+) Tj`)

type escrituraCampo struct {
	x, y   float64
	cadena string
}

// redibujar devuelve lo que escribe la apariencia regenerada: el tamaño de
// /Tf, cada Tm con su Tj y la letra de sus recursos.
func redibujar(t *testing.T, l *lienzo, ad pdfDict) (float64, []escrituraCampo, pdfObj) {
	t.Helper()
	st := l.aparienciaRegenerada(ad)
	if st == nil {
		t.Fatal("sin apariencia regenerada")
	}
	dibujo := string(st.Raw)
	m := reTf.FindStringSubmatch(dibujo)
	if m == nil {
		t.Fatalf("sin Tf:\n%s", dibujo)
	}
	tam, _ := strconv.ParseFloat(m[1], 64)
	hallados := reTmTj.FindAllStringSubmatch(dibujo, -1)
	out := make([]escrituraCampo, 0, len(hallados))
	for _, e := range hallados {
		x, _ := strconv.ParseFloat(e[1], 64)
		y, _ := strconv.ParseFloat(e[2], 64)
		out = append(out, escrituraCampo{x, y, e[3]})
	}
	rec, _ := st.Dict["Resources"].(pdfDict)
	fuentes, _ := rec["Font"].(pdfDict)
	return tam, out, fuentes["SytueCampoF"]
}

func casiIgual(a, b float64) bool { return math.Abs(a-b) < 0.01 }

const (
	helveticaDR = `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`
	// courierNewDR es la de bug2055455.pdf de pdf.js: una TrueType sin
	// incrustar con un /Ascent y un /Descent muy separados.
	courierNewDR = `<< /Type /Font /Subtype /TrueType /BaseFont /CourierNew /FirstChar 56 /LastChar 56 /Widths [600] ` +
		`/Encoding /WinAnsiEncoding /FontDescriptor << /Type /FontDescriptor /FontName /CourierNew /Flags 34 ` +
		`/FontBBox [-122 -680 623 1021] /ItalicAngle 0 /Ascent 1021 /Descent -680 /CapHeight 571 /StemV 40 >> >>`
)

// trueTypeDR es una TrueType sin incrustar de 556 de ancho con el ascendente y
// el descendente dados.
func trueTypeDR(asc, desc int) string {
	return fmt.Sprintf(`<< /Type /Font /Subtype /TrueType /BaseFont /Zzz /FirstChar 32 /LastChar 126 /Widths [%s] `+
		`/Encoding /WinAnsiEncoding /FontDescriptor << /Type /FontDescriptor /FontName /Zzz /Flags 32 `+
		`/FontBBox [0 -300 1000 1000] /Ascent %d /Descent %d /ItalicAngle 0 /StemV 80 >> >>`,
		strings.TrimSpace(strings.Repeat("556 ", 95)), asc, desc)
}

// Un campo que se redibuja escribe con la letra que nombra su /DA en el /DR,
// no con la Helvetica, y la centra con su /Ascent y su /Descent. El «8» de
// bug2055455.pdf queda en la base 6,77 de su campo de 18,99 puntos, que es
// donde lo pone PDFium; con la Helvetica salía en 3,74.
//
// VISTO EN ROJO (2026-12-14): sin letraDelDA el recurso es la Helvetica, la
// cadena «(8)» y la base 3,736.
func TestCampoRedibujadoConLaLetraDelDA(t *testing.T) {
	t.Parallel()
	l, ad := campoParaRedibujar(t, `/Rect [20 60 35.307 78.992] /V (8) /Q 1 /DA (/F1 16 Tf 0 g)`, courierNewDR)
	tam, escritas, recurso := redibujar(t, l, ad)
	if ref, ok := recurso.(pdfRef); !ok || ref.Num != 5 {
		t.Errorf("letra del campo = %v; quería la CourierNew del /DR (5 0 R)", recurso)
	}
	if tam != 16 || len(escritas) != 1 {
		t.Fatalf("tam %v, escrituras %v", tam, escritas)
	}
	e := escritas[0]
	// Centrado: (15,307 − 9,6)/2. Base: 18,992/2 − 16·(1021 − 680)/2000.
	if e.cadena != "<38>" || !casiIgual(e.x, 2.8535) || !casiIgual(e.y, 6.768) {
		t.Errorf("escrito %+v; quería <38> en (2,85, 6,77)", e)
	}
	if texto, _ := l.d.TextoPlano(0); strings.TrimSpace(texto) != "8" {
		t.Errorf("texto de la página %q, quería «8»", texto)
	}
}

// Sin la letra en el /DR, o con una que no tiene lo que hay que escribir, se
// sigue escribiendo con la Helvetica.
func TestCampoRedibujadoSinLetraDelDA(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ nombre, widget, fuente string }{
		{"no está en el /DR", `/Rect [10 10 190 30] /V (abc) /DA (/Zz 10 Tf 0 g)`, helveticaDR},
		{
			"no tiene la letra", `/Rect [10 10 190 30] /V (abc) /DA (/F1 10 Tf 0 g)`,
			strings.Replace(courierNewDR, "/BaseFont /CourierNew", "/BaseFont /ABCDEF+CourierNew", 1),
		},
		{
			"compuesta", `/Rect [10 10 190 30] /V (abc) /DA (/F1 10 Tf 0 g)`,
			`<< /Type /Font /Subtype /Type0 /BaseFont /ArialMT /Encoding /Identity-H /DescendantFonts [<< /Type /Font ` +
				`/Subtype /CIDFontType2 /BaseFont /ArialMT /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> >>] >>`,
		},
	} {
		l, ad := campoParaRedibujar(t, c.widget, c.fuente)
		_, escritas, recurso := redibujar(t, l, ad)
		dict, _ := recurso.(pdfDict)
		if dict["BaseFont"] != pdfName("Helvetica") || len(escritas) != 1 || escritas[0].cadena != "(abc)" {
			t.Errorf("%s: letra %v, escrito %v; quería «(abc)» en Helvetica", c.nombre, recurso, escritas)
		}
	}
}

// El tamaño automático es el mayor de los pasos de PDFium con el que la línea
// cabe: en campos de 12, 16, 20, 30, 50 y 100 puntos de alto, una «H» en
// Helvetica sale a 8, 10, 14, 20, 40 y 80, y en Courier a 9, 12, 14, 25, 45 y
// 90. La base, a alto/2 − tam·(A + D)/2000.
//
// VISTO EN ROJO (2026-12-14): con min(alto·0,66; 14) salían 7,92, 10,56, 13,2,
// 14, 14 y 14.
func TestTamanoAutomaticoPorPasos(t *testing.T) {
	t.Parallel()
	courier := `<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>`
	for _, c := range []struct {
		fuente string
		alto   float64
		tam    float64
		suma   float64 // ascendente + descendente
	}{
		{helveticaDR, 12, 8, 720},
		{helveticaDR, 16, 10, 720},
		{helveticaDR, 20, 14, 720},
		{helveticaDR, 30, 20, 720},
		{helveticaDR, 50, 40, 720},
		{helveticaDR, 100, 80, 720},
		{courier, 12, 9, 552},
		{courier, 16, 12, 552},
		{courier, 20, 14, 552},
		{courier, 30, 25, 552},
		{courier, 50, 45, 552},
		{courier, 100, 90, 552},
	} {
		w := fmt.Sprintf(`/Rect [10 10 390 %v] /V (H) /DA (/F1 0 Tf 0 g)`, 10+c.alto)
		l, ad := campoParaRedibujar(t, w, c.fuente)
		tam, escritas, _ := redibujar(t, l, ad)
		if tam != c.tam || len(escritas) != 1 || !casiIgual(escritas[0].y, c.alto/2-tam*c.suma/2000) {
			t.Errorf("alto %v: tam %v %v; quería %v", c.alto, tam, escritas, c.tam)
		}
	}
	// Un texto largo baja hasta que cabe a lo ancho: 30 «H» en 98 puntos, a 4.
	l, ad := campoParaRedibujar(t, `/Rect [10 10 110 110] /V (`+strings.Repeat("H", 30)+`) /DA (/F1 0 Tf 0 g)`, helveticaDR)
	if tam, _, _ := redibujar(t, l, ad); tam != 4 {
		t.Errorf("texto largo a %v, quería 4", tam)
	}
}

// En un campo de varias líneas la primera base queda a un ascendente del borde
// de arriba y cada línea baja ascendente − descendente; el retorno de carro
// solo, el salto de línea de los formularios, también parte. Con /Ascent 1000
// y /Descent −100, a 10 puntos en 60 de alto: bases 49 y 38, como en PDFium.
//
// VISTO EN ROJO (2026-12-14): «HHH\rHHH» salía en una línea, a 48.
func TestVariasLineasComoPDFium(t *testing.T) {
	t.Parallel()
	l, ad := campoParaRedibujar(t, `/Rect [10 10 190 70] /Ff 4096 /V (HHH\rHHH) /DA (/F1 10 Tf 0 g)`, trueTypeDR(1000, -100))
	_, escritas, _ := redibujar(t, l, ad)
	if len(escritas) != 2 || !casiIgual(escritas[0].y, 49) || !casiIgual(escritas[1].y, 38) || escritas[0].x != 1 {
		t.Errorf("escrito %+v; quería dos líneas en x = 1, y = 49 y 38", escritas)
	}
	// Automático: el mayor paso hasta 12 con el que caben las líneas. Seis en
	// 58 puntos con Helvetica (1170 de alto de línea), a 8.
	l, ad = campoParaRedibujar(t, `/Rect [10 10 210 70] /Ff 4096 /V (H\rH\rH\rH\rH\rH) /DA (/F1 0 Tf 0 g)`, helveticaDR)
	if tam, escritas, _ := redibujar(t, l, ad); tam != 8 || len(escritas) != 6 {
		t.Errorf("seis líneas a %v (%d escritas), quería 8", tam, len(escritas))
	}
	l, ad = campoParaRedibujar(t, `/Rect [10 10 210 70] /Ff 4096 /V (H) /DA (/F1 0 Tf 0 g)`, helveticaDR)
	if tam, _, _ := redibujar(t, l, ad); tam != 12 {
		t.Errorf("una línea a %v, quería el tope, 12", tam)
	}
}

// El aire hasta el borde es el grosor del borde, 1 si no lo dice, y el doble
// biselado o hundido; las casillas de un peine reparten el ancho sin él.
//
// VISTO EN ROJO (2026-12-14): con margenCampo, todos en x = 2 y la primera
// casilla del peine en 14,39.
func TestMargenDelBordeComoPDFium(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		extra string
		x     float64
	}{
		{"", 1},
		{"/BS << /W 0 >>", 0},
		{"/BS << /W 3 >>", 3},
		{"/BS << /W 3 /S /B >>", 6},
		{"/BS << /W 2 /S /I >>", 4},
	} {
		l, ad := campoParaRedibujar(t, `/Rect [10 10 190 40] /V (HHH) /DA (/F1 10 Tf 0 g) `+c.extra, helveticaDR)
		if _, escritas, _ := redibujar(t, l, ad); len(escritas) != 1 || escritas[0].x != c.x {
			t.Errorf("%q: escrito %+v, quería x = %v", c.extra, escritas, c.x)
		}
	}
	// Peine de 5 en 180: casillas de 35,6 desde x = 1; la «H» mide 7,22.
	l, ad := campoParaRedibujar(t, `/Rect [10 10 190 30] /Ff 16777216 /MaxLen 5 /V (HH) /DA (/F1 10 Tf 0 g)`, helveticaDR)
	_, escritas, _ := redibujar(t, l, ad)
	if len(escritas) != 2 || !casiIgual(escritas[0].x, 15.19) || !casiIgual(escritas[1].x, 50.79) || !casiIgual(escritas[0].y, 6.4) {
		t.Errorf("peine %+v; quería x = 15,19 y 50,79 en y = 6,4", escritas)
	}
}

// El descendente cuenta siempre hacia abajo y, sin /Ascent, valen los de la
// letra estándar: así lo mide PDFium (base 70 con /Descent 200 y con −200).
func TestMetricasVerticalesDelDA(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		fuente    string
		asc, desc float64
	}{
		{trueTypeDR(800, 200), 800, -200},
		{trueTypeDR(800, -200), 800, -200},
		{courierNewDR, 1021, -680},
		{helveticaDR, 945, -225},
		{`<< /Type /Font /Subtype /Type1 /BaseFont /Times-Bold >>`, 890, -248},
		{`<< /Type /Font /Subtype /Type1 /BaseFont /Arial,BoldItalic >>`, 962, -225},
		{`<< /Type /Font /Subtype /Type1 /BaseFont /Helv >>`, 872, -255},
	} {
		l, _ := campoParaRedibujar(t, `/Rect [0 0 10 10]`, c.fuente)
		fd, _ := l.d.resolver(pdfRef{Num: 5}).(pdfDict)
		base, _ := fd["BaseFont"].(pdfName)
		if a, d := l.metricasVerticales(fd, string(base)); a != c.asc || d != c.desc {
			t.Errorf("%s: %v %v, quería %v %v", c.fuente[:60], a, d, c.asc, c.desc)
		}
	}
}

// El rótulo de un botón va centrado, también si no cabe: «Reset all but a» a
// 12 puntos mide 76,7 y en un botón de 70 empieza en −3,35, como en PDFium.
//
// VISTO EN ROJO (2026-12-14): iba a la izquierda, en x = 1.
func TestRotuloDeBotonCentrado(t *testing.T) {
	t.Parallel()
	l, ad := campoParaRedibujar(t, `/FT /Btn /Ff 65536 /Rect [20 140 90 170] /MK << /CA (Reset all but a) >> /DA (/F1 12 Tf 0 g)`, helveticaDR)
	_, escritas, _ := redibujar(t, l, ad)
	ancho := anchoHelveticaEnEm("Reset all but a") * 12
	if len(escritas) != 1 || !casiIgual(escritas[0].x, (70-ancho)/2) {
		t.Errorf("rótulo %+v; quería x = %.3f", escritas, (70-ancho)/2)
	}
}
