// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
)

var conValores = true

var laminasDePrueba = struct{ forma, flecha, grafico, proceso, jerarquia string }{
	forma:  laminas.SanearForma("star", "320", "180", "#F4F4F5", "#0A0A0A", "Fase & cierre").HTML("Estrella"),
	flecha: laminas.SanearForma("arrow", "320", "180", "", "", "").HTML("Flecha"),
	grafico: laminas.HTMLDeGrafico(&laminas.Grafico{
		Tipo: "bar", Variante: "barh", Rejilla: [][]string{{"", "Ventas"}, {"Enero", "10"}, {"Febrero", "20"}},
		Titulo: "Primer trimestre", Leyenda: "right", Etiquetas: &conValores, Colores: []string{"#0D9488"},
	}, laminas.TextosGrafico{}),
	proceso: laminas.SmartArt{Disposicion: "process", Elementos: []laminas.ElementoSmart{{Texto: "Idea"}, {Texto: "Prueba"}}}.HTML("Diagrama", ""),
	jerarquia: laminas.SmartArt{
		Disposicion: "hierarchy", Elementos: []laminas.ElementoSmart{{Texto: "Dirección"}, {Texto: "Ventas", Nivel: 1}, {Texto: "Compras", Nivel: 1}},
	}.HTML("Diagrama", ""),
}

func partesConLaminas(t *testing.T, formato BlobFormat) map[string]string {
	t.Helper()
	l := laminasDePrueba
	html := "<p>Antes</p>" + l.forma + l.flecha + l.grafico + l.proceso + l.jerarquia + l.grafico + "<p>Después</p>"
	datos, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), formato)
	if err != nil {
		t.Fatal(err)
	}
	partes := zipParts(t, datos)
	for nombre, x := range partes {
		if !strings.HasSuffix(nombre, ".xml") && !strings.HasSuffix(nombre, ".rels") {
			continue
		}
		for d := xml.NewDecoder(strings.NewReader(x)); ; {
			if _, err := d.Token(); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Fatalf("%s: %v", nombre, err)
			}
		}
	}
	return partes
}

func salenVeces(t *testing.T, donde, x string, quiero map[string]int) {
	t.Helper()
	for trozo, n := range quiero {
		if m := strings.Count(x, trozo); m != n {
			t.Errorf("%s: %q sale %d veces y quería %d", donde, trozo, m, n)
		}
	}
}

func TestLasFigurasDeDocusSonFormasYGraficosDeWord(t *testing.T) {
	t.Parallel()
	p := partesConLaminas(t, FormatOOXML)
	salenVeces(t, "document.xml", p["word/document.xml"], map[string]int{
		`prst="star5"`: 1, `Fase &amp; cierre`: 2, `<w:t>Fase`: 0, `<c:chart `: 2, `<wpg:wgp>`: 2, `prst="roundRect"`: 5,
		`>Dirección<`: 1, `name="Sytue diagrama hierarchy 0 1 1"`: 1, `descr="Estrella — Fase &amp; cierre"`: 1, `Enero`: 0, `<w:jc w:val="center"/>`: 12,
	})
	salenVeces(t, "[Content_Types].xml", p["[Content_Types].xml"], map[string]int{`Extension="xlsx"`: 1, `/word/charts/chart1.xml"`: 1, `/word/charts/chart2.xml"`: 1})
	salenVeces(t, "document.xml.rels", p["word/_rels/document.xml.rels"], map[string]int{`Target="charts/chart1.xml"`: 1, `Target="charts/chart2.xml"`: 1})
	salenVeces(t, "chart1.xml", p["word/charts/chart1.xml"], map[string]int{
		`<c:barChart>`: 1, `Febrero`: 1, `Ventas`: 1, `<c:barDir val="bar"/>`: 1, `>Primer trimestre<`: 1, `<c:legendPos val="r"/>`: 1, `0D9488`: 1,
	})
	if p["word/embeddings/Microsoft_Excel_Sheet2.xlsx"] == "" || !strings.Contains(p["word/charts/_rels/chart2.xml.rels"], "Microsoft_Excel_Sheet2.xlsx") {
		t.Error("el gráfico va sin su libro")
	}
}

