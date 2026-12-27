// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

// Pruebas de mutación (fronteras, signos y ramas sin cubrir) en la exportación a Office, HTML y RTF.

func TestMutacionFormatosPaqueteYEscapado(t *testing.T) {
	t.Parallel()
	for _, f := range []Formato{DOCX, XLSX, PPTX, HTML, Plano, RTF, PNG, JPEG, TIFF} {
		if TipoDe(f) == "" {
			t.Errorf("TipoDe(%q) vacío", f)
		}
	}
	if TipoDe("otro") != "" {
		t.Errorf("TipoDe(desconocido) = %q", TipoDe("otro"))
	}
	for _, f := range []Formato{PNG, JPEG, TIFF} {
		if !f.EsImagen() {
			t.Errorf("%q.EsImagen() = false", f)
		}
		if _, err := Escribir(Documento{}, Opciones{Formato: f}); !errors.Is(err, ErrFormato) {
			t.Errorf("Escribir(%q) = %v, quería ErrFormato", f, err)
		}
	}
	if DOCX.EsImagen() || !DOCX.DeWord() || !RTF.DeWord() || HTML.DeWord() {
		t.Error("clasificación de Formato errónea")
	}

	// escapar elimina caracteres de control prohibidos en XML y 0xFFFE/0xFFFF, conservando \t y \n.
	got := escapar("a&<b>\"'c\t\nd\x00\x0b\x1f\ufffe\uffff")
	if quiero := "a&amp;&lt;b&gt;&#34;&#39;c&#x9;&#xA;d"; got != quiero {
		t.Errorf("escapar = %q, quería %q", got, quiero)
	}
	for _, c := range []struct {
		in, out string
	}{
		{"es", "es"},
		{"es-ES", "es-ES"},
		{"zh-Hans-CN", "zh-Hans-CN"},
		{"a", ""},
		{"es_ES", ""},
		{"es-demasiadolargo", ""},
		{"es-Ñ", ""},
	} {
		if g := idiomaValido(c.in); g != c.out {
			t.Errorf("idiomaValido(%q) = %q, quería %q", c.in, g, c.out)
		}
	}
}

func TestMutacionCifrasYFechas(t *testing.T) {
	t.Parallel()
	// Fronteras de leerCifra: signo contable al final solo si lleva separador decimal/millares,
	// moneda a ambos lados rechazada, moneda + % rechazada, unidad desconocida rechazada.
	if c, ok := leerCifra("12,50-"); !ok || !c.negativo {
		t.Errorf("12,50- debía ser negativo: %+v %v", c, ok)
	}
	if _, ok := leerCifra("2-"); ok {
		t.Error("2- es un apartado, no un número negativo")
	}
	if _, ok := leerCifra("€10 EUR"); ok {
		t.Error("moneda a los dos lados debía rechazarse")
	}
	if _, ok := leerCifra("€10%"); ok {
		t.Error("moneda con porcentaje debía rechazarse")
	}
	if _, ok := leerCifra("10 kg"); ok {
		t.Error("unidad no monetaria debía rechazarse")
	}
	if c, ok := leerCifra("(1.234,50)"); !ok || !c.negativo || !c.parentesis {
		t.Errorf("(1.234,50): %+v %v", c, ok)
	}

	// Fronteras de cifra.con y cifra.dato: cero inicial, maxCifras (15 vs 16), grupos de millares, -0 y %.
	c15, _ := leerCifra("123456789012345")
	if _, _, _, ok := c15.con(""); !ok {
		t.Error("15 cifras (maxCifras) debía aceptarse")
	}
	c16, _ := leerCifra("1234567890123456")
	if _, _, _, ok := c16.con(""); ok {
		t.Error("16 cifras (> maxCifras) debía rechazarse")
	}
	cCero, _ := leerCifra("0123")
	if _, _, _, ok := cCero.con(""); ok {
		t.Error("0123 con cero inicial debía rechazarse")
	}
	cMalGrupo, _ := leerCifra("1234.567")
	if _, _, _, ok := cMalGrupo.con(","); ok {
		t.Error("primer grupo > 3 dígitos debía rechazarse")
	}
	cMenosCero, _ := leerCifra("-0,00")
	if d, ok := cMenosCero.dato(",", false); !ok || d.valor != "0" {
		t.Errorf("-0,00 dio %+v %v, quería valor 0 sin signo", d, ok)
	}
	cMas, _ := leerCifra("+15,5%")
	if d, ok := cMas.dato(",", false); !ok || d.valor != "0.155" || !strings.Contains(d.formato, ";-") || !strings.Contains(d.formato, "%") {
		t.Errorf("+15,5%% dio %+v %v", d, ok)
	}

	// Fechas: separadores mezclados, ISO, puntos -> dm, >12 -> dm/md, día==mes sin orden, bisiesto.
	if _, ok := leerFecha("2026-03/15"); ok {
		t.Error("separadores mezclados en fecha debían rechazarse")
	}
	fPunto, ok := leerFecha("05.06.2026")
	if !ok || fPunto.orden() != diaMes {
		t.Errorf("fecha con puntos: %+v orden=%q", fPunto, fPunto.orden())
	}
	fMD, ok := leerFecha("03/25/2026")
	if !ok || fMD.orden() != mesDia {
		t.Errorf("03/25/2026: %+v orden=%q", fMD, fMD.orden())
	}
	fIgual, _ := leerFecha("07/07/2026")
	if d, ok := fIgual.dato(""); !ok || d.valor == "" {
		t.Errorf("07/07/2026 sin orden debía resolverse: %+v %v", d, ok)
	}
	fAmbigua, _ := leerFecha("05/06/2026")
	if _, ok := fAmbigua.dato(""); ok {
		t.Error("05/06/2026 sin orden debía quedar ambigua")
	}
	fBisOK, _ := leerFecha("2024-02-29")
	fBisMal, _ := leerFecha("2025-02-29")
	if _, ok := fBisOK.dato(""); !ok {
		t.Error("2024-02-29 debía ser válida")
	}
	if _, ok := fBisMal.dato(""); ok {
		t.Error("2025-02-29 debía rechazarse")
	}
}

