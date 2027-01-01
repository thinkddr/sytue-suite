// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"maps"
	"math"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var reNumeroSolo = regexp.MustCompile(`^(\d+|[ivxIVX]+)$`)

// sinDistinguirVacias deja igual que no salga ninguna región y que salga una vacía: en un fichero no se
// distinguen, y la página queda sin nada en los dos casos. Y el número de un campo, que en el documento
// es solo lo último que se vio, da igual cuál sea: en un fichero hay un formato por sección.
func sinDistinguirVacias(ss []vectorDeUna) []vectorDeUna {
	for i := range ss {
		for _, r := range []*vectorDeRegion{&ss[i].Encabezado, &ss[i].Pie} {
			for _, p := range []**string{&r.Primera, &r.Impar, &r.Par} {
				if *p != nil && **p == "" {
					*p = nil
				} else if *p != nil && reNumeroSolo.MatchString(**p) {
					*p = new(string)
				}
			}
		}
	}
	return ss
}

func idaYVuelta(t *testing.T, html string, f BlobFormat) (map[string]string, string) {
	t.Helper()
	data, _, ext, err := Export(KindDocument, "", stateWithContent(t, "doc:html", html), f)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Import("ida."+ext, data)
	if err != nil {
		t.Fatal(err)
	}
	return zipParts(t, data), res.Content
}

// Cada sección vuelve con su papel, su salto, su numeración y lo que sale en sus páginas; y lo que ha
// vuelto una vez ya no cambia.
func TestLasHojasVanYVuelven(t *testing.T) {
	t.Parallel()
	for _, f := range formatosConHojas {
		for _, c := range leerVectoresHojas(t).Casos {
			t.Run(string(f)+"/"+c.Nombre, func(t *testing.T) {
				_, vuelta := idaYVuelta(t, c.HTML, f)
				got, quiero := sinDistinguirVacias(seccionesDeVector(parseHTMLDoc(vuelta, true))), sinDistinguirVacias(c.Secciones)
				if !reflect.DeepEqual(got, quiero) {
					hay, _ := json.Marshal(got)
					falta, _ := json.Marshal(quiero)
					t.Errorf("sale %s\nquería %s\n%s", hay, falta, vuelta)
				}
				if _, otra := idaYVuelta(t, vuelta, f); otra != vuelta {
					t.Errorf("a la segunda cambia:\n%s\n%s", vuelta, otra)
				}
			})
		}
	}
}

var formatosConHojas = []BlobFormat{FormatOOXML, FormatODF}

func papelDePrueba(ancho, alto float64, margenes [4]float64) string {
	return (&xpagina{ancho: ancho, alto: alto, margenes: margenes}).medidas()
}

func hojaDePrueba(salto, extra string) string {
	return marcaHoja(salto, papelDePrueba(794, 1123, [4]float64{96, 96, 96, 96})+extra, -1)
}

// Las columnas de Word son secciones continuas DENTRO de una hoja: ni cambian de papel ni repiten
// encabezados, y las de una hoja no se mezclan con las de otra.
func TestDocxColumnasDentroDeLasHojas(t *testing.T) {
	t.Parallel()
	marca := hojaDePrueba(saltoPagina, "")
	const tabla = `<table><tbody><tr><td style="border:1px solid #000000">x</td></tr></tbody></table>`
	for nombre, c := range map[string]struct {
		html, tipos, vuelve string
		parrafos            int // los que vuelven: uno por sección vacía, y ninguno más de los que había
	}{
		"en las dos": {
			`<p>a</p>` + dosColumnas + `<p>b</p></div>` + marca + dosColumnas + `<p>c</p></div><p>d</p>`,
			"1 continuous:2 nextPage:2 continuous:1", "a[2 b]|[2 c]d", 4,
		},
		"tras una tabla":             {tabla + marca + `<p>b</p>`, "1 nextPage:1", tabla + "|b", 1},
		"tras una raya":              {`<p>a</p><hr>` + marca + `<p>b</p>`, "1 nextPage:1", "a<hr>|b", 2},
		"vacías":                     {marca + marca, "1 nextPage:1 nextPage:1", "||", 3},
		"columnas vacías al empezar": {marca + dosColumnas + `</div>` + marca + `<p>b</p>`, "1 nextPage:1 nextPage:1", "||b", 3},
		"y una protegida": {
			`<p>a</p>` + protegida("s", `<p>b</p>`) + marca + protegida("t", `<p>c</p>`), "1 nextPage:1", "a{s b}|{t c}", 3,
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			partes, vuelta := idaYVuelta(t, c.html, FormatOOXML)
			var tipos []string
			for _, s := range seccionesDocx([]byte(partes["word/document.xml"])) {
				tipo := s.tipo
				if tipo != "" {
					tipo += ":"
				}
				tipos = append(tipos, tipo+docxNum(float64(s.columnas)))
			}
			if got := strings.Join(tipos, " "); got != c.tipos {
				t.Errorf("secciones %q, quería %q\n%s", got, c.tipos, partes["word/document.xml"])
			}
			if got := soloEstructura(vuelta); got != c.vuelve || strings.Count(vuelta, "<p") != c.parrafos {
				t.Errorf("vuelve %q, quería %q\n%s", got, c.vuelve, vuelta)
			}
		})
	}
}

