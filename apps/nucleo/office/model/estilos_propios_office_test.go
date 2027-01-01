// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strings"
	"testing"
)

const conEstilosPropios = `<div data-sytue-styles='[` +
	`{"id":"Clausula","name":"Cláusula","type":"p","based":"p","next":"","css":"font-size: 14pt; color: #1A5276; margin-bottom: 8pt; font-weight: 700; text-align: justify;"},` +
	`{"id":"Subclausula","name":"Subcláusula","type":"p","based":"Clausula","next":"Clausula","css":"font-style: italic; font-weight: 400; margin-left: 20px;"},` +
	`{"id":"Capitulo","name":"Capítulo","type":"p","based":"h1","next":"p","css":"color: #7D3C98; text-align: center;"},` +
	`{"id":"Portada","name":"Portada","type":"p","based":"title","next":"","css":"color: #7D3C98; line-height: 2;"},` +
	`{"id":"Leyes","name":"Leyes","type":"c","based":"","next":"","css":"font-variant: small-caps; font-weight: 700; color: #1E8449;"}]'></div>` +
	`<p data-sytue-style="Portada" style="font-size: 28pt; font-weight: 700; color: #7D3C98; line-height: 2;">Contrato</p>` +
	`<h1 data-sytue-style="Capitulo" style="color: #7D3C98; text-align: center;">Primero</h1>` +
	`<p data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276; margin-bottom: 8pt; font-weight: 700; text-align: justify;">Según la ` +
	`<span data-sytue-style="Leyes" style="font-variant: small-caps; font-weight: 700; color: #1E8449;">Ley 1/2000</span>, <span style="font-weight: 400;">fina</span> y <em>cursiva</em>.</p>` +
	`<p data-sytue-style="Subclausula" style="font-size: 14pt; color: #1A5276; margin-bottom: 20pt; font-weight: 400; text-align: right; font-style: italic; margin-left: 20px;">Aparte</p>` +
	`<ul><li data-sytue-style="Clausula" style="font-size: 14pt; color: #1A5276; margin-bottom: 8pt; font-weight: 700; text-align: justify;">En lista</li></ul>` +
	`<p>Corriente</p>`

// aplanado es lo que un documento dice de estilos: sus definiciones, y de cada bloque y cada tramo
// con uno, cuál es, su texto y lo que dice aparte de él.
func aplanado(t *testing.T, documento string) string {
	t.Helper()
	raiz := raizCruda(documento)
	es := EstilosDe(raiz)
	var b strings.Builder
	for _, e := range es {
		b.WriteString(e.ID + "|" + e.Nombre + "|" + e.Tipo + "|" + e.Base + "|" + e.Siguiente + "|" + clavesCSS(e.CSS) + "\n")
	}
	for _, n := range conAtributo(raiz, AtributoEstilo) {
		id := attr(n, AtributoEstilo)
		b.WriteString(n.Data + " " + id + " «" + nodeText(n) + "» " + clavesCSS(es.resto(id, attr(n, "style"))) + "\n")
	}
	return b.String()
}

// clavesCSS son unas declaraciones en orden y con sus valores como se comparan.
func clavesCSS(css string) string {
	ds := leerCSS(css)
	out := make([]string, len(ds))
	for i, d := range ds {
		out[i] = d[0] + "=" + claveCSS(d[0], d[1])
	}
	slices.Sort(out)
	return strings.Join(out, ";")
}

func TestEstilosPropiosVanYVuelvenDeWordYDeODF(t *testing.T) {
	t.Parallel()
	quiero := aplanado(t, conEstilosPropios)
	if strings.Count(quiero, "\n") != 11 {
		t.Fatalf("la prueba no se lee: %s", quiero)
	}
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		fichero := exportarDocumento(t, conEstilosPropios, f)
		vuelta := importarDocumento(t, fichero, f)
		if got := aplanado(t, vuelta); got != quiero {
			t.Errorf("%s:\n%s\ny se esperaba\n%s\nHTML: %s", f, got, quiero, vuelta)
		}
		// Y otra vuelta deja lo mismo.
		if otra := importarDocumento(t, exportarDocumento(t, vuelta, f), f); otra != vuelta {
			t.Errorf("%s: la segunda vuelta cambia:\n%s\n%s", f, otra, vuelta)
		}
	}
}

