// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	capitalDentro = `<div data-marco="" style="float:left;margin-right:6px;--sytue-capital:drop 3;"><p style="font-size:63.5pt;line-height:53.25pt">H</p></div>`
	capitalFuera  = `<div data-marco="" style="float:left;width:85px;margin-left:-91px;margin-right:6px;--sytue-capital:margin 3;"><p style="text-align:right;font-size:63.5pt;line-height:53.25pt">H</p></div>`
)

// capitalLeida es lo que importa de la letra capital que vuelve: su marco y lo que lleva dentro.
func capitalLeida(t *testing.T, html string) (marco, letra, sigue string) {
	t.Helper()
	_, resto, ok := strings.Cut(html, `<div data-marco="" style="`)
	marco, resto, _ = strings.Cut(resto, `">`)
	letra, sigue, _ = strings.Cut(resto, `</div>`)
	if !ok {
		t.Fatalf("sin letra capital: %s", html)
	}
	return marco, letra, sigue
}

func TestLaLetraCapitalVaYVuelve(t *testing.T) {
	t.Parallel()
	texto := `<p>abía una vez un documento</p>`
	for nombre, c := range map[string]struct{ html, docx, odt string }{
		"en el texto": {
			capitalDentro, `<w:framePr w:dropCap="drop" w:lines="3" w:hSpace="90" w:wrap="around" w:vAnchor="text" w:hAnchor="text"/>`,
			`<style:drop-cap style:lines="3" style:length="1" style:distance="4.5pt"/>`,
		},
		"en el margen": {
			capitalFuera, `<w:framePr w:dropCap="margin" w:lines="3" w:hSpace="90" w:wrap="around" w:vAnchor="text" w:hAnchor="page"/>`,
			`draw:name="Capital margin 3 `,
		},
	} {
		quiero, _, _ := capitalLeida(t, c.html)
		for f, parte := range map[BlobFormat][2]string{FormatOOXML: {"word/document.xml", c.docx}, FormatODF: {"content.xml", c.odt}} {
			partes, vuelta := idaYVuelta(t, `<p>antes</p>`+c.html+texto, f)
			if !strings.Contains(partes[parte[0]], parte[1]) {
				t.Errorf("%s, %s: falta %s en\n%s", nombre, f, parte[1], partes[parte[0]])
			}
			marco, letra, sigue := capitalLeida(t, vuelta)
			if marco != quiero || !strings.Contains(letra, "font-size:63.5pt") || !strings.Contains(letra, "line-height:53.25pt") ||
				strings.Contains(letra, "vertical-align") || !strings.Contains(letra, "H") || !strings.Contains(sigue, "abía una vez") {
				t.Errorf("%s, %s: vuelve\n%s", nombre, f, vuelta)
			}
		}
	}
}

