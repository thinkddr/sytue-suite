// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"math"
	"strings"
	"testing"
)

// Una línea y una flecha se ven fuera como en el editor —de lado a lado por el medio de su caja, la
// flecha con la punta al final— y vuelven a su sitio. VISTO EN ROJO: salía la diagonal de la caja,
// y la flecha, de bloque.
func TestLineaYFlechaSalenComoSeVen(t *testing.T) {
	t.Parallel()
	quiero := []slideBox{
		{ID: "s1b1", X: 10, Y: 10, W: 40, H: 30, Kind: "shape", Shape: "line"},
		{ID: "s1b2", X: 10, Y: 60, W: 40, H: 4.444, Kind: "shape", Shape: "arrow", Rot: 30, Stroke: "#2563EB"},
	}
	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: quiero}}})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)

	x := zipParts(t, pptx)["ppt/slides/slide1.xml"]
	for _, s := range []string{
		`name="Line 2"`, `<a:off x="1219200" y="1714500"/><a:ext cx="4876800" cy="1"/>`, // el medio de la caja
		`name="Arrow 3"`, `<a:xfrm rot="1800000">`, `<a:tailEnd type="arrow"/>`, `<a:ln w="38100">`, // 3 px
	} {
		mustContain(t, "slide1", x, s)
	}
	if strings.Contains(x, "rightArrow") {
		t.Error("la flecha sale de bloque")
	}
	c := zipParts(t, odp)["content.xml"]
	// 33,867 × 19,05 cm: del 10 % al 50 % a lo ancho y al 25 % de alto.
	mustContain(t, "content", c, `svg:x1="3.387cm" svg:y1="4.763cm" svg:x2="16.933cm" svg:y2="4.763cm"`)
	mustContain(t, "content", c, `draw:marker-end="Sytue_20_flecha"`)

	for nombre, datos := range map[string][]byte{"l.pptx": pptx, "l.odp": odp} {
		got := reimportar(t, nombre, datos).Slides[0].Boxes
		if len(got) != 2 {
			t.Fatalf("%s: %+v", nombre, got)
		}
		for i, q := range quiero {
			g := got[i]
			if g.Kind != "shape" || g.Shape != q.Shape || g.StrokeWidth != 0 || math.Abs(g.Rot-q.Rot) > 0.1 || g.FlipH || g.Stroke != cmpOr(q.Stroke, "#0A0A0A") {
				t.Errorf("%s: %+v", nombre, g)
			}
			a, b := q.extremos(960, 540)
			p, z := g.extremos(960, 540)
			if math.Hypot(a.x-p.x, a.y-p.y) > 0.2 || math.Hypot(b.x-z.x, b.y-z.y) > 0.2 {
				t.Errorf("%s, %s: va de %v a %v y tenía que ir de %v a %v", nombre, q.Shape, p, z, a, b)
			}
		}
	}
}

// Lo que se exportó cuando salía la caja vuelve con su caja, que es como se dibujó.
func TestLineaDeAntesVuelveComoSeDibujo(t *testing.T) {
	t.Parallel()
	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: []slideBox{
		{ID: "a", X: 10, Y: 10, W: 40, H: 30, Kind: "shape", Shape: "rect"},
		{ID: "b", X: 10, Y: 60, W: 40, H: 30, Kind: "shape", Shape: "rect"},
	}}}})
	p := zipParts(t, exportarPptx(t, m))
	const slide = "ppt/slides/slide1.xml"
	p[slide] = strings.Replace(p[slide], `prst="rect"`, `prst="line"`, 1)
	p[slide] = strings.Replace(p[slide], `prst="rect"`, `prst="rightArrow"`, 1)
	o := zipParts(t, exportarOdp(t, m))
	i, f := strings.Index(o["content.xml"], "<draw:rect "), strings.Index(o["content.xml"], "</draw:rect>")
	viejo := o["content.xml"][i : f+len("</draw:rect>")]
	estilo := viejo[strings.Index(viejo, "draw:style-name"):strings.Index(viejo, "svg:x=")]
	o["content.xml"] = strings.Replace(o["content.xml"], viejo, `<draw:line `+estilo+
		`svg:x1="3.387cm" svg:y1="1.905cm" svg:x2="16.933cm" svg:y2="7.62cm"><text:p/></draw:line>`, 1)
	for nombre, partes := range map[string]map[string]string{"v.pptx": p, "v.odp": o} {
		b := reimportar(t, nombre, zipStore(t, partes)).Slides[0].Boxes[0]
		if b.Shape != "line" || math.Abs(b.X-10) > 0.1 || math.Abs(b.Y-10) > 0.1 || math.Abs(b.W-40) > 0.1 || math.Abs(b.H-30) > 0.1 || b.Rot != 0 {
			t.Errorf("%s: %+v", nombre, b)
		}
	}
	if b := reimportar(t, "v.pptx", zipStore(t, p)).Slides[0].Boxes[1]; b.Shape != "arrow" || b.H != 30 || b.Stroke != "#0A0A0A" {
		t.Errorf("flecha de antes: %+v", b)
	}
}

