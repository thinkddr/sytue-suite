// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// cuadroDeSerie es el que pone la cinta (canvas/cuadros.ts).
const cuadroDeSerie = `float:right;width:240px;margin-left:16px;margin-bottom:8px;border:1px solid #64748b;padding:8px 10px;`

// cuadroMovido es uno arrastrado a un punto de la página (canvas/cuadros.ts).
const cuadroMovido = `float:right;width:240px;margin-left:16px;margin-right:60px;margin-top:40px;margin-bottom:8px;border:1px solid #64748b;padding:8px 10px;`

const tablaDePrueba = `<table><tbody><tr><td><p>a</p></td><td><p>b</p></td></tr></tbody></table>`

func cuadroHTML(css, dentro string) string {
	return `<div data-marco="" style="` + css + `">` + dentro + `</div>`
}

// cuadrosDePrueba son documentos con cuadros que tienen que volver iguales de cualquier fichero.
var cuadrosDePrueba = map[string]string{
	"el de serie":      cuadroHTML(cuadroDeSerie, `<p>uno</p><p>dos</p>`) + `<p>sigue</p>`,
	"con fondo":        cuadroHTML(`float:right;width:240px;margin-left:16px;margin-bottom:8px;border:1px solid #64748b;background-color:#fef08a;padding:8px 10px;`, `<p>uno</p><p>dos</p>`) + `<p>sigue</p>`,
	"solo fondo":       cuadroHTML(`float:left;width:120px;margin-right:16px;background-color:#fef08a;padding:8px 10px;`, `<p>uno</p><p>dos</p>`) + `<p>sigue</p>`,
	"sin nada":         cuadroHTML(`float:left;width:120px;margin-right:16px;margin-bottom:8px;`, `<p>uno</p>`) + `<p>sigue</p>`,
	"centrado":         cuadroHTML(`width:240px;margin-left:auto;margin-right:auto;margin-bottom:8px;border:1px solid #64748b;padding:8px 10px;`, `<p>uno</p>`) + `<p>sigue</p>`,
	"en su renglón":    cuadroHTML(`width:240px;margin-left:20px;border:2px dashed #ff0000;padding:4px;`, `<p>uno</p>`) + `<p>sigue</p>`,
	"doble y desigual": cuadroHTML(`float:left;width:300px;border:3px double #000000;background-color:#ffffff;padding:4px 8px 12px 16px;`, `<p>uno</p>`) + `<p>sigue</p>`,
	"borde del fondo":  cuadroHTML(`float:left;width:300px;border:1px solid #fef08a;background-color:#fef08a;padding:8px 10px;`, `<p>uno</p>`) + `<p>sigue</p>`,
	"vacío":            cuadroHTML(cuadroDeSerie, `<p><br></p>`) + `<p>sigue</p>`,
	"con título":       cuadroHTML(cuadroDeSerie, `<h2>Título</h2><p>uno</p>`) + `<p>sigue</p>`,
	"tras una tabla":   `<p>antes</p>` + cuadroHTML(cuadroDeSerie, `<p>uno</p><table><tbody><tr><td><p>a</p></td></tr></tbody></table><p>dos</p>`) + `<p>sigue</p>`,
	"dos iguales":      cuadroHTML(cuadroDeSerie, `<p>uno</p>`) + cuadroHTML(cuadroDeSerie, `<p>dos</p>`) + `<p>sigue</p>`,
	"dos distintos": cuadroHTML(cuadroDeSerie, `<p>uno</p>`) +
		cuadroHTML(`float:right;width:240px;margin-left:16px;margin-bottom:8px;border:1px solid #ff0000;padding:8px 10px;`, `<p>dos</p>`) + `<p>sigue</p>`,
	"con una raya": cuadroHTML(cuadroDeSerie, `<p>uno</p><hr><p>dos</p>`) + `<p>sigue</p>`,
	"con su fondo": cuadroHTML(`float:left;width:240px;border:1px solid #64748b;background-color:#fef08a;padding:8px 10px;`,
		`<p>uno</p><p>dos</p><p style="background-color:#FF0000">tres</p>`) + `<p>sigue</p>`,
	"ante una tabla":   `<p>antes</p>` + cuadroHTML(cuadroDeSerie, `<p>uno</p>`) + `<table><tbody><tr><td><p>a</p></td></tr></tbody></table><p>sigue</p>`,
	"el último":        `<p>antes</p>` + cuadroHTML(cuadroDeSerie, `<p>uno</p>`),
	"ante una sección": cuadroHTML(cuadroDeSerie, `<p>uno</p>`) + `<div data-sytue-section="pagina" data-width="794" data-height="1123" data-margins="96 96 96 96"></div><p>sigue</p>`,
	"en un título":     cuadroHTML(cuadroDeSerie, `<p>uno</p>`) + `<h1>sigue</h1>`,
	"solo una tabla":   `<p>antes</p>` + cuadroHTML(cuadroDeSerie, tablaDePrueba) + `<p>sigue</p>`,
	"tabla y fondo":    `<p>antes</p>` + cuadroHTML(`float:left;width:300px;margin-right:12px;border:3px double #000000;background-color:#fef08a;padding:4px 8px 12px 16px;`, tablaDePrueba) + `<p>sigue</p>`,
	"tabla sin borde":  cuadroHTML(`width:240px;margin-left:auto;margin-right:auto;margin-bottom:8px;background-color:#fef08a;padding:8px 10px;`, tablaDePrueba) + `<h1>sigue</h1>`,
	"tabla en renglón": cuadroHTML(`width:240px;margin-left:20px;border:2px dashed #ff0000;padding:4px;`, tablaDePrueba) + `<p>sigue</p>`,
	"tabla y tabla":    cuadroHTML(cuadroDeSerie, tablaDePrueba) + cuadroHTML(cuadroDeSerie, tablaDePrueba) + tablaDePrueba + `<p>sigue</p>`,
	"tabla y texto":    cuadroHTML(cuadroDeSerie, `<p>uno</p>`) + cuadroHTML(cuadroDeSerie, tablaDePrueba) + cuadroHTML(cuadroDeSerie, `<p>dos</p>`) + `<p>sigue</p>`,
	"tabla la última":  `<p>antes</p>` + cuadroHTML(cuadroDeSerie, tablaDePrueba),
	"tabla y sección":  cuadroHTML(cuadroDeSerie, tablaDePrueba) + `<div data-sytue-section="pagina" data-width="794" data-height="1123" data-margins="96 96 96 96"></div><p>sigue</p>`,
	"movido":           `<p>antes</p>` + cuadroHTML(cuadroMovido, `<p>uno</p><p>dos</p>`) + `<p>sigue</p>`,
	"movido a la izquierda": cuadroHTML(`float:left;width:200px;margin-left:80px;margin-right:16px;margin-top:24px;margin-bottom:8px;background-color:#fef08a;padding:8px 10px;`, `<p>uno</p>`) +
		`<p>sigue</p>`,
	"movido sin nada": cuadroHTML(`float:right;width:200px;margin-left:16px;margin-right:60px;margin-top:40px;`, `<p>uno</p>`) + `<p>sigue</p>`,
	"tabla movida":    `<p>antes</p>` + cuadroHTML(cuadroMovido, tablaDePrueba) + `<p>sigue</p>`,
	"en una lista":    cuadroHTML(cuadroDeSerie, `<ul><li>uno</li><li>dos</li></ul>`) + `<ul><li>sigue</li></ul>`,
}

