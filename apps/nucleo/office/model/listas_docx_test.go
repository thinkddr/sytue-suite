// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// idaYVueltaDocx exporta el HTML, lo vuelve a importar y devuelve las partes y lo que vuelve, que
// ya no cambia por muchas vueltas que dé.
func idaYVueltaDocx(t *testing.T, titulo, h string) (partes map[string]string, vuelta string) {
	t.Helper()
	vuelve := func(titulo, h string) (map[string]string, string) {
		t.Helper()
		data, _, _, err := Export(KindDocument, titulo, stateWithContent(t, "doc:html", h), FormatOOXML)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("vuelta.docx", data)
		if err != nil {
			t.Fatal(err)
		}
		return zipParts(t, data), res.Content
	}
	partes, vuelta = vuelve(titulo, h)
	if limpio := SanearContenido("doc:html", vuelta); limpio != vuelta {
		t.Errorf("lo importado cambia al sanearlo, %s", difiere(vuelta, limpio))
	}
	if _, otra := vuelve("", vuelta); otra != vuelta {
		t.Errorf("la segunda vuelta cambia, %s", difiere(vuelta, otra))
	}
	// Un enlace vuelve con el azul de Word, y una celda, con el borde que se ve en el editor.
	limpio := strings.NewReplacer(`<u><span style="color:#0563C1">`, "", `</span></u></a>`, "</a>", `<td style="border:1px solid #000000">`, "<td>").Replace(vuelta)
	return partes, sinCapa(limpio)
}

// sinCapa quita la capa de la página, que un .docx siempre trae.
func sinCapa(h string) string {
	if resto, ok := strings.CutPrefix(h, "<div data-sytue-page"); ok {
		_, resto, _ = strings.Cut(resto, "</div>")
		return resto
	}
	return h
}

// Cada lista vuelve con su numeración y cada elemento con su número: el que empieza en otro, el
// de una lista que vuelve a empezar y el de una que sigue a la anterior.
func TestDocxListasNumeradasIdaYVuelta(t *testing.T) {
	t.Parallel()
	h := `<ol style="list-style-type: sytue-lower-alpha-par;"><li>a</li><li value="5">e</li><li>f</li></ol><p>x</p>` +
		`<ol><li>uno</li><li>dos<ol style="list-style-type: lower-roman;"><li>i</li><li>ii</li></ol></li>` +
		`<li>tres<ol style="list-style-type: lower-roman;"><li>otra vez i</li></ol></li></ol><p>y</p>` +
		`<ol><li>vuelve a empezar</li></ol><p>z</p><ol><li value="2">sigue</li><li value="9">salta</li></ol>` +
		`<ol style="list-style-type: upper-roman;"><li>I</li></ol><ul><li>viñeta<ol><li>dentro</li></ol></li><li>otra<ol><li>dentro</li></ol></li></ul>`
	partes, vuelta := idaYVueltaDocx(t, "", h)
	if vuelta != h {
		t.Errorf("la ida y vuelta:\n  hay    %s\n  quiero %s", vuelta, h)
	}
	num := partes["word/numbering.xml"]
	debeContener(t, "numbering.xml", num,
		`<w:numFmt w:val="lowerLetter"/><w:lvlText w:val="%1)"/>`, `<w:numFmt w:val="lowerRoman"/><w:lvlText w:val="%2."/>`,
		`<w:lvlOverride w:ilvl="0"><w:startOverride w:val="5"/></w:lvlOverride>`)
	if i, j := strings.LastIndex(num, "<w:abstractNum "), strings.Index(num, "<w:num "); i > j {
		t.Error("un abstractNum va detrás de un num: Word da el fichero por dañado")
	}
}

// Una lista de cifras que empieza en el uno no añade nada a numbering.xml.
func TestDocxListaCorrienteNoAnadeNumeracion(t *testing.T) {
	t.Parallel()
	partes, _ := idaYVueltaDocx(t, "", `<ol><li>uno</li><li>dos</li></ol><ul><li>x</li></ul>`)
	if partes["word/numbering.xml"] != docxNumbering {
		t.Errorf("numbering.xml:\n%s", partes["word/numbering.xml"])
	}
}

