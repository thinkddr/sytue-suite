// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Un DOCX (WordprocessingML, ECMA-376) de dos maneras: seguido —párrafos, listas y tablas de
// Word que se vuelven a repartir al editarlos, con las secciones, las columnas, la cabecera y el pie
// de la hoja (docxseccion.go)— o como la hoja, cada cosa en su sitio en un cuadro de texto
// (docxhoja.go).

const (
	espacioW   = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	tipoW      = "application/vnd.openxmlformats-officedocument.wordprocessingml."
	raizDOCX   = `xmlns:w="` + espacioW + `" xmlns:r="` + relaciones + `" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" xmlns:wps="http://schemas.microsoft.com/office/word/2010/wordprocessingShape"`
	veintePtos = 20 // veinteavos de punto que hay en uno

	// altoNatural es lo que mide un renglón con el interlineado sencillo, en veces su letra.
	altoNatural = 1.17
)

type escritorDOCX struct {
	p        *paquete
	d        Documento
	op       Opciones
	rels     *enlaces // las de la parte que se escribe
	estilos  [7]Letra // la letra del texto normal y la de cada título
	listas   listasDOCX
	familias map[string]Genero
	b        *strings.Builder
	dibujos  int
	marcas   map[int]bool // las páginas a las que lleva algún enlace
	marca    int          // la que toca poner, desde uno; 0 si ninguna
	marcados int
	giradas  []*puesta // las que quedan por poner, por hojas
	anclados string    // lo que va anclado al párrafo que se abra
}

func escribirDOCX(d Documento, op Opciones) ([]byte, error) {
	e := &escritorDOCX{p: nuevoPaquete(), d: d, op: op, rels: &enlaces{}, familias: map[string]Genero{}, b: &strings.Builder{}, marcas: map[int]bool{}}
	e.medirEstilos()
	paresDistintos := false
	if op.ComoLaHoja {
		e.comoLaHoja()
	} else {
		paresDistintos = e.seguido()
	}
	cuerpo := e.b.String()
	e.p.parte("word/document.xml", tipoW+"document.main+xml", `<w:document `+raizDOCX+`><w:body>`+cuerpo+`</w:body></w:document>`)
	e.p.parte("word/styles.xml", tipoW+"styles+xml", e.hojaDeEstilos())
	e.rels.a("styles", "styles.xml", false)
	if e.listas.n > 0 {
		e.p.parte("word/numbering.xml", tipoW+"numbering+xml", e.listas.parte())
		e.rels.a("numbering", "numbering.xml", false)
	}
	e.p.parte("word/fontTable.xml", tipoW+"fontTable+xml", e.tablaDeFuentes())
	e.rels.a("fontTable", "fontTable.xml", false)
	ajustes := `<w:settings xmlns:w="` + espacioW + `"><w:defaultTabStop w:val="720"/>`
	if paresDistintos {
		ajustes += `<w:evenAndOddHeaders/>`
	}
	e.p.parte("word/settings.xml", tipoW+"settings+xml", ajustes+`<w:characterSpacingControl w:val="doNotCompress"/>`+
		`<w:compat><w:compatSetting w:name="compatibilityMode" w:uri="http://schemas.microsoft.com/office/word" w:val="15"/></w:compat></w:settings>`)
	e.rels.a("settings", "settings.xml", false)
	e.p.parte("word/_rels/document.xml.rels", "", e.rels.parte())
	e.p.propiedades(d)
	raiz := &enlaces{}
	raiz.a("officeDocument", "word/document.xml", false)
	raiz.a("http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties", "docProps/core.xml", false)
	e.p.parte("_rels/.rels", "", raiz.parte())
	return e.p.cerrar()
}

// --- Estilos ------------------------------------------------------------------------

// medirEstilos busca la letra del texto y la de cada nivel de título: la que más se usa. Lo que va
// como su estilo no dice nada, y al cambiar el estilo cambia.
func (e *escritorDOCX) medirEstilos() {
	var cuantas [7]map[Letra]int
	for i := range cuantas {
		cuantas[i] = map[Letra]int{}
	}
	for _, h := range e.d.Hojas {
		e.contarLetras(h.Piezas, &cuantas)
	}
	delete(e.marcas, 0)
	for i, m := range cuantas {
		e.estilos[i] = e.estilos[0]
		mas := 0
		for l, n := range m {
			if n > mas || n == mas && mas > 0 && masSencilla(l, e.estilos[i]) {
				e.estilos[i], mas = l, n
			}
		}
	}
	if e.estilos[0].Tam == 0 {
		e.estilos[0] = Letra{Familia: "Arial", Genero: SinRemate, Tam: 11}
	}
	for i := range e.estilos {
		l := &e.estilos[i]
		if l.Tam == 0 {
			*l = e.estilos[0]
			l.Negrita = true
		}
		e.familias[l.Familia] = l.Genero
	}
}

