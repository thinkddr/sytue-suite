// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"reflect"
	"strings"
	"testing"
)

func pngDePrueba(t *testing.T) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	for i := range 40 * 20 {
		img.Set(i%40, i/40, color.NRGBA{R: uint8(i % 40 * 6), G: 120, B: 200, A: 255}) //nolint:gosec // cabe de sobra
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// libroConFiguras es una hoja con columnas y filas de anchos propios, un grupo y filas ocultas, y
// una figura de cada clase con cada cosa que sabe llevar.
func libroConFiguras(t *testing.T) string {
	t.Helper()
	foto := pngDePrueba(t)
	return `{"active":0,"sheets":[{"name":"Hoja 1","cells":{"A1":"Mes","B2":"120","C4":"dentro de una celda"},"colWidths":{"0":40,"2":210},"rowHeights":{"1":60},` +
		`"hiddenRows":[{"start":5,"end":7}],"rowGroups":[{"start":10,"end":12,"level":1}],` +
		`"charts":[{"id":"0f3c6a1e-2b4d-4c8e-9a1f-5d6e7f8091a2","type":"bar","range":"A1:B4","x":700,"y":300}],` +
		`"slicers":[],"figures":[` +
		`{"id":"a","kind":"image","x":120,"y":90,"w":160,"h":80,"src":"` + foto + `","alt":"Un degradado azul","crop":{"t":0.1,"r":0,"b":0.25,"l":0.05},"rot":30,"flipH":true,"opacity":0.5,"shadow":true,"link":"https://example.org/a?b=1&c=2"},` +
		`{"id":"b","kind":"shape","x":75,"y":60,"w":200,"h":80,"shape":"rect","fill":"#FFFFFF","stroke":"#94A3B8","strokeWidth":1,"text":"Hola\n\n  a < b & c","align":"left","valign":"top","link":"mailto:ventas@example.org"},` +
		`{"id":"c","kind":"shape","x":600,"y":200,"w":160,"h":96,"shape":"star","text":"Centro","size":24,"bold":true,"color":"#FACC15","rot":90},` +
		`{"id":"d","kind":"shape","x":300,"y":400,"w":120,"h":90,"shape":"cylinder","fill":"transparent","stroke":"#DC2626","strokeWidth":4,"dash":"dashDot","text":"abajo","align":"right","valign":"bottom"},` +
		`{"id":"e","kind":"shape","x":400,"y":100,"w":160,"h":24,"shape":"arrow","stroke":"#2563EB","rot":45},` +
		`{"id":"f","kind":"shape","x":420,"y":300,"w":100,"h":24,"shape":"line","dash":"dot","strokeWidth":1,"link":"https://example.org/"},` +
		`{"id":"g","kind":"shape","x":65,"y":500,"w":80,"h":80,"shape":"ellipse","stroke":"transparent"},` +
		`{"id":"h","kind":"image","x":320,"y":520,"w":80,"h":40,"src":"` + foto + `"}]}]}`
}

func figurasDe(t *testing.T, doc string) []sheetFigure {
	t.Helper()
	figs := leerObjetos(t, doc).Sheets[0].Figures
	for i := range figs {
		figs[i].ID = ""
	}
	return figs
}

func compararFiguras(t *testing.T, antes, despues string) {
	t.Helper()
	a, d := figurasDe(t, antes), figurasDe(t, despues)
	if len(a) != len(d) {
		t.Fatalf("salen %d figuras y entraron %d", len(d), len(a))
	}
	for i := range a {
		if !reflect.DeepEqual(a[i], d[i]) {
			a[i].Src, d[i].Src = "", ""
			ja, _ := json.Marshal(a[i])
			jd, _ := json.Marshal(d[i])
			t.Errorf("la figura %d no vuelve igual:\n  antes:   %s\n  después: %s", i, ja, jd)
		}
	}
	ga, gd := leerObjetos(t, antes).Sheets[0].Charts, leerObjetos(t, despues).Sheets[0].Charts
	if !reflect.DeepEqual(ga, gd) {
		t.Errorf("los gráficos no vuelven a su sitio: %+v y %+v", ga, gd)
	}
}

func TestLasFigurasVanYVuelvenDeXlsx(t *testing.T) {
	t.Parallel()
	doc := libroConFiguras(t)
	xlsx, err := buildXlsx(stateWithContent(t, "doc:sheet", doc))
	if err != nil {
		t.Fatal(err)
	}
	if destino := os.Getenv("SYTUE_FICHERO"); destino != "" {
		_ = os.WriteFile(destino+".xlsx", xlsx, 0o600)
	}
	res, err := Import("x.xlsx", xlsx)
	if err != nil {
		t.Fatal(err)
	}
	compararFiguras(t, doc, res.Content)
	if len(res.Lost) > 0 {
		t.Errorf("no se pierde nada y dice %v", res.Lost)
	}
	files, _ := readZip(xlsx)
	if _, dos := files["xl/media/image2.png"]; dos || len(files["xl/media/image1.png"]) == 0 {
		t.Error("la misma imagen se guarda una vez")
	}
	if !strings.Contains(string(files["[Content_Types].xml"]), `<Default Extension="png" ContentType="image/png"/>`) {
		t.Error("falta el tipo de las imágenes")
	}
	dibujo := string(files["xl/drawings/drawing1.xml"])
	if strings.Index(dibujo, "<xdr:pic>") > strings.Index(dibujo, "<xdr:graphicFrame") {
		t.Error("las figuras van detrás de los gráficos")
	}
}

func TestLasFigurasVanYVuelvenDeOds(t *testing.T) {
	t.Parallel()
	doc := libroConFiguras(t)
	ods, _, _, err := exportODF(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", doc), nil)
	if err != nil {
		t.Fatal(err)
	}
	if destino := os.Getenv("SYTUE_FICHERO"); destino != "" {
		_ = os.WriteFile(destino+".ods", ods, 0o600)
	}
	res, err := Import("x.ods", ods)
	if err != nil {
		t.Fatal(err)
	}
	compararFiguras(t, doc, res.Content)
	if len(res.Lost) > 0 {
		t.Errorf("no se pierde nada y dice %v", res.Lost)
	}
	if got := leerObjetos(t, res.Content).Sheets[0].Cells["C4"]; got != "dentro de una celda" {
		t.Errorf("la celda con una figura dice %q", got)
	}
}

// paqueteXlsxConDibujo es un libro de una hoja con ese dibujo, como lo escribiría otro programa.
func paqueteXlsxConDibujo(t *testing.T, hoja, dibujo, rels string, mas map[string]string) []byte {
	t.Helper()
	const xmlns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	const relaciones = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	files := map[string]string{
		"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"xl/workbook.xml":            `<workbook ` + xmlns + `><sheets><sheet name="H" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": relaciones + `<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   `<worksheet ` + xmlns + `>` + hoja + `<sheetData><row r="1"><c r="A1"><v>42</v></c></row></sheetData><drawing r:id="rId1"/></worksheet>`,
		"xl/worksheets/_rels/sheet1.xml.rels": relaciones +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/></Relationships>`,
		"xl/drawings/drawing1.xml": `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
			`xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` + dibujo + `</xdr:wsDr>`,
		"xl/drawings/_rels/drawing1.xml.rels": relaciones + rels + `</Relationships>`,
	}
	for k, v := range mas {
		files[k] = v
	}
	return zipStore(t, files)
}

func desde(col, dx, fila, dy string) string {
	return `<xdr:from><xdr:col>` + col + `</xdr:col><xdr:colOff>` + dx + `</xdr:colOff><xdr:row>` + fila + `</xdr:row><xdr:rowOff>` + dy + `</xdr:rowOff></xdr:from>`
}

// TestFigurasDeExcel lee un dibujo como los de Excel: una forma con los colores de su estilo, un
// grupo movido y escalado, una línea del revés, la imagen de openpyxl (ruta desde la raíz y sin
// `xfrm`), una forma oculta y el respaldo de un segmentador.
func TestFigurasDeExcel(t *testing.T) {
	t.Parallel()
	estilo := `<xdr:style><a:lnRef idx="2"><a:schemeClr val="accent1"/></a:lnRef><a:fillRef idx="1"><a:schemeClr val="accent1"/></a:fillRef>` +
		`<a:effectRef idx="0"><a:schemeClr val="accent1"/></a:effectRef><a:fontRef idx="minor"><a:schemeClr val="lt1"/></a:fontRef></xdr:style>`
	xfrm := func(attrs, x, y, cx, cy string) string {
		return `<a:xfrm` + attrs + `><a:off x="` + x + `" y="` + y + `"/><a:ext cx="` + cx + `" cy="` + cy + `"/></a:xfrm>`
	}
	const fin = `<xdr:clientData/></xdr:twoCellAnchor>`
	hasta := `<xdr:to><xdr:col>3</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>5</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>`
	dibujo := `<xdr:twoCellAnchor>` + desde("1", "95250", "2", "0") + hasta +
		`<xdr:sp macro="" textlink=""><xdr:nvSpPr><xdr:cNvPr id="2" name="Rectángulo 1" descr="Aviso"><a:hlinkClick r:id="rId2" tooltip="Más"/></xdr:cNvPr><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr>` +
		xfrm("", "704850", "381000", "1905000", "952500") + `<a:prstGeom prst="roundRect"><a:avLst/></a:prstGeom></xdr:spPr>` + estilo +
		`<xdr:txBody><a:bodyPr vertOverflow="clip" rtlCol="0" anchor="t"/><a:lstStyle/><a:p><a:pPr algn="l"/><a:r><a:rPr lang="es-ES" sz="1100"/><a:t>Uno</a:t></a:r><a:br/><a:r><a:t>dos</a:t></a:r></a:p></xdr:txBody></xdr:sp>` + fin +
		// Un grupo: sus hijas miden en el espacio del grupo, que está al doble.
		`<xdr:twoCellAnchor>` + desde("0", "0", "10", "0") + hasta + `<xdr:grpSp><xdr:nvGrpSpPr><xdr:cNvPr id="3" name="Grupo"/><xdr:cNvGrpSpPr/></xdr:nvGrpSpPr><xdr:grpSpPr>` +
		`<a:xfrm><a:off x="0" y="1905000"/><a:ext cx="1905000" cy="952500"/><a:chOff x="0" y="0"/><a:chExt cx="952500" cy="476250"/></a:xfrm></xdr:grpSpPr>` +
		`<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="4" name="Elipse"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr>` + xfrm("", "476250", "0", "476250", "476250") +
		`<a:prstGeom prst="ellipse"><a:avLst/></a:prstGeom><a:solidFill><a:srgbClr val="16A34A"/></a:solidFill><a:ln><a:noFill/></a:ln></xdr:spPr></xdr:sp></xdr:grpSp>` + fin +
		`<xdr:twoCellAnchor>` + desde("2", "0", "0", "0") + hasta + `<xdr:cxnSp macro=""><xdr:nvCxnSpPr><xdr:cNvPr id="5" name="Conector"/><xdr:cNvCxnSpPr/></xdr:nvCxnSpPr><xdr:spPr>` +
		xfrm(` flipH="1"`, "1219200", "0", "952500", "952500") + `<a:prstGeom prst="straightConnector1"><a:avLst/></a:prstGeom><a:ln w="19050"><a:solidFill><a:srgbClr val="DC2626"/></a:solidFill><a:headEnd type="triangle"/></a:ln></xdr:spPr></xdr:cxnSp>` + fin +
		`<xdr:oneCellAnchor>` + desde("0", "0", "1", "0") + `<xdr:ext cx="381000" cy="190500"/><xdr:pic><xdr:nvPicPr><xdr:cNvPr id="6" name="Image 1" descr="Logotipo"><a:hlinkClick r:id="rId3"/></xdr:cNvPr><xdr:cNvPicPr/></xdr:nvPicPr>` +
		`<xdr:blipFill><a:blip r:embed="rId1"/><a:stretch><a:fillRect/></a:stretch></xdr:blipFill><xdr:spPr><a:prstGeom prst="rect"/></xdr:spPr></xdr:pic><xdr:clientData/></xdr:oneCellAnchor>` +
		`<xdr:twoCellAnchor>` + desde("0", "0", "0", "0") + hasta + `<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="7" name="Oculta" hidden="1"/><xdr:cNvSpPr/></xdr:nvSpPr><xdr:spPr><a:prstGeom prst="rect"/></xdr:spPr></xdr:sp>` + fin +
		`<mc:AlternateContent><mc:Choice Requires="sle"><xdr:twoCellAnchor>` + desde("0", "0", "0", "0") + hasta + `<xdr:graphicFrame/>` + fin + `</mc:Choice><mc:Fallback><xdr:twoCellAnchor>` +
		desde("0", "0", "0", "0") + hasta + `<xdr:sp><xdr:nvSpPr><xdr:cNvPr id="8" name="Respaldo"/></xdr:nvSpPr><xdr:spPr><a:prstGeom prst="rect"/></xdr:spPr></xdr:sp>` + fin + `</mc:Fallback></mc:AlternateContent>`
	foto := pngDePrueba(t)
	crudo, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(foto, "data:image/png;base64,"))
	fichero := paqueteXlsxConDibujo(t, `<cols><col min="2" max="2" width="29.29" customWidth="1"/></cols>`, dibujo,
		`<Relationship Id="rId1" Type="`+relImagen+`" Target="/xl/media/image1.png"/>`+
			`<Relationship Id="rId2" Type="`+relHyperlink+`" Target="https://example.org/aviso" TargetMode="External"/>`+
			// Lo que no se puede abrir se queda fuera, y la imagen entra igual.
			`<Relationship Id="rId3" Type="`+relHyperlink+`" Target="file:///C:/secreto.txt" TargetMode="External"/>`, map[string]string{
			"xl/media/image1.png": string(crudo),
			"xl/theme/theme1.xml": `<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:themeElements><a:clrScheme name="x"><a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1><a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1><a:accent1><a:srgbClr val="156082"/></a:accent1></a:clrScheme>` +
				`<a:fmtScheme name="x"><a:fillStyleLst><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:fillStyleLst><a:lnStyleLst><a:ln w="12700"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln><a:ln w="19050"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln></a:lnStyleLst></a:fmtScheme></a:themeElements></a:theme>`,
		})
	res, err := Import("de-excel.xlsx", fichero)
	if err != nil {
		t.Fatal(err)
	}
	quiero := []sheetFigure{
		// B3 + 10 px: 40 de encabezado y 96 de la columna A.
		{Kind: "shape", Shape: "roundRect", X: 146, Y: 72, W: 200, H: 100, Alt: "Aviso", Link: "https://example.org/aviso", Fill: "#156082", Stroke: "#156082", Text: "Uno\ndos", Size: 15, Align: "left", VAlign: "top"},
		{Kind: "shape", Shape: "ellipse", X: 140, Y: 264, W: 100, H: 100, Fill: "#16A34A", Stroke: "transparent"},
		// De (100, 0) a (0, 100) desde C1, con la punta al principio.
		{Kind: "shape", Shape: "arrow", X: 325, Y: 62, W: 141, H: 24, Stroke: "#DC2626", StrokeWidth: 2, Rot: 315},
		{Kind: "image", X: 40, Y: 48, W: 40, H: 20, Alt: "Logotipo", Src: foto},
	}
	got := figurasDe(t, res.Content)
	if len(got) != len(quiero) {
		t.Fatalf("salen %d figuras y quiero %d: %+v", len(got), len(quiero), got)
	}
	for i := range quiero {
		if !reflect.DeepEqual(got[i], quiero[i]) {
			got[i].Src, quiero[i].Src = "", ""
			t.Errorf("la figura %d:\n  es     %+v\n  quiero %+v", i, got[i], quiero[i])
		}
	}
	if len(res.Lost) > 0 {
		t.Errorf("no se pierde nada y dice %v", res.Lost)
	}
}

// TestFigurasDeCalc lee lo que escribe LibreOffice: un cuadro de texto, una forma con el texto en
// tramos, una línea con punta y algo anclado a la hoja.
func TestFigurasDeCalc(t *testing.T) {
	t.Parallel()
	const ns = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" ` +
		`xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0" xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" xmlns:xlink="http://www.w3.org/1999/xlink"`
	contenido := `<office:document-content ` + ns + `><office:automatic-styles>` +
		`<style:style style:name="gr1" style:family="graphic"><style:graphic-properties draw:stroke="solid" svg:stroke-width="0.0529cm" svg:stroke-color="#3465a4" draw:fill="solid" draw:fill-color="#729fcf" draw:textarea-vertical-align="middle"/></style:style>` +
		`<style:style style:name="gr2" style:family="graphic"><style:graphic-properties draw:stroke="none" draw:fill="none"/></style:style>` +
		`<style:style style:name="gr3" style:family="graphic"><style:graphic-properties svg:stroke-color="#ff0000" draw:stroke="solid" draw:marker-start="Arrowheads_1"/></style:style>` +
		`<style:style style:name="P1" style:family="paragraph"><style:paragraph-properties fo:text-align="center"/><style:text-properties fo:font-size="18pt"/></style:style>` +
		`<style:style style:name="T1" style:family="text"><style:text-properties fo:color="#ff0000" fo:font-weight="bold"/></style:style>` +
		`</office:automatic-styles><office:body><office:spreadsheet><table:table table:name="H">` +
		`<table:shapes><draw:rect draw:z-index="2" draw:style-name="gr1" svg:x="2.54cm" svg:y="2.54cm" svg:width="5.08cm" svg:height="2.54cm"/></table:shapes>` +
		`<table:table-row><table:table-cell office:value-type="string"><draw:custom-shape draw:z-index="0" draw:style-name="gr1" svg:x="0.254cm" svg:y="0cm" svg:width="5.08cm" svg:height="2.54cm">` +
		`<text:p text:style-name="P1"><text:span text:style-name="T1">a <text:s/>b</text:span></text:p><text:p>c</text:p><draw:enhanced-geometry draw:type="diamond"/></draw:custom-shape><text:p>celda</text:p></table:table-cell>` +
		`<table:table-cell><draw:frame draw:z-index="1" draw:style-name="gr2" svg:x="0cm" svg:y="0cm" svg:width="2.54cm" svg:height="1.27cm"><draw:text-box><text:p>nota</text:p></draw:text-box></draw:frame></table:table-cell></table:table-row>` +
		`<table:table-row><table:table-cell><draw:a xlink:type="simple" xlink:href="https://example.org/"><draw:line draw:z-index="3" draw:style-name="gr3" svg:x1="0cm" svg:y1="0cm" svg:x2="2.54cm" svg:y2="0cm"/></draw:a></table:table-cell></table:table-row>` +
		`</table:table></office:spreadsheet></office:body></office:document-content>`
	res, err := Import("de-calc.ods", zipStore(t, map[string]string{"mimetype": "application/vnd.oasis.opendocument.spreadsheet", "content.xml": contenido}))
	if err != nil {
		t.Fatal(err)
	}
	quiero := []sheetFigure{
		{Kind: "shape", Shape: "diamond", X: 50, Y: 24, W: 192, H: 96, Fill: "#729FCF", Stroke: "#3465A4", Text: "a  b\nc", Size: 24, Bold: true, Color: "#FF0000"},
		{Kind: "shape", Shape: "rect", X: 136, Y: 24, W: 96, H: 48, Fill: "transparent", Stroke: "transparent", Text: "nota", Align: "left", VAlign: "top"},
		{Kind: "shape", Shape: "rect", X: 136, Y: 120, W: 192, H: 96, Fill: "#729FCF", Stroke: "#3465A4", Align: "left"},
		{Kind: "shape", Shape: "arrow", X: 40, Y: 36, W: 96, H: 24, Stroke: "#FF0000", StrokeWidth: 1, Rot: 180, Link: "https://example.org/"},
	}
	got := figurasDe(t, res.Content)
	if len(got) != len(quiero) {
		t.Fatalf("salen %d figuras y quiero %d: %+v", len(got), len(quiero), got)
	}
	for i := range quiero {
		if !reflect.DeepEqual(got[i], quiero[i]) {
			t.Errorf("la figura %d:\n  es     %+v\n  quiero %+v", i, got[i], quiero[i])
		}
	}
	if c := leerObjetos(t, res.Content).Sheets[0].Cells["A1"]; c != "celda" {
		t.Errorf("la celda dice %q", c)
	}
	if len(res.Lost) > 0 {
		t.Errorf("no se pierde nada y dice %v", res.Lost)
	}
}
