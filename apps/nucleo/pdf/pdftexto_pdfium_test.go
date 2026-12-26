// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

// textoPlanoDe abre el PDF y devuelve el texto de su primera página.
func textoPlanoDe(t *testing.T, datos []byte) string {
	t.Helper()
	d, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	txt, err := d.TextoPlano(0)
	if err != nil {
		t.Fatalf("TextoPlano: %v", err)
	}
	return strings.TrimSpace(txt)
}

// conCmapMac deja la `cmap` de Go Regular en una sola subtabla (1,0), la de
// Macintosh Roman, como una TrueType simbólica hecha en un Mac.
func conCmapMac(t *testing.T) []byte {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	ttf, ok := reescribirCmapUnicodeTTF(goregular.TTF, map[uint16]uint16{'a': uint16(gidDe(t, cara, 'a'))})
	if !ok {
		t.Fatal("no se pudo rehacer la cmap")
	}
	cmap := datosTablaSfnt(ttf, "cmap")
	i := bytes.Index(ttf, cmap)
	if len(cmap) < 12 || binary.BigEndian.Uint16(cmap[2:]) != 1 {
		t.Fatal("la cmap rehecha no es una sola subtabla")
	}
	binary.BigEndian.PutUint16(ttf[i+4:], 1) // plataforma Macintosh
	binary.BigEndian.PutUint16(ttf[i+6:], 0) // Roman
	return ttf
}

// pdfTrueTypeIncrustada escribe «\210\216» con una TrueType simple incrustada.
func pdfTrueTypeIncrustada(t *testing.T, flags int, encoding string, programa []byte) []byte {
	t.Helper()
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Simbolica ` + encoding +
		` /FirstChar 32 /LastChar 255 /Widths [` + strings.Repeat("500 ", 224) + `] /FontDescriptor 6 0 R >>`
	desc := fmt.Sprintf(`<< /Type /FontDescriptor /FontName /ABCDEF+Simbolica /Flags %d /FontBBox [0 -200 1000 900] `+
		`/ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 7 0 R >>`, flags)
	return pdfConContenido(t, `BT /F1 20 Tf 10 50 Td (\210\216) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`,
		fuente, desc, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa))
}

// Una TrueType simbólica incrustada sin /Encoding y con la subtabla (1,0) de
// Macintosh lee los códigos altos en Mac Roman: «\210\216» es «àé», como en
// PDFium. issue2017r.pdf de pdf.js daba «ˆŽ» con la WinAnsi. La que no es
// simbólica, la que solo trae (3,0), la que declara su /Encoding y la que trae
// también la (3,1) de Unicode, como Go Regular, siguen con la WinAnsi: esa
// tabla dice qué letra es cada glifo, y la Arial de issue15910.pdf, que numera
// su (1,0) con los códigos de WinAnsi, daba «Allg‰u» como PDFium.
//
// VISTO EN ROJO (2026-12-20): sin la rama de simbolicaConCmapMac en
// aplicarBase sale «ˆŽ»; sin el Flags&4, la no simbólica sale «àé»; sin el
// !cmapConSubtabla(cmap, 3, 1), Go Regular también.
func TestTrueTypeSimbolicaConCmapMacLeeMacRoman(t *testing.T) {
	t.Parallel()
	mac := conCmapMac(t)
	for _, c := range []struct {
		nombre, encoding string
		flags            int
		programa         []byte
		quiero           string
	}{
		{"simbólica con (1,0)", "", 4, mac, "àé"},
		{"no simbólica", "", 32, mac, "ˆŽ"},
		{"solo (3,0)", "", 4, comoSimbolica(t, 'a', 'a'), "ˆŽ"},
		{"(1,0) y (3,1)", "", 4, goregular.TTF, "ˆŽ"},
		{"con /Encoding", "/Encoding /WinAnsiEncoding", 4, mac, "ˆŽ"},
	} {
		if got := textoPlanoDe(t, pdfTrueTypeIncrustada(t, c.flags, c.encoding, c.programa)); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.nombre, got, c.quiero)
		}
	}
}

// En una Type3, PDFium no lee los nombres de /Differences que solo son de la
// ZapfDingbats («a192»): el código queda como Latin-1. french_diacritics.pdf
// los usa para dibujos de letras acentuadas y salía «➚➛» en vez de «ÀÁ». Un
// nombre de verdad («eacute») sí cuenta, y una letra imprimible que se
// convierte en un signo de más allá de U+2000 («bullet» en la «B») también se
// queda en su letra.
//
// VISTO EN ROJO (2026-12-20): sin nombreDeDibujoType3 sale «➚➪❆•€é»; sin
// el sub != "Type3", la Helvetica da «À».
func TestType3IgnoraNombresDeDibujo(t *testing.T) {
	t.Parallel()
	glifo := "500 0 d0 0 0 400 400 re f"
	fuente := `<< /Type /Font /Subtype /Type3 /FontBBox [0 0 500 500] /FontMatrix [0.001 0 0 0.001 0 0] ` +
		`/CharProcs << /x 6 0 R >> /Encoding << /Differences [65 /a65 66 /bullet 128 /Euro 192 /a192 /a193 200 /eacute] >> ` +
		`/FirstChar 32 /LastChar 255 /Widths [` + strings.Repeat("500 ", 224) + `] >>`
	datos := pdfConContenido(t, `BT /F1 20 Tf 10 50 Td (\300\301AB\200\310) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`,
		fuente, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(glifo), glifo))
	if got := textoPlanoDe(t, datos); got != "ÀÁAB€é" {
		t.Errorf("Type3: %q, quería %q", got, "ÀÁAB€é")
	}

	helvetica := `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding << /Differences [192 /a192] >> >>`
	datos = pdfConContenido(t, `BT /F1 20 Tf 10 50 Td (\300) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, helvetica)
	if got := textoPlanoDe(t, datos); got != "➚" {
		t.Errorf("Helvetica: %q, quería %q", got, "➚")
	}
}

