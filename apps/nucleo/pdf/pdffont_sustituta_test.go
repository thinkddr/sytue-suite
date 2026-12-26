// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// La clase de letra de la sustituta sale del nombre: «Sans» manda sobre
// «Serif», porque Microsoft Sans Serif es de palo seco.
func TestFamiliaSustitutaSansMandaSobreSerif(t *testing.T) {
	t.Parallel()
	for nombre, quiere := range map[string]string{
		"MicrosoftSansSerif":    familiaCSSSans,
		"MS Sans Serif,Bold":    familiaCSSSans,
		"SansSerif":             familiaCSSSans,
		"Arial-BoldMT":          familiaCSSSans,
		"TimesNewRomanPSMT":     familiaCSSSerif,
		"Times-Roman":           familiaCSSSerif,
		"Georgia":               familiaCSSSerif,
		"CourierNewPSMT":        familiaCSSMono,
		"ABCDEF+DejaVuSansMono": familiaCSSMono,
	} {
		if got := familiaSustituta(nombre, nil, nil); got != quiere {
			t.Errorf("familiaSustituta(%q) = %q, quería %q", nombre, got, quiere)
		}
	}
}

// En PNG, una Times sin incrustar se pinta con Liberation Serif —las métricas de
// Times, como Poppler con fontconfig y Foxit con la suya— y una de palo seco,
// con TeX Gyre Heros. Antes las dos salían con Go Regular. La que se llama
// Liberation Sans sale con ella: la tenemos, y es la que el lector nombra al
// redibujar un campo con letras que WinAnsi no tiene.
func TestSinIncrustarSePintaConLaMismaClaseDeLetra(t *testing.T) {
	t.Parallel()
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 30 Td (A) Tj /F2 12 Tf (A) Tj /F3 12 Tf (A) Tj /F4 12 Tf (A) Tj ET`,
		`/Resources << /Font << /F1 5 0 R /F2 6 0 R /F3 7 0 R /F4 8 0 R >> >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Times-Roman >>`,
		`<< /Type /Font /Subtype /TrueType /BaseFont /MicrosoftSansSerif /FirstChar 65 /LastChar 65 /Widths [667] >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /LiberationSans >>`,
		`<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+LiberationSans-Bold /FirstChar 65 /LastChar 65 /Widths [722] >>`))
	if err != nil {
		t.Fatal(err)
	}
	l, _, err := d.recorrerPagina(0, OpcionesRender{Escala: 1}, &rasterizador{})
	if err != nil {
		t.Fatal(err)
	}
	quiere := map[string]*sfnt.Font{
		"Times-Roman":                pdffuente.Serif(false, false).SFNT(),
		"MicrosoftSansSerif":         pdffuente.Sans(false, false),
		"LiberationSans":             pdffuente.Pila(false, false)[1].SFNT(),
		"ABCDEF+LiberationSans-Bold": pdffuente.Pila(true, false)[1].SFNT(),
	}
	vistas := 0
	for _, f := range l.fuentes {
		cara, ok := quiere[f.nombreBase]
		if !ok {
			continue
		}
		vistas++
		f.caraSfnt()
		if !f.reserva || f.cara != cara {
			t.Errorf("%s se pinta con otra letra (reserva=%v)", f.nombreBase, f.reserva)
		}
	}
	if vistas != len(quiere) {
		t.Fatalf("se construyeron %d de las %d fuentes", vistas, len(quiere))
	}
}

// Helvetica y Arial sin incrustar se pintan con una Helvetica, como PDFium, que
// pinta las dos con la suya: la «1» va sin pie. Con la Liberation Sans, que es
// una Arial, la «1» de 535 puntos de zineTest.pdf (pdfcpu) salía con un pie
// tan ancho como media letra. Esta máquina de pruebas no tiene Arial, así que
// también ArialMT sale con la sustituta. Y lo que la Helvetica no trae, el
// cirílico, sigue saliendo de la Liberation: no se queda en blanco.
//
// VISTO EN ROJO (2026-12-21): con la Liberation Sans de sustituta, la fila
// más baja de la «1» mide 43 píxeles y la del medio 9; sin caer a la
// Liberation, la «Ж» no deja tinta.
func TestPalosecoSinIncrustarPintaLaUnoSinPie(t *testing.T) {
	t.Parallel()
	for _, fuente := range []string{
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`,
		`<< /Type /Font /Subtype /TrueType /BaseFont /ArialMT /FirstChar 49 /LastChar 49 /Widths [556] ` +
			`/FontDescriptor << /Type /FontDescriptor /FontName /ArialMT /Flags 32 /FontBBox [-665 -325 2000 1006] ` +
			`/ItalicAngle 0 /Ascent 905 /Descent -212 /CapHeight 716 /StemV 80 >> >>`,
	} {
		img := paginaPintada(t, pdfConContenido(t, `BT /F1 100 Tf 10 20 Td (1) Tj ET`,
			`/Resources << /Font << /F1 5 0 R >> >>`, fuente), 0)
		var filas []int
		for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
			if ancho := anchoDeTintaEnFila(img, y); ancho > 0 {
				filas = append(filas, ancho)
			}
		}
		if len(filas) < 40 {
			t.Fatalf("%s: la «1» ocupa %d filas", fuente[:60], len(filas))
		}
		// La penúltima fila: la última es el borde suavizado.
		abajo, medio := filas[len(filas)-2], filas[len(filas)/2]
		if abajo > medio*3/2 {
			t.Errorf("%s: la «1» lleva pie: abajo mide %d píxeles y en medio %d", fuente[:60], abajo, medio)
		}
	}
	cirilico := pdfConContenido(t, `BT /F1 60 Tf 10 20 Td <C6> Tj ET`,
		`/Resources << /Font << /F1 5 0 R >> >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica `+
			`/Encoding << /Type /Encoding /BaseEncoding /WinAnsiEncoding /Differences [198 /afii10024] >> >>`)
	if n := tinta(paginaPintada(t, cirilico, 0)); n < 200 {
		t.Errorf("la «Ж» de una Helvetica sin incrustar deja %d píxeles de tinta", n)
	}
}