// TestLasLetrasCapitalesDeOtros: las que escriben Word y LibreOffice.
func TestLasLetrasCapitalesDeOtros(t *testing.T) {
	t.Parallel()
	letra := func(marco string) string {
		return `<w:p><w:pPr><w:framePr ` + marco + `/><w:spacing w:after="0" w:line="824" w:lineRule="exact"/></w:pPr><w:r><w:rPr><w:position w:val="-10"/><w:sz w:val="106"/></w:rPr><w:t>E</w:t></w:r></w:p>` +
			`<w:p><w:r><w:t>n un lugar</w:t></w:r></w:p>`
	}
	for marco, quiero := range map[string]string{
		`w:dropCap="drop" w:lines="3" w:wrap="around" w:vAnchor="text" w:hAnchor="text"`:                  `float:left;--sytue-capital:drop 3;`,
		`w:dropCap="margin" w:lines="3" w:hSpace="142" w:wrap="around" w:vAnchor="text" w:hAnchor="page"`: `float:left;width:71px;margin-left:-80.47px;margin-right:9.47px;--sytue-capital:margin 3;`,
	} {
		res, err := Import("w.docx", docxDeCuerpo(t, letra(marco)))
		if err != nil {
			t.Fatal(err)
		}
		if hay, dentro, _ := capitalLeida(t, res.Content); hay != quiero || !strings.Contains(dentro, "vertical-align:-5pt") {
			t.Errorf("%s: %s", marco, res.Content)
		}
	}
	const o = "urn:oasis:names:tc:opendocument:xmlns:"
	res, err := Import("w.odt", zipStore(t, map[string]string{"content.xml": `<office:document-content xmlns:office="` + o + `office:1.0" xmlns:style="` + o + `style:1.0" xmlns:text="` + o + `text:1.0"><office:automatic-styles>` +
		`<style:style style:name="P1" style:family="paragraph"><style:paragraph-properties><style:drop-cap style:lines="2" style:length="2" style:distance="0.1cm"/></style:paragraph-properties></style:style></office:automatic-styles>` +
		`<office:body><office:text><text:p text:style-name="P1"><text:span>En</text:span> un lugar</text:p><text:p>sin ella</text:p></office:text></office:body></office:document-content>`}))
	if err != nil {
		t.Fatal(err)
	}
	marco, dentro, sigue := capitalLeida(t, res.Content)
	if marco != `float:left;margin-right:6px;--sytue-capital:drop 2;` || !strings.Contains(dentro, "En") || !strings.Contains(sigue, "un lugar") || strings.Count(res.Content, "data-marco") != 1 {
		t.Errorf("de LibreOffice: %s", res.Content)
	}
}

// TestLaLetraCapitalEnElPDF: dentro del texto la rodean sus renglones y ni uno más; la del margen no los
// toca. Y las dos se apoyan en el último.
func TestLaLetraCapitalEnElPDF(t *testing.T) {
	t.Parallel()
	const pagina = `<div data-sytue-page="" data-width="600" data-height="900" data-margins="100 100 100 100"></div>`
	rojo := func(html string) string { return strings.Replace(html, `<p style="`, `<p style="color:#ff0000;`, 1) }
	doc, _, _ := pdfDocus(t, pagina+rojo(capitalDentro)+`<p>`+strings.Repeat("HHHH ", 60)+`</p>`+rojo(capitalFuera)+`<p>`+strings.Repeat("HHHH ", 60)+`</p>`)
	img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 4.0 / 3})
	if err != nil {
		t.Fatal(err)
	}
	// caja es la de lo pintado de ese color entre esas dos alturas.
	caja := func(roja bool, y0, y1 int) (x0, x1, abajo int) {
		x0 = 600
		for y := y0; y < y1; y++ {
			for x := range 600 {
				if p := img.RGBAAt(x, y); p.G < 100 && p.B < 100 && (p.R > 150) == roja {
					x0, x1, abajo = min(x0, x), max(x1, x), y
				}
			}
		}
		return x0, x1, abajo
	}
	for k, c := range []struct {
		arriba, izquierda int
		estrechos         int
	}{{100, 100, 3}, {100 + 24*9 + 12, 9, 0}} {
		izq, der, base := caja(true, c.arriba, c.arriba+100)
		if izq < c.izquierda || der > c.izquierda+85 {
			t.Errorf("%d: la letra va de %d a %d", k, izq, der)
		}
		for i := range 4 {
			y := c.arriba + 24*i
			x, _, abajo := caja(false, y, y+24)
			if entra := x > 150; entra != (i < c.estrechos) {
				t.Errorf("%d: el renglón %d empieza en %d", k, i+1, x)
			}
			if d := abajo - base; i == 2 && (d < -1 || d > 1) {
				t.Errorf("%d: la letra se apoya en %d y su renglón en %d", k, base, abajo)
			}
		}
	}
	if dir := os.Getenv("SYTUE_PDF_VOLCAR"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "capital-pdf.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(png.Encode(f, img), f.Close()); err != nil {
			t.Fatal(err)
		}
	}
}