// pdfCompuestaCoreana escribe tres CID de Adobe-Korea1 con una Identity-H sin
// incrustar, con el /CIDSystemInfo y la /ToUnicode que se den.
func pdfCompuestaCoreana(t *testing.T, registro, orden, tounicode string) []byte {
	t.Helper()
	tu := ""
	if tounicode != "" {
		tu = " /ToUnicode 8 0 R"
	}
	objs := []string{
		`<< /Type /Font /Subtype /Type0 /BaseFont /Batang /Encoding /Identity-H /DescendantFonts [6 0 R]` + tu + ` >>`,
		fmt.Sprintf(`<< /Type /Font /Subtype /CIDFontType0 /BaseFont /Batang /CIDSystemInfo << /Registry (%s) /Ordering (%s) /Supplement 0 >> `+
			`/FontDescriptor 7 0 R /DW 1000 >>`, registro, orden),
		`<< /Type /FontDescriptor /FontName /Batang /Flags 6 /FontBBox [0 -120 1000 880] /ItalicAngle 0 /Ascent 880 /Descent -120 /CapHeight 700 /StemV 80 >>`,
	}
	if tounicode != "" {
		objs = append(objs, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tounicode), tounicode))
	}
	return pdfConContenido(t, `BT /F1 20 Tf 10 50 Td <0A4B0C20082D> Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, objs...)
}

func toUnicodeConUsecmap(bfchar string) string {
	return "/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n" +
		"/Adobe-Korea1-UCS2 usecmap\n/CMapName /Prueba def\n" +
		"1 begincodespacerange <0000> <FFFF> endcodespacerange\n" + bfchar +
		"endcmap CMapName currentdict /CMap defineresource pop end end"
}

// Una /ToUnicode que hereda con usecmap la Adobe-Korea1-UCS2 da el texto de
// esa colección para los códigos que no dice, y la colección cuenta por su
// /Ordering aunque el /Registry no sea «Adobe»: issue5010.pdf de pdf.js,
// coreano, salía vacío. PDFium lee «인터뷰» en los dos casos.
//
// VISTO EN ROJO (2026-12-20): sin el case "usecmap" de
// interpretarCMapToUnicode los dos primeros casos salen en U+200B; pidiendo
// otra vez el Registry == "Adobe" en coleccionAdobe, el de Unidocs también.
func TestToUnicodeConUsecmapYOrderingSinAdobe(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, registro, orden, tounicode, quiero string
	}{
		{"usecmap", "Foo", "Bar", toUnicodeConUsecmap(""), "인터뷰"},
		{"usecmap y bfchar", "Foo", "Bar", toUnicodeConUsecmap("1 beginbfchar <0A4B> <0041> endbfchar\n"), "A터뷰"},
		{"Ordering sin Adobe", "Unidocs", "Korea1", "", "인터뷰"},
	} {
		if got := textoPlanoDe(t, pdfCompuestaCoreana(t, c.registro, c.orden, c.tounicode)); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.nombre, got, c.quiero)
		}
	}
	got := textoPlanoDe(t, pdfCompuestaCoreana(t, "Foo", "Bar", ""))
	if strings.ContainsFunc(got, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) {
		t.Errorf("sin colección ni usecmap salió coreano: %q", got)
	}
}

// pdfChinaSimple escribe «目录» en GBK y «XY» con una TrueType simple que se
// llama como diga `base`, declarada WinAnsi.
func pdfChinaSimple(t *testing.T, sub, base string, programa []byte) []byte {
	t.Helper()
	fuente := fmt.Sprintf(`<< /Type /Font /Subtype /%s /BaseFont /%s /Encoding /WinAnsiEncoding `+
		`/FirstChar 32 /LastChar 255 /Widths [%s] /FontDescriptor 6 0 R >>`, sub, base, strings.Repeat("278 ", 224))
	desc := `<< /Type /FontDescriptor /FontName /Fuente /Flags 32 /FontBBox [0 -120 1000 880] ` +
		`/ItalicAngle 0 /Ascent 880 /Descent -120 /CapHeight 700 /StemV 80`
	objs := []string{fuente}
	if programa != nil {
		objs = append(objs, desc+` /FontFile2 7 0 R >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa))
	} else {
		objs = append(objs, desc+` >>`)
	}
	return pdfConContenido(t, `BT /F1 20 Tf 10 50 Td <C4BFC2BC> Tj (XY) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, objs...)
}

// Una TrueType simple sin incrustar que se llama 宋体, 黑体, 仿宋, 楷体 o
// 新宋体 en GBK es una fuente china de Windows: PDFium lee su texto en GBK,
// con dos bytes por carácter de ideograma, y no hace caso de /Widths: el
// carácter de dos bytes avanza un cuadratín y el de uno, medio. Es lo que
// traen XiaoBiaoSong.pdf y issue20489.pdf, que daban «Ä¿Â¼». No vale si va
// incrustada, si es Type1, si lleva prefijo de subconjunto o si el nombre es
// latino.
//
// VISTO EN ROJO (2026-12-20): sin chinaSimpleEnGBK todos salen «Ä¿Â¼XY»;
// sin el tienePrograma, la incrustada sale en chino; sin el bucle de
// anchuras de comoCompuestaGBK, la «X» y la «Y» miden un cuadratín.
func TestChinaSimpleSinIncrustarEnGBK(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, sub, base string
		programa          []byte
		chino             bool
	}{
		{"宋体", "TrueType", "#CB#CE#CC#E5", nil, true},
		{"黑体", "TrueType", "#BA#DA#CC#E5", nil, true},
		{"仿宋_GB2312", "TrueType", "#B7#C2#CB#CE_GB2312", nil, true},
		{"宋体,Bold", "TrueType", "#CB#CE#CC#E5,Bold", nil, true},
		{"SimSun", "TrueType", "SimSun", nil, false},
		{"subconjunto", "TrueType", "ABCDEF+#CB#CE#CC#E5", nil, false},
		{"incrustada", "TrueType", "#CB#CE#CC#E5", goregular.TTF, false},
		{"Type1", "Type1", "#CB#CE#CC#E5", nil, false},
	} {
		d, err := LeerPDF(pdfChinaSimple(t, c.sub, c.base, c.programa))
		if err != nil {
			t.Fatal(err)
		}
		txt, _ := d.TextoPlano(0)
		if got := strings.TrimSpace(txt); (got == "目录XY") != c.chino {
			t.Errorf("%s: %q, ¿chino? %v", c.nombre, got, c.chino)
			continue
		}
		if !c.chino {
			continue
		}
		l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}}
		fd, _ := d.resolver(pdfRef{Num: 5}).(pdfDict)
		var anchos []float64
		for _, g := range l.construir(fd).decodificar(pdfString("\xC4\xBF\xC2\xBCXY")) {
			anchos = append(anchos, g.ancho)
		}
		if fmt.Sprint(anchos) != "[1000 1000 500 500]" {
			t.Errorf("%s: anchuras %v, quería [1000 1000 500 500]", c.nombre, anchos)
		}
	}
}

// Los espacios de medio cuadratín de Adobe-Japan1 (231), Adobe-GB1 (7716) y
// Adobe-CNS1 (13648) son U+0020 en PDFium, no el U+2002 de las tablas de
// Adobe, y buscar «a b» no encontraba unas palabras separadas por él. El de
// ancho fijo de Japan1 (8950) sigue en U+2002.
//
// VISTO EN ROJO (2026-12-20): sin espaciosDeMedioAncho los tres primeros
// salen U+2002.
func TestEspaciosDeMedioAnchoAdobe(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		coleccion string
		cid       uint32
		quiero    string
	}{
		{"Adobe-Japan1", 231, " "},
		{"Adobe-GB1", 7716, " "},
		{"Adobe-CNS1", 13648, " "},
		{"Adobe-Japan1", 8950, "\u2002"},
	} {
		if got := textoDeCIDAdobe(c.coleccion, c.cid); got != c.quiero {
			t.Errorf("%s %d: %q, quería %q", c.coleccion, c.cid, got, c.quiero)
		}
	}
}

// tintaCJK pinta una página CJK y da sus píxeles oscuros y la columna del
// primero.
func tintaCJK(t *testing.T, contenido string, fuente []string) (n, x0 int) {
	t.Helper()
	img, err := paginaCJK(t, contenido, fuente).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	x0 = b.Max.X
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.R < 220 || c.G < 220 || c.B < 220 {
				n++
				x0 = min(x0, x)
			}
		}
	}
	return n, x0
}

// Una compuesta CJK sin incrustar pinta también su ASCII con la letra CJK del
// sistema, como PDFium, y el carácter que no llena su anchura del PDF va en
// medio de su hueco. Aquí la «letra CJK» dibuja un punto en la «A»: con la
// Liberation saldría una «A» entera, y sin centrar, el punto pegado al
// principio de su cuadratín, que va de x = 10 a x = 50.
//
// VISTO EN ROJO (2026-12-20): sin el f.cjkSinIncrustar() de dibujarTexto sale
// la «A» de la Liberation (233 píxeles); sin centradoCJK, el punto empieza en
// x = 14.
func TestPNGCompuestaCJKPintaASCIIConLetraCJKCentrada(t *testing.T) {
	fuente := fuenteCJKSinIncrustar("Ryumin-Light", "90ms-RKSJ-H", "Japan1", "")
	const a = "BT /F1 40 Tf 10 10 Td <41> Tj ET"
	punto := ficheroTemporal(t, "punto.ttf", letraQueDibuja(t, map[rune]rune{'A': '.'}))

	conRutasCJK(t, func(string) []string { return nil })
	nA, _ := tintaCJK(t, a, fuente)
	conRutasCJK(t, func(string) []string { return []string{punto} })
	n, x0 := tintaCJK(t, a, fuente)
	if n == 0 || 3*n > nA {
		t.Fatalf("la «A» no salió con la letra CJK: %d píxeles (con la Liberation, %d)", n, nA)
	}
	if x0 < 20 {
		t.Fatalf("el punto empieza en x = %d, no en medio de su cuadratín (de 10 a 50)", x0)
	}
}

// pdfConToUnicode escribe «A», «AB»… en Helvetica, tantas letras como
// caracteres se pidan, con una /ToUnicode que da a cada una el suyo.
func pdfConToUnicode(t *testing.T, cars ...string) []byte {
	t.Helper()
	return pdfMostrandoToUnicode(t, `BT /F1 20 Tf 10 50 Td (`+"ABCDEFGH"[:len(cars)]+`) Tj ET`, cars...)
}

// pdfMostrandoToUnicode es pdfConToUnicode con otro contenido.
func pdfMostrandoToUnicode(t *testing.T, contenido string, cars ...string) []byte {
	t.Helper()
	var pares strings.Builder
	for i, u := range cars {
		fmt.Fprintf(&pares, "<%02X> <%s>\n", 'A'+i, u)
	}
	tu := "/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n" +
		"1 begincodespacerange <00> <FF> endcodespacerange\n" +
		fmt.Sprintf("%d beginbfchar\n%sendbfchar\n", len(cars), pares.String()) +
		"endcmap CMapName currentdict /CMap defineresource pop end end"
	return pdfConContenido(t, contenido, `/Resources << /Font << /F1 5 0 R >> >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 6 0 R >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tu), tu))
}

