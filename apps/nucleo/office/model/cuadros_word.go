// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Los cuadros de texto propios de Word: una forma (wps:wsp de DrawingML, o una de VML en los ficheros
// antiguos) con su borde, su fondo y lo que deja entre ellos y el texto. Así entran, y así sale el cuadro
// que solo lleva tablas: en un marco (cuadros_texto.go) el borde y el fondo son de los párrafos, y él no
// tiene ninguno que los lleve.

// docxForma es cómo se pinta la forma de un cuadro.
type docxForma struct {
	borde string // «1px solid #64748b», o "" si no lleva
	fondo string // «RRGGBB»
	aire  [4]float64
}

// aireDeSerie es lo que separa el texto de la forma si no se dice: 0,05 pulgadas arriba y abajo y 0,1 a
// los lados (§20.1.2.1.1, y lo mismo el inset de VML).
var aireDeSerie = [4]float64{4.8, 9.6, 4.8, 9.6}

// en pone en un marco lo que pinta la forma. Sin borde ni fondo no hay nada de lo que separar el texto.
func (f docxForma) en(m docxMarco) docxMarco {
	if f.borde == "" && f.fondo == "" {
		return m
	}
	m.borde, m.fondo = f.borde, f.fondo
	for i, px := range f.aire {
		m.relleno[i] = math.Round(min(max(px, 0), 96))
	}
	return m
}

func (f docxForma) pinta() bool { return f.borde != "" || f.fondo != "" }

// --- DrawingML ---

// lecturaForma es la wps:wsp que se está leyendo.
type lecturaForma struct {
	dentro bool
	forma  docxForma
	pr     xnode // su wps:spPr
	cuadro bool  // es un cuadro de texto y no una forma
	// lo del dibujo entero: su nombre, la relación de su gráfico y cuántas formas van.
	nombre, grafico string
	formas          int
}

// elementoForma lee, de una wps:wsp, su spPr, su style y su bodyPr, que va detrás del texto: lo que deja
// alrededor se lo pone al cuadro que se acaba de leer. La imagen con la que se rellena es la del dibujo, si
// no tiene ya otra. Dice si se ha comido el elemento.
func (d *docxDec) elementoForma(t xml.StartElement, l *lecturaForma, leidas []docxCaja, imagen *string) bool {
	switch {
	case t.Name.Local == "wsp":
		*l = lecturaForma{dentro: true, forma: docxForma{aire: aireDeSerie}, nombre: l.nombre, grafico: l.grafico, formas: l.formas + 1}
		return true
	case t.Name.Local == "pic": // una imagen del mismo grupo
		*l = lecturaForma{nombre: l.nombre, formas: l.formas + 1}
		return false
	case t.Name.Local == "docPr":
		l.nombre = attrLocal(t, "name")
		return false
	case t.Name.Local == "chart":
		l.grafico = attrLocal(t, "id")
		return true
	case !l.dentro:
		return false
	case t.Name.Local == "cNvSpPr":
		l.cuadro = verdadero(attrLocal(t, "txBox"))
		return true
	case t.Name.Local == "spPr":
		_ = d.dec.DecodeElement(&l.pr, &t)
		l.forma.fondo, l.forma.borde = d.h().pinturaDeForma(&l.pr, nil)
		if b := l.pr.first("blip"); b != nil {
			*imagen = cmp.Or(*imagen, b.attr("embed"))
		}
		return true
	case t.Name.Local == "style":
		var estilo xnode
		_ = d.dec.DecodeElement(&estilo, &t)
		l.forma.fondo, l.forma.borde = d.h().pinturaDeForma(&l.pr, &estilo)
		return true
	case t.Name.Local == "bodyPr":
		for i, a := range [4]string{"tIns", "rIns", "bIns", "lIns"} {
			if emu, err := strconv.ParseFloat(attrLocal(t, a), 64); err == nil {
				l.forma.aire[i] = emu / emuPorPx
			}
		}
		if n := len(leidas); n > 0 {
			leidas[n-1].forma.aire = l.forma.aire
		}
		return true
	}
	return false
}