// La punta del principio va y vuelve, sola o con la del final.
func TestLineaConDosPuntas(t *testing.T) {
	t.Parallel()
	quiero := []slideBox{
		{ID: "a", X: 10, Y: 10, W: 40, H: 5, Kind: "shape", Shape: "arrow", StartArrow: true, Rot: 30, HTML: "<p>Ida y vuelta</p>"},
		{ID: "b", X: 10, Y: 60, W: 40, H: 5, Kind: "shape", Shape: "line", StartArrow: true},
	}
	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: quiero}}})
	pptx, odp := exportarPptx(t, m), exportarOdp(t, m)
	x := zipParts(t, pptx)["ppt/slides/slide1.xml"]
	mustContain(t, "slide1", x, `<a:headEnd type="arrow"/><a:tailEnd type="arrow"/></a:ln>`)
	mustContain(t, "slide1", x, `<a:headEnd type="arrow"/></a:ln>`)
	for nombre, datos := range map[string][]byte{"l.pptx": pptx, "l.odp": odp} {
		got := reimportar(t, nombre, datos).Slides[0].Boxes
		if len(got) != 2 || got[0].Shape != "arrow" || !got[0].StartArrow || math.Abs(got[0].Rot-30) > 0.1 {
			t.Fatalf("%s: con dos puntas vuelve %+v", nombre, got)
		}
		// Con una sola, al principio: la misma línea, dibujada al revés.
		p, z := got[1].extremos(960, 540)
		if got[1].Shape != "arrow" || got[1].StartArrow || p.x < z.x {
			t.Errorf("%s: con una al principio vuelve %+v", nombre, got[1])
		}
	}

	// La de bloque de otros programas, con su texto o sin él, es una forma y no un trazo.
	p := zipParts(t, pptx)
	const slide = "ppt/slides/slide1.xml"
	p[slide] = strings.ReplaceAll(p[slide], `prst="line"`, `prst="leftRightArrow"`)
	b := reimportar(t, "otro.pptx", zipStore(t, p)).Slides[0].Boxes
	if b[0].Shape != "leftRightArrow" || b[0].StartArrow || b[1].Shape != "leftRightArrow" || b[1].StartArrow {
		t.Errorf("de bloque: %+v", b)
	}
	for tipo, forma := range map[string]string{"left-right-arrow": "leftRightArrow", "left-arrow": "leftArrow", "right-arrow": "rightArrow", "ooxml-heart": "heart"} {
		o := zipParts(t, exportarOdp(t, jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: []slideBox{{ID: "a", X: 10, Y: 10, W: 40, H: 30, Kind: "shape", Shape: "star"}}}}})))
		o["content.xml"] = strings.ReplaceAll(o["content.xml"], `draw:type="star5"`, `draw:type="`+tipo+`"`)
		o["meta.xml"] = "<office:meta><meta:generator>Otro</meta:generator></office:meta>"
		b := reimportar(t, "otro.odp", zipStore(t, o)).Slides[0].Boxes[0]
		if b.Shape != forma || b.StartArrow || b.FlipH {
			t.Errorf("%s de otro programa: %+v", tipo, b)
		}
	}
}