// escritas resume lo que un documento lleva escrito de sus hojas: «|» es una marca, con su salto, su papel
// y su comienzo; E y P, un encabezado y un pie, con 1 o 2 si es el de la primera página o el de las pares
// y un asterisco si esa sección tiene distinta la primera.
func escritas(h string) string {
	for _, r := range [][2]string{
		{`<div data-sytue-(?:page|styles).*?</div>|\s*<p[^>]*>|</p>|\n`, ""},
		{`<div data-sytue-hoja="(\w+)" data-width="(\d+)[.\d]*" data-height="(\d+)[.\d]*" data-margins="[^"]*"( data-desde="\d+")?[^>]*></div>`, "|$1 ${2}x$3$4 "},
		{` data-desde="(\d+)"`, " desde $1"},
		{`<span data-page-field(?:="([^"]*)")?[^>]*>([^<]*)</span>`, "[$1:$2]"},
		{`<div data-doc-header(="first")?(="even")?( data-first-page-different)?[^>]*>(.*?)</div>`, "(E$1$2$3:$4)"},
		{`<div data-doc-footer(="first")?(="even")?( data-first-page-different)?[^>]*>(.*?)</div>`, "(P$1$2$3:$4)"},
		{`="first"`, "1"},
		{`="even"`, "2"},
		{` data-first-page-different`, "*"},
	} {
		h = regexp.MustCompile(r[0]).ReplaceAllString(h, r[1])
	}
	return h
}