// El texto extraído lleva en letras las ligaduras latinas y las formas de
// presentación hebreas y árabes, como PDFium: «ﬁ» es «fi», «ﬃ» es «ffi», «ﭏ»
// es «אל» y la palabra árabe en formas de presentación sale en letras y en
// orden de lectura, con la lam-alef «ﻻ» como «لا». Lo demás de
// compatibilidad se queda, como allí: «Ａ», «①», la ligadura armenia «ﬓ» y
// el signo «﬩».
//
// VISTO EN ROJO (2026-12-20): sin sinFormasDePresentacion en textoDePagina
// salen «ﬁﬀﬃ», «ﭏ» y «ﻻﺮﻬﺳ»; con la U+FB29 dentro del rango, «﬩» sale «+».
func TestTextoSinFormasDePresentacion(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre string
		uni    []string
		quiero string
	}{
		{"ligaduras", []string{"FB01", "FB00", "FB03", "0044"}, "fiffffiD"},
		{"hebreo", []string{"FB4F"}, "אל"},
		{"árabe", []string{"FEB3", "FEEC", "FEAE", "FEFB"}, "لارهس"},
		{"se quedan", []string{"FF21", "2460", "FB13", "FB29"}, "Ａ①ﬓ﬩"},
	} {
		if got := textoPlanoDe(t, pdfConToUnicode(t, c.uni...)); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.nombre, got, c.quiero)
		}
	}
}