func TestEstilosPropiosEnElDocxVanEnStyles(t *testing.T) {
	t.Parallel()
	files, err := readZip(exportarDocumento(t, conEstilosPropios, FormatOOXML))
	if err != nil {
		t.Fatal(err)
	}
	styles, doc := string(files["word/styles.xml"]), string(files["word/document.xml"])
	for _, quiero := range []string{
		`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Subclausula"><w:name w:val="Subcláusula"/><w:basedOn w:val="Clausula"/><w:next w:val="Clausula"/><w:qFormat/>`,
		`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Capitulo"><w:name w:val="Capítulo"/><w:basedOn w:val="Heading1"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:jc w:val="center"/></w:pPr><w:rPr><w:color w:val="7D3C98"/></w:rPr></w:style>`,
		`<w:style w:type="character" w:customStyle="1" w:styleId="Leyes"><w:name w:val="Leyes"/><w:qFormat/><w:rPr><w:b/><w:bCs/><w:smallCaps/><w:color w:val="1E8449"/></w:rPr></w:style>`,
	} {
		if !strings.Contains(styles, quiero) {
			t.Errorf("falta en styles.xml %s\n%s", quiero, styles)
		}
	}
	for _, quiero := range []string{
		`<w:p><w:pPr><w:pStyle w:val="Capitulo"/></w:pPr><w:r><w:t xml:space="preserve">Primero</w:t></w:r></w:p>`,
		// La negrita, que dan los dos estilos, se repite: en Word se apagarían el uno al otro.
		`<w:r><w:rPr><w:rStyle w:val="Leyes"/><w:b/><w:bCs/></w:rPr><w:t xml:space="preserve">Ley 1/2000</w:t></w:r>`,
	} {
		if !strings.Contains(doc, quiero) {
			t.Errorf("el párrafo repite lo de su estilo; falta %s\n%s", quiero, doc)
		}
	}
}

