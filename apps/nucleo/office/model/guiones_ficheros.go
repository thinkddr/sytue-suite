// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"regexp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La división de palabras («Guiones» en Word) en los ficheros. En Docus es del documento, con su idioma
// (data-guiones y data-lang en la capa de la página), y un párrafo puede quedarse fuera (`hyphens: manual`).
// Word lo dice igual: w:autoHyphenation (§17.15.1.10) y w:suppressAutoHyphens (§17.3.1.34). En ODF es una
// propiedad del texto de cada párrafo, fo:hyphenate (§20.189), que aquí va en el estilo por defecto.

const (
	atrGuiones  = "data-guiones"
	atrIdioma   = "data-lang"
	propGuiones = "hyphens"
)

// noDivide dice si ese `style` deja enteras las palabras de su párrafo.
func noDivide(css map[string]string) bool {
	v := css[propGuiones]
	return v == "manual" || v == "none"
}

// atributosIdioma son los de la capa de la página con el idioma del documento y si divide las palabras.
func atributosIdioma(idioma string, guiones bool) string {
	var out string
	if idioma != "" {
		out = ` ` + atrIdioma + `="` + idioma + `"`
	}
	if guiones {
		out += ` ` + atrGuiones + `="auto"`
	}
	return out
}

// ---- Word ----

var (
	idiomaEnEstilos   = `<w:sz w:val="24"/></w:rPr></w:rPrDefault>`
	reIdiomaEnEstilos = regexp.MustCompile(`<w:lang w:val="[A-Za-z-]+"/>(</w:rPr></w:rPrDefault>)`)
)

// conIdiomaDocx le dice a un styles.xml de Docus en qué idioma está el documento.
func conIdiomaDocx(estilos, idioma string) string {
	if !i18n.IsLocale(idioma) {
		return estilos
	}
	lang := `<w:lang w:val="` + i18n.Locale(idioma).Tag().String() + `"/>`
	return strings.Replace(estilos, idiomaEnEstilos, strings.Replace(idiomaEnEstilos, `</w:rPr>`, lang+`</w:rPr>`, 1), 1)
}

// idiomaDeDocx es el que dan los estilos de un fichero a su texto: el del corriente o el de todos. "" si no
// lo dicen o no es de los de la suite.
func idiomaDeDocx(estilos []byte) string {
	type lang struct {
		Val string `xml:"val,attr"`
	}
	var doc struct {
		Todos   lang `xml:"docDefaults>rPrDefault>rPr>lang"`
		Estilos []struct {
			Tipo  string `xml:"type,attr"`
			Serie string `xml:"default,attr"`
			Lang  lang   `xml:"rPr>lang"`
		} `xml:"style"`
	}
	if xml.Unmarshal(estilos, &doc) != nil {
		return ""
	}
	tag := doc.Todos.Val
	for _, e := range doc.Estilos {
		if e.Tipo == "paragraph" && (e.Serie == "1" || e.Serie == "true") && e.Lang.Val != "" {
			tag = e.Lang.Val
		}
	}
	if l, ok := i18n.FromTag(tag); ok {
		return string(l)
	}
	return ""
}

// elementosDocx son los caracteres que en Word no son texto, sino un elemento (§17.3.3).
var elementosDocx = map[rune]string{'\t': `<w:tab/>`, '\u00ad': `<w:softHyphen/>`, '\u2011': `<w:noBreakHyphen/>`}

// textoDocx es lo de dentro de un tramo, en elementos `tag` (t o delText) y los de esos caracteres.
func textoDocx(tag, texto string) string {
	var b strings.Builder
	trozo := func(s string) {
		b.WriteString(`<w:` + tag + ` xml:space="preserve">` + xmlEscape(s) + `</w:` + tag + `>`)
	}
	de := 0
	for i, r := range texto {
		elemento := elementosDocx[r]
		if elemento == "" {
			continue
		}
		if i > de {
			trozo(texto[de:i])
		}
		b.WriteString(elemento)
		de = i + len(string(r))
	}
	if de < len(texto) || texto == "" {
		trozo(texto[de:])
	}
	return b.String()
}

// ---- ODF ----

// textoPorDefectoODF es lo que dice el estilo por defecto del idioma y de la división de palabras.
func textoPorDefectoODF(p *xpagina) string {
	var out string
	if i18n.IsLocale(p.idioma) {
		pais, _ := i18n.Locale(p.idioma).Tag().Region()
		out = ` fo:language="` + p.idioma + `" fo:country="` + pais.String() + `"`
	}
	if p.guiones {
		out += ` fo:hyphenate="true" fo:hyphenation-remain-char-count="2" fo:hyphenation-push-char-count="2"`
	}
	if out != "" {
		out = `<style:text-properties` + out + `/>`
	}
	return out
}

// enterasODF es la propiedad de texto de un párrafo que no divide sus palabras.
func enterasODF(css string) string {
	if noDivide(estiloCSS(css)) {
		return `fo:hyphenate="false" `
	}
	return ""
}

// divide dice si un párrafo con ese estilo divide sus palabras: lo del más cercano de los que hereda que lo diga.
func (p odfPropios) divide(nombre string) bool {
	for _, s := range p.cadena(nombre) {
		if v := s.Texto.mapa()["hyphenate"]; v != "" {
			return v == "true"
		}
	}
	return false
}

// algunoDivide es si lo hace algún estilo del fichero, lo lleve o no un párrafo.
func (p odfPropios) algunoDivide() bool {
	si := func(s *odfComun) bool { return s != nil && s.Texto.mapa()["hyphenate"] == "true" }
	if si(p.porDefecto) {
		return true
	}
	for _, estilos := range []map[string]*odfComun{p.comun, p.automatico} {
		for _, s := range estilos {
			if si(s) {
				return true
			}
		}
	}
	return false
}

// guionesODF es, de un fichero en el que algún estilo divide las palabras, lo que hacen sus párrafos.
type guionesODF struct {
	divide map[string]bool // por estilo; nil si no lo hace ninguno
	alguno bool            // de los que se han leído
}

// leerGuiones le pone a un párrafo ya leído que sus palabras van enteras.
func (d *odfDec) leerGuiones(estilo string, p *xpara) {
	if d.hojas == nil || d.hojas.guiones.divide == nil {
		return
	}
	g := &d.hojas.guiones
	si, visto := g.divide[estilo]
	if !visto {
		si = d.propios.divide(estilo)
		g.divide[estilo] = si
	}
	if g.alguno = g.alguno || si; !si {
		p.css = conDeclaracion(p.css, propGuiones, "manual")
	}
}

// sinGuiones se lo quita a todos si no divide ninguno: el documento no lo hace.
func (g guionesODF) sinGuiones(blocks []xblock) {
	if g.divide == nil || g.alguno {
		return
	}
	for _, p := range parrafosDe(nil, blocks) {
		p.css = cssJunto(slices.DeleteFunc(leerCSS(p.css), func(q DeclaracionCSS) bool { return q[0] == propGuiones }))
	}
}

// idiomaODF es el que da el fichero a su texto; "" si no lo dice o no es de los de la suite.
func (p odfPropios) idiomaODF() string {
	for _, s := range p.cadena("Standard") {
		if l, ok := i18n.FromTag(s.Texto.mapa()["language"]); ok {
			return string(l)
		}
	}
	return ""
}