func TestLasFigurasDeDocusSonFormasYGraficosDeLibreOffice(t *testing.T) {
	t.Parallel()
	p := partesConLaminas(t, FormatODF)
	x := p["content.xml"]
	salenVeces(t, "content.xml", x, map[string]int{
		`Fase &amp; cierre`: 2, `<draw:object `: 2, `<draw:g `: 2, `text:anchor-type="as-char"`: 6, `>Dirección<`: 1,
		`draw:name="Sytue diagrama hierarchy 0 1 1"`: 1, `<svg:title>Estrella — Fase &amp; cierre</svg:title>`: 1, `Enero`: 0,
	})
	if strings.Contains(x, `draw:style-name=""`) {
		t.Error("hay una forma sin estilo")
	}
	if !strings.Contains(p["Object 1/content.xml"], "Febrero") || p["Object 2/content.xml"] == "" {
		t.Error("el gráfico va sin sus datos")
	}
}

func TestLasFigurasDeDocusEnElPDF(t *testing.T) {
	t.Parallel()
	l := laminasDePrueba
	doc, texto, inf := pdfDocus(t, "<p>Antes</p>"+l.forma+l.flecha+l.grafico+l.proceso+l.jerarquia+"<p>Después</p>")
	todo := strings.Join(texto, " ")
	for _, t1 := range []string{"Antes", "Fase & cierre", "Febrero", "Primer trimestre", "Prueba", "Dirección", "Compras", "Después"} {
		if strings.Count(todo, t1) != 1 {
			t.Errorf("%q sale %d veces en %q", t1, strings.Count(todo, t1), todo)
		}
	}
	if doc == nil || inf.ImagenesSinAlt+inf.ImagenesPerdidas != 0 {
		t.Errorf("hay figuras sin texto alternativo: %+v", inf)
	}
}

// Al volver de Word y de LibreOffice, cada figura es la misma que salió, en su sitio.
func TestLasFigurasDeDocusVuelvenEnteras(t *testing.T) {
	t.Parallel()
	l := laminasDePrueba
	oscura := laminas.SanearForma("rect", "200", "100", "#0A0A0A", "#123456", "Fin").HTML("Rectángulo")
	html := "<p>Antes</p>" + l.forma + l.flecha + l.grafico + l.proceso + l.jerarquia + oscura + "<p>Después</p>"
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		datos, _, ext, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), formato)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		for i, f := range []string{l.forma, l.flecha, l.grafico, l.proceso, l.jerarquia, oscura} {
			if !strings.Contains(r.Content, f) {
				t.Errorf("%s: la figura %d no vuelve igual:\n%s\nen\n%s", ext, i, f, r.Content)
			}
		}
		if strings.Count(r.Content, "<p>")+strings.Count(r.Content, "<p ") != 2 {
			t.Errorf("%s: sobran párrafos: %s", ext, r.Content)
		}
	}
}

func TestLasFigurasDeDocusEnTextoPlano(t *testing.T) {
	t.Parallel()
	datos, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", "<p>Antes</p>"+laminasDePrueba.forma+"<p>Después</p>"), FormatMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if x := string(datos); !strings.Contains(x, "\n[Estrella — Fase & cierre]\n") {
		t.Errorf("%q", x)
	}
}

