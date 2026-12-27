// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// El texto de un RTF: párrafos, letra, tablas y dibujos.

// bloques escribe párrafos y tablas dentro de tantas tablas como diga dentroDe. fin es cómo acaba el
// último párrafo: en un RTF, la celda y la sección terminan con el suyo.
func (e *escritorRTF) bloques(ns []*etiqueta, dentroDe int, fin string) {
	for i, n := range ns {
		switch n.nombre {
		case "w:p":
			acaba := `\par`
			if i == len(ns)-1 {
				acaba = fin
			}
			e.parrafo(n, dentroDe)
			e.b.WriteString(acaba)
		case "w:tbl":
			e.tabla(n, dentroDe+1)
		}
	}
}

func (e *escritorRTF) parrafo(p *etiqueta, dentroDe int) {
	b, pr := e.b, p.hijo("w:pPr")
	estilo := pr.hijo("w:pStyle").val()
	base := letraRTF{}.con(e.estilos[""].hijo("w:rPr")).con(e.estilos[estilo].hijo("w:rPr"))
	b.WriteString("\n")
	num := pr.hijo("w:numPr")
	l := e.listas[num.hijo("w:numId").val()]
	if l != nil {
		b.WriteString(`{\listtext\pard\plain` + e.letra(base) + " " + deRTF(l.siguiente()) + `\tab}`)
	}
	fmt.Fprintf(b, `\pard\widctlpar\plain\s%d`, max(0, slices.Index(estilosRTF, estilo)))
	if dentroDe > 0 {
		fmt.Fprintf(b, `\intbl\itap%d`, dentroDe)
	}
	if nivel := e.estilos[estilo].hijo("w:pPr", "w:outlineLvl").val(); nivel != "" {
		b.WriteString(`\keepn\outlinelevel` + nivel)
	}
	if l != nil {
		fmt.Fprintf(b, `\ls%d\ilvl%d`, l.n, l.nivel)
	}
	e.formaDeParrafo(pr)
	b.WriteString(e.letra(base) + " ")
	e.enRenglon(p.hijos, base)
}

// formaDeParrafo escribe las sangrías, los tabuladores y lo demás.
func (e *escritorRTF) formaDeParrafo(pr *etiqueta) {
	b := e.b
	rtl := pr.hijo("w:bidi").nombre != ""
	ind := pr.hijo("w:ind")
	empieza, acaba := ind.num("w:left"), ind.num("w:right")
	// \li y \ri son la izquierda y la derecha del papel; \lin y \rin, el lado por el que se empieza y el
	// otro, que es lo que dice Word.
	izq, der := empieza, acaba
	lado := map[string]string{"center": `\qc`, "both": `\qj`, "right": `\qr`}[pr.hijo("w:jc").val()]
	if rtl {
		izq, der = acaba, empieza
		b.WriteString(`\rtlpar`)
		switch lado { // Word dice la derecha y la izquierda al revés
		case "":
			lado = `\qr`
		case `\qr`:
			lado = `\ql`
		}
	}
	b.WriteString(cual(lado, `\ql`))
	if ind.nombre != "" {
		fmt.Fprintf(b, `\fi%d\li%d\ri%d\lin%d\rin%d`, ind.num("w:firstLine")-ind.num("w:hanging"), izq, der, empieza, acaba)
	}
	if x := pr.hijo("w:spacing"); x.nombre != "" {
		fmt.Fprintf(b, `\sb%d`, x.num("w:before"))
		if n := x.num("w:line"); n > 0 {
			if x.attrs["w:lineRule"] == "exact" {
				n = -n
			}
			fmt.Fprintf(b, `\sl%d\slmult0`, n)
		}
	}
	if f := pr.hijo("w:shd").attrs["w:fill"]; f != "" {
		fmt.Fprintf(b, `\cbpat%d`, e.color(f))
	}
	for _, t := range pr.hijo("w:tabs").hijos {
		if t.val() == "right" {
			b.WriteString(`\tqr`)
		}
		if t.attrs["w:leader"] == "dot" {
			b.WriteString(`\tldot`)
		}
		b.WriteString(`\tx` + t.attrs["w:pos"])
	}
}

// --- La letra -----------------------------------------------------------------------

type letraRTF struct {
	familia, tam, color, fondo, sube     string
	negrita, cursiva, tachada, subrayada bool
	rtl, compleja                        bool
}

