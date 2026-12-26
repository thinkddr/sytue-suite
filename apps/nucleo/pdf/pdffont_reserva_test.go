// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// TestFuenteNoDeclaradaMideComoHelvetica: un /Tf con un nombre que los
// recursos de la página no declaran (issue5954.pdf de pdf.js la tiene en los
// recursos de /Pages) pinta con la fuente de reserva, y esa tiene que avanzar
// como la Helvetica. Con 500 para todo, «Issue» salía «I ssue».
func TestFuenteNoDeclaradaMideComoHelvetica(t *testing.T) {
	for _, tc := range []struct {
		texto  string
		avance float64 // del primer glifo, en milésimas del cuerpo
	}{
		{"I", 278},
		{"W", 944},
		{"m", 833},
		{"1", 556},
	} {
		// El /Ts sube la «x» a otra línea, para que salga en su fragmento.
		contenido := "BT /F1 10 Tf 5 50 Td (" + tc.texto + ") Tj 20 Ts (x) Tj ET"
		d, err := LeerPDF(pdfConContenido(t, contenido, ""))
		if err != nil {
			t.Fatal(err)
		}
		frags, err := d.TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		var x float64 = -1
		for _, f := range frags {
			if f.Texto == "x" {
				x = f.X
			}
		}
		if want := 5 + tc.avance/100; math.Abs(x-want) > 0.01 {
			t.Errorf("tras %q la «x» empieza en %.2f, no en %.2f (fragmentos %+v)", tc.texto, x, want, frags)
		}
	}
}

// TestReservaEstrechaLaLetraALasAnchurasDelPDF: una fuente estrecha sin
// incrustar (Arial Narrow en bug1671312_ArialNarrow.pdf de pdf.js) se pinta con
// la de reserva, que es ancha, y cada letra se montaba sobre la siguiente. Con
// /Widths al 82 % de la Helvetica, la «W» se estrecha a su hueco y empieza
// donde acaba el de la «I»; con los de la Helvetica, no se toca.
func TestReservaEstrechaLaLetraALasAnchurasDelPDF(t *testing.T) {
	bordeDerecho := func(escala float64) int {
		anchos := make([]string, len(anchosHelvetica))
		for i, w := range anchosHelvetica {
			anchos[i] = fmt.Sprint(math.Round(float64(w) * escala))
		}
		fuente := "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /SytueEstrecha" +
			" /FirstChar 32 /LastChar 126 /Widths [" + strings.Join(anchos, " ") + "]" +
			" /FontDescriptor << /Type /FontDescriptor /FontName /SytueEstrecha /Flags 32" +
			" /FontBBox [-200 -200 1000 900] /ItalicAngle 0 /Ascent 900 /Descent -200" +
			" /CapHeight 700 /StemV 80 >> >> >> >>"
		img := pintarPaginaRGBA(t, "BT /F1 70 Tf 2 20 Td (IW) Tj ET", fuente)
		borde := -1
		for y := range 100 {
			for x := range 100 {
				if img.RGBAAt(x, y).R < 128 {
					borde = max(borde, x)
				}
			}
		}
		return borde
	}
	// La «I» avanza 0,278 em y el dibujo de la «W» de TeX Gyre Heros llega a
	// 0,929 em: a 70 puntos, la línea acaba en 2 + 19,5 + 65 ≈ 86,5, y el
	// último píxel oscuro es el 85.
	if b := bordeDerecho(1); b < 85 {
		t.Errorf("con las anchuras de la Helvetica la «W» acaba en %d: se ha estrechado", b)
	}
	// Al 82 %, en 2 + 16 + 53,3 ≈ 71,3. Si el estrechamiento moviera el origen
	// de la «W» y no solo su dibujo, acabaría en 68.
	if b := bordeDerecho(0.82); b < 70 || b > 72 {
		t.Errorf("con las anchuras al 82 %% la «W» acaba en %d, no en ≈ 71", b)
	}
}