func TestMutacionDocxSeccionesHTMLPPTXXLSXLegible(t *testing.T) {
	t.Parallel()
	// masSencilla y deSiONo: orden determinista de desempate.
	if deSiONo(false, false) != 0 || deSiONo(true, true) != 0 || deSiONo(false, true) != -1 || deSiONo(true, false) != 1 {
		t.Error("deSiONo no cumple orden false < true")
	}
	base := Letra{Familia: "Arial", Tam: 11, Color: "000000"}
	if !masSencilla(base, Letra{Familia: "Times", Tam: 11, Color: "000000"}) {
		t.Error("masSencilla debe ordenar por familia")
	}
	if !masSencilla(base, Letra{Familia: "Arial", Tam: 12, Color: "000000"}) {
		t.Error("masSencilla debe ordenar por tamaño")
	}
	if !masSencilla(base, Letra{Familia: "Arial", Tam: 11, Color: "000000", Negrita: true}) {
		t.Error("masSencilla debe preferir normal a negrita")
	}
	if !masSencilla(base, Letra{Familia: "Arial", Tam: 11, Color: "000000", Cursiva: true}) {
		t.Error("masSencilla debe preferir normal a cursiva")
	}

	// bloqueSeguido.sigueEn y columnasDe.
	h1 := &Hoja{Ancho: 595, Alto: 842}
	h2 := &Hoja{Ancho: 595, Alto: 842}
	hDist := &Hoja{Ancho: 612, Alto: 792}
	b1 := &bloqueSeguido{hoja: h1, columnas: [][2]float64{{50, 250}, {300, 500}}, llenas: true}
	b2 := &bloqueSeguido{hoja: h2, columnas: [][2]float64{{50, 250}, {300, 500}}, llenas: true}
	if !b1.sigueEn(b2) {
		t.Error("dos bloques iguales de dos columnas llenas deben seguir en la misma sección")
	}
	if b1.sigueEn(&bloqueSeguido{hoja: hDist, columnas: b1.columnas, llenas: true}) {
		t.Error("distinto tamaño de hoja no debe seguir en la misma sección")
	}
	if b1.sigueEn(&bloqueSeguido{hoja: h2, columnas: [][2]float64{{50, 250}, {300, 520}}, llenas: true}) {
		t.Error("columna > 6pt más ancha no debe seguir en la misma sección")
	}
	if b1.sigueEn(&bloqueSeguido{hoja: h2, columnas: b1.columnas, llenas: false}) {
		t.Error("columnas no llenas no deben seguir en la misma sección")
	}
	// columnasDe devuelve nil si las columnas vuelven hacia atrás (mezcladas).
	if cs := columnasDe([]*puesta{
		{Pieza: Pieza{Columna: [2]float64{50, 200}}},
		{Pieza: Pieza{Columna: [2]float64{300, 450}}},
		{Pieza: Pieza{Columna: [2]float64{60, 190}}},
	}); cs != nil {
		t.Errorf("columnas mezcladas debía dar nil, dio %v", cs)
	}

	// DOCX con texto girado (girarHasta) y RTL (enSuHoja).
	docRot := Documento{
		Idioma: "es",
		Hojas: []Hoja{
			{
				Numero: 1, Ancho: 595, Alto: 842, RTL: true,
				Piezas: []Pieza{
					{Clase: Parrafo, Caja: Caja{100, 100, 500, 120}, Columna: [2]float64{100, 500}, Tramos: []Tramo{{Texto: "שלום", Letra: base}}},
					{Clase: Parrafo, Giro: 90, Caja: Caja{20, 200, 40, 350}, Tramos: []Tramo{{Texto: "Lateral", Letra: base}}},
				},
			},
		},
	}
	rawDOCX, err := Escribir(docRot, Opciones{Formato: DOCX})
	if err != nil {
		t.Fatal(err)
	}
	xmlDoc := leerEntradaZip(t, rawDOCX, "word/document.xml")
	if !strings.Contains(xmlDoc, "Lateral") || !strings.Contains(xmlDoc, "txbxContent") {
		t.Errorf("DOCX sin texto girado en cuadro: %s", xmlDoc)
	}

	// HTML: alineacionHTML para todas las alineaciones y white-space:pre-wrap con doble espacio.
	for a, quiero := range map[Alineacion]string{
		Izquierda:   "",
		Centro:      "text-align:center;",
		Derecha:     "text-align:right;",
		Justificado: "text-align:justify;",
	} {
		if got := alineacionHTML(a); got != quiero {
			t.Errorf("alineacionHTML(%v) = %q, quería %q", a, got, quiero)
		}
	}
	if got := comoVa(Pieza{Alinear: Justificado, Tramos: []Tramo{{Texto: "a  b"}}}); !strings.Contains(got, "text-align:justify;") || !strings.Contains(got, "white-space:pre-wrap;") {
		t.Errorf("comoVa = %q", got)
	}

	// XLSX: recortar respetando pares subrogados UTF-16 sin partir un emoji a la mitad.
	sEmoji := strings.Repeat("a", 30) + "😀" // 30 + 2 = 32 unidades UTF-16
	if r := recortar(sEmoji, 31); r != strings.Repeat("a", 30) {
		t.Errorf("recortar partió par subrogado UTF-16: %q (len=%d)", r, len(r))
	}
	if r := recortar("corto", 31); r != "corto" {
		t.Errorf("recortar acortó cadena válida: %q", r)
	}

	// legible: contraste mínimo (1.25) y claridad() con color inválido, oscuro y claro.
	if claridad("zzzzzz") != 0 {
		t.Error("claridad de color inválido debe ser 0")
	}
	if math.Abs(claridad("000000")) > 1e-9 || math.Abs(claridad("ffffff")-1) > 1e-6 {
		t.Errorf("claridad negro/blanco = %v / %v", claridad("000000"), claridad("ffffff"))
	}
	if !Oscuro("000000") || Oscuro("ffffff") || Oscuro("") {
		t.Error("Oscuro() incorrecto en extremos")
	}
	if seVe("fcfcfc", "ffffff") {
		t.Error("casi blanco sobre blanco no debe considerarse visible")
	}
	if !seVe("000000", "ffffff") {
		t.Error("negro sobre blanco debe ser visible")
	}
	docOscuro := legible(Documento{Hojas: []Hoja{{Piezas: []Pieza{
		{Relleno: "101010", Tramos: []Tramo{{Texto: "oscuro", Letra: Letra{Color: "151515"}}}},
	}}}})
	if c := docOscuro.Hojas[0].Piezas[0].Tramos[0].Letra.Color; c != "ffffff" {
		t.Errorf("texto oscuro sobre fondo oscuro debía pasar a ffffff, dio %q", c)
	}

	// PPTX RTL + RTF con caracteres fuera de BMP y símbolos especiales.
	rawPPTX, err := Escribir(docRot, Opciones{Formato: PPTX})
	if err != nil {
		t.Fatal(err)
	}
	slide := leerEntradaZip(t, rawPPTX, "ppt/slides/slide1.xml")
	if !strings.Contains(slide, `rtl="1"`) {
		t.Errorf("PPTX RTL sin rtl=1: %s", slide)
	}
	rawRTF, err := Escribir(Documento{
		Hojas: []Hoja{{
			Numero: 1, Ancho: 595, Alto: 842,
			Piezas: []Pieza{{Clase: Parrafo, Caja: Caja{50, 50, 400, 80}, Tramos: []Tramo{{Texto: `a\b{c} € 😀`, Letra: base}}}},
		}},
	}, Opciones{Formato: RTF})
	if err != nil {
		t.Fatal(err)
	}
	rtf := string(rawRTF)
	if !strings.Contains(rtf, `a\\b\{c\}`) || !strings.Contains(rtf, `\u8364?`) || !strings.Contains(rtf, `\u-10179?`) {
		t.Errorf("RTF escapado/unicode incompleto: %s", rtf)
	}
}

func leerEntradaZip(t *testing.T, raw []byte, nombre string) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name != nombre {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Fatalf("falta %q en el ZIP", nombre)
	return ""
}