// Lo de Word: qué se escribe en el editor de lo que cada sección cita y de lo que hereda.
func TestDocxImportaLasHojas(t *testing.T) {
	t.Parallel()
	const (
		a4  = `<w:pgSz w:w="11910" w:h="16845"/>`
		tum = `<w:pgSz w:w="16845" w:h="11910" w:orient="landscape"/>`
		rom = `<w:pgNumType w:fmt="lowerRoman"/>`
	)
	ref := func(tipo, id string) string {
		clase := map[byte]string{'h': "header", 'f': "footer"}[id[0]]
		return `<w:` + clase + `Reference w:type="` + tipo + `" r:id="` + id + `"/>`
	}
	parte := func(raiz, dentro string) string {
		return `<w:` + raiz + ` ` + wNS + `><w:p>` + dentro + `</w:p></w:` + raiz + `>`
	}
	texto := func(s string) string { return `<w:r><w:t>` + s + `</w:t></w:r>` }
	numero := `<w:fldSimple w:instr="PAGE"><w:r><w:t>9</w:t></w:r></w:fldSimple>`
	partes := map[string]string{
		"word/_rels/document.xml.rels": `<Relationships>` +
			`<Relationship Id="h1" Target="h1.xml"/><Relationship Id="h2" Target="h2.xml"/><Relationship Id="h0" Target="h0.xml"/>` +
			`<Relationship Id="f1" Target="f1.xml"/><Relationship Id="f2" Target="f2.xml"/></Relationships>`,
		"word/h1.xml": parte("hdr", texto("Uno")), "word/h2.xml": parte("hdr", texto("Dos")), "word/h0.xml": parte("hdr", ""),
		"word/f1.xml": parte("ftr", numero), "word/f2.xml": parte("ftr", texto("Pie")),
	}
	pares := `<w:settings ` + wNS + `><w:evenAndOddHeaders/></w:settings>`
	for nombre, c := range map[string]struct {
		secciones []string // el sectPr de cada una
		pares     bool
		quiero    string
	}{
		"sin tipo, página siguiente; y las continuas, seguidas": {
			secciones: []string{a4, tum, `<w:type w:val="continuous"/>` + tum, `<w:type w:val="continuous"/>` + a4, `<w:type w:val="oddPage"/><w:pgNumType w:start="0"/>`},
			quiero:    "a|pagina 1123x794 bc|pagina 794x1123 d|impar 794x1123 desde 0 e",
		},
		"vinculada: no se repite": {
			secciones: []string{ref("default", "h1") + ref("default", "f2"), "", ref("default", "h2")},
			quiero:    "(E:Uno)(P:Pie)a|pagina 794x1123 b|pagina 794x1123 (E:Dos)c",
		},
		"la misma parte citada otra vez es suya": {
			secciones: []string{ref("default", "h1"), ref("default", "h1")},
			quiero:    "(E:Uno)a|pagina 794x1123 (E:Uno)b",
		},
		"primera página distinta, y su encabezado": {
			secciones: []string{ref("default", "h1") + ref("first", "h2") + ref("default", "f2") + `<w:titlePg/>`, "", `<w:titlePg/>`},
			// El pie de la primera no se dice: esa página va sin él. Y la tercera sección lo pide otra vez.
			quiero: "(E*:Uno)(E1:Dos)(P*:Pie)a|pagina 794x1123 b|pagina 794x1123 (E*:Uno)(P*:Pie)c",
		},
		"la primera página solo tiene el suyo": {
			secciones: []string{ref("first", "h2") + `<w:titlePg/>`}, quiero: "(E*:)(E1:Dos)a",
		},
		"titlePg apagado": {
			secciones: []string{ref("default", "h1") + ref("first", "h2") + `<w:titlePg w:val="0"/>`}, quiero: "(E:Uno)(E1:Dos)a",
		},
		"impares y pares": {
			secciones: []string{ref("default", "h1") + ref("even", "h2") + ref("default", "f2"), ref("default", "h2")}, pares: true,
			// El pie de las pares no se dice, y las pares van sin él.
			quiero: "(E:Uno)(E2:Dos)(P:Pie)(P2:)a|pagina 794x1123 (E:Dos)b",
		},
		"las pares, si el documento no las usa, no": {
			secciones: []string{ref("default", "h1") + ref("even", "h2")}, quiero: "(E:Uno)a",
		},
		"prólogo en romanos": {
			secciones: []string{ref("default", "h1") + ref("default", "f1") + rom, `<w:pgNumType w:start="1"/>`, "", rom},
			// El pie es el mismo y está vinculado, pero el formato cambia: lleva su propia copia.
			quiero: "(E:Uno)(P:[lower-roman 1:i])a|pagina 794x1123 desde 1 (P:[:1])b|pagina 794x1123 c|pagina 794x1123 (P:[lower-roman 1:i])d",
		},
		"el comienzo de la primera, en su campo": {
			secciones: []string{ref("default", "f1") + `<w:pgNumType w:start="7"/>`, "", `<w:pgNumType w:start="3"/>`},
			quiero:    "(P:[decimal 7:7])a|pagina 794x1123 b|pagina 794x1123 desde 3 c",
		},
		"vacío lo que tapa, y nada donde no tapa": {
			secciones: []string{ref("default", "h0"), ref("default", "h1"), ref("default", "h0")},
			quiero:    "a|pagina 794x1123 (E:Uno)b|pagina 794x1123 (E:)c",
		},
		"la de antes de un cambio de sección anotado no cuenta": {
			secciones: []string{a4 + `<w:sectPrChange w:id="1"><w:sectPr>` + tum + `</w:sectPr></w:sectPrChange>`, a4}, quiero: "a|pagina 794x1123 b",
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			var cuerpo strings.Builder
			for i, s := range c.secciones {
				s, letra := `<w:sectPr>`+s+`</w:sectPr>`, texto(string(rune('a'+i)))
				if i == len(c.secciones)-1 {
					cuerpo.WriteString(`<w:p>` + letra + `</w:p>` + s)
				} else {
					cuerpo.WriteString(`<w:p><w:pPr>` + s + `</w:pPr>` + letra + `</w:p>`)
				}
			}
			p := maps.Clone(partes)
			if c.pares {
				p["word/settings.xml"] = pares
			}
			vuelta := importarDocx(t, cuerpo.String(), p)
			if got := escritas(vuelta); got != c.quiero {
				t.Errorf("ha entrado %s\nquería     %s", got, c.quiero)
			}
			if _, otra := idaYVuelta(t, vuelta, FormatOOXML); escritas(otra) != c.quiero {
				t.Errorf("y al volver de la exportación, %s", escritas(otra))
			}
		})
	}
}