// pinturaDeForma es el fondo y el borde de una forma: los que dice su spPr o, donde calla, los de su
// estilo (§20.1.4.2), que son del tema.
func (h *docxHoja) pinturaDeForma(pr, estilo *xnode) (fondo, borde string) {
	relleno, dicho := h.rellenoDe(pr)
	if !dicho && estilo != nil {
		relleno = h.colorDeRef(estilo.kid("fillRef"))
	}
	ln := pr.kid("ln")
	color, dicho := h.rellenoDe(ln)
	if !dicho && estilo != nil {
		color = h.colorDeRef(estilo.kid("lnRef"))
	}
	if color == "" {
		return relleno, ""
	}
	// Las tres líneas del tema de Office miden medio punto, uno y uno y medio.
	grosor := 9525.0
	if estilo != nil && estilo.kid("lnRef") != nil {
		grosor = 6350 * float64(max(atoiDefault(estilo.kid("lnRef").attr("idx"), 1), 1))
	}
	trazo := "solid"
	if ln != nil {
		if w, err := strconv.ParseFloat(ln.attr("w"), 64); err == nil {
			grosor = w
		}
		if g := ln.kid("prstDash"); g != nil {
			trazo = trazoCSS(g.attr("val"))
		}
		if c := ln.attr("cmpd"); c != "" && c != "sng" {
			trazo = "double"
		}
	}
	return relleno, bordeDeForma(grosor/emuPorPx, trazo, color)
}

// rellenoDe es el color del relleno que dice un nodo («RRGGBB», o "" si no pinta nada), y si lo dice.
func (h *docxHoja) rellenoDe(n *xnode) (color string, dicho bool) {
	if n == nil {
		return "", false
	}
	for i := range n.Kids {
		if !esRellenoDML(n.Kids[i].XMLName.Local) {
			continue
		}
		dec, se, ok := decDeNodo(&n.Kids[i])
		if !ok {
			return "", true
		}
		p := rellenoDML(dec, se, h.esquema)
		if !p.hay {
			return "", true
		}
		return enPapel(p.color), true
	}
	return "", false
}

// degradadoDe es el relleno degradado de una forma, sobre el papel; "" si no lo lleva.
func (h *docxHoja) degradadoDe(pr *xnode) string {
	if g := pr.kid("gradFill"); g != nil {
		if dec, se, ok := decDeNodo(g); ok {
			return rellenoDML(dec, se, h.esquema).degradado.texto(rgbDML{1, 1, 1, 1})
		}
	}
	return ""
}

// colorDeRef es el color con el que una forma usa un trazo o un relleno del tema; el 0 es ninguno.
func (h *docxHoja) colorDeRef(ref *xnode) string {
	if ref == nil || atoiDefault(ref.attr("idx"), 0) == 0 {
		return ""
	}
	for i := range ref.Kids {
		if esColorDML(ref.Kids[i].XMLName.Local) {
			if dec, se, ok := decDeNodo(&ref.Kids[i]); ok {
				if c, ok := colorDML(dec, se, h.esquema); ok {
					return enPapel(c)
				}
			}
		}
	}
	return ""
}

// enPapel es cómo se ve un color sobre la hoja: transparente del todo, no se ve.
func enPapel(c rgbDML) string {
	if c.a <= 0.01 {
		return ""
	}
	return c.sobre(rgbDML{1, 1, 1, 1}).hex()
}

// esquema resuelve un color del tema por su nombre de DrawingML.
func (h *docxHoja) esquema(nombre string) string {
	switch nombre {
	case "tx1":
		nombre = "dk1"
	case "bg1":
		nombre = "lt1"
	case "tx2":
		nombre = "dk2"
	case "bg2":
		nombre = "lt2"
	}
	return cmp.Or(h.tema.colores[nombre], map[string]string{"dk1": "000000", "lt1": "FFFFFF"}[nombre])
}

// trazoCSS es una línea discontinua de DrawingML (prstDash) o de VML (dashstyle).
func trazoCSS(v string) string {
	switch v = strings.ToLower(v); v {
	case "", "solid":
		return "solid"
	case "dot", "sysdot", "shortdot", "1 1":
		return "dotted"
	}
	return "dashed"
}

// bordeDeForma es el borde de CSS de una línea de ese grosor, en px, como los de un párrafo (bordeCSS).
func bordeDeForma(px float64, trazo, color string) string {
	ancho := max(1, math.Round(px))
	if trazo == "double" {
		ancho = max(ancho, 3)
	}
	return docxNum(min(ancho, 16)) + "px " + trazo + " #" + strings.ToLower(color)
}

// --- VML ---

