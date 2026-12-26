// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// conFuenteDentro es una página que escribe `texto` con una fuente. `cuerpos` son sus ficheros y
// tablas, del objeto 5 en adelante.
func conFuenteDentro(t *testing.T, fuente, texto string, cuerpos ...string) *PDFDoc {
	t.Helper()
	objs := append([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 50] /Contents 4 0 R /Resources << /Font << /F0 << /Type /Font " + fuente + " >> >> >> >>",
		flujoPDF("", []byte("BT /F0 24 Tf 10 15 Td "+texto+" Tj ET")),
	}, cuerpos...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
}

// anchosDeGo son los /Widths de la fuente de prueba entre dos letras.
func anchosDeGo(t *testing.T, desde, hasta rune, mas float64) string {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	var b strings.Builder
	for r := desde; r <= hasta; r++ {
		g, err := cara.GlyphIndex(&buf, r)
		if err != nil {
			t.Fatal(err)
		}
		a, err := cara.GlyphAdvance(&buf, g, fixed.I(1000), font.HintingNone)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%.2f ", float64(a)/64+mas)
	}
	return fmt.Sprintf("/FirstChar %d /LastChar %d /Widths [%s]", desde, hasta, b.String())
}

// casan dice si cada fuente de la primera página trae lo que se usa de ella.
func casan(d *PDFDoc) bool {
	x := nuevasLetrasQueFaltan()
	for _, f := range fuentesDe(d) {
		if !x.casa(d, f) {
			return false
		}
	}
	return true
}

// cffCIDDeCien es cffCIDDePruebaTest con las letras de 100 de ancho.
func cffCIDDeCien(t *testing.T) []byte {
	t.Helper()
	out := cffCIDDePruebaTest()
	i := bytes.LastIndex(out, []byte{139, 20}) // 0 defaultWidthX
	if i < 0 {
		t.Fatal("sin anchura por defecto")
	}
	out[i] = 239
	return out
}

// cmapRota apunta la primera tabla de caracteres fuera de la suya. La fuente se sigue leyendo por
// las demás.
func cmapRota(t *testing.T, ttf []byte) []byte {
	t.Helper()
	out := bytes.Clone(ttf)
	for i := range int(binary.BigEndian.Uint16(out[4:])) {
		if e := out[12+16*i:]; string(e[:4]) == "cmap" {
			donde := binary.BigEndian.Uint32(e[8:])
			binary.BigEndian.PutUint32(out[donde+8:], 1<<20)
			return out
		}
	}
	t.Fatal("sin cmap")
	return nil
}

