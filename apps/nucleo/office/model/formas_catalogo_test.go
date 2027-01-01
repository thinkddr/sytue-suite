// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// formasDelCatalogo son sus nombres.
func formasDelCatalogo() (ids []string) {
	for _, g := range escena.FormasPorGrupo() {
		for _, f := range g.Formas {
			if escena.DeCatalogo(f) {
				ids = append(ids, f)
			}
		}
	}
	return ids
}

// Cada forma del catálogo sale con su nombre de Office y vuelve siendo ella, con su texto y su
// color, en los dos formatos de cada editor.
func TestLasFormasDelCatalogoVanYVuelven(t *testing.T) {
	t.Parallel()
	ids := formasDelCatalogo()
	diapo, contenido := vanYVuelven(t, ids)
	for _, id := range ids {
		if !strings.Contains(diapo, `<a:prstGeom prst="`+id+`">`) {
			t.Errorf("%s no sale en el .pptx", id)
		}
		if !strings.Contains(contenido, `draw:type="ooxml-`+id+`" draw:enhanced-path="`) {
			t.Errorf("%s no sale en el .odp", id)
		}
	}
}

// vanYVuelven saca esas formas a los cuatro ficheros y comprueba que vuelven siendo ellas. Devuelve la
// diapositiva del .pptx y el contenido del .odp.
func vanYVuelven(t *testing.T, ids []string) (diapo, contenido string) {
	t.Helper()
	cajas, figs := make([]slideBox, 0, len(ids)), make([]sheetFigure, 0, len(ids))
	for i, id := range ids {
		x, y := float64(i%8*12), float64(i/8*13)
		cajas = append(cajas, slideBox{ID: "b" + id, X: x, Y: y, W: 10, H: 11, Kind: "shape", Shape: id, Fill: "#C00000", HTML: "<p>" + id + "</p>"})
		figs = append(figs, sheetFigure{ID: "f" + id, Kind: "shape", Shape: id, X: 60 + x*9, Y: 40 + y*9, W: 90, H: 70, Fill: "#C00000", Text: id})
	}
	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: cajas}}})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)
	diapo, contenido = zipParts(t, pptx)["ppt/slides/slide1.xml"], zipParts(t, odp)["content.xml"]
	for nombre, f := range map[string][]byte{"f.pptx": pptx, "f.odp": odp} {
		vuelven := reimportar(t, nombre, f).Slides[0].Boxes
		if len(vuelven) != len(ids) {
			t.Fatalf("%s: vuelven %d de %d", nombre, len(vuelven), len(ids))
		}
		for i, b := range vuelven {
			if b.Shape != ids[i] || b.Fill != "#C00000" || !strings.Contains(b.HTML, ids[i]) {
				t.Errorf("%s: %s vuelve %+v", nombre, ids[i], b)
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
		vuelven := figurasDe(t, res.Content)
		if len(vuelven) != len(ids) {
			t.Fatalf("%s: vuelven %d de %d", nombre, len(vuelven), len(ids))
		}
		for i, f := range vuelven {
			if f.Shape != ids[i] || f.Fill != "#C00000" || f.Text != ids[i] {
				t.Errorf("%s: %s vuelve %+v", nombre, ids[i], f)
			}
		}
	}
	return diapo, contenido
}

// Las que no están entran como la que más se les parece, y la que no se parece a ninguna, con la
// caja de su texto.
func TestLasFormasQueNoEstanEntranComoLaMasParecida(t *testing.T) {
	t.Parallel()
	for prst, quiere := range map[string]string{
		"rect": "", "line": "line", "straightConnector1": "line", "star5": "star", "can": "cylinder",
		"wedgeRectCallout": "callout", "star12": "star8", "flowChartDecision": "diamond", "gear6": "",
	} {
		if s := prstToShape(prst); s != quiere {
			t.Errorf("%s entra como %q, quería %q", prst, s, quiere)
		}
	}
	for tipo, quiere := range map[string]string{
		"rectangle": "rect", "isosceles-triangle": "triangle", "cross": "plus", "flowchart-data": "flowChartInputOutput",
		"ooxml-star12": "star8", "ooxml-gear6": "rect", "mso-spt99": "rect",
	} {
		if s := odpShapeOf(tipo, "", "", ""); s != quiere {
			t.Errorf("%s entra como %q, quería %q", tipo, s, quiere)
		}
	}
	for id := range prstParecidos {
		if s := prstToShape(id); prstDe(s) == "" {
			t.Errorf("%s entra como %q, que no existe", id, s)
		}
	}
	for id, s := range odpAjenas {
		if prstDe(s) == "" {
			t.Errorf("%s entra como %q, que no existe", id, s)
		}
	}
}