// anchoDeTintaEnFila es lo que va del primer al último píxel oscuro de la fila y.
func anchoDeTintaEnFila(img *image.RGBA, y int) int {
	primero, ultimo := -1, -1
	for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
		if img.RGBAAt(x, y).R < 128 {
			if primero < 0 {
				primero = x
			}
			ultimo = x
		}
	}
	if primero < 0 {
		return 0
	}
	return ultimo - primero + 1
}

// Al editar, lo que le falta a una fuente de remate se escribe con Liberation
// Serif, en su propio recurso; a una «Sans Serif», con Liberation Sans.
func TestEditarSustituyeConLaMismaClaseDeLetra(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ base, recurso, cara string }{
		{"ABCDEF+TimesNewRomanPSMT", "SytueEditR4", "LiberationSerif"},
		{"ABCDEF+MicrosoftSansSerif", "SytueEditR0", "LiberationSans"},
	} {
		t.Run(c.base, func(t *testing.T) {
			t.Parallel()
			fuente := strings.Replace(objSubconjunto("Hola"), "/ABCDEF+Prueba", "/"+c.base, 1)
			d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`, helvetica, fuente))
			if err != nil {
				t.Fatal(err)
			}
			salida, _, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola $5"}})
			if err != nil {
				t.Fatalf("editar: %v", err)
			}
			d2, err := LeerPDF(salida)
			if err != nil {
				t.Fatal(err)
			}
			cat := fuentesDeSalida(t, d2)
			sust, _ := d2.resolver(cat[pdfName(c.recurso)]).(pdfDict)
			if sust == nil {
				t.Fatalf("fuentes de la página = %v, quería %s", clavesOrdenadas(cat), c.recurso)
			}
			if base, _ := sust["BaseFont"].(pdfName); !strings.Contains(string(base), c.cara) {
				t.Errorf("la sustitución es %q, quería %s", base, c.cara)
			}
		})
	}
}

// Una CIDFontType2 sin incrustar ni /ToUnicode, como las que escribe Word,
// manda glifos de la fuente del sistema. En Arial, Times New Roman y Courier New
// se conoce el orden hasta el glifo 653: el 207 es la «Ó» y el checo de
// issue13916.pdf («š», «ě», «ř», «ů») está en el 227, 268, 284 y 292. Verdana
// solo se sabe hasta el 194 y Century Gothic en el ASCII; lo de más arriba, y
// Calibri entera, se queda sin texto.
func TestCIDSinIncrustarDeWindowsRecuperaSusLetras(t *testing.T) {
	t.Parallel()
	leer := func(base, glifos string, extra ...string) string {
		t.Helper()
		toUnicode := ""
		if len(extra) > 0 {
			toUnicode = " /ToUnicode " + extra[0]
		}
		d, err := LeerPDF(pdfConContenido(t, `BT /F1 24 Tf 10 50 Td <`+glifos+`> Tj ET`,
			`/Resources << /Font << /F1 5 0 R >> >>`,
			append([]string{
				`<< /Type /Font /Subtype /Type0 /BaseFont /` + base + ` /Encoding /Identity-H /DescendantFonts [6 0 R]` + toUnicode + ` >>`,
				`<< /Type /Font /Subtype /CIDFontType2 /BaseFont /` + base + ` /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor 7 0 R /DW 600 >>`,
				`<< /Type /FontDescriptor /FontName /` + base + ` /Flags 32 /FontBBox [-665 -325 2000 1040] /ItalicAngle 0 /Ascent 728 /Descent -210 /CapHeight 716 /StemV 80 >>`,
			},
				extra[min(len(extra), 1):]...)...))
		if err != nil {
			t.Fatal(err)
		}
		s, err := d.TextoPlano(0)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(strings.ReplaceAll(s, "\u200b", ""))
	}
	for _, caso := range []struct{ base, glifos, quiero string }{
		{"Arial,Bold", "00240044002B00CF", "AaHÓ"},
		{"TimesNewRomanPSMT", "00E3010C011C0124", "šěřů"},
		{"CourierNewPS-ItalicMT", "00CF028C028D", "Óπ"}, // 652 (π) sí; 653, no
		{"Verdana", "002400C8", "A"},                    // el 200 (Á) ya no se sabe
		{"CenturyGothic", "002400CF", "A"},
		{"Calibri", "00240044", ""},
		// Arial Black comparte con la Arial los 155 primeros glifos y luego va
		// por su cuenta: el 227 es la «ł» y no la «š» (issue5801.pdf).
		{"ArialBlack,Bold", "003300E30108012300E3", "PłąŚł"},
		// Lo que lleva otra cosa detrás de «Arial» es otra fuente.
		{"ArialNarrow", "0024", ""},
		{"ArialUnicodeMS", "0024", ""},
		{"Arial-BoldItalicMT", "002400CF", "AÓ"},
	} {
		if got := leer(caso.base, caso.glifos); got != caso.quiero {
			t.Errorf("%s sin incrustar, glifos %s = %q; quería %q", caso.base, caso.glifos, got, caso.quiero)
		}
	}
	// Una /ToUnicode que es la CMap Identity-H no dice la verdad en una de
	// Windows sin incrustar: sus códigos siguen siendo glifos. En una que no se
	// conoce se sigue leyendo como «el código es la letra».
	cmapIdentidad := "<< /Length 43 >>\nstream\n1 begincidrange <0000> <FFFF> 0 endcidrange\nendstream"
	for _, caso := range []struct{ base, glifos, toUnicode, quiero string }{
		{"ArialBlack,Bold", "003300E3", "/Identity-H", "Pł"},
		{"ArialBlack,Bold", "003300E3", "8 0 R", "Pł"},
		{"Calibri", "00500051", "8 0 R", "PQ"},
	} {
		if got := leer(caso.base, caso.glifos, caso.toUnicode, cmapIdentidad); got != caso.quiero {
			t.Errorf("%s con /ToUnicode %s, glifos %s = %q; quería %q", caso.base, caso.toUnicode, caso.glifos, got, caso.quiero)
		}
	}
}

// Un subconjunto incrustado de Times New Roman sin `cmap` ni `post` que
// conserva los números de glifo de la fuente entera, como los dos PDF reales
// de SafeDocs de pdf-differences, se lee con el orden de Windows si los anchos
// del /W son los de esas letras. Si no cuadran —un subconjunto que renumera, o
// una familia sin tabla de anchos como Verdana—, no se inventa nada. El
// programa es Go Regular sin esas dos tablas: lo que se mira es el número.
//
// VISTO EN ROJO (2026-12-21): sin runasDeWindowsIncrustada, «Gournier» sale
// como ocho U+200B.
func TestSubconjuntoDeWindowsSinCmapRecuperaSusLetras(t *testing.T) {
	t.Parallel()
	programa := quitarTablaSfntTest(t, quitarTablaSfntTest(t, goregular.TTF, "cmap"), "post")
	leer := func(base, glifos, anchos string) string {
		t.Helper()
		d, err := LeerPDF(pdfConContenido(t, `BT /F1 24 Tf 10 50 Td <`+glifos+`> Tj ET`,
			`/Resources << /Font << /F1 5 0 R >> >>`,
			`<< /Type /Font /Subtype /Type0 /BaseFont /`+base+` /Encoding /Identity-H /DescendantFonts [6 0 R] >>`,
			`<< /Type /Font /Subtype /CIDFontType2 /BaseFont /`+base+` /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> `+
				`/FontDescriptor 7 0 R /DW 1000 /W [`+anchos+`] >>`,
			`<< /Type /FontDescriptor /FontName /`+base+` /Flags 96 /FontBBox [-497 -306 1333 1023] /ItalicAngle -16 `+
				`/Ascent 891 /Descent -216 /CapHeight 0 /StemV 0 /FontFile2 8 0 R >>`,
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa)))
		if err != nil {
			t.Fatal(err)
		}
		s, err := d.TextoPlano(0)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(strings.ReplaceAll(s, "\u200b", ""))
	}
	// G, e, i, n, o, r y u de la Times-Italic, en los glifos de Windows.
	const gournier = "002A0052005800550051004C00480055"
	const anchosCursiva = "42 [722] 72 [444] 76 [278] 81 [500 500] 85 [389] 88 [500]"
	for _, c := range []struct{ por, base, glifos, anchos, quiero string }{
		{"cuadran", "BXCJIO+TimesNewRomanPS-ItalicMT", gournier, anchosCursiva, "Gournier"},
		{"renumerado", "BXCJIO+TimesNewRomanPS-ItalicMT", "0001000200030004000500060007", "1 [722 500 500 389 500 278 444]", ""},
		{"anchos de otra", "BXCJIO+TimesNewRomanPS-ItalicMT", gournier, "42 [600] 72 [600] 76 [600] 81 [600 600] 85 [600] 88 [600]", ""},
		// Con los anchos de la Helvetica, que no son los suyos, tampoco.
		{"sin tabla de anchos", "BXCJIO+Verdana-Italic", gournier, "42 [778] 72 [556] 76 [222] 81 [556 556] 85 [333] 88 [556]", ""},
	} {
		if got := leer(c.base, c.glifos, c.anchos); got != c.quiero {
			t.Errorf("%s: %q, quería %q", c.por, got, c.quiero)
		}
	}
}

// En una fuente sin incrustar el glifo lo elige la codificación; /ToUnicode
// solo dice qué texto es. issue4934.pdf pinta «AaBbCc» en WinAnsi con una
// /ToUnicode que lo da en minúsculas, y aquí salía «aabbcc».
func TestSinIncrustarDibujaPorLaCodificacion(t *testing.T) {
	pintar := func(contenido string, conToUnicode bool) []byte {
		fuente := `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`
		objs := []string{fuente}
		if conToUnicode {
			tu := "1 begincodespacerange <00> <FF> endcodespacerange 1 beginbfchar <41> <0061> endbfchar"
			objs = []string{
				`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding /ToUnicode 6 0 R >>`,
				fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tu), tu),
			}
		}
		return rasterizar(t, pdfConContenido(t, "BT /F1 60 Tf 10 20 Td ("+contenido+") Tj ET",
			`/Resources << /Font << /F1 5 0 R >> >>`, objs...), OpcionesRender{Escala: 1})
	}
	if !bytes.Equal(pintar("A", true), pintar("A", false)) {
		t.Error("la /ToUnicode cambió el glifo dibujado de la «A»")
	}
	if bytes.Equal(pintar("A", false), pintar("a", false)) {
		t.Fatal("la prueba no distingue «A» de «a»")
	}
}

// El espacio duro de WinAnsi (0xA0) y de MacRoman (0xCA) es el glifo «space»
// de las fuentes estándar: mide lo mismo que el espacio.
func TestEspacioDuroMideComoElEspacio(t *testing.T) {
	for _, caso := range []struct {
		cod, base string
		codigo    uint32
	}{{"WinAnsiEncoding", "Helvetica", 0xA0}, {"MacRomanEncoding", "Times-Roman", 0xCA}} {
		pdf := pdfConContenido(t, "BT /F1 20 Tf (a) Tj ET", `/Resources << /Font << /F1 5 0 R >> >>`,
			`<< /Type /Font /Subtype /Type1 /BaseFont /`+caso.base+` /Encoding /`+caso.cod+` >>`)
		d, err := LeerPDF(pdf)
		if err != nil {
			t.Fatal(err)
		}
		l, _, err := d.recorrerPagina(0, OpcionesRender{Escala: 1}, &rasterizador{})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range l.fuentes {
			if duro, espacio := f.glifoDe(caso.codigo, false).ancho, f.glifoDe(32, true).ancho; duro != espacio {
				t.Errorf("%s: el espacio duro mide %v y el espacio %v", caso.cod, duro, espacio)
			}
		}
	}
}

// Symbol y ZapfDingbats sin /Widths miden lo que sus métricas AFM, no un ancho
// medio para todo: θ («q» en Symbol) mide 521, y el grado que /Differences
// pone en el código 1, 400. Con 600 para todo, issue11150_reduced.pdf de
// pdf.js, que superpone dos θ con «(q)521(q)», las dejaba corridas y en
// negrita. En ZapfDingbats, ✓ (0x33, «a20») mide 755.
func TestSymbolYDingbatsMidenLoQueSuAFM(t *testing.T) {
	for _, caso := range []struct {
		fuente string
		codigo uint32
		quiero float64
	}{
		{`/BaseFont /Symbol`, 'q', 521},
		{`/BaseFont /Symbol /Encoding << /Differences [1 /degree] >>`, 1, 400},
		{`/BaseFont /Symbol /Encoding << /Differences [1 /degree] >>`, 0xB0, 400},
		{`/BaseFont /Symbol`, 0xE4, 786}, // el ™ sin serifa, que no es el 0xD4 (890)
		{`/BaseFont /ZapfDingbats`, 0x33, 755},
	} {
		pdf := pdfConContenido(t, "BT /F1 20 Tf (a) Tj ET", `/Resources << /Font << /F1 5 0 R >> >>`,
			`<< /Type /Font /Subtype /Type1 `+caso.fuente+` >>`)
		d, err := LeerPDF(pdf)
		if err != nil {
			t.Fatal(err)
		}
		l, _, err := d.recorrerPagina(0, OpcionesRender{Escala: 1}, &rasterizador{})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range l.fuentes {
			if w := f.glifoDe(caso.codigo, false).ancho; w != caso.quiero {
				t.Errorf("%s, código %#x: mide %v; quería %v", caso.fuente, caso.codigo, w, caso.quiero)
			}
		}
	}
}