// Una fuente que va dentro pero no casa se rehace con lo que se está viendo; la que casa no se toca.
func TestRehacerLasFuentesQueNoCasan(t *testing.T) {
	conDirectoriosFuentes(t)
	const (
		winansi    = " /Encoding /WinAnsiEncoding"
		identidad  = "/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >>"
		conLetrasA = "1 beginbfchar\n<01> <0005>\nendbfchar"
	)
	truetype := func(flags int, resto string) string {
		return fmt.Sprintf("/Subtype /TrueType /BaseFont /GoRegular /FontDescriptor << /Type /FontDescriptor /FontName /GoRegular /Flags %d /ItalicAngle 0 /Ascent 900 /Descent -200 /CapHeight 700 /StemV 80 /FontBBox [0 -200 1000 900] /FontFile2 5 0 R >> ", flags) + resto
	}
	type1 := func(fichero string) string {
		return "/Subtype /Type1 /BaseFont /Prueba /FirstChar 65 /LastChar 65 /Widths [700] /FontDescriptor << /Type /FontDescriptor /FontName /Prueba /Flags 4 /ItalicAngle 0 /Ascent 900 /Descent -200 /CapHeight 700 /StemV 80 /FontBBox [0 0 700 700] /" + fichero + " 5 0 R >>"
	}
	compuesta := func(enc, hija string) string {
		return "/Subtype /Type0 /BaseFont /SofiaCID /Encoding " + enc + " /ToUnicode 6 0 R /DescendantFonts [<< /Type /Font " + hija + " /BaseFont /SofiaCID " + identidad +
			" /DW 100 /FontDescriptor << /Type /FontDescriptor /FontName /SofiaCID /Flags 4 /ItalicAngle 0 /Ascent 900 /Descent -200 /CapHeight 700 /StemV 80 /FontBBox [0 0 700 700] /FontFile3 5 0 R >> >>]"
	}
	ttf := flujoPDF(fmt.Sprintf("/Length1 %d", len(goregular.TTF)), goregular.TTF)
	rota := cmapRota(t, goregular.TTF)
	programaT1, len1 := type1DePrueba(t)
	t1 := flujoPDF(fmt.Sprintf("/Length1 %d", len1), programaT1)
	sinCifrar, len1 := type1DePruebaDe(t, codificacionDeLaA, "A", "[0.001 0 0 0.001 0 0]", -1)
	cffCID := flujoPDF("/Subtype /CIDFontType0C", cffCIDDeCien(t))
	unicode := func(codigos string) string {
		return flujoPDF("", []byte("/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n1 begincodespacerange <0000> <FFFF> endcodespacerange\n1 beginbfchar\n<"+codigos+"> <0041>\nendbfchar\nendcmap end end"))
	}
	normal := anchosDeGo(t, 'A', 'C', 0) + winansi
	for _, caso := range []struct {
		nombre, fuente, texto string
		casa                  bool
		cuerpos               []string
	}{
		{"la que casa", truetype(32, normal), "(ABC)", true, []string{ttf}},
		{"casi un punto de más es el redondeo", truetype(32, anchosDeGo(t, 'A', 'C', 0.9)+winansi), "(ABC)", true, []string{ttf}},
		{"más de uno, no", truetype(32, anchosDeGo(t, 'A', 'C', 1.1)+winansi), "(ABC)", false, []string{ttf}},
		{"mide distinto de lo que dice el PDF", truetype(32, anchosDeGo(t, 'A', 'C', 40)+winansi), "(ABC)", false, []string{ttf}},
		{"mide distinto, pero no se usa", truetype(32, "/FirstChar 65 /LastChar 67 /Widths [667 9 9]"+winansi), "(A)", true, []string{ttf}},
		{"sin decir con qué tabla se lee", truetype(32, anchosDeGo(t, 'A', 'C', 0)), "(ABC)", false, []string{ttf}},
		{"de símbolos, pero con tabla", truetype(4, normal), "(ABC)", false, []string{ttf}},
		{"un nombre de letra que no dice nada", truetype(32, anchosDeGo(t, 'A', 'C', 0)+" /Encoding << /BaseEncoding /WinAnsiEncoding /Differences [70 /g70] >>"), "(ABC)", false, []string{ttf}},
		{"la tabla de caracteres rota", truetype(32, normal), "(ABC)", false, []string{flujoPDF(fmt.Sprintf("/Length1 %d", len(rota)), rota)}},
		{"una TrueType donde van las Type 1", strings.Replace(truetype(32, normal), "FontFile2", "FontFile", 1), "(ABC)", false, []string{ttf}},
		{"Type 1", type1("FontFile"), "(A)", true, []string{t1}},
		{"Type 1 con las letras sin cifrar", type1("FontFile"), "(A)", false, []string{flujoPDF(fmt.Sprintf("/Length1 %d", len1), sinCifrar)}},
		{"compuesta", compuesta("/Identity-H", "/Subtype /CIDFontType0"), "<0005>", true, []string{cffCID, unicode("0005")}},
		{"compuesta de otra clase que su fichero", compuesta("/Identity-H", "/Subtype /CIDFontType2"), "<0005>", false, []string{cffCID, unicode("0005")}},
		{"la letra que falta también se escribe", compuesta("/Identity-H", "/Subtype /CIDFontType0"), "<00000005>", false, []string{cffCID, unicode("0005")}},
		{
			"la tabla de códigos, escrita como la del texto", compuesta("7 0 R", "/Subtype /CIDFontType0"), "<01>", false,
			[]string{cffCID, unicode("01"), flujoPDF("/Type /CMap /CMapName /Mia /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >>", []byte("begincmap 1 begincodespacerange <00> <FF> endcodespacerange\n"+conLetrasA+"\nendcmap"))},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			d := conFuenteDentro(t, caso.fuente, caso.texto, caso.cuerpos...)
			if suya := casan(d); suya != caso.casa {
				t.Errorf("casa: %v", suya)
			}
			out := archivada(t, d)
			if !casan(out) {
				t.Error("la de la copia no casa")
			}
			nombre, _ := fuentesDe(out)["F0"]["BaseFont"].(pdfName)
			if strings.HasPrefix(string(nombre), etiquetaDeCompletada) == caso.casa {
				t.Errorf("la copia lleva %s", nombre)
			}
			if inf := out.ComprobarArchivo(); !inf.CumplePDFA {
				t.Errorf("no cumple: %+v", inf.Problemas)
			}
		})
	}
}