// pdfCompuestaConToUnicodeAMedias escribe los glifos de «Hola» con el programa
// incrustado como CIDFontType2 Identity y una /ToUnicode que solo dice la «H».
func pdfCompuestaConToUnicodeAMedias(t *testing.T, programa []byte) []byte {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	var cods strings.Builder
	for _, r := range "Hola" {
		fmt.Fprintf(&cods, "%04X", gidDe(t, cara, r))
	}
	tu := "/CIDInit /ProcSet findresource begin 12 dict begin begincmap\n" +
		"1 begincodespacerange <0000> <FFFF> endcodespacerange\n" +
		fmt.Sprintf("1 beginbfchar\n<%s> <0048>\nendbfchar\n", cods.String()[:4]) +
		"endcmap CMapName currentdict /CMap defineresource pop end end"
	return pdfConContenido(t, `BT /F1 20 Tf 10 50 Td <`+cods.String()+`> Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`,
		`<< /Type /Font /Subtype /Type0 /BaseFont /ABCDEF+GoRegular /Encoding /Identity-H `+
			`/DescendantFonts [6 0 R] /ToUnicode 9 0 R >>`,
		`<< /Type /Font /Subtype /CIDFontType2 /BaseFont /ABCDEF+GoRegular /CIDToGIDMap /Identity `+
			`/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor 7 0 R >>`,
		`<< /Type /FontDescriptor /FontName /ABCDEF+GoRegular /Flags 32 /FontBBox [0 -200 1000 900] `+
			`/ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 8 0 R >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa),
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tu), tu))
}

// vaciarGlifo deja sin contorno el glifo de r en Go Regular, como hace un
// subconjunto con los que no usa: su entrada de `loca` pasa a ser la del
// siguiente, y la `cmap` sigue diciendo que es r.
func vaciarGlifo(t *testing.T, r rune) []byte {
	t.Helper()
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	g := int(gidDe(t, cara, r))
	ttf := bytes.Clone(goregular.TTF)
	head, loca := datosTablaSfnt(ttf, "head"), datosTablaSfnt(ttf, "loca")
	i := bytes.Index(ttf, loca)
	if len(head) < 54 || i < 0 {
		t.Fatal("Go Regular sin head o loca")
	}
	if binary.BigEndian.Uint16(head[50:]) == 0 {
		copy(ttf[i+2*g:i+2*g+2], ttf[i+2*g+2:i+2*g+4])
	} else {
		copy(ttf[i+4*g:i+4*g+4], ttf[i+4*g+4:i+4*g+8])
	}
	return ttf
}

// Con una /ToUnicode a medias, los códigos que no dice salen de la `cmap` del
// programa incrustado, como el glifo pintado: en PDFBOX-5838-0024320-reduced
// de PDFBox, «Honors Research Project» salía «H Re ea ch P ec » con huecos
// (PDFium da «HRQRUV ReVeaUch»). Pero no de un glifo que el subconjunto dejó
// vacío: ese carácter no está en la página, y sigue saliendo U+200B.
//
// VISTO EN ROJO (2026-12-20): sin la rama de runasPendientes en runasPorGlifo
// sale «H\u200b\u200b\u200b»; sin sinGlifosVacios, el glifo vaciado sale «a».
func TestToUnicodeAMediasUsaLaCmapDelPrograma(t *testing.T) {
	t.Parallel()
	if got := textoPlanoDe(t, pdfCompuestaConToUnicodeAMedias(t, goregular.TTF)); got != "Hola" {
		t.Errorf("a medias: %q, quería «Hola»", got)
	}
	if got := textoPlanoDe(t, pdfCompuestaConToUnicodeAMedias(t, vaciarGlifo(t, 'a'))); got != "Hol\u200b" {
		t.Errorf("glifo vacío: %q, quería «Hol» y U+200B", got)
	}
}

// La edición no toma de la `cmap` del programa lo que la /ToUnicode no dice,
// aunque el texto ya lo haya leído de ahí: esas letras van a la copia
// ampliada, que las declara con su anchura y en su /ToUnicode. Si no, se
// escribirían con la fuente original, sin /W (anchura 1000) y sin que otro
// lector sepa qué son.
//
// VISTO EN ROJO (2026-12-20): con runaParaTexto guardando lo leído en
// gidARuna, el informe es {sustituidas:0 ampliadas:0}.
func TestEditarConToUnicodeAMediasAmplia(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfCompuestaConToUnicodeAMedias(t, goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola $"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "Hola $" {
		t.Errorf("texto extraído = %q, quería «Hola $»", got)
	}
	if informe.sustituidas != 0 || informe.ampliadas != 5 {
		t.Errorf("informe = %+v, quería 5 ampliadas («o», «l», «a», « » y «$») y ninguna sustituida", informe)
	}
}

// pdfContenidosEnTrozos escribe una página cuyo /Contents es un array de
// flujos, cada uno con su diccionario (sin /Length) y sus bytes.
func pdfContenidosEnTrozos(t *testing.T, trozos ...[2]string) []byte {
	t.Helper()
	refs := make([]string, len(trozos))
	objs := make([]string, 0, 4+len(trozos))
	objs = append(objs,
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		"",
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	)
	for i, tr := range trozos {
		objs = append(objs, fmt.Sprintf("<< /Length %d %s >>\nstream\n%s\nendstream", len(tr[1]), tr[0], tr[1]))
		refs[i] = fmt.Sprintf("%d 0 R", len(objs))
	}
	objs[2] = `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Resources << /Font << /F1 4 0 R >> >> ` +
		`/Contents [` + strings.Join(refs, " ") + `] >>`
	return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
}

// El texto se lee como se pinta: el flujo de /Contents que no se puede
// decodificar se salta y el resto se lee, como en PDFium. bomb_giant.pdf de
// pdf.js lleva tras el flujo del texto tres en /JBIG2Decode, y la página daba
// un error en vez de «GIANT JBIG2 BOMB». Si los bytes del que no se decodifica
// ya son operadores en claro, se leen, también como en PDFium.
//
// VISTO EN ROJO (2026-12-20): con contenidoDePagina en textoDePagina,
// TextoPlano falla con «filtro JBIG2Decode».
func TestTextoSaltaElFlujoQueNoSeDecodifica(t *testing.T) {
	t.Parallel()
	binario := strings.Repeat("\xe1\xf0\x93\xbe", 64)
	uno := [2]string{"", "BT /F1 20 Tf 10 200 Td (Uno) Tj ET"}
	dos := [2]string{"", "BT /F1 20 Tf 10 100 Td (Dos) Tj ET"}
	for _, c := range []struct {
		nombre string
		medio  [2]string
		quiero string
	}{
		{"JBIG2", [2]string{"/Filter /JBIG2Decode", binario}, "Uno\nDos"},
		{"Flate roto", [2]string{"/Filter /FlateDecode", "\x78\x9c" + binario}, "Uno\nDos"},
		{"en claro", [2]string{"/Filter /JBIG2Decode", "BT /F1 20 Tf 10 150 Td (Medio) Tj ET"}, "Uno\nMedio\nDos"},
	} {
		if got := textoPlanoDe(t, pdfContenidosEnTrozos(t, uno, c.medio, dos)); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.nombre, got, c.quiero)
		}
	}
}

// Un texto sin eje x —tamaño 0, «0 Tz», una Tm o una CTM que lo anulan— no
// tiene anchura ni se ve, y PDFium no lo extrae, tampoco en vertical; con
// altura 0 sí (medido con pypdfium2). Antes salía: el «( )» de
// `AcroForm_TEST.pdf` de pdfminer.six, con «0 0 0 1 0 0 Tm», caía en x = 0 y
// partía «BUTTON» en «BUTTO  N».
//
// VISTO EN ROJO (2026-12-21): sin el corte de recolectorTexto.anadir salen
// «XY» y «BUTTO  N».
func TestTextoSinEjeXNoSeExtrae(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ por, contenido, quiero string }{
		{"Tm con a = 0", `BT /F1 12 Tf 20 100 Td (AB) Tj 0 0 0 1 0 0 Tm 36 100 Td (XY) Tj 1 0 0 1 36 100 Tm (CD) Tj ET`, "ABCD"},
		{
			"un espacio en mitad de la palabra",
			`BT /F1 12 Tf 1 0 0 1 20 100 Tm (BUTTO) Tj 0 0 0 1 0 0 Tm 60.668 100 TD ( ) Tj 1 0 0 1 0 0 Tm 60.668 100 TD (N) Tj ET`, "BUTTON",
		},
		{"tamaño 0", `BT /F1 12 Tf 20 100 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 12 Tf (CD) Tj ET`, "ABCD"},
		{"0 Tz", `BT /F1 12 Tf 20 100 Td (AB) Tj 0 Tz (XY) Tj 100 Tz (CD) Tj ET`, "ABCD"},
		{"CTM sin eje x", `BT /F1 12 Tf 20 100 Td (AB) Tj ET q 0 0 0 1 0 0 cm BT /F1 12 Tf 50 100 Td (XY) Tj ET Q ` +
			`BT /F1 12 Tf 36 100 Td (CD) Tj ET`, "ABCD"},
		{"con altura 0 sí", `BT /F1 12 Tf 20 100 Td (AB) Tj 1 0 0 0 36 100 Tm (XY) Tj 1 0 0 1 52 100 Tm (CD) Tj ET`, "ABXYCD"},
		{"girado un cuarto de vuelta sí", `BT /F1 12 Tf 0 1 -1 0 100 50 Tm (ABCD) Tj ET`, "ABCD"},
	} {
		if got := textoPlanoDe(t, pdfConContenido(t, c.contenido, helvetica, objHelvetica)); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.por, got, c.quiero)
		}
	}
	tu := "begincmap 1 begincodespacerange <0000> <FFFF> endcodespacerange\n" +
		"1 beginbfrange <0041> <005A> <0041> endbfrange endcmap"
	vertical := compuesta("/Identity-V", "", tu)
	for _, c := range []struct{ por, cambio, quiero string }{
		{"en vertical, Tm con a = 0", "0 0 0 1 100 276 Tm", "ABCD"},
		{"en vertical, con altura 0 sí", "1 0 0 0 100 276 Tm", "ABXYCD"},
	} {
		contenido := `BT /F1 12 Tf 100 300 Td <00410042> Tj ` + c.cambio + ` <00580059> Tj 1 0 0 1 100 276 Tm <00430044> Tj ET`
		if got := textoCompuesta(t, contenido, vertical); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.por, got, c.quiero)
		}
	}
}

// Trazado (Tr 1, 2, 5 y 6) con un grosor de más de 0,01, el texto sin eje x sí
// se extrae: así lo hace PDFium (medido con pypdfium2), que es lo que separa
// la «Times-Roman zero font size» trazada de NegativeFontSize.pdf, que sale,
// de la Helvetica rellena, que no.
//
// VISTO EN ROJO (2026-12-21): sin trazoConGrosor en sinEjeXNiTrazo,
// los casos trazados salen «ABCD», «AB CD» y «AB».
func TestTextoSinEjeXTrazadoSeExtrae(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ por, contenido, quiero string }{
		{"trazado", `BT 1 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABXYCD"},
		{"relleno y trazo", `BT 2 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABXYCD"},
		{"trazo y recorte", `BT 5 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABXYCD"},
		{"todo", `BT 6 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABXYCD"},
		{"grosor negativo", `-1 w BT 1 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABXYCD"},
		{"Tm con a = 0", `BT 1 Tr /F1 20 Tf 1 0 0 1 50 700 Tm (AB) Tj 0 0 0 1 90 700 Tm (XY) Tj 1 0 0 1 120 700 Tm (CD) Tj ET`, "AB XY CD"},
		{"lejos", `BT 2 Tr /F1 20 Tf 50 700 Td (AB) Tj ET BT 2 Tr /F1 0 Tf 300 400 Td (XY) Tj ET`, "AB\nXY"},
		{"grosor 0,01, no", `0.01 w BT 1 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABCD"},
		{"invisible, no", `BT 3 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABCD"},
		{"recorte relleno, no", `BT 4 Tr /F1 20 Tf 50 700 Td (AB) Tj /F1 0 Tf (XY) Tj /F1 20 Tf (CD) Tj ET`, "ABCD"},
	} {
		if got := textoPlanoDe(t, pdfConContenido(t, c.contenido, helvetica, objHelvetica)); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.por, got, c.quiero)
		}
	}
}

// Un texto que el flujo muestra sin BT empieza con la matriz de texto en la
// identidad, como tras BT: PDFium lo pinta y lo extrae donde dice el Td
// (`issue18768_narrow_space_font.pdf` de pdf.js). Con la matriz a cero, aquí
// ni se veía ni salía.
//
// VISTO EN ROJO (2026-12-21): sin tm ni tlm iniciales en ejecutarModo, la
// página sale sin tinta y sin texto.
func TestTextoSinBTEmpiezaEnLaIdentidad(t *testing.T) {
	t.Parallel()
	pdf := pdfConContenido(t, `/F1 12 Tf 30 40 Td (Hola) Tj`, helvetica, objHelvetica)
	if got := textoPlanoDe(t, pdf); got != "Hola" {
		t.Errorf("texto = %q, quería «Hola»", got)
	}
	img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: 1})))
	if err != nil {
		t.Fatal(err)
	}
	if x := bordeIzquierdoDeTinta(t, img); x < 30 || x > 32 {
		t.Errorf("la tinta empieza en x = %d, quería la «H» en 30-32", x)
	}
}

