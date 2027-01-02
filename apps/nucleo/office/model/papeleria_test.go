// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
)

func piezaDePrueba(t *testing.T, valor string) papeleria.Pieza {
	t.Helper()
	p, ok := papeleria.Leer(valor)
	if !ok {
		t.Fatal(valor)
	}
	return p
}

func documentoDePieza(p papeleria.Pieza, celdas ...string) string {
	return p.CapaPagina() + p.Tabla(celdas)
}

const direccion = "Ana López\nCalle Mayor, 1\n28001 Madrid"

// Una hoja de etiquetas, o un sobre, va al .docx y al .odt con sus medidas exactas, sin bordes ni
// título, y vuelve siendo la misma: las mismas medidas, en su página, y las mismas líneas.
func TestLaPiezaVaYVuelve(t *testing.T) {
	t.Parallel()
	dir := papeleria.Lineas(direccion, nil)
	for nombre, c := range map[string]struct {
		valor     string
		celdas    []string
		docx, odt []string
	}{
		"etiquetas": {
			"etiquetas 210 297 63.5 38.1 3 7 2.5 0 7.25 15.15",
			[]string{dir, dir, dir, dir},
			[]string{
				`<w:tblLayout w:type="fixed"/>`, `<w:gridCol w:w="3742"/><w:gridCol w:w="3742"/><w:gridCol w:w="3600"/>`,
				`<w:trHeight w:val="2160" w:hRule="exact"/>`, `<w:pgSz w:w="11906" w:h="16838"/>`, `<w:pgMar w:top="859"`, `w:line="20" w:lineRule="exact"`,
			},
			[]string{`style:column-width="6.600cm"`, `style:column-width="6.350cm"`, `style:row-height="3.810cm"`, `fo:border="none"`, `<text:p text:style-name="FinDePieza"/></office:text>`},
		},
		"sobre": {
			"sobre 220 110 110 55",
			[]string{papeleria.Lineas("Sytue\nMadrid", nil), dir},
			[]string{`<w:pgSz w:w="12473" w:h="6236" w:orient="landscape"/>`, `<w:trHeight w:val="2551" w:hRule="exact"/>`, `<w:gridCol w:w="5669"/>`},
			[]string{`style:column-width="10.000cm"`, `style:row-height="4.500cm"`},
		},
		"con el fondo de una celda": {
			"etiquetas 210 297 105 148.5 2 2 0 0 0 0", nil,
			[]string{`w:fill="FFF2CC"`},
			[]string{`fo:background-color="#fff2cc"`},
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			p := piezaDePrueba(t, c.valor)
			html := documentoDePieza(p, c.celdas...)
			if c.celdas == nil {
				html = strings.Replace(html, "font-size:11pt", "font-size:11pt;background-color:#FFF2CC", 1)
			}
			for _, f := range []struct {
				formato        BlobFormat
				fichero, parte string
				lleva          []string
			}{{FormatOOXML, "ida.docx", "word/document.xml", c.docx}, {FormatODF, "ida.odt", "content.xml", c.odt}} {
				data, _, _, err := Export(KindDocument, "Mi título", stateWithContent(t, "doc:html", html), f.formato)
				if err != nil {
					t.Fatal(err)
				}
				doc := zipParts(t, data)
				for _, x := range append(f.lleva, nombreDePieza(p)) {
					mustContain(t, f.fichero, doc[f.parte], x)
				}
				noTiene(t, doc[f.parte], "Mi título")
				res, err := Import(f.fichero, data)
				if err != nil {
					t.Fatal(err)
				}
				if es, no := sinLetra(res.Content), sinLetra(html); es != no {
					t.Errorf("%s vuelve\n%s\n no\n%s", f.fichero, es, no)
				}
			}
			if odt, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), FormatODF); err != nil {
				t.Fatal(err)
			} else {
				m := p.Margenes()
				pagina := `fo:page-width="` + cmMM(p.PapelAncho) + `" fo:page-height="` + cmMM(p.PapelAlto) + `"`
				mustContain(t, "styles.xml", zipParts(t, odt)["styles.xml"], pagina)
				mustContain(t, "styles.xml", zipParts(t, odt)["styles.xml"], `fo:margin-top="`+cmMM(m[0])+`"`)
			}
		})
	}
}

// sinLetra deja la estructura y las medidas: el fichero dice además la letra de cada línea.
func sinLetra(h string) string {
	h = regexp.MustCompile(`<span[^>]*>|</span>|<p[^>]*>|<br/?>|\n`).ReplaceAllString(h, "")
	return strings.ReplaceAll(strings.ToLower(h), "</p>", "|")
}

