// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

const temaDePrueba = `<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:themeElements><a:clrScheme name="x">` +
	`<a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1><a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>` +
	`<a:accent1><a:srgbClr val="4472C4"/></a:accent1></a:clrScheme></a:themeElements></a:theme>`

// cuadroDeWord es un cuadro de texto como los escribe Word: con su respaldo de VML, que no se lee.
func cuadroDeWord(spPr, estilo, bodyPr string) string {
	return `<w:r><mc:AlternateContent xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"><mc:Choice Requires="wps"><w:drawing>` +
		`<wp:anchor distT="45720" distB="45720" distL="114300" distR="114300" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing">` +
		`<wp:positionH relativeFrom="margin"><wp:align>right</wp:align></wp:positionH>` +
		`<wp:positionV relativeFrom="paragraph"><wp:posOffset>0</wp:posOffset></wp:positionV>` +
		`<wp:extent cx="2286000" cy="582367"/><wp:wrapSquare wrapText="bothSides"/><wp:docPr id="217" name="Cuadro de texto 2"/>` +
		`<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData>` +
		`<wps:wsp xmlns:wps="http://schemas.microsoft.com/office/word/2010/wordprocessingShape"><wps:cNvSpPr txBox="1"/>` +
		`<wps:spPr bwMode="auto"><a:xfrm><a:off x="0" y="0"/><a:ext cx="2286000" cy="582367"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>` + spPr + `</wps:spPr>` + estilo +
		`<wps:txbx><w:txbxContent><w:p><w:r><w:t>Dentro</w:t></w:r></w:p></w:txbxContent></wps:txbx>` + bodyPr + `</wps:wsp>` +
		`</a:graphicData></a:graphic></wp:anchor></w:drawing></mc:Choice><mc:Fallback><w:pict><v:shape xmlns:v="urn:schemas-microsoft-com:vml"><v:textbox><w:txbxContent><w:p><w:r><w:t>Dentro</w:t></w:r></w:p></w:txbxContent></v:textbox></v:shape></w:pict></mc:Fallback></mc:AlternateContent></w:r>`
}

func TestLosCuadrosDeWordEntranConSuBordeYSuFondo(t *testing.T) {
	t.Parallel()
	const sitio = `float:right;width:240px;margin-left:12px;margin-bottom:4.8px;`
	estilo := `<wps:style><a:lnRef idx="2"><a:schemeClr val="accent1"/></a:lnRef><a:fillRef idx="1"><a:schemeClr val="lt1"/></a:fillRef><a:effectRef idx="0"><a:schemeClr val="accent1"/></a:effectRef><a:fontRef idx="minor"><a:schemeClr val="dk1"/></a:fontRef></wps:style>`
	for _, c := range []struct{ que, spPr, estilo, bodyPr, css string }{
		{
			"el que inserta Word", `<a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill><a:ln w="9525"><a:solidFill><a:srgbClr val="000000"/></a:solidFill><a:miter lim="800000"/></a:ln>`, "",
			`<wps:bodyPr rot="0" vert="horz" wrap="square" lIns="91440" tIns="45720" rIns="91440" bIns="45720" anchor="t"><a:spAutoFit/></wps:bodyPr>`,
			`border:1px solid #000000;background-color:#ffffff;padding:5px 10px;`,
		},
		{
			"con colores del tema", `<a:solidFill><a:schemeClr val="accent1"><a:lumMod val="20000"/><a:lumOff val="80000"/></a:schemeClr></a:solidFill><a:ln w="28575" cmpd="sng"><a:solidFill><a:schemeClr val="tx1"/></a:solidFill><a:prstDash val="sysDash"/></a:ln>`, "",
			`<wps:bodyPr lIns="0" tIns="76200" rIns="0" bIns="76200"/>`,
			`border:3px dashed #000000;background-color:#dae3f3;padding:8px 0;`,
		},
		{
			"con el estilo de una forma", "", estilo, `<wps:bodyPr/>`,
			`border:1px solid #4472c4;background-color:#ffffff;padding:5px 10px;`,
		},
		{"sin nada, aunque su estilo diga", `<a:noFill/><a:ln><a:noFill/></a:ln>`, estilo, `<wps:bodyPr/>`, ""},
		{"sin decirlo", "", "", "", ""},
		{"solo un degradado", `<a:gradFill><a:gsLst><a:gs pos="0"><a:srgbClr val="FF0000"/></a:gs><a:gs pos="100000"><a:srgbClr val="FF0000"/></a:gs></a:gsLst></a:gradFill>`, "", "", `background-color:#ff0000;padding:5px 10px;`},
	} {
		t.Run(c.que, func(t *testing.T) {
			html := importarDocx(t, `<w:p><w:r><w:t>Antes</w:t></w:r>`+cuadroDeWord(c.spPr, c.estilo, c.bodyPr)+`</w:p>`, map[string]string{"word/theme/theme1.xml": temaDePrueba})
			tieneTodo(t, html, `<p>Antes</p><div data-marco="" style="`+sitio+c.css+`"><p>Dentro</p></div>`)
		})
	}
}

