// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/hex"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// comoSeVe da las letras en el orden en que se ven y, en árabe, en la forma que les toca.
func TestComoSeVe(t *testing.T) {
	t.Parallel()
	for texto, quiero := range map[string]string{
		"Hola (sí)":  "Hola (sí)",
		"שלום 12":    "12 םולש",
		"(שלום)":     "(םולש)",
		"سلام":       "\uFEE1\uFEFC\uFEB3",             // seen inicial, lam-alef final, mim suelta
		"باب":        "\uFE8F\uFE8E\uFE91",             // la alef no se une a la que sigue
		"بَ":         "\uFE8F\u064E",                   // la vocal, con su letra
		"(باب)":      "(\uFE8F\uFE8E\uFE91)",           // los paréntesis, del revés
		"زعبي abc 7": "abc 7 \uFEF2\uFE92\uFECB\uFEAF", // lo latino no se da la vuelta
		"ب\u200bب":   "ب\u200bب",                       // con un hueco de por medio no se sabe
		"中文":         "中文",
	} {
		if got := comoSeVe(texto); got != quiero {
			t.Errorf("%q: %+q, quiero %+q", texto, got, quiero)
		}
	}
}

// campoVisto es lo que redibuja el visor de un campo con /NeedAppearances: el nombre de la
// letra, el texto como va escrito y lo que ocupa.
func campoVisto(t *testing.T, valor, fuente string) (nombre pdfName, texto string, ancho float64) {
	t.Helper()
	l, ad := campoParaRedibujar(t, `/Rect [0 0 395 20] /DA (/F1 10 Tf 0 g)`, fuente)
	ad["V"] = cadenaUTF16(valor)
	_, escritas, recurso := redibujar(t, l, ad)
	fd, _ := recurso.(pdfDict)
	nombre, _ = fd["BaseFont"].(pdfName)
	crudo, err := hex.DecodeString(strings.Trim(escritas[0].cadena, "<>"))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range l.fuenteDeDict(fd, "").decodificar(pdfString(crudo)) {
		texto += g.texto
		ancho += g.ancho
	}
	return nombre, texto, ancho
}

// El visor escribe cualquier texto, tenga las letras distintas que tenga, con la Liberation
// que se parece a la del impreso. Pasadas 37, salía «?».
func TestElVisorEscribeCualquierTexto(t *testing.T) {
	t.Parallel()
	var muchos strings.Builder
	for i := range 60 {
		muchos.WriteRune(rune(0x4E00 + i))
	}
	nombre, texto, ancho := campoVisto(t, muchos.String()+"Añ ﾊ𠀀", timesNegritaDR)
	if texto != muchos.String()+"Añ ﾊ𠀀" {
		t.Errorf("escrito %q", texto)
	}
	serif := pdffuente.Serif(true, false)
	latino := float64(serif.Avance(serif.Glifo('A')) + serif.Avance(serif.Glifo('ñ')) + serif.Avance(serif.Glifo(' ')))
	if nombre != "LiberationSerif-Bold" || ancho != 60*1000+latino+500+1000 {
		t.Errorf("con %s mide %v; un ideograma es un cuadratín y el de ancho medio, la mitad", nombre, ancho)
	}
	for fuente, quiero := range map[string]pdfName{
		helveticaDR: "LiberationSans",
		courierDR:   "LiberationSans",
		strings.Replace(helveticaDR, "/Helvetica", "/Helvetica-BoldOblique", 1): "LiberationSans-BoldItalic",
		strings.Replace(helveticaDR, "/Helvetica", "/Times-Italic", 1):          "LiberationSerif-Italic",
	} {
		if nombre, _, _ := campoVisto(t, "Ω", fuente); nombre != quiero {
			t.Errorf("%s: con %s, quiero %s", fuente, nombre, quiero)
		}
	}
	// Y con esa se pinta.
	l, ad := campoParaRedibujar(t, `/Rect [0 0 395 20] /DA (/F1 10 Tf 0 g)`, timesNegritaDR)
	ad["V"] = cadenaUTF16("Ω")
	_, _, recurso := redibujar(t, l, ad)
	fd, _ := recurso.(pdfDict)
	if cara, _ := l.fuenteDeDict(fd, "").caraSfnt(); cara != serif.SFNT() {
		t.Error("no se pinta con la Liberation Serif negrita")
	}
}

