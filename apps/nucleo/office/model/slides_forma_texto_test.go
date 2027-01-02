// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// El texto de una forma sale en el fichero con la tinta con que se lee en el editor, y al volver no
// se queda escrita: sigue siendo la de serie. Lo que sí tiene color lo conserva.
func TestTintaDelTextoDeUnaForma(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ relleno, tinta, quiero string }{
		{"#475569", "#0A0A0A", "#FFFFFF"},
		{"#FED7AA", "#0A0A0A", "#0A0A0A"},
		{"#FED7AA", "FFFFFF", "#0A0A0A"},
		{"transparent", "0A0A0A", "0A0A0A"},
		{"", "0A0A0A", "0A0A0A"},
	} {
		if got := TintaDeForma(c.relleno, c.tinta); got != c.quiero {
			t.Errorf("%q sobre %q: %q, quiero %q", c.tinta, c.relleno, got, c.quiero)
		}
	}
	const uno = `<p style="text-align:center">Paso 1</p>`
	const dos = `<p>Paso <span style="color:#DC2626">2</span></p>`
	m := jsonDe(t, slidesModel{Slides: []slideT{
		{ID: "s1", Boxes: []slideBox{
			{ID: "s1b1", X: 10, Y: 10, W: 30, H: 20, Kind: "shape", Shape: "rect", HTML: uno},
			{ID: "s1b2", X: 10, Y: 50, W: 30, H: 20, Kind: "shape", Shape: "rect", Fill: "#FED7AA", HTML: dos},
		}},
		// Con la tinta de la diapositiva invertida se mide contra esa, que es blanca.
		{ID: "s2", Bg: "#0A0A0A", Boxes: []slideBox{{ID: "s2b1", X: 10, Y: 10, W: 30, H: 20, Kind: "shape", Shape: "rect", Fill: "#FED7AA", HTML: uno}}},
	}})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)
	x := zipParts(t, pptx)
	mustContain(t, "slide1", x["ppt/slides/slide1.xml"], `<a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill>`)
	mustContain(t, "slide2", x["ppt/slides/slide2.xml"], `<a:solidFill><a:srgbClr val="0A0A0A"/></a:solidFill></a:rPr><a:t>Paso 1`)
	mustContain(t, "content", zipParts(t, odp)["content.xml"], `fo:color="#FFFFFF"`)
	for nombre, datos := range map[string][]byte{"f.pptx": pptx, "f.odp": odp} {
		b := reimportar(t, nombre, datos).Slides[0].Boxes
		if strings.Contains(strings.ToUpper(b[0].HTML), "FFFFFF") || !strings.Contains(b[0].HTML, "Paso 1") {
			t.Errorf("%s: la tinta de serie vuelve escrita: %s", nombre, b[0].HTML)
		}
		if !strings.Contains(strings.ToUpper(b[1].HTML), "DC2626") {
			t.Errorf("%s: se pierde el color propio: %s", nombre, b[1].HTML)
		}
	}
}