// Los que trae un fichero de Word: los suyos (customStyle), con lo que heredan de los de Word, los
// que solo están en la galería y no los ocultos ni los que nadie usa.
func TestEstilosPropiosDeUnFicheroDeWord(t *testing.T) {
	t.Parallel()
	const w = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`
	styles := `<w:styles ` + w + `><w:docDefaults><w:rPrDefault><w:rPr><w:sz w:val="22"/></w:rPr></w:rPrDefault></w:docDefaults>` +
		`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:pPr><w:spacing w:after="160"/></w:pPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Ttulo2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:b/><w:sz w:val="26"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Artículo 1"><w:name w:val="Artículo 1"/><w:basedOn w:val="Ttulo2"/><w:next w:val="Texto"/><w:rPr><w:color w:val="990000"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Texto"><w:name w:val="Texto"/><w:basedOn w:val="Normal"/><w:pPr><w:jc w:val="both"/></w:pPr><w:rPr><w:b/><w:caps/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Nota"><w:name w:val="Nota"/><w:basedOn w:val="Texto"/><w:rPr><w:b w:val="0"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Galeria"><w:name w:val="Galería"/><w:basedOn w:val="Normal"/><w:qFormat/></w:style>` +
		`<w:style w:type="paragraph" w:customStyle="1" w:styleId="Nadie"><w:name w:val="Nadie"/><w:basedOn w:val="Normal"/></w:style>` +
		`<w:style w:type="character" w:customStyle="1" w:styleId="Marca"><w:name w:val="Marca"/><w:rPr><w:i/><w:color w:val="00AA00"/></w:rPr></w:style></w:styles>`
	p := func(estilo, dentro string) string {
		return `<w:p><w:pPr><w:pStyle w:val="` + estilo + `"/></w:pPr>` + dentro + `</w:p>`
	}
	doc := `<w:document ` + w + `><w:body>` +
		p("Artículo 1", `<w:r><w:t>Objeto</w:t></w:r>`) +
		p("Texto", `<w:r><w:t>Todo</w:t></w:r><w:r><w:rPr><w:rStyle w:val="Marca"/></w:rPr><w:t> marcado</w:t></w:r>`) +
		p("Texto", `<w:r><w:rPr><w:b w:val="0"/></w:rPr><w:t>Fino</w:t></w:r><w:r><w:t> y grueso</w:t></w:r>`) +
		p("Nota", `<w:r><w:t>Nota</w:t></w:r>`) + `</w:body></w:document>`
	data, err := zipPackageBytes(map[string][]byte{"word/document.xml": []byte(doc), "word/styles.xml": []byte(styles)})
	if err != nil {
		t.Fatal(err)
	}
	vuelta := importarDocumento(t, data, FormatOOXML)
	es := EstilosDe(raizCruda(vuelta))
	got := make([]string, len(es))
	for i, e := range es {
		got[i] = e.ID + "|" + e.Nombre + "|" + e.Tipo + "|" + e.Base + "|" + e.Siguiente + "|" + e.CSS
	}
	quiero := []string{
		"Artculo1|Artículo 1|p|h2|Texto|font-size: 13pt; color: #990000; margin-bottom: 10.67px;",
		"Texto|Texto|p|p||font-size: 11pt; margin-bottom: 10.67px; font-weight: 700; text-transform: uppercase; text-align: justify;",
		"Nota|Nota|p|Texto||font-weight: 400;",
		"Galeria|Galería|p|p||font-size: 11pt; margin-bottom: 10.67px;",
		"Marca|Marca|c|||font-style: italic; color: #00AA00;",
	}
	if strings.Join(got, "\n") != strings.Join(quiero, "\n") {
		t.Errorf("estilos:\n%s\ny se esperaba\n%s", strings.Join(got, "\n"), strings.Join(quiero, "\n"))
	}
	for _, q := range []string{
		`<h2 data-sytue-style="Artculo1" style="font-size:13pt;color:#990000;margin-bottom:10.67px">Objeto</h2>`,
		`<p data-sytue-style="Texto" style="font-size:11pt;margin-bottom:10.67px;font-weight:700;text-transform:uppercase;text-align:justify">Todo<span data-sytue-style="Marca" style="color:#00AA00;font-style:italic"> marcado</span></p>`,
		`<p data-sytue-style="Texto" style="font-size:11pt;margin-bottom:10.67px;font-weight:700;text-transform:uppercase;text-align:justify"><span style="font-weight:400">Fino</span> y grueso</p>`,
	} {
		if !strings.Contains(vuelta, q) {
			t.Errorf("falta %s\n%s", q, vuelta)
		}
	}
}

func TestEstilosPropiosDanSuLetraAlPDF(t *testing.T) {
	t.Parallel()
	for _, blk := range parseHTMLBlocks(conEstilosPropios) {
		if p := blk.para; p != nil && strings.HasPrefix(p.plain(), "Según") {
			if r := p.runs[0]; !r.b || r.color != "1A5276" {
				t.Errorf("%+v", r)
			}
			return
		}
	}
	t.Error("no está el párrafo")
}

// Comparar con un documento trae también las definiciones de los estilos de lo que llega.
func TestCompararTraeLosEstilosPropios(t *testing.T) {
	t.Parallel()
	out, _ := CompararHTML(`<p>Uno</p>`, conEstilosPropios, OpcionesComparar{AbiertoEsOriginal: true})
	es := EstilosDe(raizCruda(out))
	for _, id := range []string{"Clausula", "Subclausula", "Capitulo", "Portada", "Leyes"} {
		if es.De(id) == nil {
			t.Errorf("falta %s en %s", id, es.JSON())
		}
	}
	if es.De("Subclausula").Base != "Clausula" {
		t.Error(es.JSON())
	}
}

func exportarDocumento(t *testing.T, documento string, f BlobFormat) []byte {
	t.Helper()
	data, _, _, err := Export(KindDocument, "", stateWithContent(t, "doc:html", documento), f)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func importarDocumento(t *testing.T, data []byte, f BlobFormat) string {
	t.Helper()
	res, err := Import(map[BlobFormat]string{FormatOOXML: "ida.docx", FormatODF: "ida.odt"}[f], data)
	if err != nil {
		t.Fatal(err)
	}
	return res.Content
}

const conLosDeSiempreCambiados = `<div data-sytue-styles='[` +
	`{"id":"title","name":"title","type":"p","based":"","next":"","css":"text-align: center; font-style: italic;"},` +
	`{"id":"h1","name":"h1","type":"p","based":"","next":"h2","css":"font-size: 20pt; color: #7D3C98; font-weight: 400;"},` +
	`{"id":"blockquote","name":"blockquote","type":"p","based":"","next":"","css":"color: #1A5276; font-style: normal;"},` +
	`{"id":"p","name":"p","type":"p","based":"","next":"","css":"font-family: Georgia; font-size: 13pt; text-align: justify;"},` +
	`{"id":"Capitulo","name":"Capítulo","type":"p","based":"h1","next":"p","css":"text-align: center;"}]'></div>` +
	`<p data-sytue-style="title" style="font-size: 28pt; font-weight: 700; text-align: center; font-style: italic;">Contrato</p>` +
	`<h1 data-sytue-style="h1" style="font-size: 20pt; color: #7D3C98; font-weight: 400;">Primero</h1>` +
	`<h1 data-sytue-style="Capitulo" style="font-size: 20pt; color: #7D3C98; font-weight: 400; text-align: center;">Capítulo</h1>` +
	`<h2>De fábrica</h2>` +
	`<p data-sytue-style="p" style="font-family: Georgia; font-size: 13pt; text-align: justify;">Corriente y <strong>fuerte</strong></p>` +
	`<p data-sytue-style="p" style="font-family: Georgia; font-size: 13pt; text-align: right;">A la derecha</p>` +
	`<blockquote data-sytue-style="blockquote" style="color: #1A5276; font-style: normal;">Cita</blockquote>`

// Cambiar uno de siempre (Normal, Título 1…) viaja en su propio estilo de Word o de LibreOffice.
func TestLosDeSiempreCambiadosVanYVuelvenDeWordYDeODF(t *testing.T) {
	t.Parallel()
	quiero := aplanado(t, conLosDeSiempreCambiados)
	if strings.Count(quiero, "\n") != 11 {
		t.Fatalf("la prueba no se lee: %s", quiero)
	}
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		vuelta := importarDocumento(t, exportarDocumento(t, conLosDeSiempreCambiados, f), f)
		if got := aplanado(t, vuelta); got != quiero {
			t.Errorf("%s:\n%s\ny se esperaba\n%s\nHTML: %s", f, got, quiero, vuelta)
		}
		if !strings.Contains(vuelta, `<h2>De fábrica</h2>`) {
			t.Errorf("%s: el título 2 no ha cambiado: %s", f, vuelta)
		}
		if otra := importarDocumento(t, exportarDocumento(t, vuelta, f), f); otra != vuelta {
			t.Errorf("%s: la segunda vuelta cambia:\n%s\n%s", f, otra, vuelta)
		}
	}
	files, err := readZip(exportarDocumento(t, conLosDeSiempreCambiados, FormatOOXML))
	if err != nil {
		t.Fatal(err)
	}
	styles := string(files["word/styles.xml"])
	for _, id := range []string{"Normal", "BodyText", "Title", "Heading1", "Heading2", "Quote", "Capitulo"} {
		if n := strings.Count(styles, `w:styleId="`+id+`"`); n != 1 {
			t.Errorf("%s está %d veces en styles.xml", id, n)
		}
	}
	if q := `<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Heading2"/>`; !strings.Contains(styles, q) {
		t.Errorf("falta %s\n%s", q, styles)
	}
}