// Tf se lee desde el final, como en PDFium: el cuerpo es el último operando
// (0 si no es un número) y la fuente, el penúltimo; sin él, o con un nombre que
// los recursos no tienen, la de reserva. «11 Tf» pinta a cuerpo 11 —el campo
// «Potato» de `appearances-a-more3.pdf` de qpdf salía vacío— y «/F1 Tf» o «Tf»
// solo dejan el cuerpo a 0, y no pintan ni dan texto aunque antes hubiera otro.
// Medido con pypdfium2: la tinta de «sss» a cuerpo 11 llega hasta x = 35,5.
//
// VISTO EN ROJO (2026-12-21): con el «len(ops) >= 2» de antes, «11 Tf» sale
// sin tinta y «/F1 Tf» pinta a cuerpo 20.
func TestTfComoPDFium(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		por, tf, quiero string
		hastaX          int // donde acaba la tinta de «sss», o 0 si no se pinta
	}{
		{"solo el cuerpo", "11 Tf", "sss", 35},
		{"solo el cuerpo, tras otra fuente", "/F1 20 Tf (A) Tj 11 Tf", "A\nsss", 35},
		{"una fuente que no está", "/F9 11 Tf", "sss", 35},
		{"solo la fuente", "/F1 20 Tf (A) Tj /F1 Tf", "A", 0},
		{"sin operandos", "/F1 20 Tf (A) Tj Tf", "A", 0},
	} {
		pdf := pdfConContenido(t, "BT 20 60 Td "+c.tf+" 0 -20 Td (sss) Tj ET", helvetica, objHelvetica)
		if got := textoPlanoDe(t, pdf); got != c.quiero {
			t.Errorf("%s: texto %q, quería %q", c.por, got, c.quiero)
		}
		img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: 1})))
		if err != nil {
			t.Fatal(err)
		}
		hasta := 0
		b := img.Bounds()
		for y := 100 - 52; y < b.Max.Y; y++ { // de y = 52 hacia abajo: la línea de «sss», en 40
			for x := b.Min.X; x < b.Max.X; x++ {
				if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
					hasta = max(hasta, x)
				}
			}
		}
		if hasta < c.hastaX-1 || hasta > c.hastaX+1 {
			t.Errorf("%s: la tinta de «sss» llega a x = %d, quería %d", c.por, hasta, c.hastaX)
		}
	}
}