// La colección de letras de la fuente es la de la tabla que la lee.
func TestArchivarUnaTablaDeAdobe(t *testing.T) {
	conDirectoriosFuentes(t)
	const fuente = "/Subtype /Type0 /BaseFont /SofiaCID /Encoding /%s /DescendantFonts [<< /Type /Font /Subtype /CIDFontType0 /BaseFont /SofiaCID /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> " +
		"/DW 500 /FontDescriptor << /Type /FontDescriptor /FontName /SofiaCID /Flags 32 /FontFile3 5 0 R >> >>]"
	out := archivada(t, conFuenteDentro(t, fmt.Sprintf(fuente, "UniGB-UCS2-H"), "<00410042>", flujoPDF("/Subtype /CIDFontType0C", cffCIDDeCien(t))))
	f := fuentesDe(out)["F0"]
	hijas, _ := out.resolver(f["DescendantFonts"]).(pdfArray)
	hija, _ := out.resolver(hijas[0]).(pdfDict)
	coleccion, _ := out.resolver(hija["CIDSystemInfo"]).(pdfDict)
	if f["Encoding"] != pdfName("UniGB-UCS2-H") || string(coleccion["Ordering"].(pdfString)) != "GB1" {
		t.Errorf("tabla %v, colección %v", f["Encoding"], coleccion)
	}
}

// Lo que en una fuente se entiende sin decirlo, en la copia va dicho.
func TestArchivarLoQueUnaFuenteNoDice(t *testing.T) {
	conDirectoriosFuentes(t)
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	gid := gidDe(t, cara, 'A')
	var ancho float64
	if _, err := fmt.Sscanf(anchosDeGo(t, 'A', 'A', 0), "/FirstChar 65 /LastChar 65 /Widths [%f ]", &ancho); err != nil {
		t.Fatal(err)
	}
	d := conFuenteDentro(t, fmt.Sprintf("/Subtype /Type0 /BaseFont /GoRegular /Encoding /Identity-H /ToUnicode 6 0 R /DescendantFonts [<< /Subtype /CIDFontType2 /BaseFont /GoRegular /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> "+
		"/DW %.2f /FontDescriptor << /Type /FontDescriptor /FontName /GoRegular /Flags 4 /FontFile2 5 0 R >> >>]", ancho), fmt.Sprintf("<%04x>", gid),
		flujoPDF(fmt.Sprintf("/Length1 %d", len(goregular.TTF)), goregular.TTF),
		flujoPDF("", fmt.Appendf(nil, "1 begincodespacerange <0000> <FFFF> endcodespacerange 1 beginbfchar <%04x> <0041> endbfchar", gid)))
	if !casan(d) {
		t.Fatal("la fuente ya no casaba")
	}
	out := archivada(t, d)
	hijas, _ := out.resolver(fuentesDe(out)["F0"]["DescendantFonts"]).(pdfArray)
	hija, _ := out.resolver(hijas[0]).(pdfDict)
	if hija["Type"] != pdfName("Font") || hija["CIDToGIDMap"] != pdfName("Identity") || hija["BaseFont"] != pdfName("GoRegular") {
		t.Errorf("la fuente queda %v", hija)
	}
}