// Un número de página del cuerpo lleva el formato de su sección.
func TestDocxNumeroDePaginaEnElCuerpo(t *testing.T) {
	t.Parallel()
	campo := func(sect string) string {
		return `<w:p><w:pPr>` + sect + `</w:pPr><w:fldSimple w:instr="PAGE"><w:r><w:t>9</w:t></w:r></w:fldSimple></w:p>`
	}
	h := importarDocx(t, campo(`<w:sectPr><w:pgNumType w:fmt="lowerRoman" w:start="4"/></w:sectPr>`)+campo("")+`<w:sectPr><w:pgNumType w:fmt="upperRoman" w:start="9"/></w:sectPr>`, nil)
	if got, quiero := escritas(h), "[lower-roman 4:iv]|pagina 794x1123 desde 9 [upper-roman 1:I]"; got != quiero {
		t.Errorf("ha entrado %s\nquería     %s", got, quiero)
	}
}

// Lo que se escribe para Word: cada sección cita solo lo que cambia, y lo que él obliga a repetir.
func TestDocxExportaLasHojas(t *testing.T) {
	t.Parallel()
	marca := func(salto string, desde int) string {
		return marcaHoja(salto, papelDePrueba(1123, 794, [4]float64{10, 20, 30, 40}), desde)
	}
	r := regionHTML
	partes, vuelta := idaYVuelta(t, r(clEncabezado, varNormal, true, "A")+r(clEncabezado, varPrimera, false, "Portada")+r(clPie, varNormal, false, "Pie")+
		`<p>uno</p>`+marca(saltoPar, 4)+`<p>dos</p>`+marca(saltoPagina, -1)+r(clEncabezado, varPares, false, "Par")+r(clPie, varNormal, true, "Otro")+`<p>tres</p>`, FormatOOXML)
	if got, quiero := escritas(vuelta), "(E*:A)(E1:Portada)(P:Pie)uno|par 1123x794 desde 4 dos|pagina 1123x794 (E2:Par)(P*:Otro)tres"; got != quiero {
		t.Errorf("vuelve %s\nquería %s", got, quiero)
	}
	debeContener(t, "settings.xml", partes["word/settings.xml"], `<w:evenAndOddHeaders/>`)
	todas := reSeccion.FindAllString(partes["word/document.xml"], -1)
	secciones := make([]string, 0, len(todas))
	for _, s := range todas {
		s = regexp.MustCompile(`<w:(header|footer)Reference w:type="(\w+)" r:id="([^"]+)"/>`).ReplaceAllStringFunc(s, func(ref string) string {
			m := regexp.MustCompile(`<w:(\w)\w+Reference w:type="(\w+)" r:id="([^"]+)"/>`).FindStringSubmatch(ref)
			destino := regexp.MustCompile(`Id="` + m[3] + `"[^>]*Target="([^"]+)"`).FindStringSubmatch(partes["word/_rels/document.xml.rels"])[1]
			return m[1] + ":" + m[2] + "=" + strings.TrimSpace(regexp.MustCompile(`<[^>]+>`).ReplaceAllString(partes["word/"+destino], "")) + ";"
		})
		secciones = append(secciones, regexp.MustCompile(`</?w:sectPr>| w:header=.*?/>|w:`).ReplaceAllString(s, ""))
	}
	quiero := []string{
		`h:default=A;h:first=Portada;h:even=A;f:default=Pie;f:first=Pie;f:even=Pie;<pgSz w="11910" h="16845"/><pgMar top="1440" right="1440" bottom="1440" left="1440"<titlePg/>`,
		`<type val="evenPage"/><pgSz w="16845" h="11910" orient="landscape"/><pgMar top="150" right="300" bottom="450" left="600"<pgNumType start="4"/>`,
		`h:first=A;h:even=Par;f:default=Otro;f:first=;f:even=Otro;<type val="nextPage"/><pgSz w="16845" h="11910" orient="landscape"/><pgMar top="150" right="300" bottom="450" left="600"<titlePg/>`,
	}
	if !reflect.DeepEqual(secciones, quiero) {
		t.Errorf("sale %s\nquería %s", strings.Join(secciones, "\n     "), strings.Join(quiero, "\n       "))
	}
	if partes["word/header3.xml"] == "" || partes["word/header4.xml"] != "" || partes["word/footer3.xml"] == "" || partes["word/footer4.xml"] != "" {
		t.Error("una región que se cita dos veces va en una sola parte")
	}
}

