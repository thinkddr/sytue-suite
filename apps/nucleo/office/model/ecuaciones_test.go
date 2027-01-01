// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

const eqAparte = `\sum_{i=1}^{n} \frac{a_i}{2}`

var htmlEcuaciones = `<p>Sea ` + ecuacion.HTML(`E=mc^2`, false, "color:#C00000;font-size:14pt") + ` y nada más.</p>` +
	`<p style="text-align:center">` + ecuacion.HTML(eqAparte, true, "") + `</p>` +
	`<p style="text-align:right">` + ecuacion.HTML(`x`, true, "") + `<br>` + ecuacion.HTML(`y`, true, "") + `</p>`

func TestEcuacionesIdaYVuelta(t *testing.T) {
	t.Parallel()
	for formato, nombre := range map[BlobFormat]string{FormatOOXML: "a.docx", FormatODF: "a.odt", FormatHTML: "a.html"} {
		t.Run(nombre, func(t *testing.T) {
			res, err := Import(nombre, exportarDocumento(t, htmlEcuaciones, formato))
			if err != nil {
				t.Fatal(err)
			}
			// Las de un .odt y las de un .html traen su LaTeX tal cual; las de Word, el de lo que dice.
			for latex, canonico := range map[string]string{`E=mc^2`: `E = mc^{2}`, eqAparte: `\sum_{i = 1}^{n} \frac{a_{i}}{2}`} {
				if formato == FormatOOXML {
					latex = canonico
				}
				if !strings.Contains(res.Content, ecuacion.Atributo+`="`+latex+`"`) {
					t.Errorf("falta %q:\n%s", latex, res.Content)
				}
			}
			if n := strings.Count(res.Content, ecuacion.AtributoAparte+`="block"`); n != 3 {
				t.Errorf("%d ecuaciones aparte, quería 3:\n%s", n, res.Content)
			}
			for _, alineada := range []string{"text-align:center", "text-align:right"} {
				if formato != FormatHTML && !strings.Contains(res.Content, alineada) {
					t.Errorf("falta %s:\n%s", alineada, res.Content)
				}
			}
			if formato == FormatOOXML && (!strings.Contains(res.Content, "color:#C00000") || !strings.Contains(res.Content, "font-size:14pt")) {
				t.Errorf("se ha perdido la letra:\n%s", res.Content)
			}
			if !strings.Contains(res.Content, "∑_(i=1)^n (a_i)/2</span>") {
				t.Errorf("no se lee en una línea:\n%s", res.Content)
			}
		})
	}
}

func TestEcuacionesEnLosFicheros(t *testing.T) {
	t.Parallel()
	doc := zipParts(t, exportarDocumento(t, htmlEcuaciones, FormatOOXML))["word/document.xml"]
	tieneTodo(t, doc, `<m:oMath xmlns:m=`, `<m:sSup><m:e>`, `<w:color w:val="C00000"/><w:sz w:val="28"/>`,
		`<m:oMathParaPr><m:jc m:val="center"/></m:oMathParaPr>`, `<m:nary><m:naryPr><m:chr m:val="∑"/><m:limLoc m:val="undOvr"/></m:naryPr>`, `<m:jc m:val="right"/>`)
	if strings.Contains(doc, "<w:br/>") {
		t.Error("sobra el salto entre dos ecuaciones aparte")
	}
	odt := zipParts(t, exportarDocumento(t, htmlEcuaciones, FormatODF))
	tieneTodo(t, odt["content.xml"], `<draw:object xlink:href="./Object 1"`, `style:vertical-rel="baseline"`, `<svg:title>E=mc^2</svg:title>`)
	tieneTodo(t, odt["Object 2/content.xml"], `<math xmlns="http://www.w3.org/1998/Math/MathML" display="block"`, `<mstyle mathsize="11pt">`, `<munderover>`)
	tieneTodo(t, odt["META-INF/manifest.xml"], `manifest:full-path="Object 1/" manifest:version="1.3" manifest:media-type="application/vnd.oasis.opendocument.formula"`)
	tieneTodo(t, string(exportarDocumento(t, htmlEcuaciones, FormatHTML)), `data-display="block" contenteditable="false"><math `, `<mfrac>`)
	tieneTodo(t, string(exportarDocumento(t, htmlEcuaciones, FormatMarkdown)), "Sea E=mc^2 y nada más.", "∑_(i=1)^n (a_i)/2")
}

// En el PDF las ecuaciones aparte van dibujadas, con cómo se leen de texto alternativo; las que van en
// una línea, escritas.
func TestEcuacionesEnPDF(t *testing.T) {
	t.Parallel()
	p := xpara{align: "center", runs: []xrun{{eq: eqAparte, aparte: true, text: "∑"}, {brk: true}, {eq: "x", aparte: true, text: "x"}}}
	partes := uaPartes(p, &InformePDF{})
	if len(partes) != 2 || partes[0].Imagen == nil || partes[0].Imagen.Alt != "∑" || !bytes.HasPrefix(partes[0].Imagen.Datos, []byte("\x89PNG")) || partes[0].Imagen.Ancho <= 0 {
		t.Errorf("no son dos imágenes: %+v", partes)
	}
	partes = uaPartes(xpara{runs: []xrun{{text: "Sea "}, {eq: "x^2", text: "x^2"}}}, &InformePDF{})
	if len(partes) != 1 || partes[0].Parrafo == nil || len(partes[0].Parrafo.Fragmentos) != 2 || partes[0].Parrafo.Fragmentos[1].Texto != "x^2" {
		t.Errorf("no va en su línea: %+v", partes)
	}
}

