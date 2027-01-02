// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

// Una ecuación de una diapositiva va a PowerPoint como tal, y vuelve; quien no las entienda lee la reserva.
func TestEcuacionesEnPPTX(t *testing.T) {
	t.Parallel()
	aparte := ecuacion.HTML(`\sum_{i=1}^{n}\frac{a_i}{2}`, true, "")
	enLinea := ecuacion.HTML(`E=mc^2`, false, "color:#C00000")
	html := `<p>Sea ` + enLinea + ` siempre.</p><p style="text-align:center">` + aparte + `</p>`
	modelo, err := json.Marshal(slidesModel{Slides: []slideT{{ID: "a", Boxes: []slideBox{
		{ID: "t", X: 5, Y: 5, W: 90, H: 40, HTML: html},
		{ID: "f", Kind: "shape", Shape: "rect", X: 5, Y: 50, W: 40, H: 40, HTML: "<p>" + ecuacion.HTML("x^2", false, "") + "</p>"},
		{ID: "s", X: 50, Y: 50, W: 40, H: 40, HTML: "<p>Sin ecuaciones</p>"},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	data := exportarPptx(t, string(modelo))
	x := zipParts(t, data)["ppt/slides/slide1.xml"]
	tieneTodo(t, x, `<mc:Choice xmlns:a14="http://schemas.microsoft.com/office/drawing/2010/main" Requires="a14"><p:sp>`,
		`<a14:m><m:oMath xmlns:m=`, `<m:oMathParaPr><m:jc m:val="centerGroup"/></m:oMathParaPr>`,
		`<a:solidFill><a:srgbClr val="C00000"/></a:solidFill><a:latin typeface="Cambria Math"/>`, `</mc:Choice><mc:Fallback><p:sp>`, `<a:t>E=mc^2</a:t>`)
	if strings.Contains(x, "<w:") || strings.Contains(x, "\x00") {
		t.Errorf("lleva letra de Word, o ninguna:\n%s", x)
	}
	if n := strings.Count(x, "<mc:AlternateContent"); n != 2 {
		t.Errorf("%d cajas con reserva, quiero 2", n)
	}
	m := reimportar(t, "a.pptx", data)
	if len(m.Slides) != 1 || len(m.Slides[0].Boxes) != 3 {
		t.Fatalf("la reserva entra como otra caja: %+v", m.Slides)
	}
	vuelve := m.Slides[0].Boxes[0].HTML
	tieneTodo(t, vuelve, `data-sytue-eq="E = mc^{2}"`, `data-sytue-eq="\sum_{i = 1}^{n} \frac{a_{i}}{2}" data-display="block"`, "color:#C00000", "Sea ", " siempre.", "text-align:center")
	tieneTodo(t, m.Slides[0].Boxes[1].HTML, `data-sytue-eq="x^{2}"`)
}

// Como la escribe PowerPoint: la letra en DrawingML, y la reserva, una caja con un dibujo de fondo.
func TestEcuacionDePowerPoint(t *testing.T) {
	t.Parallel()
	const a = `<a:rPr lang="en-US" sz="2800" i="1"><a:solidFill><a:schemeClr val="accent1"/></a:solidFill><a:latin typeface="Cambria Math" panose="02040503050406030204" pitchFamily="18" charset="0"/></a:rPr>`
	const sp = `<p:sp><p:nvSpPr><p:cNvPr id="4" name="TextBox 3"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="100000" y="100000"/><a:ext cx="3000000" cy="600000"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`
	const mate = `<a14:m><m:oMathPara xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math"><m:oMathParaPr><m:jc m:val="centerGroup"/></m:oMathParaPr><m:oMath>` +
		`<m:f><m:fPr><m:ctrlPr>` + a + `</m:ctrlPr></m:fPr><m:num><m:r>` + a + `<m:t>𝑎</m:t></m:r></m:num><m:den><m:r>` + a + `<m:t>2</m:t></m:r></m:den></m:f></m:oMath></m:oMathPara></a14:m>`
	const caja = `<mc:AlternateContent xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"><mc:Choice xmlns:a14="http://schemas.microsoft.com/office/drawing/2010/main" Requires="a14">` +
		sp + `<a:noFill/></p:spPr><p:txBody><a:bodyPr wrap="square"/><a:lstStyle/><a:p><a:pPr/>` + mate + `<a:endParaRPr lang="en-US"/></a:p></p:txBody></p:sp></mc:Choice>` +
		`<mc:Fallback>` + sp + `<a:blipFill><a:blip r:embed="rId9"/><a:stretch/></a:blipFill></p:spPr><p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="en-US"/><a:t> </a:t></a:r></a:p></p:txBody></p:sp></mc:Fallback></mc:AlternateContent>`
	m := pptxConMarcadores(t, 12192000, "", "", "", caja)
	if len(m.Slides) != 1 || len(m.Slides[0].Boxes) != 1 {
		t.Fatalf("no es una sola caja: %+v", m.Slides)
	}
	h := m.Slides[0].Boxes[0].HTML
	tieneTodo(t, h, `data-sytue-eq="\frac{a}{2}" data-display="block"`, "color:#", "font-size:28px")
}

// La reserva de lo que no se entiende sí entra.
func TestLaReservaDePowerPointEntraSiLoPrimeroNo(t *testing.T) {
	t.Parallel()
	const caja = `<mc:AlternateContent xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"><mc:Choice xmlns:p14="http://schemas.microsoft.com/office/powerpoint/2010/main" Requires="p14"><p14:contentPart/></mc:Choice>` +
		`<mc:Fallback><p:sp><p:nvSpPr><p:cNvPr id="4" name="TextBox 3"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="100000" y="100000"/><a:ext cx="3000000" cy="600000"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>` +
		`<p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang="en-US"/><a:t>reserva</a:t></a:r></a:p></p:txBody></p:sp></mc:Fallback></mc:AlternateContent>`
	m := pptxConMarcadores(t, 12192000, "", "", "", caja)
	if len(m.Slides[0].Boxes) != 1 || !strings.Contains(m.Slides[0].Boxes[0].HTML, "reserva") {
		t.Errorf("la reserva se ha perdido: %+v", m.Slides[0].Boxes)
	}
}

// En el PDF va dibujada, en su renglón y del color del texto, con cómo se lee de texto alternativo.
func TestEcuacionesEnElPDFDeDiapos(t *testing.T) {
	t.Parallel()
	modelo, err := json.Marshal(slidesModel{Slides: []slideT{{ID: "a", Boxes: []slideBox{
		{ID: "t", X: 5, Y: 5, W: 90, H: 80, HTML: `<p>Sea ` + ecuacion.HTML(`E=mc^2`, false, "color:#C00000") + ` siempre.</p><p style="text-align:center">` +
			ecuacion.HTML(eqAparte, true, "") + `</p>`},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	pdf, _ := pdfDeDiapos(t, "ecuaciones", string(modelo), "")
	pt := paginaPDF(t, "ecuaciones", pdf, 0)
	rojos, negros := 0, 0
	for y := range 540 {
		for x := range 960 {
			switch c := pt(float64(x), float64(y)); {
			case c.R > 150 && c.G < 90 && c.B < 90:
				rojos++
			case c.R < 90 && c.G < 90 && c.B < 110:
				negros++
			}
		}
	}
	if rojos < 30 || negros < 200 {
		t.Errorf("no se ven: %d puntos rojos y %d de tinta", rojos, negros)
	}
}