// formaVML es cómo se pinta una forma de VML. Si no dice nada lleva un borde negro de tres cuartos de
// punto y fondo blanco.
func formaVML(t xml.StartElement) docxForma {
	f := docxForma{aire: aireDeSerie}
	if !esNoVML(attrLocal(t, "filled")) {
		f.fondo = colorVML(attrLocal(t, "fillcolor"), "FFFFFF")
	}
	if !esNoVML(attrLocal(t, "stroked")) {
		grosor := 1.0
		if v := attrLocal(t, "strokeweight"); v != "" {
			grosor = pxDeVML(v)
		}
		f.borde = bordeDeForma(grosor, "solid", colorVML(attrLocal(t, "strokecolor"), "000000"))
	}
	return f
}

func esNoVML(v string) bool { return v == "f" || v == "false" || v == "0" }

// colorVML lee un color de VML: «#4f81bd [3204]», «#fff», «red», «window»… El número entre corchetes es
// el del tema, y delante va siempre cómo se ve.
func colorVML(v, siNo string) string {
	v, _, _ = strings.Cut(strings.TrimSpace(v), " ")
	switch strings.ToLower(v) {
	case "window":
		return "FFFFFF"
	case "windowtext":
		return "000000"
	}
	if c := normalizeColor(v); c != "" {
		return c
	}
	if c, ok := colorPredefinido(v); ok {
		return c.hex()
	}
	return siNo
}

// detalleVML lee lo que una forma dice en sus hijos: el trazo de su línea y lo que su texto deja alrededor.
func (f *docxForma) detalleVML(t xml.StartElement) {
	switch t.Name.Local {
	case "stroke":
		trazo := trazoCSS(attrLocal(t, "dashstyle"))
		if l := attrLocal(t, "linestyle"); l != "" && l != "single" {
			trazo = "double"
		}
		if c := camposCSS(f.borde); len(c) == 3 {
			px, _ := strconv.ParseFloat(strings.TrimSuffix(c[0], "px"), 64)
			f.borde = bordeDeForma(px, trazo, strings.TrimPrefix(c[2], "#"))
		}
	case "textbox":
		// «izquierda,arriba,derecha,abajo»; el que no se dice es el de serie.
		for i, v := range strings.Split(attrLocal(t, "inset"), ",") {
			if v = strings.TrimSpace(v); v != "" && i < 4 {
				f.aire[[4]int{3, 0, 1, 2}[i]] = pxDeVML(v)
			}
		}
	}
}

// --- Exportación ---

// cuadroPropio dice si el cuadro que empieza en blocks[i] sale como uno de Word, y dónde acaba: el que
// tiene borde o fondo y solo lleva tablas. Word no admite comentarios ni notas al pie dentro de un cuadro,
// así que con ellos sigue siendo un marco.
func (w *docxWriter) cuadroPropio(blocks []xblock, i int) (fin int, ok bool) {
	if blocks[i].marco == nil || w.enCuadro || i > 0 && blocks[i-1].marco == blocks[i].marco {
		return 0, false
	}
	fin = finDeMarco(blocks, i)
	if m := leerMarco(blocks[i].marco.css); !m.adornado() || m.ancho <= 0 {
		return 0, false
	}
	if slices.ContainsFunc(blocks[i:fin], func(b xblock) bool { return b.table == nil || b.table.pieza != nil }) {
		return 0, false
	}
	for _, p := range parrafosDe(nil, blocks[i:fin]) {
		if slices.ContainsFunc(p.runs, func(r xrun) bool { return r.note != nil || len(w.byMark[r.mark]) > 0 }) {
			return 0, false
		}
	}
	return fin, true
}

