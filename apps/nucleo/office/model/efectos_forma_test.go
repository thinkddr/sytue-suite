// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/json"
	"testing"
)

// TestLosEfectosDeUnaFormaVanYVuelven: juntos y sueltos, en los cuatro formatos y con la sombra.
func TestLosEfectosDeUnaFormaVanYVuelven(t *testing.T) {
	t.Parallel()
	foto := pngDePrueba(t)
	cajas := []slideBox{
		{ID: "a", X: 5, Y: 10, W: 20, H: 20, Kind: "shape", Shape: "star", Fill: "#C00000", Glow: "8 #2563EB", Reflect: "35 0", Inner: "5 4 45"},
		{ID: "b", X: 30, Y: 10, W: 20, H: 20, Kind: "image", Src: foto, Soft: 6, Reflect: "90 8", Bevel: "angle 8", Alt: "Foto"},
		{ID: "c", X: 55, Y: 10, W: 20, H: 20, Kind: "shape", Shape: "ellipse", Fill: "#FACC15", Glow: "18 #DC2626", Soft: 12, Shadow: true, Inner: "9 0 0", Bevel: "circle 6"},
	}
	figs := make([]sheetFigure, len(cajas))
	for i, b := range cajas {
		figs[i] = sheetFigure{
			ID: b.ID, Kind: b.Kind, Shape: b.Shape, Src: b.Src, X: 60 + b.X*9, Y: 40, W: 90, H: 70, Fill: b.Fill, Glow: b.Glow, Soft: b.Soft, Reflect: b.Reflect, Inner: b.Inner, Bevel: b.Bevel, Shadow: b.Shadow,
		}
	}
	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: cajas}}})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)
	for nombre, f := range map[string][]byte{"f.pptx": pptx, "f.odp": odp} {
		for i, b := range reimportar(t, nombre, f).Slides[0].Boxes {
			if c := cajas[i]; b.Glow != c.Glow || b.Soft != c.Soft || b.Shadow != c.Shadow {
				t.Errorf("%s: la %s vuelve con %q, %v y sombra %v", nombre, c.ID, b.Glow, b.Soft, b.Shadow)
			}
			if c := cajas[i]; nombre == "f.pptx" && (b.Reflect != c.Reflect || b.Inner != c.Inner || b.Bevel != c.Bevel) { // LibreOffice no los tiene
				t.Errorf("la %s vuelve con el reflejo %q, la sombra interior %q y el bisel %q", c.ID, b.Reflect, b.Inner, b.Bevel)
			}
		}
	}
	diapo, estilos := zipParts(t, pptx)["ppt/slides/slide1.xml"], zipParts(t, odp)["content.xml"]
	mustContain(t, "el resplandor", diapo, `<a:effectLst><a:glow rad="101600"><a:srgbClr val="2563EB"><a:alpha val="60000"/></a:srgbClr></a:glow><a:innerShdw blurRad="63500" dist="50800" dir="2700000"><a:srgbClr val="000000"><a:alpha val="50000"/></a:srgbClr></a:innerShdw><a:reflection blurRad="6350" stA="50000" endA="300" endPos="35000" dist="0" dir="5400000" sy="-100000" algn="bl" rotWithShape="1"/></a:effectLst>`)
	mustContain(t, "los bordes suaves", diapo, `</a:outerShdw><a:softEdge rad="152400"/></a:effectLst>`)
	mustContain(t, "el bisel", diapo, `</a:effectLst><a:scene3d><a:camera prst="orthographicFront"/><a:lightRig rig="threePt" dir="t"/></a:scene3d><a:sp3d><a:bevelT w="101600" h="101600" prst="angle"/></a:sp3d></p:spPr>`)
	mustContain(t, "el resplandor de LibreOffice", estilos, `loext:glow-color="#2563EB" loext:glow-transparency="40%"`)
	mustContain(t, "los bordes de LibreOffice", estilos, `loext:softedge-radius="`)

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
			if c := figs[i]; f.Glow != c.Glow || f.Soft != c.Soft || f.Shadow != c.Shadow {
				t.Errorf("%s: la %s vuelve con %q, %v y sombra %v", nombre, c.ID, f.Glow, f.Soft, f.Shadow)
			}
			if c := figs[i]; nombre == "f.xlsx" && (f.Reflect != c.Reflect || f.Inner != c.Inner || f.Bevel != c.Bevel) {
				t.Errorf("la %s de la hoja vuelve con el reflejo %q, la sombra interior %q y el bisel %q", c.ID, f.Reflect, f.Inner, f.Bevel)
			}
		}
	}
	// PDF no difumina: los halos y lo de bordes suaves van como imágenes.
	datos, inf := pdfDeDiapos(t, "efectos", m, "")
	if n := bytes.Count(datos, []byte("/Subtype /Image")); n < 9 || inf.ImagenesPerdidas != 0 {
		t.Errorf("el PDF lleva %d imágenes y pierde %d", n, inf.ImagenesPerdidas)
	}
	if _, _, err := ExportPDFAccesible(KindSpreadsheet, "H", "es", hoja); err != nil {
		t.Error(err)
	}
}