// contarLetras apunta cuánto texto va con cada letra, y a qué páginas llevan sus enlaces.
func (e *escritorDOCX) contarLetras(ps []Pieza, cuantas *[7]map[Letra]int) {
	for i := range ps {
		p := &ps[i]
		n := 0
		if p.Clase == Titulo {
			n = min(max(p.Nivel, 1), 6)
		}
		for _, t := range p.Tramos {
			e.marcas[t.Pagina] = true
			l := t.Letra
			l.Subrayada, l.Tachada, l.Resaltado, l.Sube = false, false, "", 0
			if n == 0 {
				l.Negrita, l.Cursiva, l.Color = false, false, ""
			}
			cuantas[n][l] += len(t.Texto)
		}
		for _, f := range p.Filas {
			for _, c := range f.Celdas {
				e.contarLetras(c.Piezas, cuantas)
			}
		}
	}
}

// masSencilla desempata siempre igual entre dos letras que se usan lo mismo.
func masSencilla(a, b Letra) bool {
	return cmp.Or(cmp.Compare(a.Familia, b.Familia), cmp.Compare(a.Tam, b.Tam), cmp.Compare(a.Color, b.Color), deSiONo(a.Negrita, b.Negrita), deSiONo(a.Cursiva, b.Cursiva)) < 0
}

