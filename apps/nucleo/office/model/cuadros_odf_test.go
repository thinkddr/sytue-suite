// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"regexp"
	"testing"
)

// Un .odt no lleva el fondo de un párrafo que no sea de un estilo suyo, vaya o no en un cuadro.
func TestLosCuadrosDeTextoVanYVuelvenEnOdt(t *testing.T) {
	t.Parallel()
	idaYVueltaDeCuadros(t, FormatODF, ".odt", func(s string) string { return regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(s, "") })
}

// De un borde doble, ODF pide lo que mide cada raya y lo que las separa.
func TestElBordeDobleDeUnCuadroEnOdt(t *testing.T) {
	t.Parallel()
	html := cuadrosDePrueba["doble y desigual"]
	salida, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), FormatODF)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "content.xml", zipParts(t, salida)["content.xml"], `style:border-line-width="0.75pt 0.75pt 0.75pt" fo:border="2.25pt double #000000"`)
}

// Los marcos que hace Writer: el aspecto les viene de un estilo común, el ancla puede ser de la página y
// uno puede ir dentro de otro.
func TestLosMarcosDeWriterSonCuadros(t *testing.T) {
	t.Parallel()
	const espacios = ` xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" ` +
		`xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0" ` +
		`xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0"`
	estilos := `<office:document-styles` + espacios + `><office:styles><style:style style:name="Frame" style:family="graphic">` +
		`<style:graphic-properties fo:margin="0.2cm" style:wrap="parallel" style:horizontal-pos="center" fo:padding="0.15cm" fo:border="0.06pt solid #000000"/>` +
		`</style:style></office:styles></office:document-styles>`
	frame := func(estilo, dentro string) string {
		return `<draw:frame draw:style-name="` + estilo + `" text:anchor-type="paragraph" svg:x="12cm" svg:width="2.54cm"><draw:text-box>` + dentro + `</draw:text-box></draw:frame>`
	}
	estilo := func(nombre, props string) string {
		return `<style:style style:name="` + nombre + `" style:family="graphic" style:parent-style-name="Frame"><style:graphic-properties ` + props + `/></style:style>`
	}
	for nombre, c := range map[string]struct{ cuerpo, quiero string }{
		"en el centro, sin que se rodee": {
			`<text:p>antes` + frame("a", `<text:p>uno</text:p>`) + `</text:p>`,
			`[width:96px;margin-left:auto;margin-right:auto;margin-top:7.53px;margin-bottom:7.53px;border:1px solid #000000;padding:5.67px; (uno) ] (antes) `,
		},
		"a la derecha, por su sitio": {
			`<text:h text:outline-level="2">` + frame("b", `<text:p>uno</text:p><text:p>dos</text:p>`) + `Título</text:h>`,
			`[float:right;width:96px;margin-left:7.53px;margin-right:52.47px;margin-top:7.53px;margin-bottom:7.53px;background-color:#ff0000;padding:5.67px; (uno) (dos) ] Heading2(Título) `,
		},
		"de la página": {
			frame("b", `<text:p>uno</text:p>`) + `<text:p>antes</text:p>`,
			`[float:right;width:96px;margin-left:7.53px;margin-right:52.47px;margin-top:7.53px;margin-bottom:7.53px;background-color:#ff0000;padding:5.67px; (uno) ] (antes) `,
		},
		"uno dentro de otro": {
			`<text:p>` + frame("b", `<text:p>uno`+frame("a", `<text:p>dentro</text:p>`)+`</text:p>`) + `</text:p>`,
			`[float:right;width:96px;margin-left:7.53px;margin-right:52.47px;margin-top:7.53px;margin-bottom:7.53px;background-color:#ff0000;padding:5.67px; (dentro) (uno) ] () `,
		},
		"en una celda, su texto": {
			`<table:table xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0"><table:table-row><table:table-cell><text:p>` + frame("b", `<text:p>uno</text:p>`) + `</text:p></table:table-cell></table:table-row></table:table>`,
			`tabla `,
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			contenido := `<office:document-content` + espacios + `><office:automatic-styles>` + estilo("a", `style:wrap="none"`) +
				estilo("b", `style:horizontal-pos="from-left" fo:margin-right="0cm" fo:border="none" fo:background-color="#ff0000"`) +
				`</office:automatic-styles><office:body><office:text>` + c.cuerpo + `</office:text></office:body></office:document-content>`
			vuelta, err := Import("w.odt", zipDe(t, map[string][]byte{
				"mimetype": []byte("application/vnd.oasis.opendocument.text"), "content.xml": []byte(contenido), "styles.xml": []byte(estilos),
			}))
			if err != nil {
				t.Fatal(err)
			}
			if hay := esqueletoDeCuadros(t, vuelta.Content); hay != c.quiero {
				t.Errorf("hay\n%s\ny quiero\n%s\n%s", hay, c.quiero, vuelta.Content)
			}
		})
	}
}