// Una forma de VML que no dice nada tiene borde y fondo; en línea, el cuadro va en su renglón.
func TestLosCuadrosDeVMLYLosEnLinea(t *testing.T) {
	t.Parallel()
	vml := func(atributos, dentro string) string {
		return `<w:p><w:r><w:pict xmlns:v="urn:schemas-microsoft-com:vml" xmlns:w10="urn:schemas-microsoft-com:office:word">` +
			`<v:shape style="position:absolute;margin-left:0;margin-top:0;width:180pt;height:60pt" ` + atributos + `>` + dentro +
			`<w:txbxContent><w:p><w:r><w:t>Cuadro</w:t></w:r></w:p></w:txbxContent></v:textbox>` +
			`<w10:wrap type="square"/></v:shape></w:pict></w:r></w:p>`
	}
	for css, xml := range map[string]string{
		`border:1px solid #000000;background-color:#ffffff;padding:5px 10px;`: vml(``, `<v:textbox>`),
		`border:3px double #4f81bd;background-color:#ffff00;padding:4px 8px;`: vml(`fillcolor="yellow" strokecolor="#4f81bd [3204]" strokeweight="1.5pt"`, `<v:stroke linestyle="thinThin"/><v:textbox inset="6pt,3pt,6pt,3pt">`),
		`border:2px dashed #ff0000;padding:5px 10px 5px 0;`:                   vml(`filled="f" strokecolor="#f00" strokeweight="1.5pt"`, `<v:stroke dashstyle="dash"/><v:textbox inset="0">`),
	} {
		tieneTodo(t, importarDocx(t, xml, nil), `<div data-marco="" style="float:left;width:240px;`+css+`"><p>Cuadro</p></div>`)
	}
	enLinea := `<w:p><w:r><w:drawing><wp:inline xmlns:wp="x"><wp:extent cx="1905000" cy="582367"/><a:graphic xmlns:a="y"><a:graphicData><wps:wsp xmlns:wps="z">` +
		`<wps:spPr><a:ln w="19050"><a:solidFill><a:srgbClr val="00FF00"/></a:solidFill></a:ln></wps:spPr><wps:txbx><w:txbxContent><w:p><w:r><w:t>Cuadro</w:t></w:r></w:p></w:txbxContent></wps:txbx></wps:wsp></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`
	tieneTodo(t, importarDocx(t, enLinea, nil), `<div data-marco="" style="width:200px;border:2px solid #00ff00;padding:5px 10px;"><p>Cuadro</p></div>`)
}

// El cuadro que solo lleva una tabla sale como uno de Word, menos con lo que Word no admite dentro de él.
func TestElCuadroDeUnaTablaEsUnoDeWord(t *testing.T) {
	t.Parallel()
	exportar := func(html string) string {
		salida, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), FormatOOXML)
		if err != nil {
			t.Fatal(err)
		}
		return zipParts(t, salida)["word/document.xml"]
	}
	doc := exportar(cuadroHTML(cuadroDeSerie, tablaDePrueba) + `<p>sigue</p>`)
	for _, q := range []string{
		`<mc:Choice Requires="wps">`, `<wp:extent cx="2286000"`, `<wp:align>right</wp:align>`, `distL="152400"`, `distB="76200"`,
		`<a:ln w="9525"><a:solidFill><a:srgbClr val="64748B"/></a:solidFill>`, `lIns="95250" tIns="76200" rIns="95250" bIns="76200"`,
	} {
		mustContain(t, "document.xml", doc, q)
	}
	if strings.Contains(doc, "<w:framePr") {
		t.Errorf("un marco dentro del cuadro: %s", doc)
	}
	conNota := cuadroHTML(cuadroDeSerie, `<table><tbody><tr><td><p>a<sup data-footnote="n1">1</sup></p></td></tr></tbody></table>`) + `<p>sigue</p>`
	if doc := exportar(conNota); strings.Contains(doc, "footnoteReference") && strings.Contains(doc, "<wps:txbx>") {
		t.Errorf("una nota al pie dentro de un cuadro: %s", doc)
	}
}