// TestReservaEstrechaLaLetraQueNoCabe: con solo dos anchuras la mediana no
// dice nada, y una «W» de 400 milésimas (pattern_text_non_embedded_font.pdf de
// pdf.js) se pintaba con los 944 de la de reserva, montada sobre la siguiente.
// Se estrecha ella sola a su hueco, hasta el 40 % como mucho, y la «i», que
// cabe en el suyo, no se ensancha.
func TestReservaEstrechaLaLetraQueNoCabe(t *testing.T) {
	bordeDerechoDe := func(nombre, texto string, anchoW int) int {
		fuente := fmt.Sprintf("<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /%s"+
			" /FirstChar 87 /LastChar 105 /Widths [%d 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 500]"+
			" /Encoding /WinAnsiEncoding /FontDescriptor << /Type /FontDescriptor /FontName /%s"+
			" /Flags 32 /FontBBox [0 -200 1000 900] /ItalicAngle 0 /Ascent 900 /Descent -200"+
			" /CapHeight 700 /StemV 80 >> >> >> >>", nombre, anchoW, nombre)
		img := pintarPaginaRGBA(t, "BT /F1 70 Tf 2 20 Td ("+texto+") Tj ET", fuente)
		borde := -1
		for y := range 100 {
			for x := range 100 {
				if img.RGBAAt(x, y).R < 128 {
					borde = max(borde, x)
				}
			}
		}
		return borde
	}
	bordeDerecho := func(texto string, anchoW int) int { return bordeDerechoDe("SytueSoloDos", texto, anchoW) }
	// La «W» de la reserva llega a 0,94 em: a 70 puntos, de 2 a ≈ 67,8. Con
	// 400 milésimas, 0,42 de eso: ≈ 29,8.
	if b := bordeDerecho("W", 944); b < 66 {
		t.Errorf("con su anchura la «W» acaba en %d: se ha estrechado", b)
	}
	if b := bordeDerecho("W", 400); b < 28 || b > 31 {
		t.Errorf("con 400 milésimas la «W» acaba en %d, no en ≈ 30", b)
	}
	// Con 100, el tope del 40 %: ≈ 28,3, no los ≈ 9 de estrecharla a su hueco.
	if b := bordeDerecho("W", 100); b < 27 || b > 30 {
		t.Errorf("con 100 milésimas la «W» acaba en %d, no en ≈ 28", b)
	}
	// La «i» (222 en la reserva) en un hueco de 500 queda como es: su palo,
	// de 0,067 a 0,155 em, acaba en ≈ 12,9.
	if b := bordeDerecho("i", 400); b < 11 || b > 14 {
		t.Errorf("la «i» acaba en %d, no en ≈ 13: se ha ensanchado o movido", b)
	}
	// Una estándar, o su nombre en Windows, se pinta con su letra tal cual.
	for _, nombre := range []string{"Helvetica", "Arial,Bold"} {
		if b := bordeDerechoDe(nombre, "W", 400); b < 66 {
			t.Errorf("la «W» de %s acaba en %d: se ha estrechado", nombre, b)
		}
	}
}