// Lo que escribe Word: letras con paréntesis, una lista que sigue tras un párrafo, otra con su
// comienzo y un nivel compuesto («1.1.»), que en el editor son cifras.
func TestDocxListasDeWord(t *testing.T) {
	t.Parallel()
	item := func(num, nivel, texto string) string {
		return `<w:p><w:pPr><w:numPr><w:ilvl w:val="` + nivel + `"/><w:numId w:val="` + num + `"/></w:numPr></w:pPr><w:r><w:t>` + texto + `</w:t></w:r></w:p>`
	}
	nivel := func(n, inicio, formato, texto string) string {
		return `<w:lvl w:ilvl="` + n + `"><w:start w:val="` + inicio + `"/><w:numFmt w:val="` + formato + `"/><w:lvlText w:val="` + texto + `"/></w:lvl>`
	}
	got := importarDocx(t,
		item("1", "0", "a")+item("1", "1", "a.a")+`<w:p><w:r><w:t>entre medias</w:t></w:r></w:p>`+item("1", "0", "b")+
			item("2", "0", "c1")+item("3", "0", "tres"),
		map[string]string{"word/numbering.xml": `<w:numbering ` + wNS + `>` +
			`<w:abstractNum w:abstractNumId="0">` + nivel("0", "1", "upperLetter", "%1)") + nivel("1", "1", "decimal", "%1.%2.") + `</w:abstractNum>` +
			`<w:abstractNum w:abstractNumId="1">` + nivel("0", "3", "decimal", "%1.") + `</w:abstractNum>` +
			`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num>` +
			`<w:num w:numId="2"><w:abstractNumId w:val="0"/><w:lvlOverride w:ilvl="0"><w:startOverride w:val="1"/></w:lvlOverride></w:num>` +
			`<w:num w:numId="3"><w:abstractNumId w:val="1"/></w:num></w:numbering>`})
	debeContener(t, "listas de Word", got,
		`<ol style="list-style-type: sytue-upper-alpha-par;"><li>a<ol><li>a.a</li></ol></li></ol><p>entre medias</p>`,
		`<ol style="list-style-type: sytue-upper-alpha-par;"><li value="2">b</li><li value="1">c1</li></ol>`,
		`<ol><li value="3">tres</li></ol>`)
}

// Título y Subtítulo van con sus estilos de Word y vuelven con su letra; los títulos de 4 a 6,
// tal cual.
func TestDocxTituloYSubtituloIdaYVuelta(t *testing.T) {
	t.Parallel()
	h := `<p style="font-size:28pt;font-weight:700">La obra</p><p style="font-size:14pt;color:#475569;text-align:center">Una bajada con <em>énfasis</em></p>` +
		`<h1>Uno</h1><h4>Cuatro</h4><h5>Cinco</h5><h6>Seis</h6><h4 style="font-weight:400">Fino</h4><p>texto</p>`
	partes, vuelta := idaYVueltaDocx(t, "", h)
	if vuelta != h {
		t.Errorf("la ida y vuelta:\n  hay    %s\n  quiero %s", vuelta, h)
	}
	debeContener(t, "document.xml", partes["word/document.xml"],
		`<w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t xml:space="preserve">La obra</w:t></w:r>`, `<w:pStyle w:val="Subtitle"/>`, `<w:pStyle w:val="Heading6"/>`)
	// Como los escribe el navegador.
	web := `<p style="font-size: 14pt; color: rgb(71, 85, 105);">Una bajada</p>`
	if partes, _ := idaYVueltaDocx(t, "", web); !strings.Contains(partes["word/document.xml"], `<w:pStyle w:val="Subtitle"/>`) {
		t.Errorf("el subtítulo del navegador no es un Subtitle:\n%s", partes["word/document.xml"])
	}
	// El nombre del documento, que la exportación pone delante, es su Título.
	if _, vuelta := idaYVueltaDocx(t, "Informe", `<h1>Uno</h1>`); vuelta != `<p style="font-size:28pt;font-weight:700">Informe</p><h1>Uno</h1>` {
		t.Errorf("con nombre: %s", vuelta)
	}
}

// Un .docx de una versión anterior se abre como siempre: su Título es el título 1 y sus listas,
// que en el fichero eran todas la misma, empiezan cada una en el uno.
func TestDocxDeUnaVersionAnterior(t *testing.T) {
	t.Parallel()
	// El resumen es el del styles.xml que se publicaba: si se retoca, dejaría de reconocerse.
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(docxStylesAnteriores[0]))); got != "c7c0e1aab5d7e574d3aa900ad35d10c6fa9be955efea7a968fecfa4e46382a3c" {
		t.Fatalf("los estilos anteriores han cambiado: %s", got)
	}
	item := `<w:p><w:pPr><w:pStyle w:val="ListParagraph"/><w:numPr><w:ilvl w:val="0"/><w:numId w:val="2"/></w:numPr></w:pPr><w:r><w:t>uno</w:t></w:r></w:p>`
	got := importarDocx(t, `<w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr><w:r><w:t>Informe</w:t></w:r></w:p>`+item+`<w:p><w:r><w:t>x</w:t></w:r></w:p>`+item,
		map[string]string{"word/styles.xml": docxStylesAnteriores[0], "word/numbering.xml": docxNumbering})
	debeContener(t, "versión anterior", got, `<h1>Informe</h1><ol><li>uno</li></ol><p>x</p><ol><li>uno</li></ol>`)
}

