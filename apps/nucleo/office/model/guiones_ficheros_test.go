// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

const conGuiones = `<div data-sytue-page="" data-width="794" data-height="1123" data-margins="96 96 96 96" data-lang="es" data-guiones="auto" contenteditable="false" aria-hidden="true"></div>`

// Que las palabras se dividan, el párrafo que no, el idioma del documento y los dos guiones especiales van a
// los ficheros y vuelven.
func TestLosGuionesVanYVuelven(t *testing.T) {
	t.Parallel()
	const cuerpo = `<p>El uno</p><p style="hyphens:manual">El dos</p><h2 style="hyphens:manual">Tres</h2><p>im` + "\u00ad" + `portante y franco` + "\u2011" + `alemán</p>` +
		`<table><tbody><tr><td><p style="hyphens:manual">celda</p></td></tr></tbody></table>`
	for f, escribe := range map[BlobFormat]map[string][]string{
		FormatOOXML: {
			"word/settings.xml": {`<w:autoHyphenation/>`},
			"word/styles.xml":   {`<w:lang w:val="es-ES"/></w:rPr></w:rPrDefault>`},
			"word/document.xml": {`<w:suppressAutoHyphens/>`, `<w:t xml:space="preserve">im</w:t><w:softHyphen/>`, `<w:noBreakHyphen/><w:t xml:space="preserve">alemán</w:t>`},
		},
		FormatODF: {
			"styles.xml":  {`fo:language="es" fo:country="ES" fo:hyphenate="true"`},
			"content.xml": {`fo:hyphenate="false"`},
		},
	} {
		partes, vuelta := idaYVuelta(t, conGuiones+cuerpo, f)
		for parte, trozos := range escribe {
			for _, x := range trozos {
				mustContain(t, string(f)+" "+parte, partes[parte], x)
			}
		}
		for _, x := range []string{`data-lang="es" data-guiones="auto"`, "im\u00adportante", "franco\u2011alemán"} {
			mustContain(t, string(f), vuelta, x)
		}
		if n := strings.Count(vuelta, "hyphens:manual"); n != 3 {
			t.Errorf("%s: %d párrafos enteros y no 3\n%s", f, n, vuelta)
		}
		if limpio := SanearContenido("doc:html", vuelta); limpio != vuelta {
			t.Errorf("%s: cambia al sanearlo, %s", f, difiere(vuelta, limpio))
		}
		if _, otra := idaYVuelta(t, vuelta, f); otra != vuelta {
			t.Errorf("%s: la segunda vuelta cambia, %s", f, difiere(vuelta, otra))
		}
		// Sin dividir no se dice nada, y el párrafo que lo decía se queda como los demás.
		partes, vuelta = idaYVuelta(t, `<p style="hyphens:manual">uno</p>`, f)
		if todo := partes["word/settings.xml"] + partes["styles.xml"] + vuelta; strings.Contains(todo, "yphenat") || strings.Contains(todo, "hyphens") || strings.Contains(todo, "guiones") {
			t.Errorf("%s: %s", f, todo)
		}
	}
}

// Un fichero de Word dice el idioma en el estilo del texto corriente o para todos, y un `off` es que no.
func TestLosGuionesDeWord(t *testing.T) {
	t.Parallel()
	estilos := func(todos, normal string) string {
		return `<w:styles ` + wNS + `><w:docDefaults><w:rPrDefault><w:rPr>` + todos + `</w:rPr></w:rPrDefault></w:docDefaults>` +
			`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:rPr>` + normal + `</w:rPr></w:style></w:styles>`
	}
	for _, c := range []struct{ ajuste, estilos, quiero string }{
		{`<w:autoHyphenation/>`, estilos(`<w:lang w:val="fr-CA"/>`, ""), ` data-lang="fr" data-guiones="auto"`},
		{`<w:autoHyphenation w:val="1"/>`, estilos(`<w:lang w:val="fr-CA"/>`, `<w:lang w:val="de-AT"/>`), ` data-lang="de" data-guiones="auto"`},
		{`<w:autoHyphenation/>`, estilos(`<w:lang w:val="zh-CN"/>`, ""), ` data-guiones="auto"`},
		{`<w:autoHyphenation w:val="false"/>`, estilos(`<w:lang w:val="fr-CA"/>`, ""), ``},
		{``, estilos(`<w:lang w:val="fr-CA"/>`, ""), ``},
	} {
		h := parseDocxHoja(map[string][]byte{
			"word/settings.xml": []byte(`<w:settings ` + wNS + `>` + c.ajuste + `</w:settings>`),
			"word/styles.xml":   []byte(c.estilos),
		})
		if got := atributosIdioma(h.idioma, h.guiones); got != c.quiero {
			t.Errorf("%s: %q y no %q", c.ajuste, got, c.quiero)
		}
	}
}

// En el PDF se dividen con el idioma del documento, menos el párrafo que no y el tramo que va en otro.
func TestLosGuionesDelPDF(t *testing.T) {
	t.Parallel()
	doc := parseHTMLDoc(conGuiones+`<p>uno <span lang="fr">deux</span></p><p style="hyphens:manual">dos</p>`, true)
	p := &pintorDocus{doc: &doc, guiones: doc.hojas[0].papel().idioma}
	var got []string
	for _, b := range doc.blocks {
		if b.para != nil {
			for _, f := range p.parrafo(*b.para, cuerpo).Fragmentos {
				got = append(got, strings.TrimSpace(f.Texto)+":"+f.Guiones)
			}
		}
	}
	if s := strings.Join(got, " "); s != "uno:es deux:fr dos:" {
		t.Errorf("sale %q", s)
	}
}