// Las de otros programas: en su renglón y con una forma conocida, es una figura con sus colores; un
// cuadro de texto lo sigue siendo, y un gráfico que Docus no pinta entra como tabla.
func TestLasFormasYLosGraficosAjenosDeWord(t *testing.T) {
	t.Parallel()
	forma := func(cuadro, prst, contenido string) string {
		return `<w:p><w:r><w:t>Antes</w:t></w:r><w:r><w:drawing><wp:inline><wp:extent cx="1905000" cy="952500"/><wp:docPr id="4" name="Nube 4"/>` +
			`<a:graphic><a:graphicData uri="` + nsWps + `"><wps:wsp><wps:cNvSpPr` + cuadro + `/><wps:spPr><a:prstGeom prst="` + prst + `"/>` +
			`<a:solidFill><a:srgbClr val="123456"/></a:solidFill><a:ln w="12700"><a:solidFill><a:srgbClr val="ABCDEF"/></a:solidFill></a:ln></wps:spPr>` +
			`<wps:txbx><w:txbxContent>` + contenido + `</w:txbxContent></wps:txbx><wps:bodyPr/></wps:wsp></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`
	}
	grafico := func(clase string) string {
		return `<c:chartSpace xmlns:c="` + nsGrafico + `"><c:chart><c:plotArea><c:` + clase + `><c:ser><c:tx><c:v>Ventas</c:v></c:tx><c:cat><c:strLit><c:pt idx="0"><c:v>Enero</c:v></c:pt></c:strLit></c:cat>` +
			`<c:val><c:numLit><c:pt idx="0"><c:v>7</c:v></c:pt></c:numLit></c:val></c:ser></c:` + clase + `></c:plotArea></c:chart></c:chartSpace>`
	}
	leer := func(cuerpo, chart string) string {
		t.Helper()
		datos, err := zipPackageBytes(map[string][]byte{
			"word/document.xml":            []byte(`<w:document xmlns:w="w" xmlns:wp="wp" xmlns:a="` + nsDrawing + `" xmlns:wps="` + nsWps + `" xmlns:c="` + nsGrafico + `" xmlns:r="r"><w:body>` + cuerpo + `</w:body></w:document>`),
			"word/_rels/document.xml.rels": []byte(`<Relationships><Relationship Id="rId9" Type="` + relGrafico + `" Target="charts/chart1.xml"/></Relationships>`),
			"word/charts/chart1.xml":       []byte(chart),
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x.docx", datos)
		if err != nil {
			t.Fatal(err)
		}
		return r.Content
	}
	un := `<w:p><w:r><w:t>Idea</w:t></w:r></w:p>`
	tieneTodo(t, leer(forma("", "cloud", un), ""), `<p>Antes</p><figure data-shape data-shape-type="cloud" data-w="200" data-h="100" data-fill="#123456" data-stroke="#ABCDEF" data-text="Idea"`)
	for _, x := range []string{leer(forma(` txBox="1"`, "cloud", un), ""), leer(forma("", "rect", un), ""), leer(forma("", "cloud", un+un), "")} {
		if strings.Contains(x, "<figure") || !strings.Contains(x, "Idea") {
			t.Errorf("no es un cuadro de texto: %s", x)
		}
	}
	marco := `<w:p><w:r><w:drawing><wp:inline><wp:extent cx="1905000" cy="952500"/><wp:docPr id="4" name="Gráfico 4"/><a:graphic><a:graphicData uri="` + nsGrafico +
		`"><c:chart r:id="rId9"/></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`
	tieneTodo(t, leer(marco, grafico("lineChart")), `<figure data-chart data-chart-type="line" data-chart-grid="[[&#34;&#34;,&#34;Ventas&#34;],[&#34;Enero&#34;,&#34;7&#34;]]"`)
	if x := leer(marco, grafico("radarChart")); !strings.Contains(x, "<table") || !strings.Contains(x, "Enero") || strings.Contains(x, "<p><table") {
		t.Errorf("el gráfico que no se pinta no entra como tabla: %s", x)
	}
}

// TestLasFormasQueFlotanEntranEnUnCuadro: una de otro programa conserva su lado y su sitio; la que va
// detrás del texto es un fondo y no se trae.
func TestLasFormasQueFlotanEntranEnUnCuadro(t *testing.T) {
	t.Parallel()
	word := func(ancla, sitio, ajuste, texto string) string {
		t.Helper()
		datos, err := zipPackageBytes(map[string][]byte{
			"word/document.xml": []byte(`<w:document xmlns:w="w" xmlns:wp="wp" xmlns:a="` + nsDrawing + `" xmlns:wps="` + nsWps + `"><w:body><w:p><w:r><w:t>Antes</w:t></w:r><w:r><w:drawing>` +
				`<wp:anchor distL="114300" distR="114300" ` + ancla + `><wp:positionH relativeFrom="column">` + sitio + `</wp:positionH><wp:positionV relativeFrom="paragraph"><wp:posOffset>0</wp:posOffset></wp:positionV>` +
				`<wp:extent cx="1905000" cy="952500"/>` + ajuste + `<wp:docPr id="4" name="Nube 4"/><a:graphic><a:graphicData uri="` + nsWps + `"><wps:wsp><wps:cNvSpPr/>` +
				`<wps:spPr><a:prstGeom prst="cloud"/><a:solidFill><a:srgbClr val="123456"/></a:solidFill></wps:spPr>` + texto + `<wps:bodyPr/></wps:wsp></a:graphicData></a:graphic></wp:anchor></w:drawing></w:r></w:p>` +
				`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:left="1440" w:right="1440" w:top="1440" w:bottom="1440"/></w:sectPr></w:body></w:document>`),
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x.docx", datos)
		if err != nil {
			t.Fatal(err)
		}
		return r.Content
	}
	const nube = `<figure data-shape data-shape-type="cloud" data-w="200" data-h="100" data-fill="#123456"`
	cuadrado, izquierda := `<wp:wrapSquare wrapText="bothSides"/>`, `<wp:posOffset>0</wp:posOffset>`
	tieneTodo(t, word(`behindDoc="0"`, `<wp:align>right</wp:align>`, cuadrado, ""), `Antes`, `<div data-marco="" style="float:right;width:200px;margin-left:12px;">`+nube)
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} { // y sale y vuelve en el mismo sitio
		datos, _, ext, err := Export(KindDocument, "", stateWithContent(t, "doc:html", word("", `<wp:align>right</wp:align>`, cuadrado, "")), formato)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		tieneTodo(t, r.Content, `<div data-marco="" style="float:right;width:200px;margin-left:12px;">`+nube)
	}
	conTexto := word("", izquierda, cuadrado, `<wps:txbx><w:txbxContent><w:p><w:r><w:t>Idea</w:t></w:r></w:p></w:txbxContent></wps:txbx>`)
	tieneTodo(t, conTexto, `float:left;width:200px;margin-right:12px;">`+nube, `data-text="Idea"`)
	if x := word(`behindDoc="1"`, izquierda, `<wp:wrapNone/>`, ""); strings.Contains(x, "<figure") {
		t.Errorf("un fondo no se trae: %s", x)
	}

	odt := func(atravesar string) string {
		t.Helper()
		datos, err := zipPackageBytes(map[string][]byte{
			"content.xml": []byte(`<office:document-content xmlns:office="o" xmlns:style="s" xmlns:draw="d" xmlns:svg="v" xmlns:text="t" xmlns:fo="f"><office:automatic-styles>` +
				`<style:style style:name="gr1" style:family="graphic"><style:graphic-properties draw:fill="solid" draw:fill-color="#123456" draw:stroke="none" style:run-through="` + atravesar + `" style:wrap="parallel" style:horizontal-pos="right" style:horizontal-rel="paragraph" fo:margin-left="0.25cm"/></style:style>` +
				`</office:automatic-styles><office:body><office:text><text:p><draw:custom-shape text:anchor-type="paragraph" draw:name="Nube" draw:style-name="gr1" svg:width="5cm" svg:height="2.5cm"><draw:enhanced-geometry draw:type="cloud"/></draw:custom-shape>Antes</text:p></office:text></office:body></office:document-content>`),
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := Import("x.odt", datos)
		if err != nil {
			t.Fatal(err)
		}
		return r.Content
	}
	tieneTodo(t, odt("foreground"), `<div data-marco="" style="float:right;width:189px;`, `<figure data-shape data-shape-type="cloud"`, `data-fill="#123456"`, `Antes`)
	if x := odt("background"); strings.Contains(x, "<figure") || !strings.Contains(x, "Antes") {
		t.Errorf("un fondo no se trae: %s", x)
	}
}