// El formato y el comienzo del número de página son el pgNumType de la sección, y con ellos el
// campo es solo el número. El corriente sigue sin escribir nada.
func TestDocxNumeroDePaginaIdaYVuelta(t *testing.T) {
	t.Parallel()
	pie := func(valor, texto string) string {
		return `<p>x</p><div data-doc-footer style="` + docFooterStyle + `">pág. <span data-page-field` + valor + ` style="white-space:nowrap">` + texto + `</span></div>`
	}
	for _, c := range [][3]string{
		{`="lower-roman 3"`, "iii", `<w:pgNumType w:fmt="lowerRoman" w:start="3"/>`},
		{`="upper-roman 1"`, "I", `<w:pgNumType w:fmt="upperRoman" w:start="1"/>`},
		{`="decimal 7"`, "7", `<w:pgNumType w:start="7"/>`},
	} {
		partes, vuelta := idaYVueltaDocx(t, "", pie(c[0], c[1]))
		if vuelta != pie(c[0], c[1]) {
			t.Errorf("la ida y vuelta de %s:\n%s", c[0], vuelta)
		}
		debeContener(t, "sección", partes["word/document.xml"], c[2]+`</w:sectPr>`)
		debeContener(t, "pie", partes["word/footer1.xml"], `<w:fldSimple w:instr=" PAGE "><w:r><w:t>`+c[1]+`</w:t></w:r></w:fldSimple>`)
	}
	if partes, _ := idaYVueltaDocx(t, "", pie("", "Página 1 de 2")); strings.Contains(partes["word/document.xml"], "pgNumType") {
		t.Error("la numeración corriente no lleva pgNumType")
	}
	// Cada hoja, con la suya: la portada en romanos no manda en lo demás.
	g := gruposDocx(seccionesDocx([]byte(`<w:sectPr><w:pgNumType w:fmt="lowerRoman"/></w:sectPr><w:sectPr><w:pgSz w:w="1"/></w:sectPr>`)))
	if len(g) != 2 || g[0].formato != "lower-roman" || g[1].formato != "decimal" {
		t.Errorf("la numeración de otra sección: %+v", g)
	}
}

// Los marcadores y los enlaces a un punto del documento viajan como los de Word.
func TestDocxMarcadoresIdaYVuelta(t *testing.T) {
	t.Parallel()
	h := `<p id="Mi_señal">destino</p><h2 id="h-3">Título</h2><p>va a <a href="#Mi_señal">allí</a>, <a href="#h-3">al título</a>, ` +
		`<a href="#Celda">a la tabla</a> y <a href="https://sytue.test/a#b">fuera</a></p>` +
		`<table><tbody><tr><td><p id="Celda">celda</p></td></tr></tbody></table><ul><li id="Punto">elemento</li></ul>`
	partes, vuelta := idaYVueltaDocx(t, "", h)
	if vuelta != h {
		t.Errorf("la ida y vuelta:\n  hay    %s\n  quiero %s", vuelta, h)
	}
	debeContener(t, "document.xml", partes["word/document.xml"],
		`<w:bookmarkStart w:id="1" w:name="Mi_señal"/>`, `w:name="_h_3"/>`, `<w:hyperlink w:anchor="_h_3">`)
	if strings.Contains(partes["word/_rels/document.xml.rels"], `Target="#`) {
		t.Error("un enlace interno no es una relación externa")
	}
	// Dos anclas que Word tomaría por el mismo nombre no comparten marcador, y ninguna pasa de 40.
	w := newDocxWriter()
	largo := strings.Repeat("a", 60)
	vistos := map[string]bool{}
	for _, id := range []string{"Uno", "uno", "u no", "u-no", "3x", largo, largo + "b"} {
		n := w.marcador(id)
		if vistos[strings.ToLower(n)] || len([]rune(n)) > 40 || !reLetra.MatchString(strings.TrimPrefix(n, "_")) && n[0] != '_' {
			t.Errorf("el marcador de %q es %q", id, n)
		}
		vistos[strings.ToLower(n)] = true
	}
}

