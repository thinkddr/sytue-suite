// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
)

// los degradados de las pruebas: uno en diagonal, otro con una parada en medio que no llega a los
// lados, y uno radial.
var degradadosDePrueba = []string{
	"linear:45:#2563EB@0,#7C3AED@100", "linear:270:#C00000@10,#FFFFFF@50,#0A0A0A@90", "radial:#FFFFFF@0,#FACC15@30,#DC2626@100",
}

// TestLosDegradadosVanYVuelven: en los seis formatos vuelve el mismo, y no su color medio.
func TestLosDegradadosVanYVuelven(t *testing.T) {
	t.Parallel()
	cajas, figs := make([]slideBox, 0, len(degradadosDePrueba)), make([]sheetFigure, 0, len(degradadosDePrueba))
	var html strings.Builder
	for i, d := range degradadosDePrueba {
		x := float64(i * 30)
		cajas = append(cajas, slideBox{ID: d, X: x, Y: 10, W: 25, H: 30, Kind: "shape", Shape: "ellipse", Fill: d, HTML: "<p>Hola</p>"})
		figs = append(figs, sheetFigure{ID: d, Kind: "shape", Shape: "star", X: 60 + x*9, Y: 40, W: 90, H: 70, Fill: d, Text: "Hola"})
		html.WriteString(laminas.SanearForma("star", "200", "100", d, "#0A0A0A", "Hola").HTML("Estrella"))
	}
	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: cajas}}})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)
	for nombre, f := range map[string][]byte{"f.pptx": pptx, "f.odp": odp} {
		for i, b := range reimportar(t, nombre, f).Slides[0].Boxes {
			if b.Fill != degradadosDePrueba[i] {
				t.Errorf("%s: %s vuelve %s", nombre, degradadosDePrueba[i], b.Fill)
			}
		}
	}
	libro, err := json.Marshal(sheetModel{Sheets: []sheetData{{Name: "H", Cells: map[string]string{"A1": "x"}, Figures: figs}}})
	if err != nil {
		t.Fatal(err)
	}
	hoja := stateWithContent(t, "doc:sheet", string(libro))
	xlsx, err := buildXlsx(hoja)
	if err != nil {
		t.Fatal(err)
	}
	ods, _, _, err := exportODF(KindSpreadsheet, "H", hoja, nil)
	if err != nil {
		t.Fatal(err)
	}
	for nombre, f := range map[string][]byte{"f.xlsx": xlsx, "f.ods": ods} {
		res, err := Import(nombre, f)
		if err != nil {
			t.Fatal(err)
		}
		for i, f := range figurasDe(t, res.Content) {
			if f.Fill != degradadosDePrueba[i] {
				t.Errorf("%s: %s vuelve %s", nombre, degradadosDePrueba[i], f.Fill)
			}
		}
	}
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindDocument, "", stateWithContent(t, "doc:html", "<p>Antes</p>"+html.String()+"<p>Después</p>"), formato)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(r.Content, html.String()) {
			t.Errorf("%s:\n%s\ny era\n%s", ext, r.Content, html.String())
		}
	}
	for x, parte := range map[string]string{
		`<a:gradFill rotWithShape="1"><a:gsLst><a:gs pos="0"><a:srgbClr val="2563EB"/></a:gs><a:gs pos="100000"><a:srgbClr val="7C3AED"/></a:gs></a:gsLst><a:lin ang="2700000" scaled="1"/></a:gradFill>`: zipParts(t, pptx)["ppt/slides/slide1.xml"],
		`draw:style="linear" draw:angle="45deg" draw:border="0%" draw:start-color="#2563EB" draw:end-color="#7C3AED" draw:start-intensity="100%" draw:end-intensity="100%"/>`:                             zipParts(t, odp)["styles.xml"],
	} {
		if !strings.Contains(parte, x) {
			t.Errorf("falta %s en\n%s", x, parte)
		}
	}
	datos, _ := pdfDeDiapos(t, "degradados", m, "")
	if n := bytes.Count(datos, []byte("/ShadingType 2")); n != 2 || !bytes.Contains(datos, []byte("/ShadingType 3")) {
		t.Errorf("el PDF lleva %d degradados lineales", n)
	}
	pdfDocus(t, html.String())
}

// TestLosDegradadosDeOtrosProgramas: los que no son como los del editor entran por el más parecido.
func TestLosDegradadosDeOtrosProgramas(t *testing.T) {
	t.Parallel()
	esquema := func(string) string { return "4472C4" }
	paradas := `<gsLst><gs pos="0"><schemeClr val="accent1"/></gs><gs pos="100000"><srgbClr val="000000"><alpha val="50000"/></srgbClr></gs></gsLst>`
	for x, quiero := range map[string]string{
		`<gradFill>` + paradas + `<lin ang="5400000" scaled="0"/></gradFill>`:                                                       "linear:90:#4472C4@0,#808080@100",
		`<gradFill>` + paradas + `<lin ang="18900000"/></gradFill>`:                                                                 "linear:315:#4472C4@0,#808080@100",
		`<gradFill>` + paradas + `<path path="rect"/></gradFill>`:                                                                   "radial:#4472C4@0,#808080@100",
		`<gradFill>` + paradas + `<path path="circle"><fillToRect l="100000" b="100000"/></path></gradFill>`:                        "linear:135:#4472C4@0,#808080@100",
		`<gradFill><gsLst><gs pos="0"><srgbClr val="112233"/></gs><gs pos="100000"><srgbClr val="112233"/></gs></gsLst></gradFill>`: "",
		`<solidFill><srgbClr val="112233"/></solidFill>`:                                                                            "",
	} {
		dec := xml.NewDecoder(strings.NewReader(x))
		se, _ := dec.Token()
		p := rellenoDML(dec, se.(xml.StartElement), esquema) //nolint:forcetypeassert // lo acaba de escribir la prueba
		if s := p.degradado.texto(rgbDML{1, 1, 1, 1}); s != quiero || !p.hay {
			t.Errorf("%s entra como %q y quería %q", x, s, quiero)
		}
	}
	const colores = ` start-color="#ff0000" end-color="#0000ff"`
	for x, quiero := range map[string]string{
		`<gradient style="linear" angle="450"` + colores + `/>`:            "linear:45:#FF0000@0,#0000FF@100",
		`<gradient style="linear" angle="0" border="20%"` + colores + `/>`: "linear:90:#FF0000@20,#0000FF@100",
		`<gradient style="axial" angle="90deg"` + colores + `/>`:           "linear:0:#FF0000@0,#0000FF@50,#FF0000@100",
		`<gradient style="ellipsoid" cx="10%"` + colores + `/>`:            "radial:#0000FF@0,#FF0000@100",
		`<gradient style="linear"` + colores + `><gradient-stop offset="0" color-value="#ffffff"/><gradient-stop offset="0.4" color-value="#00ff00"/></gradient>`: "linear:90:#FFFFFF@0,#00FF00@40",
		`<gradient style="linear" start-color="rojo" end-color="#0000ff"/>`:                                                                                       "",
	} {
		dec := xml.NewDecoder(strings.NewReader(x))
		se, _ := dec.Token()
		if s := degradadoODF(dec, se.(xml.StartElement)); s != quiero { //nolint:forcetypeassert // ídem
			t.Errorf("%s entra como %q y quería %q", x, s, quiero)
		}
	}
}