// Lo que la Liberation no trae se pinta con una letra del sistema que lo tenga, en el sitio
// que ocupa en ella. Una de uso privado no se busca: en cada letra es otra cosa.
func TestLoQueFaltaConLetraDelSistema(t *testing.T) {
	sistema := conTablaName(t, letraQueDibuja(t, map[rune]rune{'\u0E01': 'H', '\uFE8F': 'W', '\uE001': 'M'}), "DejaVu Sans", "Book")
	oscuros := func(valor string) int {
		t.Helper()
		l, ad := campoParaRedibujar(t, `/Rect [0 0 395 40] /DA (/F1 30 Tf 0 g)`, helveticaDR)
		ad["V"] = cadenaUTF16(valor)
		img, err := l.d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		return pixelesOscuros(img)
	}
	conDirectoriosFuentes(t)
	if n := oscuros("ก"); n != 0 {
		t.Fatalf("sin letras del sistema se pintan %d píxeles para tailandés", n)
	}
	if n := oscuros("ب"); n == 0 {
		t.Errorf("el árabe de reserva debería pintar tinta incluso sin fuentes del sistema")
	}
	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{"dejavu.ttf": sistema}))
	if n := oscuros("ก"); n < 50 {
		t.Errorf("con la del sistema se pintan %d píxeles para tailandés", n)
	}
	if n := oscuros("ب"); n < 50 {
		t.Errorf("con la del sistema se pintan %d píxeles para árabe", n)
	}
	if n := oscuros("\uE001"); n != 0 {
		t.Errorf("la de uso privado pinta %d píxeles", n)
	}
	if _, _, ancho := campoVisto(t, "ب", helveticaDR); ancho < 900 || ancho > 1100 {
		t.Errorf("mide %v, quiero lo que la «W» de Go Regular", ancho)
	}
}

var reDelNavegador = regexp.MustCompile(`<text aria-hidden="true" class="[^"]*f\d+" [^>]*textLength="([^"]+)" lengthAdjust="spacingAndGlyphs"[^>]*>([^<]*)</text>`)

// Lo que ninguna letra a mano sabe dibujar lo pone en el SVG la del navegador, cada palabra
// de una pieza, en letras y en orden de lectura: el navegador une el árabe y le da la vuelta.
// En la web, que no tiene las del sistema, salía en blanco.
func TestLoQueFaltaLoPoneElNavegador(t *testing.T) {
	t.Parallel()
	svg := func(d *PDFDoc) (string, []string) {
		t.Helper()
		s, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
		if err != nil {
			t.Fatal(err)
		}
		puestas := reDelNavegador.FindAllStringSubmatch(s, -1)
		out := make([]string, len(puestas))
		for i, m := range puestas {
			out[i] = m[2] + " " + m[1]
		}
		return s, out
	}
	l, ad := campoParaRedibujar(t, `/Rect [0 0 395 20] /DA (/F1 10 Tf 1 0 0 rg)`, strings.Replace(helveticaDR, "/Helvetica", "/Times-BoldItalic", 1))
	ad["V"] = cadenaUTF16("中文 a<b 本 \uE001")
	s, puestas := svg(l.d)
	if !slices.Equal(puestas, []string{"中文 20", "本 10"}) {
		t.Errorf("del navegador: %q", puestas)
	}
	for _, q := range []string{`fill="#ff0000"`, `font-weight="bold"`, `font-style="italic"`, "font-family:Georgia"} {
		if !strings.Contains(s, q) {
			t.Errorf("falta %s", q)
		}
	}
	ad["V"] = cadenaUTF16("مرحبا سلام")
	if _, puestas = svg(l.d); !slices.Equal(puestas, []string{"سلام 15", "مرحبا 25"}) {
		t.Errorf("en árabe: %q", puestas)
	}
	// Lo que sí tiene letra no la lleva dos veces, ni lo invisible.
	ad["V"] = cadenaUTF16("Ω Жук")
	if s, _ = svg(l.d); strings.Contains(s, ">Ω<") && strings.Contains(s, "font-weight") {
		t.Error("la omega va con la letra del navegador")
	}
	japones := fuenteCJKSinIncrustar("Ryumin-Light", "90ms-RKSJ-H", "Japan1", "")
	if _, puestas = svg(paginaCJK(t, "BT /F1 40 Tf 10 10 Td <977696F1> Tj ET", japones)); !slices.Equal(puestas, []string{"要約 80"}) {
		t.Errorf("japonés sin incrustar: %q", puestas)
	}
	if _, puestas = svg(paginaCJK(t, "BT /F1 40 Tf 3 Tr 10 10 Td <977696F1> Tj ET", japones)); len(puestas) != 0 {
		t.Errorf("el invisible sale: %q", puestas)
	}
	// Con contorno, que es como muchos hacen la negrita, y hueco.
	s, puestas = svg(paginaCJK(t, "q 2 0 0 2 0 0 cm 0 0 1 RG 0.5 w BT /F1 20 Tf 2 Tr 5 5 Td <977696F1> Tj ET Q", japones))
	if !slices.Equal(puestas, []string{"要約 80"}) || !strings.Contains(s, ` fill="#000000" stroke=`) || !strings.Contains(s, `stroke="#0000ff" stroke-width="1"`) {
		t.Errorf("con contorno: %q\n%s", puestas, s)
	}
	s, puestas = svg(paginaCJK(t, "0 0 1 RG BT /F1 40 Tf 1 Tr 10 10 Td <977696F1> Tj ET", japones))
	if !slices.Equal(puestas, []string{"要約 80"}) || !strings.Contains(s, ` fill="none" stroke=`) {
		t.Errorf("hueco: %q\n%s", puestas, s)
	}
}
