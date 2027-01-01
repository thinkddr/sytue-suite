// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

// Lo que un documento lleva puesto a mano va a .odt y vuelve: la letra de un tramo, el espaciado, el fondo
// y el borde de un párrafo, sus tabuladores, y el ancho, el borde y el fondo de sus tablas.
func TestElFormatoDirectoVaYVuelveDeODF(t *testing.T) {
	t.Parallel()
	for html, quiere := range map[string][2]string{ // lo que lleva content.xml y lo que vuelve
		`<p>a <span style="font-size:20pt">b</span></p>`:                                         {`fo:font-size="20pt"`, `a <span style="font-size:20pt">b</span>`},
		`<p><span style="font-family:Georgia, serif">b</span></p>`:                               {`fo:font-family="Georgia" style:font-family-generic="roman"`, `<span style="font-family:Georgia,serif">b</span>`},
		`<p><span style="font-family:'Times New Roman'">b</span></p>`:                            {`Times New Roman`, `Times New Roman`},
		`<p><span style="background-color:#ffff00">b</span></p>`:                                 {`fo:background-color="#FFFF00"`, `<span style="background-color:#FFFF00">b</span>`},
		`<p><span style="letter-spacing:2px">b</span></p>`:                                       {`fo:letter-spacing="1.5pt"`, `<span style="letter-spacing:1.5pt">b</span>`},
		`<p><span style="text-transform:uppercase">b</span></p>`:                                 {`fo:text-transform="uppercase"`, `<span style="text-transform:uppercase">b</span>`},
		`<p><span style="font-variant:small-caps">b</span></p>`:                                  {`fo:font-variant="small-caps"`, `<span style="font-variant:small-caps">b</span>`},
		`<p><span style="display:none">b</span></p>`:                                             {`text:display="none"`, `<span style="display:none">b</span>`},
		`<p><span style="vertical-align:3px">b</span></p>`:                                       {`style:text-position="19% 100%"`, `<span style="vertical-align:0.19em">b</span>`},
		`<p>a <span style="border:1px solid #475569">b</span></p>`:                               {`fo:border="0.75pt solid #475569"`, `<p>a <span style="border:0.75pt solid #475569">b</span></p>`},
		`<p>a <span style="border:2px dotted rgb(255, 0, 0);font-size:20pt"><b>b</b></span></p>`: {`fo:border="1.5pt dotted #FF0000"`, `border:1.5pt dotted #FF0000`},
		`<p>a <span style="border:none">b</span></p>`:                                            {`<text:p text:style-name="P1">a b</text:p>`, `<p>a b</p>`},
		`<p style="margin-left:40px;text-indent:20px;line-height:1.8;margin-bottom:24px">b</p>`:  {`fo:line-height="150%"`, `<p style="margin-left:30pt;text-indent:15pt;line-height:1.8;margin-bottom:18pt">b</p>`},
		`<p style="padding:4px 8px;background-color:#ffff00">b</p>`:                              {`fo:padding-left="6pt"`, `<p style="background-color:#FFFF00;padding:4px 8px">b</p>`},
		`<p style="border:1px solid #475569;padding:4px">b</p>`:                                  {`fo:border="0.75pt solid #475569"`, `<p style="border:0.75pt solid #475569;padding:4px">b</p>`},
		`<h2 style="margin-top:30px">b</h2>`:                                                     {`fo:font-weight="bold"`, `margin-top:22.5pt">b</h2>`},
		`<blockquote>b</blockquote>`:                                                             {`fo:margin-left="1cm"`, `<blockquote>b</blockquote>`},
		`<blockquote style="margin-left:80px">b</blockquote>`:                                    {`fo:margin-left="60pt"`, `<blockquote style="margin-left:60pt">b</blockquote>`},
		`<ul><li style="line-height:2;margin-left:40px">b</li></ul>`:                             {`fo:line-height=`, `<li style="line-height:2">b</li>`},
		`<p style="white-space:pre-wrap;tab-size:47px;--sytue-tabs:120px left, 600px right dot">a` + "\tb</p>": {
			`<style:tab-stops><style:tab-stop style:position="90pt"/><style:tab-stop style:position="450pt" style:type="right" style:leader-style="dotted" style:leader-text="."/></style:tab-stops>`,
			`<p style="white-space:pre-wrap;tab-size:47px;--sytue-tabs:120px left, 600px right dot">a` + "\tb</p>",
		},
		`<p style="white-space:pre-wrap">  a  <b>  b</b></p>`: {`<text:s text:c="2"/>a<text:s text:c="2"/>`, `<p style="white-space:pre-wrap">  a  <strong>  b</strong></p>`},
		`<table><tr><td>a</td><td>b</td></tr></table>`:        {`fo:border="0.5pt solid #000000"`, `<tr><td>a</td><td>b</td></tr>`},
		`<table><tr><td style="border:1px solid #ff0000;background-color:#ffff00;width:200px;vertical-align:middle;padding:4px 8px">a</td><td style="border:none;width:100px">b</td></tr></table>`: {
			`style:column-width="150pt"`,
			`<table style="width:300px"><tbody><tr><td style="border:0.75pt solid #FF0000;background-color:#FFFF00;padding:4px 8px;vertical-align:middle;width:200px">a</td><td style="border:none;width:100px">b</td></tr>`,
		},
		`<table style="width:300px;margin-left:auto;margin-right:auto"><tr><td colspan="2">a</td></tr><tr><td style="width:100px">b</td><td style="width:200px">c</td></tr></table>`: {
			`style:width="225pt" table:align="center"`, `<table style="width:300px;margin-left:auto;margin-right:auto"><tbody><tr><td colspan="2" style="width:300px">a</td>`,
		},
	} {
		partes, vuelta := idaYVuelta(t, html, FormatODF)
		if !strings.Contains(partes["content.xml"], quiere[0]) {
			t.Errorf("%s\n  no lleva %s:\n%s", html, quiere[0], partes["content.xml"])
		}
		if !strings.Contains(vuelta, quiere[1]) {
			t.Errorf("%s\n  no vuelve con %s:\n%s", html, quiere[1], vuelta)
		}
		sinAtributosRepetidos(t, partes["content.xml"])
		if _, otra := idaYVuelta(t, vuelta, FormatODF); otra != vuelta {
			t.Errorf("%s\n  otra vuelta lo cambia:\n%s\n%s", html, vuelta, otra)
		}
	}
}