// TestReservaEnsanchaLaLetraQueNoLlenaSuHueco: al revés que la de arriba, una
// letra de reserva más estrecha que su anchura del PDF se ensancha, hasta 1,6
// veces, como la sustituta multiple master de PDFium: el guion de 639 de una
// LucidaSans-Demi sin incrustar (issue9291.pdf) se quedaba pegado a la «n».
func TestReservaEnsanchaLaLetraQueNoLlenaSuHueco(t *testing.T) {
	bordeDerecho := func(nombre string, ancho int) int {
		fuente := fmt.Sprintf("<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /%s"+
			" /FirstChar 111 /LastChar 111 /Widths [%d] /Encoding /WinAnsiEncoding"+
			" /FontDescriptor << /Type /FontDescriptor /FontName /%s /Flags 32"+
			" /FontBBox [0 -200 1000 900] /ItalicAngle 0 /Ascent 900 /Descent -200"+
			" /CapHeight 700 /StemV 80 >> >> >> >>", nombre, ancho, nombre)
		img := pintarPaginaRGBA(t, "BT /F1 70 Tf 2 20 Td (o) Tj ET", fuente)
		borde := -1
		for y := range 100 {
			for x := range 100 {
				if img.RGBAAt(x, y).R < 128 {
					borde = max(borde, x)
				}
			}
		}
		return borde
	}
	// La «o» de la reserva (556) acaba en ≈ 0,52 em: a 70 puntos, en ≈ 38.
	natural := bordeDerecho("SytueAncha", 556)
	if natural < 36 || natural > 40 {
		t.Fatalf("con su anchura la «o» acaba en %d, no en ≈ 38", natural)
	}
	// Con 700, 1,26 veces: ≈ 2 + 36·1,26 ≈ 47.
	if b := bordeDerecho("SytueAncha", 700); b < 45 || b > 49 {
		t.Errorf("con 700 milésimas la «o» acaba en %d, no en ≈ 47", b)
	}
	// Con 1500, el tope de 1,6: ≈ 60, no los ≈ 99 de llenar el hueco.
	if b := bordeDerecho("SytueAncha", 1500); b < 57 || b > 62 {
		t.Errorf("con 1500 milésimas la «o» acaba en %d, no en ≈ 60", b)
	}
	// Una estándar se pinta con su letra tal cual.
	if b := bordeDerecho("Helvetica", 1000); b != natural {
		t.Errorf("la «o» de Helvetica acaba en %d y no en %d: se ha ensanchado", b, natural)
	}
}

func TestEsEstandarOAlias(t *testing.T) {
	for nombre, quiero := range map[string]bool{
		"Helvetica": true, "Helvetica,Bold": true, "Times-Roman": true, "Courier-BoldOblique": true,
		"Arial": true, "ArialMT": true, "Arial-BoldMT": true, "Arial,BoldItalic": true,
		"TimesNewRomanPS-ItalicMT": true, "Times New Roman": true, "CourierNewPSMT": true,
		"ABCDEF+Arial-BoldMT": true, "Symbol": true, "ZapfDingbats": true,
		"ArialNarrow": false, "Arial-Black": false, "Calibri": false, "Verdana": false,
		"PatternTextTest": false, "Bold": false, "MT": false, "": false,
	} {
		if got := esEstandarOAlias(nombre); got != quiero {
			t.Errorf("esEstandarOAlias(%q) = %v", nombre, got)
		}
	}
}

// TestAnchoEstandarFueraDeLaTabla: lo que no se descompone en una letra ASCII
// mide lo que en la Liberation que sustituye a la estándar, que son las
// anchuras AFM de Adobe. Y un código que /Differences renombra por debajo de
// 32, como los que usa el campo sin apariencia para la «ł», mide lo que su
// glifo: antes, 556 para todo.
func TestAnchoEstandarFueraDeLaTabla(t *testing.T) {
	for _, c := range []struct {
		tabla *[95]uint16
		texto string
		ancho float64
	}{
		{&anchosHelvetica, "ł", 222},
		{&anchosHelvetica, "Ł", 556},
		{&anchosHelvetica, "ß", 611},
		{&anchosHelvetica, "€", 556},
		{&anchosHelvetica, "’", 222},
		{&anchosHelveticaNegrita, "ł", 278},
		{&anchosTimes, "ł", 278},
		{&anchosTimes, "ß", 500},
		{&anchosTimesNegrita, "Ł", 667},
	} {
		if w, ok := anchoEstandar(c.tabla, c.texto); !ok || w != c.ancho {
			t.Errorf("%q mide %v (%v), no %v", c.texto, w, ok, c.ancho)
		}
	}

	const fuente = "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica" +
		" /Encoding << /BaseEncoding /WinAnsiEncoding /Differences [1 /lslash] >> >> >> >>"
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 10 Tf 5 50 Td (\001) Tj 20 Ts (x) Tj ET`, "/Resources "+fuente))
	if err != nil {
		t.Fatal(err)
	}
	frags, err := d.TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(frags) != 2 || frags[0].Texto != "ł" || math.Abs(frags[1].X-7.22) > 0.01 {
		t.Errorf("fragmentos %+v: quería «ł» y la «x» en 7,22", frags)
	}
}
