// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

// diaposConAlt es una presentación con una imagen descrita (con un «&» y un salto que el
// texto alternativo aplana) y otra sin describir.
func diaposConAlt(t *testing.T) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"slides": []map[string]any{{
		"id": "s1",
		"boxes": []map[string]any{
			{
				"id": "a", "x": 10, "y": 10, "w": 30, "h": 30, "kind": "image", "html": "", "src": onePxPNG,
				"alt": "Gráfico de ventas\n  de 2026 & previsión",
			},
			{"id": "b", "x": 50, "y": 10, "w": 30, "h": 30, "kind": "image", "html": "", "src": onePxPNG},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// imagenesImportadas son los textos alternativos de las imágenes de una presentación importada.
func imagenesImportadas(t *testing.T, nombre string, datos []byte) []string {
	t.Helper()
	res, err := Import(nombre, datos)
	if err != nil {
		t.Fatalf("importar %s: %v", nombre, err)
	}
	var m slidesModel
	if err := json.Unmarshal([]byte(res.Content), &m); err != nil {
		t.Fatalf("modelo de %s: %v", nombre, err)
	}
	var alts []string
	for _, s := range m.Slides {
		for _, b := range s.Boxes {
			if b.Kind == "image" {
				alts = append(alts, b.Alt)
			}
		}
	}
	return alts
}

// TestElTextoAlternativoDeUnaImagenSaleEnElPptx: `descr` en el <p:cNvPr> de la imagen
// descrita (escapado y en una línea); la que no lo lleva sale sin él. Y vuelve al importar.
func TestElTextoAlternativoDeUnaImagenSaleEnElPptx(t *testing.T) {
	t.Parallel()
	s := stateWithContent(t, "doc:slides", diaposConAlt(t))
	datos, _, _, err := Export(KindPresentation, "Alt", s, FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	diapo := zipParts(t, datos)["ppt/slides/slide1.xml"]
	if !strings.Contains(diapo, `descr="Gráfico de ventas de 2026 &amp; previsión"`) {
		t.Errorf("la imagen descrita no lleva su descr:\n%s", diapo)
	}
	if strings.Count(diapo, "descr=") != 1 {
		t.Errorf("la imagen sin describir sale con descr:\n%s", diapo)
	}
	alts := imagenesImportadas(t, "alt.pptx", datos)
	if len(alts) != 2 || alts[0] != "Gráfico de ventas de 2026 & previsión" || alts[1] != "" {
		t.Errorf("al importar el .pptx: %q", alts)
	}
}

// TestElTextoAlternativoDeUnaImagenSaleEnElOdp: `svg:title` en el draw:frame de la
// imagen, como el de las imágenes del .odt; y de vuelta al importar, también de un
// `svg:desc` si no hay título.
func TestElTextoAlternativoDeUnaImagenSaleEnElOdp(t *testing.T) {
	t.Parallel()
	s := stateWithContent(t, "doc:slides", diaposConAlt(t))
	datos, _, _, err := Export(KindPresentation, "Alt", s, FormatODF)
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, datos)
	contenido := partes["content.xml"]
	if !strings.Contains(contenido, `<svg:title>Gráfico de ventas de 2026 &amp; previsión</svg:title></draw:frame>`) {
		t.Errorf("el marco de la imagen no lleva su svg:title:\n%s", contenido)
	}
	if strings.Count(contenido, "<svg:title>") != 1 {
		t.Errorf("la imagen sin describir sale con svg:title")
	}
	alts := imagenesImportadas(t, "alt.odp", datos)
	if len(alts) != 2 || alts[0] != "Gráfico de ventas de 2026 & previsión" || alts[1] != "" {
		t.Errorf("al importar el .odp: %q", alts)
	}
	// Un .odp de LibreOffice con la descripción solo en svg:desc.
	conDesc := strings.Replace(contenido, `<svg:title>Gráfico de ventas de 2026 &amp; previsión</svg:title>`,
		`<svg:desc>Solo la descripción</svg:desc>`, 1)
	partes["content.xml"] = conDesc
	entradas := map[string][]byte{}
	for k, v := range partes {
		entradas[k] = []byte(v)
	}
	if alts := imagenesImportadas(t, "desc.odp", zipDe(t, entradas)); len(alts) == 0 || alts[0] != "Solo la descripción" {
		t.Errorf("con svg:desc: %q", alts)
	}
}

// TestLaAlternativaDeGraficosYFormasYElAdornoVanYVuelven: un gráfico, una forma (con texto o sin
// él) y una línea descritos salen descritos, y lo marcado como adorno, con la marca de cada
// formato; un cuadro de texto no lleva ni lo uno ni lo otro.
func TestLaAlternativaDeGraficosYFormasYElAdornoVanYVuelven(t *testing.T) {
	t.Parallel()
	caja := func(id, kind string, x int, mas map[string]any) map[string]any {
		b := map[string]any{"id": id, "x": x, "y": 10, "w": 10, "h": 30, "kind": kind, "html": ""}
		maps.Copy(b, mas)
		return b
	}
	grafico := map[string]any{"type": "bar", "grid": [][]string{{"", "A"}, {"x", "1"}}}
	contenido, err := json.Marshal(map[string]any{"slides": []map[string]any{{"id": "s1", "boxes": []any{
		caja("a", "image", 5, map[string]any{"src": onePxPNG, "decorative": true}),
		caja("b", "chart", 20, map[string]any{"chart": grafico, "alt": "Sube <un> 3 %"}),
		caja("c", "shape", 35, map[string]any{"shape": "rect", "alt": "Siguiente", "link": "https://sytue.eu/"}),
		caja("d", "shape", 50, map[string]any{"shape": "star", "decorative": true, "link": "https://sytue.eu/"}),
		caja("e", "shape", 65, map[string]any{"shape": "line", "alt": "Hasta aquí"}),
		caja("f", "shape", 80, map[string]any{"shape": "ellipse", "alt": "Paso", "html": "<p>1</p>"}),
		caja("g", "text", 90, map[string]any{"html": "<p>Texto</p>"}),
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]string{"image": "adorno", "chart": "Sube <un> 3 %", "rect": "Siguiente", "star": "adorno", "line": "Hasta aquí", "ellipse": "Paso", "text": ""}
	for formato, marca := range map[BlobFormat]string{FormatOOXML: `<adec:decorative `, FormatODF: ` loext:decorative="true" `} {
		s := stateWithContent(t, "doc:slides", string(contenido))
		datos, _, ext, err := Export(KindPresentation, "Alt", s, formato)
		if err != nil {
			t.Fatal(err)
		}
		partes := zipParts(t, datos)
		if n := strings.Count(partes["ppt/slides/slide1.xml"]+partes["content.xml"], marca); n != 2 {
			t.Errorf("%s: %d adornos, quiero 2", ext, n)
		}
		res, err := Import("alt."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		var m slidesModel
		if err := json.Unmarshal([]byte(res.Content), &m); err != nil {
			t.Fatal(err)
		}
		tengo := map[string]string{}
		for _, b := range m.Slides[0].Boxes {
			alt := b.Alt
			if b.adorno() {
				alt = "adorno"
			}
			tengo[cmp.Or(b.Shape, b.Kind)] = alt
		}
		if !maps.Equal(tengo, quiero) {
			t.Errorf("%s: %v\nquiero %v", ext, tengo, quiero)
		}
	}
}