func TestDocxMarcadoresDeWord(t *testing.T) {
	t.Parallel()
	marca := func(nombre string) string {
		return `<w:bookmarkStart w:id="1" w:name="` + nombre + `"/><w:bookmarkEnd w:id="1"/>`
	}
	enlace := func(ancla, texto string) string {
		return `<w:hyperlink w:anchor="` + ancla + `"><w:r><w:t>` + texto + `</w:t></w:r></w:hyperlink>`
	}
	got := importarDocx(t,
		`<w:p>`+enlace("Dos", "a dos")+enlace("Nada", " sin destino")+enlace("_Toc1", " índice")+enlace("Suelta", " suelta")+`</w:p>`+
			`<w:p>`+marca("_GoBack")+marca("_Toc1")+marca("Uno")+marca("Dos")+`<w:r><w:t>destino</w:t></w:r></w:p>`+
			marca("Suelta")+`<w:p><w:r><w:t>entre párrafos</w:t></w:r></w:p><w:p>`+marca("_GoBack")+`<w:r><w:t>fin</w:t></w:r></w:p>`, nil)
	debeContener(t, "marcadores de Word", got,
		`<a href="#Uno">a dos</a>`, ` sin destino índice`, `<a href="#Suelta"> suelta</a>`,
		`<p id="Uno">destino</p>`, `<p id="Suelta">entre párrafos</p>`, `<p>fin</p>`)
}

// El documento con todas las marcas que escriben la web y la app nativa va a .docx y vuelve sin
// perder ninguna declaración, ningún ancla ni ningún número.
func TestDocxDeLoQueEscribeDocus(t *testing.T) {
	t.Parallel()
	var v struct{ Escrito struct{ Despues string } }
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-funciones.json")), &v); err != nil {
		t.Fatal(err)
	}
	// Word mide en puntos y escribe el borde por lados.
	normal := strings.NewReplacer(": ", ":", "letter-spacing: 2px", "letter-spacing:1.5pt", "font-size:14px", "font-size:10.5pt", "#fef3c7", "#FEF3C7",
		"border: 1px solid #475569", "border-left:1px solid #475569").Replace
	_, vuelta := idaYVueltaDocx(t, "", v.Escrito.Despues)
	antes, despues := declaracionesDe(normal(v.Escrito.Despues)), declaracionesDe(normal(vuelta))
	delete(antes, "padding:4px 8px") // ponytail: el aire del recuadro no viaja; Word pone el suyo
	for d, n := range antes {
		if despues[d] < n {
			t.Errorf("la ida y vuelta pierde %q (%d de %d)", d, despues[d], n)
		}
	}
	debeContener(t, "lo que vuelve", vuelta, `id="El_final"`, `href="#El_final"`, `value="5"`, `data-page-field="lower-roman 3"`, `<h5>quinto</h5>`,
		`<li>otra</li></ol><div data-doc-footer`) // las fuentes de las citas no dejan un párrafo vacío
	if t.Failed() {
		t.Log(vuelta)
	}
}

// Los demás formatos escriben el rótulo del elemento, no una cuenta aparte.
func TestLosDemasFormatosNumeranComoElEditor(t *testing.T) {
	t.Parallel()
	s := stateWithContent(t, "doc:html", `<ol style="list-style-type: sytue-lower-alpha-par;"><li value="3">tres</li></ol><p id="Fin">fin <a href="#Fin">x</a></p>`)
	htmlData, _, _, err := Export(KindDocument, "", s, FormatHTML)
	if err != nil {
		t.Fatal(err)
	}
	debeContener(t, "html", string(htmlData), `<style>@counter-style sytue-lower-alpha-par{system:extends lower-alpha;suffix:") "}</style>`)
	odt, _, _, err := Export(KindDocument, "", s, FormatODF)
	if err != nil {
		t.Fatal(err)
	}
	debeContener(t, "odt", zipParts(t, odt)["content.xml"],
		`<text:list text:style-name="Lnumber-lower-alpha-par"><text:list-item text:start-value="3">`, `style:num-suffix=")" style:num-format="a"`, `<text:bookmark text:name="Fin"/>`)
	// Cada estilo de lista que se cita está definido: sin eso, LibreOffice no pone ni viñeta ni número.
	odt, _, _, err = Export(KindDocument, "", stateWithContent(t, "doc:html", `<ul><li>x</li></ul><ol><li>uno</li></ol><ol style="list-style-type: upper-roman;"><li>I</li></ol>`), FormatODF)
	if err != nil {
		t.Fatal(err)
	}
	content := zipParts(t, odt)["content.xml"]
	for _, m := range regexp.MustCompile(`text:list text:style-name="([^"]+)"`).FindAllStringSubmatch(content, -1) {
		if strings.Count(content, `<text:list-style style:name="`+m[1]+`">`) != 1 {
			t.Errorf("la lista %q no está definida una vez", m[1])
		}
	}
	if got := (xpara{list: "number", numero: 3, numeracion: "lower-alpha-par"}).rotulo(); got != "c)" {
		t.Errorf("el rótulo es %q", got)
	}
}