// El origen de la combinación es un dato del editor: ni es un párrafo ni sale del documento.
func TestElOrigenDeLaCombinacionNoSale(t *testing.T) {
	t.Parallel()
	origen := `<div data-sytue-mailmerge="{&#34;fields&#34;:[&#34;Nombre&#34;],&#34;records&#34;:[{&#34;Nombre&#34;:&#34;Secreta&#34;}]}" contenteditable="false" aria-hidden="true"></div>`
	html := origen + documentoDePieza(piezaDePrueba(t, "sobre 220 110 110 55"), "<p>a</p>")
	if limpio := SanearHTML(html); limpio != html {
		t.Errorf("el saneador lo cambia:\n%s", limpio)
	}
	for _, f := range []struct {
		formato BlobFormat
		parte   string
	}{{FormatOOXML, "word/document.xml"}, {FormatODF, "content.xml"}} {
		data, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), f.formato)
		if err != nil {
			t.Fatal(err)
		}
		doc := zipParts(t, data)[f.parte]
		noTiene(t, doc, "Secreta")
		if !regexp.MustCompile(`<w:body><w:tbl>|</text:sequence-decls>\s*<table:table|<office:text>\s*<table:table`).MatchString(doc) {
			t.Errorf("hay algo delante del sobre en %s", doc)
		}
	}
	if texto := documentBlocks(stateWithContent(t, "doc:html", origen+"<p>a</p>")); len(texto) != 1 {
		t.Errorf("%d bloques", len(texto))
	}
}

// En el PDF, la página es la del sobre o la de las etiquetas, sin título ni número, y con más
// registros que etiquetas sigue en otra hoja.
func TestLaPiezaEnElPDF(t *testing.T) {
	t.Parallel()
	dir := papeleria.Lineas(direccion, nil)
	muchas := make([]string, 30)
	for i := range muchas {
		muchas[i] = dir
	}
	for nombre, c := range map[string]struct {
		valor   string
		celdas  []string
		caja    string
		paginas int
	}{
		"etiquetas": {"etiquetas 210 297 70 37 3 8 0 0 0 0.5", muchas, "[0 0 595.28 841.89]", 2},
		"sobre":     {"sobre 220 110 110 55", []string{dir, dir}, "[0 0 623.62 311.81]", 1},
	} {
		s := stateWithContent(t, "doc:html", documentoDePieza(piezaDePrueba(t, c.valor), c.celdas...))
		accesible, _, err := ExportPDFAccesible(KindDocument, "Mi título", "es", s)
		if err != nil {
			t.Fatal(err)
		}
		// El mínimo aplanaría la tabla: una pieza va siempre con el accesible.
		minimo, _, _, err := exportPDF(KindDocument, "Mi título", s)
		if err != nil {
			t.Fatal(err)
		}
		for _, pdf := range [][]byte{accesible, minimo} {
			if hay := bytes.Count(pdf, []byte("/MediaBox "+c.caja)); hay != c.paginas {
				t.Errorf("%s: %d páginas de %s, esperaba %d", nombre, hay, c.caja, c.paginas)
			}
			if bytes.Contains(pdf, []byte("/S /H1")) {
				t.Errorf("%s: lleva el título", nombre)
			}
		}
		if ruta := os.Getenv("SYTUE_PDF_PIEZA"); ruta != "" {
			if err := os.WriteFile(ruta+"-"+nombre+".pdf", accesible, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Un nombre que no es de una pieza, o que no casa con la rejilla de la tabla, no la cambia.
func TestSoloEsUnaPiezaLaQueLoEs(t *testing.T) {
	t.Parallel()
	p := piezaDePrueba(t, "etiquetas 210 297 105 148.5 2 2 0 0 0 0")
	buena := nombreDePieza(p)
	for _, n := range []string{"", "Tabla1", "Sytue_", "Sytue_etiquetas_1", strings.Replace(buena, "Sytue", "Otra", 1)} {
		if piezaDeNombre(n) != nil {
			t.Errorf("%q es una pieza", n)
		}
	}
	if q := piezaDeNombre(buena); q == nil || *q != p {
		t.Errorf("%q no se lee: %+v", buena, q)
	}
	for _, filas := range []int{1, 3} {
		tabla := &xtable{cols: 2}
		for range filas {
			tabla.rows = append(tabla.rows, []xcell{{}, {}})
		}
		tabla.deImportada(&p)
		if tabla.pieza != nil {
			t.Errorf("con %d filas es la pieza", filas)
		}
	}
}