// Lo que se escribe en un .odt: una página maestra por sección, aplicada por lo primero que hay en ella.
func TestOdtExportaLasHojas(t *testing.T) {
	t.Parallel()
	marca := func(salto string, desde int) string {
		return marcaHoja(salto, papelDePrueba(1123, 794, [4]float64{100, 20, 30, 40}), desde)
	}
	const foto = `<img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==" width="10" height="10">`
	numero := `<span data-page-field="lower-roman 5" style="white-space:nowrap">v</span>`
	r := regionHTML
	html := `<div data-sytue-page="" data-width="794" data-height="1123" data-margins="96 96 96 96" data-color="#FFF8E1" contenteditable="false" aria-hidden="true"></div>` +
		r(clEncabezado, varNormal, true, "A"+foto) + r(clEncabezado, varPrimera, false, "Portada") + r(clPie, varNormal, false, numero) +
		`<p>uno</p>` + marca(saltoImpar, 4) + `<table><tbody><tr><td>dos</td></tr></tbody></table>` + marca(saltoPagina, -1) + r(clEncabezado, varPares, false, "Par") + `<ul><li>tres</li></ul>` + marca(saltoPagina, -1)
	partes, vuelta := idaYVuelta(t, html, FormatODF)
	quiero := "(E*:A)(E1:Portada)(P:[lower-roman 5:v])uno|impar 1123x794 desde 4 " +
		"<table><tbody><tr><td>dos</td></tr></tbody></table>|pagina 1123x794 (E2:Par)<ul><li>tres</li></ul>|pagina 1123x794 "
	if got := escritas(regexp.MustCompile(`<img[^>]*>`).ReplaceAllString(vuelta, "")); got != quiero {
		t.Errorf("vuelve %s\nquería %s", got, quiero)
	}
	tieneTodo(t, vuelta, `data-width="794" data-height="1123" data-margins="96 96 96 96" data-color="#FFF8E1"`, `data-margins="100 20 30 40"`, "A<img src=")
	debeContener(t, "content.xml", partes["content.xml"],
		`style:master-page-name="Standard"><style:paragraph-properties style:page-number="5"/>`,
		`<style:style style:name="TablaSeccion2impar" style:family="table" style:master-page-name="Seccion2impar"><style:table-properties style:page-number="4" table:border-model="collapsing"/>`,
		`style:master-page-name="Seccion3"><style:paragraph-properties style:page-number="auto"/>`, `style:master-page-name="Seccion4"`)
	debeContener(t, "styles.xml", partes["styles.xml"],
		`fo:page-width="842.25pt" fo:page-height="595.5pt" style:print-orientation="landscape" fo:margin-top="49.5pt" fo:margin-bottom="0pt"`,
		`fo:background-color="#fff8e1" style:num-format="i"`,
		`<style:master-page style:name="Seccion2impar" style:page-layout-name="pm2"><style:header>`,
		`<style:header-left><text:p>Par</text:p></style:header-left>`, `<style:header-first><text:p>Portada</text:p></style:header-first>`)
	// El encabezado va dentro de la página: su margen es lo que él deja, para que el texto empiece igual.
	debeContener(t, "styles.xml", partes["styles.xml"], `fo:margin-top="46.5pt"`, `<style:header-footer-properties fo:min-height="18pt" fo:margin-bottom="7.5pt"/>`)
}

