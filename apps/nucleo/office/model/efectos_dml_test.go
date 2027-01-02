// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// efectosDe son los del primer tramo con alguno de un HTML ya vuelto.
func efectosDe(html string) (xrun, bool) {
	for _, b := range parseHTMLDoc(html, true).blocks {
		if b.para == nil {
			continue
		}
		for _, r := range b.para.runs {
			if r.contorno.Px > 0 || r.sombra.Color != "" {
				return r, true
			}
		}
	}
	return xrun{}, false
}

// Cada muestra de la galería vuelve igual de Word y de PowerPoint. LibreOffice guarda la sombra y la
// letra hueca; de una rellena pierde el contorno, que no tiene.
func TestLosEfectosDeTextoVanYVuelven(t *testing.T) {
	t.Parallel()
	for _, m := range efectos.Muestras {
		estilo := "color:" + m.Color
		if m.Contorno != "" {
			estilo += ";" + efectos.PropContorno + ":" + m.Contorno
		}
		if m.Sombra != "" {
			estilo += ";" + efectos.PropSombra + ":" + m.Sombra
		}
		fuente := `<p>antes <span style="` + estilo + `">Aro</span> después</p>`
		quiero, _ := efectosDe(fuente)
		pasa := func(donde, html string, conContorno bool) {
			got, _ := efectosDe(html)
			c := quiero.contorno
			if !conContorno {
				c = efectos.Contorno{}
			}
			if got.text != "Aro" && (c.Px > 0 || quiero.sombra.Color != "") {
				t.Errorf("%s %s: el efecto no está donde estaba: %s", donde, m.ID, html)
				return
			}
			if got.contorno != c || got.sombra != quiero.sombra {
				t.Errorf("%s %s: vuelve %+v %+v y era %+v %+v\n%s", donde, m.ID, got.contorno, got.sombra, c, quiero.sombra, html)
			}
			if c.Px > 0 && got.color != quiero.color {
				t.Errorf("%s %s: la letra vuelve de color %s y era %s", donde, m.ID, got.color, quiero.color)
			}
		}
		for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
			conContorno := f == FormatOOXML || quiero.esHueca()
			_, vuelta := idaYVuelta(t, fuente, f)
			pasa("documento "+string(f), vuelta, conContorno)

			html, _ := json.Marshal(fuente)
			modelo := `{"slides":[{"boxes":[{"x":10,"y":10,"w":50,"h":50,"html":` + string(html) + `}]}]}`
			data, _, ext, err := Export(KindPresentation, "x", stateWithContent(t, "doc:slides", modelo), f)
			if err != nil {
				t.Fatal(err)
			}
			pasa(ext, reimportar(t, "x."+ext, data).Slides[0].Boxes[0].HTML, conContorno)
		}
	}
}

// Los de Word van al final de la letra, en el orden de su esquema, y en una parte que declara de quién
// son: sin eso Word da el fichero por roto.
func TestLosEfectosDeWordVanDeclarados(t *testing.T) {
	t.Parallel()
	const tramo = `<span style="color:#FFFFFF;-webkit-text-stroke:2px #DC2626;text-shadow:2px 2px 3px #94A3B8">Aro</span>`
	st := stateWithContent(t, "doc:html", `<p>`+tramo+`<sup data-footnote="n">`+tramo+`</sup></p>`)
	data, _, _, err := Export(KindDocument, "x", st, FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	partes := 0
	for nombre, parte := range zipParts(t, data) {
		raiz, _, lleva := strings.Cut(parte, "<w14:")
		if !lleva {
			continue
		}
		partes++
		for _, x := range []string{`xmlns:w14="` + nsW14 + `"`, `mc:Ignorable="w14"`, `xmlns:mc="` + nsMC + `"`} {
			if strings.Count(raiz, x) != 1 {
				t.Errorf("%s declara %d veces %s", nombre, strings.Count(raiz, x), x)
			}
		}
		if sombra, trazo := strings.Index(parte, "<w14:shadow"), strings.Index(parte, `<w14:textOutline w14:w="9525"`); sombra < 0 || trazo < sombra {
			t.Errorf("%s: la sombra (%d) va antes que el contorno (%d)", nombre, sombra, trazo)
		}
		if !strings.Contains(parte, `</w14:textOutline></w:rPr>`) {
			t.Errorf("%s: los efectos cierran la letra", nombre)
		}
	}
	if partes == 0 {
		t.Error("ninguna parte lleva los efectos")
	}
}

// Lo que escriben otros: el alfa de Word es lo que se transparenta, un contorno sin pintura no lo es, y
// los relieves de siempre (`w:outline` y `w:shadow`) se ven con su color.
func TestLosEfectosDeUnWordAjeno(t *testing.T) {
	t.Parallel()
	const w14 = ` xmlns:w14="` + nsW14 + `"`
	casos := []struct{ rPr, quiero string }{
		{`<w14:shadow` + w14 + ` w14:blurRad="38100" w14:dist="19050" w14:dir="0"><w14:srgbClr w14:val="000000"><w14:alpha w14:val="60000"/></w14:srgbClr></w14:shadow>`, `text-shadow:2px 0 4px #999999`},
		{`<w14:glow` + w14 + ` w14:rad="63500"><w14:schemeClr w14:val="accent1"/></w14:glow>`, `text-shadow:0 0 6.67px #4472C4`},
		{`<w14:textOutline` + w14 + ` w14:w="9525"><w14:noFill/><w14:round/></w14:textOutline>`, ``},
		{`<w14:textOutline` + w14 + ` w14:w="19050"><w14:gradFill><w14:gsLst><w14:gs w14:pos="0"><w14:srgbClr w14:val="2563EB"/></w14:gs><w14:gs w14:pos="100000"><w14:srgbClr w14:val="2563EB"/></w14:gs></w14:gsLst></w14:gradFill></w14:textOutline>`, `-webkit-text-stroke:4px #2563EB`},
		{`<w:outline/><w:color w:val="DC2626"/>`, `-webkit-text-stroke:2px #DC2626`},
		{`<w:shadow/>`, `text-shadow:2px 2px 0 #94A3B8`},
		{`<w:shadow w:val="0"/><w:outline w:val="0"/>`, ``},
	}
	for _, c := range casos {
		html := importarDocx(t, `<w:p><w:r><w:rPr>`+c.rPr+`</w:rPr><w:t>x</w:t></w:r></w:p>`, map[string]string{"word/theme/theme1.xml": temaDePrueba})
		if c.quiero == "" {
			if strings.Contains(html, "text-stroke") || strings.Contains(html, "text-shadow") {
				t.Errorf("%s no pinta nada y vuelve %s", c.rPr, html)
			}
			continue
		}
		if !strings.Contains(html, c.quiero) {
			t.Errorf("%s:\n vuelve %s\n quiero %s", c.rPr, html, c.quiero)
		}
	}
}
