// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"reflect"
	"strings"
	"testing"
)

// Las presentaciones personalizadas van y vuelven: en su orden, con una diapositiva repetida, sin
// las que ya no están y sin los pases que se quedan vacíos.
func TestPasesIdaYVuelta(t *testing.T) {
	t.Parallel()
	m := jsonDe(t, slidesModel{
		Slides: []slideT{{ID: "a", Boxes: []slideBox{}}, {ID: "b", Boxes: []slideBox{}}, {ID: "c", Boxes: []slideBox{}}},
		Shows: []slidePase{
			{ID: "x", Name: "Para el <consejo>", Slides: []string{"c", "borrada", "a", "c"}},
			{ID: "y", Name: "Vacía", Slides: []string{"borrada"}},
			{ID: "z", Name: "Corta", Slides: []string{"b"}},
		},
	})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)
	pres := zipParts(t, pptx)["ppt/presentation.xml"]
	last := -1
	for _, o := range []string{"<p:sldIdLst>", "<p:sldSz ", "<p:notesSz ", "<p:custShowLst>", "<p:defaultTextStyle>"} {
		i := strings.Index(pres, o)
		if i <= last {
			t.Fatalf("%s fuera de orden en %s", o, pres)
		}
		last = i
	}
	if err := xml.Unmarshal([]byte(pres), new(xnode)); err != nil {
		t.Fatal(err)
	}
	mustContain(t, "odp", zipParts(t, odp)["content.xml"],
		`<presentation:settings><presentation:show presentation:name="Para el &lt;consejo&gt;" presentation:pages="Diapositiva 3,Diapositiva 1,Diapositiva 3"/>`)
	quiero := []slidePase{
		{ID: "p1", Name: "Para el <consejo>", Slides: []string{"s3", "s1", "s3"}},
		{ID: "p2", Name: "Corta", Slides: []string{"s2"}},
	}
	for nombre, datos := range map[string][]byte{"f.pptx": pptx, "f.odp": odp} {
		if got := reimportar(t, nombre, datos).Shows; !reflect.DeepEqual(got, quiero) {
			t.Errorf("%s: %+v", nombre, got)
		}
	}
	// Un nombre de página con una coma dentro, que puede traer un .odp ajeno.
	var otro slidesModel
	otro.leerPaseODP(xml.StartElement{Attr: []xml.Attr{{Name: xml.Name{Local: "name"}, Value: "Q"}, {Name: xml.Name{Local: "pages"}, Value: "Uno, dos,Nada,Tres"}}},
		map[string]string{"Uno, dos": "s1", "Tres": "s2"})
	if len(otro.Shows) != 1 || !reflect.DeepEqual(otro.Shows[0].Slides, []string{"s1", "s2"}) {
		t.Errorf("con comas: %+v", otro.Shows)
	}
}