// Con control de cambios, la ecuación insertada lo está también en Word.
func TestEcuacionesConRevision(t *testing.T) {
	t.Parallel()
	const ins = `<ins data-track="ins" data-author="Ada" data-author-id="" data-ts="1759700000000">`
	data := exportarDocumento(t, `<p>a `+ins+ecuacion.HTML("x^2", false, "")+`</ins></p>`, FormatOOXML)
	doc := zipParts(t, data)["word/document.xml"]
	if i, j := strings.Index(doc, "<w:ins "), strings.Index(doc, "<m:oMath"); i < 0 || j < i {
		t.Errorf("la ecuación no va en su revisión:\n%s", doc)
	}
	res, err := Import("a.docx", data)
	if err != nil {
		t.Fatal(err)
	}
	// Vuelve marcada entera, que es como se cuenta y se acepta.
	tieneTodo(t, res.Content, `<p>a <span data-track-nodo="ins" data-author="Ada" data-author-id="Ada" data-ts="1759700000000"`, ecuacion.Atributo+`="x^{2}"`)
	otra := exportarDocumento(t, res.Content, FormatOOXML)
	if doc := zipParts(t, otra)["word/document.xml"]; !strings.Contains(doc, "<w:ins ") || strings.Index(doc, "<w:ins ") > strings.Index(doc, "<m:oMath") {
		t.Errorf("la ecuación marcada entera no va en su revisión:\n%s", doc)
	}
}

// Una ecuación y una imagen, insertadas o borradas enteras, vuelven igual de los dos formatos.
func TestPiezasConRevision(t *testing.T) {
	t.Parallel()
	const autora = ` data-author="Ada" data-author-id="Ada" data-ts="1759700000000" data-track-color="5" `
	piezas := map[string]string{
		"ecuación": strings.TrimPrefix(ecuacion.HTML("x^2", false, ""), "<span "),
		"imagen":   strings.TrimPrefix(imgTag("data:image/png;base64,"+base64.StdEncoding.EncodeToString(pngBytes(t)), 20, 10), "<img "),
	}
	for nombre, pieza := range piezas {
		for _, tipo := range []string{"ins", "del"} {
			etiqueta := map[string]string{"ecuación": "<span", "imagen": "<img"}[nombre]
			for extension, formato := range map[string]BlobFormat{".docx": FormatOOXML, ".odt": FormatODF} {
				html := `<p>antes ` + etiqueta + ` data-track-nodo="` + tipo + `"` + autora + pieza + ` detrás</p>`
				res, err := Import("a"+extension, exportarDocumento(t, html, formato))
				if err != nil {
					t.Fatal(err)
				}
				if n := strings.Count(res.Content, `antes `+etiqueta+` data-track-nodo="`+tipo+`"`+autora); n != 1 || !strings.Contains(res.Content, " detrás") {
					t.Errorf("%s en %s (%s) vuelve como\n%s", nombre, extension, tipo, res.Content)
				}
			}
		}
	}
}

// Las fórmulas de LibreOffice van todas «aparte» y con su anotación propia: se lee cómo se presentan, y
// solo va aparte la que está sola en su párrafo.
func TestOdtFormulasDeLibreOffice(t *testing.T) {
	t.Parallel()
	const formula = `<?xml version="1.0"?><math xmlns="http://www.w3.org/1998/Math/MathML" display="block"><semantics><mrow><msup><mi>x</mi><mn>2</mn></msup><mo stretchy="false">+</mo>` +
		`<mfrac><mi>a</mi><mrow><mi>b</mi><mo stretchy="false">−</mo><mn>1</mn></mrow></mfrac></mrow><annotation encoding="StarMath 5.0">x^2 + a over {b-1}</annotation></semantics></math>`
	marco := `<draw:frame text:anchor-type="as-char" svg:width="1cm" svg:height="1cm"><draw:object xlink:href="./Object 1"/><draw:image xlink:href="./ObjectReplacements/Object 1"/></draw:frame>`
	contenido := xmlHeader + `<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" ` +
		`xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0" xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" xmlns:xlink="http://www.w3.org/1999/xlink"><office:body><office:text>` +
		`<text:p>Si ` + marco + ` vale</text:p><text:p>` + marco + `</text:p></office:text></office:body></office:document-content>`
	data, err := buildODFPackage("application/vnd.oasis.opendocument.text", contenido, "", map[string][]byte{"Object 1/content.xml": []byte(formula)})
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import("a.odt", data)
	if err != nil {
		t.Fatal(err)
	}
	const latex = ecuacion.Atributo + `="x^{2} + \frac{a}{b - 1}"`
	tieneTodo(t, res.Content, `Si <span `+latex+` contenteditable="false">`, `<span `+latex+` data-display="block"`)
}

// Una ecuación de fuera no mete nada en el documento más que su texto.
func TestEcuacionHostil(t *testing.T) {
	t.Parallel()
	doc := `<p>` + ecuacion.HTML(`\text{<img src=x onerror=alert(1)>}" onmouseover="alert(2)`, false, "") + `</p>`
	if s := SanearHTML(doc); strings.Contains(s, "<img") || strings.Contains(s, `" onmouseover="`) {
		t.Errorf("el saneador la cambia: %s", s)
	}
	pagina := string(exportarDocumento(t, doc, FormatHTML))
	if strings.Contains(pagina, "<img") || strings.Contains(pagina, `" onmouseover="`) {
		t.Errorf("se escapa de su texto: %s", pagina)
	}
}