func deSiONo(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

func (e *escritorDOCX) hojaDeEstilos() string {
	var b strings.Builder
	n := e.estilos[0]
	idioma := ""
	if e.d.Idioma != "" {
		idioma = `<w:lang w:val="` + escapar(e.d.Idioma) + `"/>`
	}
	b.WriteString(`<w:styles xmlns:w="` + espacioW + `"><w:docDefaults><w:rPrDefault><w:rPr>` + fuentesDe(n.Familia) + tamDe(n.Tam) + idioma +
		`</w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:before="0" w:after="0" w:line="240" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>` +
		`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>` +
		`<w:style w:type="character" w:default="1" w:styleId="DefaultParagraphFont"><w:name w:val="Default Paragraph Font"/><w:uiPriority w:val="1"/><w:semiHidden/></w:style>` +
		`<w:style w:type="table" w:default="1" w:styleId="TableNormal"><w:name w:val="Normal Table"/><w:uiPriority w:val="99"/><w:semiHidden/><w:tblPr><w:tblInd w:w="0" w:type="dxa"/>` +
		`<w:tblCellMar><w:top w:w="0" w:type="dxa"/><w:left w:w="0" w:type="dxa"/><w:bottom w:w="0" w:type="dxa"/><w:right w:w="0" w:type="dxa"/></w:tblCellMar></w:tblPr></w:style>`)
	for i := 1; i < len(e.estilos); i++ {
		k := strconv.Itoa(i)
		b.WriteString(`<w:style w:type="paragraph" w:styleId="Heading` + k + `"><w:name w:val="heading ` + k + `"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/>` +
			`<w:pPr><w:keepNext/><w:outlineLvl w:val="` + strconv.Itoa(i-1) + `"/></w:pPr>` + e.letra(e.estilos[i], n, false) + `</w:style>`)
	}
	for _, x := range [][2]string{{"ListParagraph", "List Paragraph"}, {"TOC1", "toc 1"}, {"Header", "header"}, {"Footer", "footer"}} {
		b.WriteString(`<w:style w:type="paragraph" w:styleId="` + x[0] + `"><w:name w:val="` + x[1] + `"/><w:basedOn w:val="Normal"/></w:style>`)
	}
	return b.String() + `</w:styles>`
}

// --- Párrafos -----------------------------------------------------------------------

// forma es cómo se pone un párrafo, en puntos.
type forma struct {
	estilo    string
	alinear   Alineacion
	izq, der  float64
	primera   float64
	antes     float64
	linea     float64 // cero, la suya
	exacta    bool
	tabs      []tabulador
	fondo     string
	num, ilvl int
	columna   bool // empieza en otra
	seccion   string
}

func veinteavos(pt float64) string { return strconv.Itoa(int(math.Round(pt * veintePtos))) }

// abrir escribe <w:p> y sus propiedades, en el orden que pide el esquema.
func (e *escritorDOCX) abrir(f *forma, rtl bool) {
	b := e.b
	b.WriteString(`<w:p><w:pPr>`)
	if f.estilo != "" {
		b.WriteString(`<w:pStyle w:val="` + f.estilo + `"/>`)
	}
	if f.num > 0 {
		b.WriteString(`<w:numPr><w:ilvl w:val="` + strconv.Itoa(f.ilvl) + `"/><w:numId w:val="` + strconv.Itoa(f.num) + `"/></w:numPr>`)
	}
	if f.fondo != "" {
		b.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="` + f.fondo + `"/>`)
	}
	f.tabuladores(b, rtl)
	if rtl {
		b.WriteString(`<w:bidi/>`)
	}
	f.espacios(b)
	izq, der := f.izq, f.der
	if rtl {
		izq, der = der, izq
	}
	if izq != 0 || der != 0 || f.primera != 0 || f.num > 0 {
		b.WriteString(`<w:ind w:left="` + veinteavos(izq) + `" w:right="` + veinteavos(der) + `"`)
		if f.primera < 0 {
			b.WriteString(` w:hanging="` + veinteavos(-f.primera) + `"`)
		} else {
			b.WriteString(` w:firstLine="` + veinteavos(f.primera) + `"`)
		}
		b.WriteString(`/>`)
	}
	switch a := f.alinear; {
	case a == Centro:
		b.WriteString(`<w:jc w:val="center"/>`)
	case a == Justificado:
		b.WriteString(`<w:jc w:val="both"/>`)
	case (a == Derecha) != rtl: // en uno de derecha a izquierda, Word los dice al revés
		b.WriteString(`<w:jc w:val="right"/>`)
	}
	b.WriteString(f.seccion + `</w:pPr>`)
	if e.marca > 0 {
		e.marcados++
		id := strconv.Itoa(e.marcados)
		b.WriteString(`<w:bookmarkStart w:id="` + id + `" w:name="` + marcaDe(e.marca) + `"/><w:bookmarkEnd w:id="` + id + `"/>`)
		e.marca = 0
	}
	if f.columna {
		b.WriteString(`<w:r><w:br w:type="column"/></w:r>`)
	}
	b.WriteString(e.anclados)
	e.anclados = ""
}

func (f *forma) tabuladores(b *strings.Builder, rtl bool) {
	if len(f.tabs) == 0 {
		return
	}
	b.WriteString(`<w:tabs>`)
	for _, t := range f.tabs {
		lado := "left"
		if (t.alinear == Derecha) != rtl {
			lado = "right"
		}
		b.WriteString(`<w:tab w:val="` + lado + `"`)
		if f.estilo == "TOC1" {
			b.WriteString(` w:leader="dot"`)
		}
		b.WriteString(` w:pos="` + veinteavos(t.en) + `"/>`)
	}
	b.WriteString(`</w:tabs>`)
}

func (f *forma) espacios(b *strings.Builder) {
	if f.antes <= 0 && f.linea <= 0 {
		return
	}
	b.WriteString(`<w:spacing`)
	if f.antes > 0 {
		b.WriteString(` w:before="` + veinteavos(f.antes) + `"`)
	}
	if f.linea > 0 {
		regla := "atLeast"
		if f.exacta {
			regla = "exact"
		}
		b.WriteString(` w:line="` + veinteavos(f.linea) + `" w:lineRule="` + regla + `"`)
	}
	b.WriteString(`/>`)
}

var estilosDOCX = map[Clase]string{Titulo: "Heading", Elemento: "ListParagraph", Entrada: "TOC1"}

// formaDe es la de una pieza dentro de una columna que va de ese sitio a ese otro.
func (e *escritorDOCX) formaDe(p *puesta, columna [2]float64) forma {
	f := forma{alinear: p.Alinear, fondo: p.Relleno, tabs: slices.Clone(p.tabs)}
	switch p.Alinear {
	case Centro:
		// Con lo mismo a cada lado que en la hoja, para que su medio caiga donde estaba.
		f.izq, f.der = max(0, p.Columna[0]-columna[0]), max(0, columna[1]-p.Columna[1])
		if d := (p.Caja[0] + p.Caja[2]) - (columna[0] + f.izq + columna[1] - f.der); math.Abs(d) > 4 {
			if d > 0 {
				f.izq += d
			} else {
				f.der -= d
			}
		}
	case Derecha:
		f.der = max(0, columna[1]-p.Caja[2])
		if izq := p.Columna[0] - columna[0]; p.Renglones > 1 && izq > 0.1*(columna[1]-columna[0]) {
			f.izq = izq
		}
	default:
		f.izq, f.primera = max(0, p.Caja[0]-columna[0]), p.Primera
		if p.Primera < 0 {
			f.izq -= p.Primera
		}
		if der := columna[1] - p.Columna[1]; p.Alinear == Justificado || p.Renglones > 1 && der > 0.1*(columna[1]-columna[0]) {
			f.der = max(0, der)
		}
	}
	if p.Interlineado > 0 {
		f.linea, f.exacta = p.Interlineado, p.Interlineado < altoNatural*p.letra().Tam
	}
	for i := range f.tabs {
		f.tabs[i].en -= columna[0]
	}
	if f.estilo = estilosDOCX[p.Clase]; p.Clase == Titulo {
		f.estilo += strconv.Itoa(min(max(p.Nivel, 1), 6))
	}
	if p.Clase == Entrada {
		f.tabs = []tabulador{{en: columna[1] - columna[0] - f.der, alinear: Derecha}}
		f.alinear = Izquierda
	}
	return f
}

// texto escribe un párrafo.
func (e *escritorDOCX) texto(p *puesta, f forma) {
	base := e.estilos[0]
	if p.Clase == Titulo {
		base = e.estilos[min(max(p.Nivel, 1), 6)]
	}
	ts, rtl := p.Tramos, enRTL(p.Tramos)
	if p.Clase == Elemento {
		if f.num, f.ilvl = e.listas.de(p.Signo, p.Nivel); f.num == 0 && p.Signo != "" { // el que Word no sabe contar, escrito
			ts = append([]Tramo{{Texto: p.Signo + "\t", Letra: p.letra()}}, ts...)
		}
		if f.primera == 0 {
			f.izq, f.primera = f.izq+p.letra().Tam, -p.letra().Tam
		}
	}
	if len(p.Tramos) > 0 {
		f.fondo = p.Relleno
	}
	e.abrir(&f, rtl)
	e.b.WriteString(e.tramos(ts, base, rtl) + `</w:p>`)
}

// vacio es un párrafo sin nada, que casi no ocupa.
func (e *escritorDOCX) vacio(seccion string) {
	e.abrir(&forma{linea: 1, exacta: true, seccion: seccion}, false)
	e.b.WriteString(`</w:p>`)
}

// pieza escribe una en una columna.
func (e *escritorDOCX) pieza(p *puesta, columna [2]float64, antes float64, f0 forma) {
	switch {
	case p.esTexto():
		f := e.formaDe(p, columna)
		f.antes, f.columna = antes, f0.columna
		e.texto(p, f)
	case p.Clase == Figura && p.Imagen != nil:
		f := f0
		f.antes = antes
		izq, der := p.Caja[0]-columna[0], columna[1]-p.Caja[2]
		switch {
		case math.Abs(izq-der) <= 0.05*(columna[1]-columna[0]):
			f.alinear = Centro
		case der < 0.3*izq:
			f.alinear = Derecha
		default:
			f.izq = max(0, izq)
		}
		e.abrir(&f, false)
		ancho, alto := p.Caja.Ancho(), p.Caja.Alto()
		if sitio := columna[1] - columna[0] - f.izq; ancho > sitio && sitio > 0 {
			ancho, alto = sitio, alto*sitio/ancho
		}
		e.b.WriteString(`<w:r>` + e.enLinea(&p.Pieza, ancho, alto) + `</w:r></w:p>`)
	case p.Clase == Tabla:
		if f0.columna || antes > 1 || e.anclados != "" {
			f0.antes, f0.linea, f0.exacta = max(0, antes-1), 1, true
			e.abrir(&f0, false)
			e.b.WriteString(`</w:p>`)
		}
		e.tabla(&p.Pieza, columna)
	}
}

// --- Imágenes -----------------------------------------------------------------------

func (e *escritorDOCX) foto(im *Imagen, ancho, alto float64) string {
	id := e.rels.a("image", "media/"+e.p.medio("word/media", im), false)
	n := strconv.Itoa(e.dibujos)
	return `<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic><pic:nvPicPr><pic:cNvPr id="` + n + `" name="Imagen ` + n +
		`"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="` + id + `"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/>` +
		`<a:ext cx="` + emu(ancho) + `" cy="` + emu(alto) + `"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic>`
}

// nombre es el <wp:docPr> del dibujo que toca.
func (e *escritorDOCX) nombre(que, alt string) string {
	e.dibujos++
	n := strconv.Itoa(e.dibujos)
	out := `<wp:docPr id="` + n + `" name="` + que + ` ` + n + `"`
	if alt != "" {
		out += ` descr="` + escapar(alt) + `"`
	}
	return out + `/>`
}

func (e *escritorDOCX) enLinea(p *Pieza, ancho, alto float64) string {
	return `<w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="` + emu(ancho) + `" cy="` + emu(alto) + `"/>` + e.nombre("Imagen", p.Alt) +
		`<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr>` + e.foto(p.Imagen, ancho, alto) + `</wp:inline></w:drawing>`
}