// cuadro escribe esos bloques en un cuadro de texto de Word, anclado en un párrafo que no es del documento
// (separaDocx), justo donde está el cuadro. Su altura la ajusta Word al texto: la que se escribe es de partida.
func (w *docxWriter) cuadro(blocks []xblock) {
	m := leerMarco(blocks[0].marco.css)
	id := strconv.Itoa(w.nextRel)
	w.nextRel++
	emu := func(px float64) string { return strconv.Itoa(int(math.Round(px * emuPorPx))) }

	alto := 2*m.grosor() + m.relleno[0] + m.relleno[2]
	for _, b := range blocks {
		alto += 24 * float64(len(b.table.rows))
	}
	tam := `cx="` + emu(m.ancho) + `" cy="` + emu(alto) + `"/>`

	sitio, ajuste, izq, der := `<wp:align>left</wp:align>`, `<wp:wrapTopAndBottom/>`, 0.0, 0.0
	if m.izq != 0 {
		sitio = `<wp:posOffset>` + emu(m.izq) + `</wp:posOffset>`
	}
	desde, baja := "margin", 0.0
	if m.flota != "" {
		baja = max(m.arriba, 0)
	}
	switch {
	case m.flota == "right" && m.der > 0:
		desde, sitio, izq = "rightMargin", `<wp:posOffset>`+emu(-m.der-m.ancho)+`</wp:posOffset>`, m.izq
	case m.flota == "right":
		sitio, izq = `<wp:align>right</wp:align>`, m.izq
	case m.flota == "left":
		der = m.der
	case m.centrado:
		sitio = `<wp:align>center</wp:align>`
	}
	if m.flota != "" {
		ajuste = `<wp:wrapSquare wrapText="bothSides"/>`
	}

	antes, despues, _ := strings.Cut(separaDocx, `</w:p>`)
	w.body.WriteString(antes + w.pending + `<w:r><mc:AlternateContent><mc:Choice Requires="wps"><w:drawing>` +
		`<wp:anchor distT="0" distB="` + emu(max(m.bajo, 0)) + `" distL="` + emu(max(izq, 0)) + `" distR="` + emu(max(der, 0)) + `" simplePos="0" relativeHeight="` + id + `" behindDoc="0" locked="0" layoutInCell="1" allowOverlap="0">` +
		`<wp:simplePos x="0" y="0"/><wp:positionH relativeFrom="` + desde + `">` + sitio + `</wp:positionH>` +
		`<wp:positionV relativeFrom="paragraph"><wp:posOffset>` + emu(baja) + `</wp:posOffset></wp:positionV>` +
		`<wp:extent ` + tam + `<wp:effectExtent l="0" t="0" r="0" b="0"/>` + ajuste +
		`<wp:docPr id="` + id + `" name="Cuadro ` + id + `"/><wp:cNvGraphicFramePr/>` +
		`<a:graphic><a:graphicData uri="` + nsWps + `"><wps:wsp><wps:cNvSpPr txBox="1"/>` +
		`<wps:spPr><a:xfrm><a:off x="0" y="0"/><a:ext ` + tam + `</a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>` + m.pinturaDML() + `</wps:spPr>` +
		`<wps:txbx><w:txbxContent>`)
	w.pending = ""
	w.enCuadro = true
	for _, b := range blocks {
		w.table(b.table)
	}
	w.enCuadro = false
	w.body.WriteString(separaDocx + `</w:txbxContent></wps:txbx>` +
		`<wps:bodyPr rot="0" vert="horz" wrap="square" lIns="` + emu(m.relleno[3]) + `" tIns="` + emu(m.relleno[0]) + `" rIns="` + emu(m.relleno[1]) + `" bIns="` + emu(m.relleno[2]) + `" anchor="t"><a:spAutoFit/></wps:bodyPr>` +
		`</wps:wsp></a:graphicData></a:graphic></wp:anchor></w:drawing></mc:Choice></mc:AlternateContent></w:r></w:p>` + despues)
	w.seccion.recien = false
}

const nsWps = "http://schemas.microsoft.com/office/word/2010/wordprocessingShape"

// pinturaDML es el fondo y el borde de un marco en el spPr de una forma.
func (m docxMarco) pinturaDML() string {
	liso := func(c string) string { return `<a:solidFill><a:srgbClr val="` + c + `"/></a:solidFill>` }
	out := `<a:noFill/>`
	if m.fondo != "" {
		out = liso(m.fondo)
	}
	if m.borde == "" {
		return out + `<a:ln><a:noFill/></a:ln>`
	}
	_, color, _ := bordeCSS(map[string]string{"border": m.borde}, "top")
	doble, trazo := "", `<a:prstDash val="solid"/>`
	switch {
	case strings.Contains(m.borde, "double"):
		doble = ` cmpd="dbl"`
	case strings.Contains(m.borde, "dashed"):
		trazo = `<a:prstDash val="dash"/>`
	case strings.Contains(m.borde, "dotted"):
		trazo = `<a:prstDash val="sysDot"/>`
	}
	return out + `<a:ln w="` + strconv.Itoa(int(math.Round(m.grosor()*emuPorPx))) + `"` + doble + `>` + liso(cmp.Or(color, "000000")) + trazo + `</a:ln>`
}