// Al censurar, «11 Tf» es también cuerpo 11 con la fuente de reserva: la
// censura se quedaba la fuente y el cuerpo de antes, aquí la Helvetica a cuerpo
// 2, medía «sss» como letras de un punto de alto, y una zona sobre la mitad de
// arriba de las letras, que se pintan a cuerpo 11, no las quitaba.
//
// VISTO EN ROJO (2026-12-21): con el «n >= 2» de antes en estadoDeTexto, tras
// censurar queda «Asss».
func TestCensurarConTfSinFuente(t *testing.T) {
	t.Parallel()
	d := paginaACensurar(t, "BT /F1 2 Tf 20 100 Td (A) Tj 11 Tf (sss) Tj ET", "/Font << /F1 5 0 R >>", objHelvetica)
	salida := censurar(t, d, AreaRedaccion{Pagina: 0, X1: 20, Y1: 103, X2: 40, Y2: 105.5})
	if got := textoPlanoDe(t, salida); got != "A" {
		t.Fatalf("tras censurar queda %q; quería «A»", got)
	}
}

// Un texto pintado dos veces casi en el mismo sitio —su sombra, o la falsa negrita— se lee,
// se copia y se encuentra una sola vez.
func TestLoPintadoDosVecesSeLeeUna(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre, contenido, quiero string
		veces                     int
	}{
		{"con su sombra", "BT /F1 12 Tf 51 699.3 Td (Total) Tj -1 0.7 Td (Total) Tj ET", "Total", 1},
		{"los bloques enteros", "BT /F1 12 Tf 50 700 Td (Total) Tj 0 -20 Td (anual) Tj 0 20 Td (Total) Tj 0 -20 Td (anual) Tj ET", "Total\nanual", 1},
		{"dos veces seguidas en el renglón", "BT /F1 12 Tf 50 700 Td (Total) Tj ( ) Tj (Total) Tj ET", "Total Total", 2},
		{"debajo", "BT /F1 12 Tf 50 700 Td (Total) Tj 0 -2 Td (Total) Tj ET", "Total\nTotal", 2},
		{"otra cosa en su sitio", "BT /F1 12 Tf 50 700 Td (Total) Tj -30 0 Td ( ) Tj ET BT /F1 12 Tf 50 700 Td (Suma) Tj ET", "Total  Suma", 1},
		{"letra pequeña y muy seguida", "BT /F1 1 Tf 50 700 Td (Total) Tj 0 -1 Td (Total) Tj ET", "Total\nTotal", 2},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d := hojaDeTexto(t, c.contenido, "", "")
			hay, err := d.TextoPlano(0)
			if err != nil || strings.TrimSpace(hay) != c.quiero {
				t.Errorf("se copia %q (%v)", hay, err)
			}
			r, err := d.BuscarZonasPDF(BusquedaDeZonas{Textos: []string{"Total"}})
			if err != nil || len(r.Coincidencias) != c.veces {
				t.Fatalf("se encuentra %+v (%v)", r.Coincidencias, err)
			}
			// Y censurar lo encontrado no deja nada debajo.
			var zonas []AreaRedaccion
			for _, z := range r.Coincidencias {
				for _, q := range z.Zonas {
					zonas = append(zonas, AreaRedaccion{X1: q[0], Y1: q[1], X2: q[2], Y2: q[3]})
				}
			}
			tapado, err := RedactarPDF(d, zonas)
			if err != nil {
				t.Fatal(err)
			}
			if hay := textoPlanoDe(t, tapado); strings.Contains(hay, "Total") {
				t.Errorf("tras censurar queda %q", hay)
			}
		})
	}
}

// Un /ActualText vacío no quita el texto que se ve, y de los demás no salen los caracteres
// de control. Medido con PDFium, salvo que él sí los deja.
func TestUnActualTextVacioNoEsconde(t *testing.T) {
	t.Parallel()
	for dice, quiero := range map[string]string{
		"()": "Uno dos tres", "<FEFF>": "Uno dos tres", "<FEFF00000000>": "Uno dos tres", "<FEFF0064006f00320000>": "Uno do2 tres", "( )": "Uno tres",
	} {
		d := hojaDeTexto(t, "BT /F1 12 Tf 50 700 Td (Uno ) Tj /Span << /ActualText "+dice+" >> BDC (dos) Tj EMC ( tres) Tj ET", "", "")
		if hay, err := d.TextoPlano(0); err != nil || strings.Join(strings.Fields(hay), " ") != quiero {
			t.Errorf("%s: se copia %q (%v)", dice, hay, err)
		}
		if b := unTexto(t, d); strings.Join(strings.Fields(b.Texto), " ") != quiero {
			t.Errorf("%s: se lee %q", dice, b.Texto)
		}
	}
}
