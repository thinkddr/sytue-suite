// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// paginaACensurar arma una página de 200×200 con el contenido y los recursos
// dados; `objs` se numeran a partir del 5.
func paginaACensurar(t *testing.T, contenido, recursos string, objs ...string) *PDFDoc {
	t.Helper()
	todos := append([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << " + recursos + " >> >>",
		flujoDePrueba("", contenido),
	}, objs...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(todos)+1), todos))
}

// operandosDe devuelve, del contenido de la página 0 de `salida`, el último
// operando de cada aparición del operador `op`.
func operandosDe(t *testing.T, salida []byte, op string) []pdfObj {
	t.Helper()
	d := reabrir(t, salida)
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	c, err := d.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	var out []pdfObj
	var pila []pdfObj
	lx := &pdfLexer{buf: c}
	for {
		lx.saltarEspacios()
		if lx.pos >= len(lx.buf) {
			return out
		}
		if empiezaObjeto(lx.buf[lx.pos]) {
			o, err := d.parsearObjeto(lx)
			if err != nil {
				t.Fatalf("contenido ilegible: %v en %q", err, c)
			}
			pila = append(pila, o)
			continue
		}
		if o := lx.operador(); o == op && len(pila) > 0 {
			out = append(out, pila[len(pila)-1])
		} else if o == "" {
			lx.pos++
		}
		pila = pila[:0]
	}
}

// tjEscrito resume un operando de TJ: cada cadena en hexadecimal y cada ajuste
// redondeado, para compararlo con lo esperado.
func tjEscrito(o pdfObj) string {
	arr, _ := o.(pdfArray)
	partes := make([]string, 0, len(arr))
	for _, e := range arr {
		switch v := e.(type) {
		case pdfString:
			partes = append(partes, fmt.Sprintf("<%x>", []byte(v)))
		default:
			partes = append(partes, fmt.Sprint(math.Round(comoReal(v))))
		}
	}
	return strings.Join(partes, " ")
}

func censurar(t *testing.T, d *PDFDoc, zonas ...AreaRedaccion) []byte {
	t.Helper()
	salida, err := RedactarPDF(d, zonas)
	if err != nil {
		t.Fatal(err)
	}
	return salida
}

// Se quitan las letras de la zona y no la cadena entera, como Acrobat y Foxit:
// censurar «Juan Perez» en una línea escrita con un solo Tj se llevaba también
// «Nombre:» y «, DNI 123». Lo quitado deja un ajuste de su mismo avance —5058
// milésimas en la Helvetica, que no trae /Widths y se mide con sus métricas—, y
// lo que sigue se queda donde estaba.
func TestCensurarQuitaSoloLasLetrasDeLaZona(t *testing.T) {
	t.Parallel()
	d := paginaACensurar(t, "BT /F1 12 Tf 50 100 Td (Nombre: Juan Perez, DNI 123) Tj ET",
		"/Font << /F1 5 0 R >>", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	// «Juan» empieza en x = 99,344 y «Perez» acaba en 160,04.
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 100, Y1: 95, X2: 160, Y2: 112})
	tj := operandosDe(t, salida, "TJ")
	quiero := fmt.Sprintf("<%x> -5058 <%x>", "Nombre: ", ", DNI 123")
	if len(tj) != 1 || tjEscrito(tj[0]) != quiero {
		t.Fatalf("TJ = %v; quería [%s]", tj, quiero)
	}
}

// En una compuesta los códigos son de dos bytes y los anchos van en /W: antes
// no se medía, y censurar una letra se llevaba la cadena entera y todo lo que
// la seguía en la línea.
func TestCensurarLetrasDeUnaCompuesta(t *testing.T) {
	t.Parallel()
	d := paginaACensurar(t, "BT /F2 10 Tf 10 50 Td <0001000200030004> Tj ET",
		"/Font << /F2 5 0 R >>",
		"<< /Type /Font /Subtype /Type0 /BaseFont /Prueba /Encoding /Identity-H /DescendantFonts [6 0 R] >>",
		"<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Prueba "+
			"/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /W [1 [500 500 500 500]] >>")
	// Las letras van en x = 10, 15, 20 y 25; la zona toca solo la segunda.
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 16.5, Y1: 45, X2: 18.5, Y2: 60})
	tj := operandosDe(t, salida, "TJ")
	if len(tj) != 1 || tjEscrito(tj[0]) != "<0001> -500 <00030004>" {
		t.Fatalf("TJ = %v; quería [<0001> -500 <00030004>]", tj)
	}
}