// esqueletoDeCuadros es lo que se compara de un documento: sus cuadros, con su estilo, y qué bloques
// lleva cada uno, sin el formato con el que cada fichero vuelve.
func esqueletoDeCuadros(t *testing.T, contenido string) string {
	t.Helper()
	var b strings.Builder
	doc := parseHTMLDoc(contenido, true)
	var dentro *xmarco
	for _, blk := range doc.blocks {
		if blk.marco != dentro {
			if dentro != nil {
				b.WriteString("] ")
			}
			if dentro = blk.marco; dentro != nil {
				b.WriteString("[" + leerMarco(dentro.css).css() + " ")
			}
		}
		switch {
		case blk.para != nil:
			b.WriteString(blk.para.style + "(" + blk.para.plain() + ")")
			if c := estiloCSS(blk.para.css); c["background-color"] != "" || c["border"] != "" || c["border-top"] != "" {
				b.WriteString("{" + c["background-color"] + c["border"] + c["border-top"] + "}")
			}
			b.WriteString(" ")
		case blk.table != nil:
			b.WriteString("tabla ")
		case blk.hr:
			b.WriteString("raya ")
		}
	}
	return b.String()
}

func idaYVueltaDeCuadros(t *testing.T, formato BlobFormat, extension string, compara func(string) string) {
	t.Helper()
	for nombre, html := range cuadrosDePrueba {
		t.Run(nombre, func(t *testing.T) {
			salida, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), formato)
			if err != nil {
				t.Fatal(err)
			}
			vuelta, err := Import("vuelta"+extension, salida)
			if err != nil {
				t.Fatal(err)
			}
			if hay, quiero := compara(esqueletoDeCuadros(t, vuelta.Content)), compara(esqueletoDeCuadros(t, html)); hay != quiero {
				t.Errorf("vuelve\n%s\ny era\n%s\n%s", hay, quiero, vuelta.Content)
			}
			// El estilo vuelve letra por letra, no solo equivalente.
			for trozo := range strings.SplitSeq(html, `<div data-marco="" `) {
				if css, _, ok := strings.Cut(trozo, `>`); ok && strings.HasPrefix(css, "style=") {
					mustContain(t, "estilo", vuelta.Content, `<div data-marco="" `+css+`>`)
				}
			}
		})
	}
}

func TestLosCuadrosDeTextoVanYVuelvenEnDocx(t *testing.T) {
	t.Parallel()
	idaYVueltaDeCuadros(t, FormatOOXML, ".docx", func(s string) string { return s })
}

// Word pone el borde y el relleno por fuera del ancho que se dice, y el cuadro cuenta el de fuera. Los
// párrafos de sus tablas llevan el mismo marco: con otro, Word haría dos.
func TestElAnchoDeUnCuadroEnWordEsElDeDentro(t *testing.T) {
	t.Parallel()
	html := cuadroHTML(cuadroDeSerie, `<p>uno</p><table><tr><td>a</td></tr></table>`) + `<p>sigue</p>`
	salida, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	doc := zipParts(t, salida)["word/document.xml"]
	if n := strings.Count(doc, `<w:framePr w:w="3270"`); n != 2 || strings.Count(doc, "<w:framePr") != n { // 240 px menos 2 de borde y 20 de relleno, en veinteavos
		t.Errorf("hay %d marcos de ese ancho en %s", n, doc)
	}
	for _, lado := range []string{"top", "left", "bottom", "right"} {
		mustContain(t, "document.xml", doc, `<w:`+lado+` w:val="single" w:sz="6"`)
	}
}