// Lo de Writer: estilos de página, propios de un párrafo o de su estilo, con el siguiente.
func TestOdtImportaLasHojas(t *testing.T) {
	t.Parallel()
	const ns = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0"`
	pagina := func(nombre, medidas string) string {
		return `<style:page-layout style:name="` + nombre + `"><style:page-layout-properties ` + medidas + ` fo:margin="2.54cm"/>` +
			`<style:header-style><style:header-footer-properties fo:min-height="0cm" fo:margin-bottom="0cm"/></style:header-style></style:page-layout>`
	}
	maestra := func(nombre, disposicion, sigue, dentro string) string {
		return `<style:master-page style:name="` + nombre + `" style:page-layout-name="` + disposicion + `" style:next-style-name="` + sigue + `">` + dentro + `</style:master-page>`
	}
	const alto, tumbada = `fo:page-width="21cm" fo:page-height="29.7cm"`, `fo:page-width="29.7cm" fo:page-height="21cm"`
	estilos := xmlHeader + `<office:document-styles ` + ns + `><office:styles>` +
		`<style:style style:name="Capitulo" style:family="paragraph"><style:paragraph-properties fo:break-before="page"/></style:style>` +
		`<style:style style:name="DeCapitulo" style:family="paragraph" style:parent-style-name="Capitulo"/>` +
		`<style:style style:name="SinSalto" style:family="paragraph" style:parent-style-name="Capitulo"><style:paragraph-properties fo:break-before="auto"/></style:style>` +
		`<style:style style:name="Portadilla" style:family="paragraph" style:master-page-name="Standard"/>` +
		`<style:style style:name="Hija" style:family="paragraph" style:parent-style-name="Portadilla"/></office:styles><office:automatic-styles>` +
		pagina("a", alto) + pagina("t", tumbada) + pagina("r", alto+` style:num-format="i"`) + `</office:automatic-styles><office:master-styles>` +
		maestra("First", "a", "Standard", `<style:header><text:p>Membrete</text:p></style:header>`) +
		maestra("Standard", "a", "", `<style:header><text:p>Corriente</text:p></style:header><style:header-left style:display="false"><text:p>no se ve</text:p></style:header-left>`+
			`<style:footer><text:p><text:page-number text:select-page="current">1</text:page-number></text:p></style:footer>`) +
		maestra("Tumbada", "t", "Standard", ``) +
		maestra("Derecha", "a", "Izquierda", `<style:header><text:p>Derecha</text:p></style:header>`) +
		maestra("Mixta", "a", "", `<style:header><text:p>N</text:p></style:header><style:header-first><text:p>F</text:p></style:header-first>`+
			`<style:footer><text:p>PN</text:p></style:footer><style:footer-left><text:p>PP</text:p></style:footer-left>`) +
		maestra("Izquierda", "a", "Derecha", `<style:header><text:p>Izquierda</text:p></style:header>`) +
		maestra("Pares", "r", "Pares", `<style:header><text:p>Impar</text:p></style:header><style:header-left><text:p>Par</text:p></style:header-left>`+
			`<style:footer><text:p><text:page-number text:select-page="current">1</text:page-number></text:p></style:footer>`) +
		`</office:master-styles></office:document-styles>`
	const auto = `<style:style style:name="P1" style:family="paragraph" style:master-page-name="First"/>` +
		`<style:style style:name="P2" style:family="paragraph" style:master-page-name="Tumbada"><style:paragraph-properties style:page-number="auto"/></style:style>` +
		`<style:style style:name="P3" style:family="paragraph"><style:paragraph-properties fo:break-before="page"/></style:style>` +
		`<style:style style:name="P4" style:family="paragraph" style:master-page-name="Pares"><style:paragraph-properties style:page-number="3"/></style:style>` +
		`<style:style style:name="P5" style:family="paragraph" style:parent-style-name="Hija" style:master-page-name=""/>` +
		`<style:style style:name="T1" style:family="table" style:master-page-name="Tumbada"/>` +
		`<style:style style:name="P6" style:family="paragraph" style:master-page-name="Derecha"/>` +
		`<style:style style:name="P7" style:family="paragraph" style:master-page-name="Mixta"><style:paragraph-properties style:page-number="2"/></style:style>`
	p := func(estilo, texto string) string {
		return `<text:p text:style-name="` + estilo + `">` + texto + `</text:p>`
	}
	for nombre, c := range map[string][2]string{
		"la primera página y las que la siguen": {p("P1", "a") + p("", "b") + p("P3", "c"), "(E*:Corriente)(E1:Membrete)ab" + htmlSaltoPagina + "c(P*:[:1])"},
		"una apaisada suelta":                   {p("", "a") + p("P2", "b") + p("", "c") + p("P3", "d"), "(E:Corriente)(P:[:1])a|pagina 1122x793 (E:)(P:)bc|pagina 793x1122 (E:Corriente)(P:[:1])d"},
		"pares, romanos y desde el tres":        {p("P1", "a") + p("P4", "b"), "(E*:Corriente)(E1:Membrete)(P*:[:1])a|pagina 793x1122 desde 3 (E:Impar)(E2:Par)(P:[lower-roman 1:i])b"},
		"por su estilo, y uno que lo quita":     {p("P5", "a") + p("Hija", "b") + p("P5", "c"), "(E:Corriente)(P:[:1])a|pagina 793x1122 bc"},
		"una tabla, y dentro de ella no":        {p("Portadilla", "a") + `<table:table table:style-name="T1"><table:table-row><table:table-cell>` + p("P1", "x") + `</table:table-cell></table:table-row></table:table>` + p("P3", "z"), "(E:Corriente)(P:[:1])a|pagina 1122x793 (E:)(P:)<table><tbody><tr><td>x</td></tr></tbody></table>|pagina 793x1122 (E:Corriente)(P:[:1])z"},
		"dos que se alternan":                   {p("P6", "a") + p("P3", "b"), "(E:Derecha)a" + htmlSaltoPagina + "b"},
		"un estilo que empieza página":          {p("Capitulo", "a") + p("DeCapitulo", "b") + p("SinSalto", "c"), "(E:Corriente)a" + htmlSaltoPagina + "bc(P:[:1])"},
		"empieza en una par: el pie de esas":    {p("", "a") + p("P7", "b"), "(E:Corriente)(P:[:1])a|pagina 793x1122 desde 2 (E*:N)(E1:F)(P:PN)(P2:PP)b"},
		"un número en el texto":                 {`<text:p><text:page-number style:num-format="I">IV</text:page-number></text:p>`, "(E:Corriente)[upper-roman 1:I](P:[:1])"},
		"dentro de unas columnas":               {`<text:section text:style-name="S1">` + p("Portadilla", "a") + p("P2", "b") + `</text:section>`, `(E:Corriente)(P:[:1])<div class="sytue-cols" data-cols="2" style="column-count: 2; column-gap: 2em;">a</div>|pagina 1122x793 (E:)(P:)<div class="sytue-cols" data-cols="2" style="column-count: 2; column-gap: 2em;">b</div>`},
	} {
		t.Run(nombre, func(t *testing.T) {
			data, err := buildODFPackage("application/vnd.oasis.opendocument.text", xmlHeader+`<office:document-content `+ns+`><office:automatic-styles>`+auto+
				`<style:style style:name="S1" style:family="section"><style:section-properties><style:columns fo:column-count="2"/></style:section-properties></style:style>`+
				`</office:automatic-styles><office:body><office:text>`+c[0]+`</office:text></office:body></office:document-content>`, estilos, nil)
			if err != nil {
				t.Fatal(err)
			}
			res, err := Import("x.odt", data)
			if err != nil {
				t.Fatal(err)
			}
			if got := escritas(res.Content); got != c[1] {
				t.Errorf("ha entrado %s\nquería     %s", got, c[1])
			}
			// Un encabezado que crece con su texto ocupa un renglón más de margen.
			if strings.Contains(nombre, "primera") {
				tieneTodo(t, res.Content, `data-margins="114 96 96 96"`)
			}
			if limpio := SanearContenido("doc:html", res.Content); limpio != res.Content {
				t.Errorf("el HTML importado cambia al sanearlo, %s", difiere(res.Content, limpio))
			}
		})
	}
}