// La tinta de una letra puede salirse de su avance: una fuente sin incrustar
// que declara 0,3 em para la «W» y una sustituta que la dibuja de casi uno. Su
// dibujo caía debajo del recuadro y la letra se quedaba en el fichero; ahora
// cuenta lo que pinta (pdf.js, pattern_text_non_embedded_font.pdf).
func TestCensurarLaLetraCuyaTintaEntraEnLaZona(t *testing.T) {
	t.Parallel()
	d := paginaACensurar(t, "BT /F1 80 Tf 20 100 Td (WWW) Tj ET", "/Font << /F1 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 87 /LastChar 87 /Widths [300] >>")
	// Avances: 20-44, 44-68 y 68-92. La zona no toca ninguno, pero sí la tinta
	// de la segunda y la tercera, que llega a 119 y a 143.
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 100, Y1: 110, X2: 110, Y2: 120})
	tj := operandosDe(t, salida, "TJ")
	if len(tj) != 1 || tjEscrito(tj[0]) != "<57> -600" {
		t.Fatalf("TJ = %v; quería [<57> -600]", tj)
	}
}

// Un tipo 3 no mide un em: sus glifos son lo que diga su /FontMatrix. Con
// cuerpo 1 y una matriz de 0,01, el cuadrado de 700 unidades mide 7 puntos y la
// altura de un texto normal, menos de uno; la zona sobre la mitad de arriba del
// segundo no lo quitaba (pdf.js, issue5896.pdf).
func TestCensurarTipo3PorSuCaja(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConType3(t, "BT /F3 1 Tf 10 20 Td (AA) Tj ET", "[0.01 0 0 0.01 0 0]", ""))
	// Glifos en x = 10-17 y 20-27, de y = 20 a 27.
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 21, Y1: 24, X2: 26, Y2: 26})
	tj := operandosDe(t, salida, "TJ")
	if len(tj) != 1 || tjEscrito(tj[0]) != "<41> -10000" {
		t.Fatalf("TJ = %v; quería [<41> -10000]", tj)
	}
}

// Cada glifo de un tipo 3 puede declarar su caja con «d1», y es la que vale
// cuando la /FontBBox no dice nada útil: aquí [0 0 1 1] para glifos de cien
// unidades. El rabo del segundo glifo baja hasta la zona; su avance, no (pdf.js,
// issue14999_reduced.pdf, donde PDFium sacaba la «p» de debajo del recuadro).
func TestCensurarTipo3PorLaCajaDeCadaGlifo(t *testing.T) {
	t.Parallel()
	glifo := "100 0 0 -60 80 70 d1 0 -60 80 130 re f"
	d := paginaACensurar(t, "BT /F3 10 Tf 20 100 Td (AA) Tj ET", "/Font << /F3 5 0 R >>",
		"<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1 1] /FontMatrix [0.01 0 0 0.01 0 0] /CharProcs 6 0 R "+
			"/Encoding << /Differences [65 /a] >> /FirstChar 65 /LastChar 65 /Widths [100] >>",
		"<< /a 7 0 R >>", flujoDePrueba("", glifo))
	// Glifos en x = 20-28 y 30-38, de y = 94 a 107; la línea, de 97,5 a 109.
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 31, Y1: 95, X2: 37, Y2: 96.5})
	tj := operandosDe(t, salida, "TJ")
	if len(tj) != 1 || tjEscrito(tj[0]) != "<41> -1000" {
		t.Fatalf("TJ = %v; quería [<41> -1000]", tj)
	}
}

// En escritura vertical las letras bajan: la cadena se daba por larga hasta el
// borde del papel HACIA LA DERECHA, y una zona por debajo del origen no tocaba
// nada (pdf.js, vertical_rotated_fallback_glyphs.pdf).
func TestCensurarLetrasEnVertical(t *testing.T) {
	t.Parallel()
	d := paginaACensurar(t, "BT /F2 20 Tf 100 180 Td <000100020003> Tj ET",
		"/Font << /F2 5 0 R >>",
		"<< /Type /Font /Subtype /Type0 /BaseFont /Prueba /Encoding /Identity-V /DescendantFonts [6 0 R] >>",
		"<< /Type /Font /Subtype /CIDFontType0 /BaseFont /Prueba "+
			"/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW 1000 >>")
	// Los orígenes bajan de 20 en 20: y = 180, 160 y 140, y cada glifo se pinta
	// 0,88 em por debajo del suyo. La zona toca solo el tercero.
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 95, Y1: 118, X2: 105, Y2: 130})
	tj := operandosDe(t, salida, "TJ")
	if len(tj) != 1 || tjEscrito(tj[0]) != "<00010002> 1000" {
		t.Fatalf("TJ = %v; quería [<00010002> 1000]", tj)
	}
}