// sinAtributosRepetidos comprueba que ningún elemento lleva dos veces el mismo, que no es XML.
func sinAtributosRepetidos(t *testing.T, x string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(x))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if e, ok := tok.(xml.StartElement); ok {
			hay := map[xml.Name]bool{}
			for _, a := range e.Attr {
				if hay[a.Name] {
					t.Errorf("%s lleva dos veces %s", e.Name.Local, a.Name.Local)
				}
				hay[a.Name] = true
			}
		}
	}
}

// La letra de un párrafo entero la dice Writer en el estilo del párrafo, con el nombre de una letra que
// declara aparte, y lo que no dice nada (un margen de cero, un fondo transparente) no se queda.
func TestElFormatoDeUnODTDeWriter(t *testing.T) {
	t.Parallel()
	contenido := `<?xml version="1.0"?><office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" ` +
		`xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" ` +
		`xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0">` +
		`<office:font-face-decls><style:font-face style:name="Georgia1" svg:font-family="Georgia" style:font-family-generic="roman"/></office:font-face-decls>` +
		`<office:automatic-styles><style:style style:name="P1" style:family="paragraph" style:parent-style-name="Standard">` +
		`<style:paragraph-properties fo:margin-left="0cm" fo:margin-right="0cm" fo:text-indent="0cm" fo:background-color="transparent" fo:margin-top="1cm"/>` +
		`<style:text-properties style:font-name="Georgia1" fo:font-size="16pt" fo:font-variant="normal"/></style:style>` +
		`<style:style style:name="T1" style:family="text"><style:text-properties fo:font-variant="normal" fo:background-color="transparent" fo:font-size="9pt"/></style:style>` +
		"</office:automatic-styles><office:body><office:text><text:p text:style-name=\"P1\">uno\n   <text:span text:style-name=\"T1\">dos</text:span></text:p></office:text></office:body></office:document-content>"
	res, err := Import("ajeno.odt", zipStore(t, map[string]string{"content.xml": contenido}))
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "ajeno.odt", res.Content, `<p style="margin-top:28.35pt;font-size:16pt;font-family:Georgia,serif">uno <span style="font-size:9pt">dos</span></p>`)
}