// escriturasComplejas son las de izquierda a derecha que se componen, como las trata Office.
var escriturasComplejas = []*unicode.RangeTable{
	unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar, unicode.Tibetan, unicode.Sinhala, unicode.Devanagari, unicode.Bengali,
	unicode.Gurmukhi, unicode.Gujarati, unicode.Oriya, unicode.Tamil, unicode.Telugu, unicode.Kannada, unicode.Malayalam,
}

// con es esa letra con lo que dice un <w:rPr>.
func (l letraRTF) con(pr *etiqueta) letraRTF {
	for _, x := range pr.hijos {
		si := x.val() != "0" && x.val() != "none"
		switch x.nombre {
		case "w:rFonts":
			l.familia = x.attrs["w:ascii"]
		case "w:sz":
			l.tam = x.val()
		case "w:b":
			l.negrita = si
		case "w:i":
			l.cursiva = si
		case "w:strike":
			l.tachada = si
		case "w:u":
			l.subrayada = si
		case "w:color":
			l.color = x.val()
		case "w:shd":
			l.fondo = x.attrs["w:fill"]
		case "w:vertAlign":
			l.sube = x.val()
		case "w:rtl":
			l.rtl = true
		}
	}
	return l
}

// letra escribe la entera: va detrás de un \plain. Lo que se escribe en árabe, en hebreo o en
// tailandés lee otras propiedades que el resto, así que un texto de esos lleva las dos.
func (e *escritorRTF) letra(l letraRTF) string {
	f := strconv.Itoa(e.fuente(l.familia))
	var b strings.Builder
	if l.rtl || l.compleja {
		sentidos := [2]string{`\rtlch`, `\ltrch`}
		if l.rtl {
			sentidos = [2]string{`\ltrch`, `\rtlch`}
		}
		b.WriteString(sentidos[0] + `\af` + f + `\afs` + l.tam)
		if l.negrita {
			b.WriteString(`\ab`)
		}
		if l.cursiva {
			b.WriteString(`\ai`)
		}
		b.WriteString(sentidos[1])
	}
	b.WriteString(`\f` + f + `\fs` + l.tam)
	for _, x := range []struct {
		si  bool
		que string
	}{{l.negrita, `\b`}, {l.cursiva, `\i`}, {l.tachada, `\strike`}, {l.subrayada, `\ul`}, {l.sube == "superscript", `\super`}, {l.sube == "subscript", `\sub`}} {
		if x.si {
			b.WriteString(x.que)
		}
	}
	if l.color != "" {
		b.WriteString(`\cf` + strconv.Itoa(e.color(l.color)))
	}
	if l.fondo != "" {
		n := strconv.Itoa(e.color(l.fondo))
		b.WriteString(`\chshdng0\chcbpat` + n + `\cb` + n)
	}
	return b.String()
}

// enRenglon escribe lo de dentro de un párrafo.
func (e *escritorRTF) enRenglon(ns []*etiqueta, base letraRTF) {
	b := e.b
	for _, n := range ns {
		switch n.nombre {
		case "w:r":
			e.tramo(n, base)
		case "w:bookmarkStart":
			b.WriteString(`{\*\bkmkstart ` + n.attrs["w:name"] + `}{\*\bkmkend ` + n.attrs["w:name"] + `}`)
		case "w:fldSimple":
			b.WriteString(`{\field{\*\fldinst{` + deRTF(n.attrs["w:instr"]) + `}}{\fldrslt{`)
			e.enRenglon(n.hijos, base)
			b.WriteString(`}}}`)
		case "w:hyperlink":
			a := `"` + e.rels[n.attrs["r:id"]] + `"`
			if x := n.attrs["w:anchor"]; x != "" {
				a = `\l "` + x + `"`
			}
			b.WriteString(`{\field{\*\fldinst{HYPERLINK ` + deRTF(a) + `}}{\fldrslt{`)
			e.enRenglon(n.hijos, base)
			b.WriteString(`}}}`)
		}
	}
}