// Las líneas y las flechas de otros programas: de esquina a esquina, con la punta donde la digan,
// también dentro de un grupo escalado; y las de bloque, que son formas.
func TestLineasDeOtrosProgramas(t *testing.T) {
	t.Parallel()
	m := jsonDe(t, slidesModel{Slides: []slideT{{ID: "s1", Boxes: []slideBox{{ID: "a", X: 10, Y: 10, W: 40, H: 30, Kind: "text", HTML: "<p>x</p>"}}}}})
	p := zipParts(t, exportarPptx(t, m))
	const slide = "ppt/slides/slide1.xml"
	forma := func(id, nombre, xfrm, geom, dentro, texto string) string {
		return `<p:sp><p:nvSpPr><p:cNvPr id="` + id + `" name="` + nombre + `"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr>` + xfrm +
			`<a:prstGeom prst="` + geom + `"><a:avLst/></a:prstGeom>` + dentro + `</p:spPr><p:txBody><a:bodyPr/><a:p>` + texto + `</a:p></p:txBody></p:sp>`
	}
	const (
		rojo = `<a:solidFill><a:srgbClr val="C00000"/></a:solidFill>`
		caja = `<a:off x="1219200" y="685800"/><a:ext cx="2438400" cy="1828800"/></a:xfrm>`
	)
	formas := forma("11", "Line 4", `<a:xfrm flipV="1">`+caja, "line", `<a:ln w="25400">`+rojo+`<a:headEnd type="triangle"/></a:ln>`, "") +
		`<p:grpSp><p:nvGrpSpPr/><p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="6096000" cy="6858000"/><a:chOff x="0" y="0"/><a:chExt cx="12192000" cy="6858000"/></a:xfrm></p:grpSpPr>` +
		forma("12", "Line 5", `<a:xfrm>`+caja, "line", `<a:ln w="38100">`+rojo+`</a:ln>`, "") + `</p:grpSp>` +
		forma("13", "Right Arrow 6", `<a:xfrm>`+caja, "rightArrow", rojo+`<a:ln><a:noFill/></a:ln>`, "") +
		forma("14", "Left Arrow 7", `<a:xfrm>`+caja, "leftArrow", rojo, "") +
		forma("15", "Right Arrow 8", `<a:xfrm>`+caja, "rightArrow", rojo, `<a:r><a:t>Paso 1</a:t></a:r>`)
	p[slide] = strings.Replace(p[slide], "</p:spTree>", formas+"</p:spTree>", 1)
	b := reimportar(t, "otro.pptx", zipStore(t, p)).Slides[0].Boxes[1:]
	if len(b) != 5 {
		t.Fatalf("%d formas: %+v", len(b), b)
	}
	va := func(i int, x0, y0, x1, y1 float64) {
		t.Helper()
		p, q := b[i].extremos(960, 540)
		if math.Hypot(p.x-x0, p.y-y0) > 0.2 || math.Hypot(q.x-x1, q.y-y1) > 0.2 {
			t.Errorf("%d va de %v a %v, quiero (%v,%v) → (%v,%v)", i, p, q, x0, y0, x1, y1)
		}
	}
	// Volteada de arriba abajo va de abajo a arriba, y la punta la lleva el principio: al revés.
	if b[0].Shape != "arrow" || b[0].Stroke != "#C00000" || b[0].StrokeWidth != 2 {
		t.Errorf("con punta al principio: %+v", b[0])
	}
	va(0, 288, 54, 96, 198)
	// En el grupo, a la mitad de ancho.
	if b[1].Shape != "line" || b[1].StrokeWidth != 0 {
		t.Errorf("en el grupo: %+v", b[1])
	}
	va(1, 48, 54, 144, 198)
	if b[2].Shape != "rightArrow" || b[2].Fill != "#C00000" || b[2].Stroke != "transparent" || b[3].Shape != "leftArrow" || b[3].FlipH {
		t.Errorf("de bloque: %+v y %+v", b[2], b[3])
	}
	if b[4].Shape != "rightArrow" || b[4].Fill != "#C00000" || !strings.Contains(b[4].HTML, "Paso 1") {
		t.Errorf("de bloque con texto: %+v", b[4])
	}
}