// El mismo documento, guardado por LibreOffice en los dos formatos, entra con la misma página: en el .odt
// el encabezado va dentro de ella, y en el .docx, en su margen.
func TestLaPaginaDeLibreOfficeEnLosDosFormatos(t *testing.T) {
	t.Parallel()
	paginas := make([]*xpagina, 0, 2)
	for _, ext := range []string{"odt", "docx"} {
		datos, err := os.ReadFile("testdata/fidelidad/libreoffice/documento." + ext)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("documento."+ext, datos)
		if err != nil {
			t.Fatal(err)
		}
		d := parseHTMLDoc(res.Content, true)
		if len(d.hojas) != 1 || d.hojas[0].pagina == nil {
			t.Fatalf("%s: sin su página: %.300s", ext, res.Content)
		}
		paginas = append(paginas, d.hojas[0].pagina)
	}
	a, b := paginas[0], paginas[1]
	if math.Abs(a.ancho-b.ancho) > 1 || math.Abs(a.alto-b.alto) > 1 {
		t.Errorf("papel %+v y %+v", a, b)
	}
	for i := range a.margenes {
		if math.Abs(a.margenes[i]-b.margenes[i]) > 1 {
			t.Errorf("márgenes %v y %v", a.margenes, b.margenes)
		}
	}
}