func (e *escritorRTF) tramo(r *etiqueta, base letraRTF) {
	b := e.b
	l := base.con(r.hijo("w:rPr"))
	for _, x := range r.hijos {
		l.compleja = l.compleja || strings.ContainsFunc(x.texto, func(r rune) bool { return unicode.In(r, escriturasComplejas...) })
	}
	b.WriteString(`{\plain` + e.letra(l) + " ")
	detras := vanDetras(r.hijos)
	for i, x := range r.hijos {
		switch x.nombre {
		case "w:t":
			b.WriteString(deRTF(x.texto))
		case "w:tab":
			b.WriteString(`\tab `)
		case "w:softHyphen":
			b.WriteString(`\-`)
		case "w:br":
			if x.attrs["w:type"] == "column" {
				b.WriteString(`\column `)
			} else {
				b.WriteString(`\line `)
			}
		case "w:drawing":
			e.dibujo(x, detras[i])
		case "mc:AlternateContent":
			e.dibujo(x.hijo("mc:Choice", "w:drawing"), detras[i])
		}
	}
	b.WriteString("}")
}

// --- Las tablas ---------------------------------------------------------------------

func (e *escritorRTF) tabla(t *etiqueta, nivel int) {
	rejilla := t.hijo("w:tblGrid").hijos
	anchos := make([]int, len(rejilla))
	for i, c := range rejilla {
		anchos[i] = c.num("w:w")
	}
	b, pr := e.b, t.hijo("w:tblPr")
	finDeCelda := `\cell`
	if nivel > 1 {
		finDeCelda = `\nestcell{\nonesttables\par}`
	}
	for _, f := range t.hijos {
		if f.nombre != "w:tr" {
			continue
		}
		cabecera := f.hijo("w:trPr", "w:tblHeader").nombre != ""
		como := e.formaDeFila(pr, f, anchos)
		if nivel == 1 {
			b.WriteString("\n" + como)
		}
		for _, c := range f.hijos {
			e.bloques(c.hijos, nivel, finDeCelda) // la forma de la fila no tiene ninguno
		}
		if nivel == 1 {
			if cabecera {
				// Repetir la definición de fila justo antes de \row (RTF 1.9.1)
				// conserva \trhdr en LibreOffice y Word aunque las celdas lleven
				// otros grupos o tablas dentro.
				b.WriteString("\n" + como)
			}
			b.WriteString(`\row`)
		} else {
			b.WriteString("\n" + `{\*\nesttableprops` + como + `\nestrow}{\nonesttables\par}`)
		}
	}
}

// formaDeFila es la de la fila y las de sus celdas, que en un RTF van en cada fila.
func (e *escritorRTF) formaDeFila(pr, f *etiqueta, anchos []int) string {
	var b strings.Builder
	izq := pr.hijo("w:tblInd").num("w:w")
	aire := pr.hijo("w:tblCellMar")
	fmt.Fprintf(&b, `\trowd\trgaph0\trleft%d\trftsWidth3\trwWidth%d\trpaddl%d\trpaddfl3\trpaddr%d\trpaddfr3`, izq, pr.hijo("w:tblW").num("w:w"),
		aire.hijo("w:left").num("w:w"), aire.hijo("w:right").num("w:w"))
	if pr.hijo("w:jc").val() == "center" {
		b.WriteString(`\trqc`)
	}
	if x := pr.hijo("w:tblpPr"); x.nombre != "" { // donde estaba en la hoja
		fmt.Fprintf(&b, `\tphpg\tpvpg\tposx%d\tposy%d`, x.num("w:tblpX"), x.num("w:tblpY"))
	}
	if n := f.hijo("w:trPr", "w:trHeight").val(); n != "" {
		b.WriteString(`\trrh` + n)
	}
	if f.hijo("w:trPr", "w:tblHeader").nombre != "" {
		b.WriteString(`\trkeep\trhdr`)
	}
	toca, hasta := 0, izq
	for _, c := range f.hijos {
		if c.nombre != "w:tc" {
			continue
		}
		pr := c.hijo("w:tcPr")
		ancho := 0
		for range max(1, pr.hijo("w:gridSpan").num("w:val")) {
			if toca < len(anchos) {
				ancho += anchos[toca]
			}
			toca++
		}
		hasta += ancho
		b.WriteString(e.formaDeCelda(pr) + fmt.Sprintf(`\clftsWidth3\clwWidth%d\cellx%d`, ancho, hasta))
	}
	return b.String()
}