// Una CMap de codificación que da los CID con `bfchar` —que es de /ToUnicode—
// se lee, como pdf.js, pero PDFium no la usa y mide la cadena con otras
// anchuras: lo que aquí cae fuera de la zona allí cae dentro. Con ella no se
// mide letra a letra: la cadena se quita entera (pdf.js, bug920426.pdf).
func TestCensurarCMapConBfcharQuitaLaCadenaEntera(t *testing.T) {
	t.Parallel()
	cmap := "/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n" +
		"1 begincodespacerange <0000> <FFFF> endcodespacerange\n" +
		"2 beginbfchar <0041> <0024> <0042> <0025> endbfchar\nendcmap end end"
	d := paginaACensurar(t, "BT /F2 10 Tf 10 50 Td <00410042> Tj ET",
		"/Font << /F2 5 0 R >>",
		"<< /Type /Font /Subtype /Type0 /BaseFont /Prueba /Encoding 7 0 R /DescendantFonts [6 0 R] >>",
		"<< /Type /Font /Subtype /CIDFontType2 /BaseFont /Prueba "+
			"/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW 500 >>",
		flujoDePrueba("/Type /CMap", cmap))
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 16, Y1: 45, X2: 19, Y2: 60})
	if tj, tjs := operandosDe(t, salida, "TJ"), operandosDe(t, salida, "Tj"); len(tj)+len(tjs) != 0 {
		t.Fatalf("queda texto: TJ %v, Tj %v", tj, tjs)
	}
}

// Un texto en modo recorte (7 Tr) que se queda sin letras deja de recortar, y
// lo que el recorte tapaba —aquí, un rojo que llena la página— se pinta entero
// en PDFium y en Poppler (pdf.js, recursiveCompositGlyf.pdf, que salía roja).
// Lo que recortaban eran las letras quitadas: el recorte que queda es el vacío.
func TestCensurarTextoQueRecortaDejaElRecorteVacio(t *testing.T) {
	t.Parallel()
	d := paginaACensurar(t, "q BT /F1 60 Tf 7 Tr 20 100 Td (AB) Tj ET 1 0 0 rg 0 0 200 200 re f Q",
		"/Font << /F1 5 0 R >>", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 10, Y1: 90, X2: 110, Y2: 160})
	for i, x := range []*PDFDoc{d, reabrir(t, salida)} {
		img, err := x.RenderizarPaginaRGBA(0, OpcionesRender{})
		if err != nil {
			t.Fatal(err)
		}
		if c := img.RGBAAt(180, img.Bounds().Dy()-20); c.R != 255 || c.G != 255 {
			t.Errorf("documento %d: lejos de las letras se pinta %v; quería blanco", i, c)
		}
	}
}

// Un color fijado en mitad de un trazado («re rg f») se guarda aparte y se
// vuelve a escribir delante del trazado recortado. Iba pegado a él —«255 0 0
// rg0 0 60 800 re»—, el visor leía el operador «rg0», que no existe, y la
// página roja salía negra (pdf.js, filled-background.pdf).
func TestCensurarConColorEnMitadDelTrazado(t *testing.T) {
	t.Parallel()
	d := paginaACensurar(t, "0 0 200 200 re 1 0 0 rg f", "")
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 80, Y1: 80, X2: 120, Y2: 120})
	img, err := reabrir(t, salida).RenderizarPaginaRGBA(0, OpcionesRender{})
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(20, 20); c.R != 255 || c.G != 0 {
		t.Errorf("fuera de la zona se pinta %v; quería rojo", c)
	}
}

// La fuente es parte del estado gráfico: «Q» devuelve la de antes de su «q», y
// «gs» con /Font la fija sin «Tf». Medir con otra lleva las letras quitadas a
// otro sitio.
func TestCensurarMideConLaFuenteDelEstadoGrafico(t *testing.T) {
	t.Parallel()
	linea := "BT 50 100 Td (Nombre: Juan Perez, DNI 123) Tj ET"
	helvetica := "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"
	for nombre, caso := range map[string]struct{ contenido, recursos string }{
		"Q": {
			"BT /F1 12 Tf ET q BT /F2 40 Tf ET Q " + linea,
			"/Font << /F1 5 0 R /F2 6 0 R >>",
		},
		"gs": {
			"/G1 gs " + linea,
			"/Font << /F1 5 0 R >> /ExtGState << /G1 << /Font [5 0 R 12] >> >>",
		},
	} {
		d := paginaACensurar(t, caso.contenido, caso.recursos, helvetica,
			"<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>")
		salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 100, Y1: 95, X2: 160, Y2: 112})
		tj := operandosDe(t, salida, "TJ")
		quiero := fmt.Sprintf("<%x> -5058 <%x>", "Nombre: ", ", DNI 123")
		if len(tj) != 1 || tjEscrito(tj[0]) != quiero {
			t.Errorf("%s: TJ = %v; quería [%s]", nombre, tj, quiero)
		}
	}
}