// Un documento de Writer dice casi todo en sus estilos: el de por defecto, Cuerpo de texto, Título 1… Se
// leen con lo que heredan, y un tamaño en tanto por ciento lo es del estilo en el que se basa.
func TestLosEstilosDeWriterSeLeen(t *testing.T) {
	t.Parallel()
	const ns = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" ` +
		`xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" ` +
		`xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0"`
	estilo := func(nombre, familia, padre, dentro string) string {
		if padre != "" {
			padre = ` style:parent-style-name="` + padre + `"`
		}
		return `<style:style style:name="` + nombre + `" style:family="` + familia + `" style:class="text"` + padre + `>` + dentro + `</style:style>`
	}
	estilos := `<?xml version="1.0"?><office:document-styles ` + ns + `><office:styles>` +
		`<style:default-style style:family="paragraph"><style:paragraph-properties style:tab-stop-distance="2cm"/><style:text-properties fo:font-size="11pt"/></style:default-style>` +
		estilo("Standard", "paragraph", "", "") +
		estilo("Text_20_body", "paragraph", "Standard", `<style:paragraph-properties fo:margin-top="0cm" fo:margin-bottom="0.25cm" fo:line-height="115%"/>`) +
		estilo("Heading", "paragraph", "Standard", `<style:paragraph-properties fo:margin-top="0.5cm"/><style:text-properties fo:font-size="14pt"/>`) +
		estilo("Heading_20_1", "paragraph", "Heading", `<style:text-properties fo:font-size="150%" fo:font-weight="bold"/>`) +
		estilo("Title", "paragraph", "Heading", `<style:paragraph-properties fo:text-align="center"/><style:text-properties fo:font-size="28pt" fo:font-weight="bold"/>`) +
		estilo("Strong_20_Emphasis", "text", "", `<style:text-properties fo:font-weight="bold"/>`) +
		estilo("Source_20_Text", "text", "", `<style:text-properties fo:font-family="Courier" style:font-family-generic="modern"/>`) +
		`</office:styles></office:document-styles>`
	contenido := `<?xml version="1.0"?><office:document-content ` + ns + `><office:automatic-styles>` +
		`<style:style style:name="P1" style:family="paragraph" style:parent-style-name="Text_20_body"><style:paragraph-properties fo:text-align="center"/></style:style>` +
		`</office:automatic-styles><office:body><office:text>` +
		`<text:p text:style-name="Title">Título</text:p><text:h text:style-name="Heading_20_1" text:outline-level="1">Uno</text:h>` +
		`<text:p text:style-name="P1">cuerpo <text:span text:style-name="Strong_20_Emphasis">fuerte</text:span> <text:span text:style-name="Source_20_Text">código</text:span></text:p>` +
		`<text:p text:style-name="Standard">a<text:tab/>b</text:p></office:text></office:body></office:document-content>`
	res, err := Import("writer.odt", zipStore(t, map[string]string{"content.xml": contenido, "styles.xml": estilos}))
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{
		`<p style="font-size:28pt;font-weight:700;margin-top:14.17pt;text-align:center">Título</p>`, `<h1 style="font-size:21pt;margin-top:14.17pt">Uno</h1>`,
		`<p style="font-size:11pt;margin-top:0pt;margin-bottom:7.09pt;line-height:1.38;text-align:center">cuerpo <strong>fuerte</strong> <span style="font-family:Courier,monospace">código</span></p>`,
		`tab-size:75.59px">a` + "\tb</p>",
	} {
		mustContain(t, "writer.odt", res.Content, x)
	}
}