func (e *escritorRTF) formaDeCelda(pr *etiqueta) string {
	var b strings.Builder
	switch une := pr.hijo("w:vMerge"); {
	case une.val() == "restart":
		b.WriteString(`\clvmgf`)
	case une.nombre != "":
		b.WriteString(`\clvmrg`)
	}
	b.WriteString(cual(map[string]string{"center": `\clvertalc`, "bottom": `\clvertalb`}[pr.hijo("w:vAlign").val()], `\clvertalt`))
	for _, x := range pr.hijo("w:tcBorders").hijos {
		// El grosor va en octavos de punto, y aquí en veinteavos.
		fmt.Fprintf(&b, `\clbrdr%c\brdrs\brdrw%d\brdrcf%d`, x.nombre[len("w:")], max(1, (x.num("w:sz")*veintePtos+4)/8), e.color(x.attrs["w:color"]))
	}
	if f := pr.hijo("w:shd").attrs["w:fill"]; f != "" {
		fmt.Fprintf(&b, `\clcbpat%d`, e.color(f))
	}
	return b.String()
}

// --- Los dibujos --------------------------------------------------------------------

// vanDetras dice qué imágenes hay que mandar detrás del texto, que son las que tienen algo escrito encima:
// LibreOffice las pinta sobre lo que va después, digan lo que digan sus \shpz. También las pinta debajo de
// los recuadros del fondo, así que la que tiene uno se queda delante.
func vanDetras(ns []*etiqueta) []bool {
	type sitio struct {
		caja          Caja
		foto, escrito bool
	}
	sitios := make([]sitio, len(ns))
	for i, n := range ns {
		if n.nombre == "mc:AlternateContent" {
			n = n.hijo("mc:Choice", "w:drawing")
		}
		a := n.hijo("wp:anchor")
		datos, mide := a.hijo("a:graphic", "a:graphicData"), a.hijo("wp:extent")
		x, y := float64(a.hijo("wp:positionH", "wp:posOffset").veinteDe()), float64(a.hijo("wp:positionV", "wp:posOffset").veinteDe())
		sitios[i] = sitio{
			caja:    Caja{x, y, x + float64(mide.veinte("cx")), y + float64(mide.veinte("cy"))},
			foto:    datos.hijo("pic:pic").nombre != "",
			escrito: datos.hijo("wps:wsp", "wps:txbx").nombre != "",
		}
	}
	out := make([]bool, len(ns))
	for i, f := range sitios {
		toca := func(s sitio) bool {
			return s.caja[0] < f.caja[2] && f.caja[0] < s.caja[2] && s.caja[1] < f.caja[3] && f.caja[1] < s.caja[3]
		}
		out[i] = f.foto && !slices.ContainsFunc(sitios[:i], func(s sitio) bool { return !s.foto && toca(s) }) &&
			slices.ContainsFunc(sitios[i:], func(s sitio) bool { return s.escrito && toca(s) })
	}
	return out
}

func (e *escritorRTF) dibujo(d *etiqueta, alFondo bool) {
	if x := d.hijo("wp:inline"); x.nombre != "" {
		e.foto(x, x.hijo("wp:docPr").attrs["descr"])
		return
	}
	a := d.hijo("wp:anchor")
	izq, arriba := a.hijo("wp:positionH", "wp:posOffset").veinteDe(), a.hijo("wp:positionV", "wp:posOffset").veinteDe()
	mide := a.hijo("wp:extent")
	ancho, alto := mide.veinte("cx"), mide.veinte("cy")
	datos := a.hijo("a:graphic", "a:graphicData")
	giro := datos.hijo("wps:wsp", "wps:spPr", "a:xfrm").num("rot")
	var margen [2]int
	if giro != 0 {
		// Office cambia el ancho por el alto en lo que pasa de media esquina: en un cuadrado da igual. El texto
		// se queda en el centro.
		lado := max(ancho, alto)
		margen = [2]int{(lado - ancho) / 2, (lado - alto) / 2}
		izq, arriba, ancho, alto = izq-margen[0], arriba-margen[1], lado, lado
	}
	enPie, detras := 1, a.attrs["behindDoc"]
	if e.hoja {
		enPie = 0
	}
	if alFondo {
		detras = "1"
	}
	e.dibujos++
	fmt.Fprintf(e.b, `{\shp{\*\shpinst\shpleft%d\shptop%d\shpright%d\shpbottom%d\shpfhdr%d\shpbxpage\shpbypage\shpwr3\shpwrk0\shpfblwtxt%s\shpz%d\shplid%d`,
		izq, arriba, izq+ancho, arriba+alto, enPie, detras, e.dibujos, 1024+e.dibujos)
	// Medido todo desde la esquina de la hoja.
	e.propiedad("posrelh", "1")
	e.propiedad("posrelv", "1")
	if giro != 0 {
		e.propiedad("rotation", strconv.Itoa(giro/60000*65536+giro%60000*65536/60000))
		e.propiedad("fRotateText", "1")
	}
	if datos.hijo("pic:pic").nombre != "" {
		e.propiedad("shapeType", "75")
		e.b.WriteString(`{\sp{\sn pib}{\sv `)
		e.foto(a, "")
		e.b.WriteString("}}")
		e.propiedad("fLine", "0")
		if alt := a.hijo("wp:docPr").attrs["descr"]; alt != "" {
			e.propiedad("wzDescription", deRTF(alt))
		}
	} else {
		e.figura(datos.hijo("wps:wsp"), margen, giro != 0)
	}
	e.b.WriteString("}}")
}

func (n *etiqueta) veinteDe() int {
	return (&etiqueta{attrs: map[string]string{"": n.texto}}).veinte("")
}

func (e *escritorRTF) propiedad(nombre, valor string) {
	e.b.WriteString(`{\sp{\sn ` + nombre + `}{\sv ` + valor + `}}`)
}

// figura escribe lo que es un dibujo que no es una imagen: un recuadro o un cuadro de texto.
func (e *escritorRTF) figura(f *etiqueta, margen [2]int, girado bool) {
	pr := f.hijo("wps:spPr")
	texto := f.hijo("wps:txbx", "w:txbxContent")
	tipo := "1"
	// LibreOffice importa shapeType 202 (TextBox) como TextFrame, que no gira;
	// un rectángulo (1) con \shptxt gira igual en Word y en LibreOffice.
	if texto.nombre != "" && !girado {
		tipo = "202"
	}
	e.propiedad("shapeType", tipo)
	e.pinta("fFilled", "fillColor", pr.hijo("a:solidFill", "a:srgbClr").attrs["val"])
	linea := pr.hijo("a:ln")
	e.pinta("fLine", "lineColor", linea.hijo("a:solidFill", "a:srgbClr").attrs["val"])
	if w := linea.attrs["w"]; w != "" {
		e.propiedad("lineWidth", w)
	}
	if texto.nombre == "" {
		return
	}
	for i, lado := range [4]string{"dxTextLeft", "dyTextTop", "dxTextRight", "dyTextBottom"} {
		e.propiedad(lado, strconv.Itoa(margen[i%2]*emuPorPunto/veintePtos))
	}
	cuerpo := f.hijo("wps:bodyPr")
	if v := map[string]string{"vert": "3", "vert270": "2"}[cuerpo.attrs["vert"]]; v != "" {
		e.propiedad("txflTextFlow", v)
	}
	if cuerpo.attrs["wrap"] == "none" {
		e.propiedad("WrapText", "2")
	}
	e.b.WriteString(`{\shptxt `)
	e.bloques(texto.hijos, 0, `\par`)
	e.b.WriteString("}")
}

// pinta escribe si algo va de un color, y cuál: al revés que en el resto, el rojo es lo que menos vale.
func (e *escritorRTF) pinta(si, cual, color string) {
	if color == "" {
		e.propiedad(si, "0")
		return
	}
	n, _ := strconv.ParseUint(color, 16, 32)
	e.propiedad(si, "1")
	e.propiedad(cual, strconv.FormatUint(n&0xFF<<16|n&0xFF00|n>>16&0xFF, 10))
}

// foto escribe una imagen con el tamaño de su dibujo.
func (e *escritorRTF) foto(n *etiqueta, alt string) {
	mide := n.hijo("wp:extent")
	nombre := e.rels[n.dentro("a:blip").attrs["r:embed"]]
	datos := e.partes["word/"+nombre]
	tipo := `\pngblip`
	if strings.HasSuffix(nombre, ".jpg") {
		tipo = `\jpegblip`
	}
	ancho, alto := mide.veinte("cx"), mide.veinte("cy")
	b := e.b
	b.WriteString(`{\pict`)
	if alt != "" {
		b.WriteString(`{\*\picprop{\sp{\sn wzDescription}{\sv ` + deRTF(alt) + `}}}`)
	}
	// Lo que mide de por sí va en centésimas de milímetro.
	fmt.Fprintf(b, `\picscalex100\picscaley100\picw%d\pich%d\picwgoal%d\pichgoal%d%s`, ancho*127/72, alto*127/72, ancho, alto, tipo)
	b.Grow(len(datos)*2 + len(datos)/64 + 2)
	for trozo := range slices.Chunk(datos, 64) {
		b.WriteString("\n" + hex.EncodeToString(trozo))
	}
	b.WriteString("}")
}
