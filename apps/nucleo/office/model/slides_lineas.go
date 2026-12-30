// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/xml"
	"math"
	"strconv"
	"strings"
)

// La línea y la flecha de Diapos y de Calcus: en los dos editores van de lado a lado por el medio
// de su caja, giradas con ella, y la flecha lleva la punta al final (en una diapositiva, también al
// principio si lo dice `startArrow`). Aquí está esa geometría, que
// usan los ficheros de las dos, y cómo las escribe y las lee una diapositiva (las de una hoja,
// en sheet_figuras.go y sheet_figuras_ods.go).
//
// En DrawingML y en ODF una línea va de esquina a esquina de su recuadro: la nuestra se escribe con
// el recuadro de lo que se pinta, sin alto, y no con el de su caja. El alto de la caja, que no se
// ve, no viaja: vuelve el de serie.
//
// Hasta diciembre de 2026 se escribía la caja, así que fuera se veía su diagonal, y la flecha salía
// de bloque. Esos ficheros se reconocen (formaDeAntes, deAntesODP) y vuelven como se dibujaron.

const (
	// altoLinea es el alto de la caja de una línea recién leída, en px del editor.
	altoLinea = 24.0
	// grosorLinea es el trazo de una línea o una flecha que no dice el suyo, en px del editor
	// (`grosorDeSerie` de la web y `dibujo.GrosorDe` de la nativa).
	grosorLinea = 3.0
)

// extremosDeLinea son los de una línea que va por el medio de la caja `r`, girada con ella.
func extremosDeLinea(r crect, giro float64, volteada bool) (a, b cpt) {
	c := r.center()
	dx, dy := giraHorario(r.w/2, 0, giro)
	a, b = cpt{c.x - dx, c.y - dy}, cpt{c.x + dx, c.y + dy}
	if volteada {
		a, b = b, a
	}
	return a, b
}

// cajaDeLinea es lo contrario: la caja de ese alto, y su giro, de la línea que va de `a` a `b`.
func cajaDeLinea(a, b cpt, alto float64) (r crect, giro float64) {
	r.w, r.h = math.Hypot(b.x-a.x, b.y-a.y), alto
	r.x, r.y = (a.x+b.x-r.w)/2, (a.y+b.y-r.h)/2
	return r, normalizarGiro(math.Atan2(b.y-a.y, b.x-a.x) * 180 / math.Pi)
}

func (b slideBox) esLinea() bool {
	return b.Kind == "shape" && (b.Shape == "line" || b.Shape == "arrow")
}

// extremos son los de una caja que es una línea, en la unidad en que mide w × h el lienzo.
func (b slideBox) extremos(w, h float64) (p, q cpt) {
	return extremosDeLinea(crect{b.X / 100 * w, b.Y / 100 * h, b.W / 100 * w, b.H / 100 * h}, b.Rot, b.FlipH)
}

// ponerExtremos coloca la caja de una línea para que vaya de `p` a `q`.
func (b *slideBox) ponerExtremos(p, q cpt, w, h float64) {
	r, giro := cajaDeLinea(p, q, altoLinea/diapoAncho*w)
	b.X, b.Y, b.W, b.H = pctOf(r.x, w), pctOf(r.y, h), pctOf(r.w, w), pctOf(r.h, h)
	b.Rot, b.FlipH, b.FlipV = giro, false, false
}

// grosorDeLinea es el grosor propio de una línea leída, en px: 0 si es el de serie.
func grosorDeLinea(px float64) float64 {
	if px <= 0 || math.Abs(px-grosorLinea) < 0.05 {
		return 0
	}
	return grosorPropio(px)
}

// trazoDeLinea es `box` con el grosor con que se escribe: el suyo o el de serie de una línea.
func trazoDeLinea(box slideBox) float64 {
	if g := grosorPropio(box.StrokeWidth); g > 0 {
		return g
	}
	return grosorLinea
}

// --- .pptx ---

// linea es el `p:sp` de una línea o una flecha. No es un `p:cxnSp`, que es lo que PowerPoint inserta:
// al leerlo sería un conector, y perdería su texto, sus animaciones y su sitio entre las cajas.
func (pb *pptxBuild) linea(id int, box slideBox, rels *relSet, fields bool) string {
	o := opacidadCaja(box)
	pb.alfa = alfaDML(o)
	defer func() { pb.alfa = "" }()
	nombre, punta := "Line", ""
	if box.StartArrow {
		nombre, punta = "Arrow", `<a:headEnd type="arrow"/>`
	}
	if box.Shape == "arrow" {
		nombre = "Arrow"
		punta += `<a:tailEnd type="arrow"/>`
	}
	trazo := `<a:noFill/>`
	if c := shapeColor(box.Stroke, shapeStrokeDefault); c != "" {
		trazo = `<a:solidFill>` + colorHexDML(c, o) + `</a:solidFill>` + rayaDML(box.Dash)
	}
	tramo := box
	tramo.Y, tramo.H = box.Y+box.H/2, 0
	return `<p:sp><p:nvSpPr>` + cNvPr(id, nombre, box, rels) + `<p:cNvSpPr/><p:nvPr/></p:nvSpPr>` +
		`<p:spPr>` + pptxXfrm(tramo, pb) + `<a:prstGeom prst="line"><a:avLst/></a:prstGeom><a:noFill/>` +
		`<a:ln w="` + emuPx(trazoDeLinea(box)) + `">` + trazo + punta + `</a:ln>` + efectosDML(box) + `</p:spPr>` +
		`<p:txBody><a:bodyPr rtlCol="0" anchor="ctr"/><a:lstStyle/>` + pb.paragraphs(box.HTML, rels, fields) + `</p:txBody></p:sp>`
}

// formaDeAntes dice si una forma la escribió Diapos cuando ponía la caja de una línea en vez de su
// trazo: las llamaba a todas «Shape» y su id, y ahora una línea no se llama así.
func (nv nvProps) formaDeAntes() bool { return nv.nombre == "Shape "+nv.id }

// lineaDePptx acaba de leer una línea o una flecha, que en el fichero va de esquina a esquina de su
// recuadro y lleva la punta donde diga su trazo.
func (p *pptxDec) lineaDePptx(b *slideBox, nv nvProps, sp spPrLeido) {
	switch sp.prst {
	case "rightArrow":
		if nv.formaDeAntes() {
			b.Shape = "arrow"
		}
		return
	case "line", "straightConnector1":
	default:
		return
	}
	if nv.formaDeAntes() {
		b.StrokeWidth, b.Dash = sp.linea.poner(p.wEMU)
		return
	}
	b.StrokeWidth = grosorDeLinea(redondeo(sp.linea.w/emuPorPunto*escalaTexto(p.wEMU), 2))
	b.Dash = sp.linea.raya
	b.Fill = ""
	alReves := false
	if sp.linea.fin {
		b.Shape, b.StartArrow = "arrow", sp.linea.principio
	} else if sp.linea.principio {
		b.Shape, alReves = "arrow", true
	}
	pos := sp.pos
	if pos.cy <= 1 { // sin inclinación: su giro y su volteo son los de la caja
		alto := altoLinea / diapoAncho * p.wEMU
		b.X, b.Y, b.W, b.H = pctOf(pos.x, p.wEMU), pctOf(pos.y-alto/2, p.hEMU), pctOf(pos.cx, p.wEMU), pctOf(alto, p.hEMU)
		b.FlipH = pos.flipH != alReves
		return
	}
	a, z := cxnEnds(cpt{pos.x, pos.y}, cpt{pos.cx, pos.cy}, pos.rot*unidadesGiroDML, pos.flipH, pos.flipV)
	if alReves {
		a, z = z, a
	}
	b.ponerExtremos(a, z, p.wEMU, p.hEMU)
}

// --- .odp ---

// linea es el `draw:line` de una línea o una flecha, con su nombre: las de antes no lo llevaban.
func (b *odpBuild) linea(n int, box slideBox, w *odtWriter, st *strings.Builder, fields bool) string {
	nombre, punta := "Línea ", ""
	if box.Shape == "arrow" {
		nombre, punta = "Flecha ", puntaFlechaODF
	}
	if box.StartArrow {
		nombre = "Flecha "
		punta += puntaInicioODF
	}
	trazo := box
	trazo.StrokeWidth, trazo.Shape = trazoDeLinea(box), "line" // sin relleno
	trazo.FlipH, trazo.FlipV = false, false                    // ya van en sus extremos
	p, q := box.extremos(b.pw, b.ph)
	return lineaODF(p, q, ` draw:name="`+nombre+strconv.Itoa(n)+`" draw:style-name="`+
		b.estiloForma(trazo, st, "middle", "0.127cm", "0.254cm", punta)+`" `+odpIDAttrs(n)+adornoODP(box)+` `, odpAlt(box)+b.paras(w, box.HTML, fields))
}

// puntaFlechaODF es la del final de una flecha, en las propiedades gráficas de su estilo.
const puntaFlechaODF = `draw:marker-end="Sytue_20_flecha" draw:marker-end-width="0.3cm" draw:marker-end-center="false" `

// puntaInicioODF es la del principio.
const puntaInicioODF = `draw:marker-start="Sytue_20_flecha" draw:marker-start-width="0.3cm" draw:marker-start-center="false" `

// lineaODF es el elemento de una línea: sus extremos (en cm), los atributos `cab` y lo de dentro.
func lineaODF(p, q cpt, cab, dentro string) string {
	return `<draw:line` + cab + `svg:x1="` + cmStr(p.x) + `" svg:y1="` + cmStr(p.y) +
		`" svg:x2="` + cmStr(q.x) + `" svg:y2="` + cmStr(q.y) + `">` + dentro + `</draw:line>`
}

// deAntesODP dice si el fichero salió tal cual de Diapos: lleva sus estilos y no el nombre del
// programa que lo guardó. En uno así, una línea sin nombre es de las que se escribían con su caja.
func (d *odfDec) deAntesODP() bool {
	return bytes.Contains(d.files["styles.xml"], []byte("Sytue_20_flecha")) && !bytes.Contains(d.files["meta.xml"], []byte("generator"))
}

// trazoLeidoODP son el grosor propio y el tipo del trazo de una forma o de una línea.
func (d *odfDec) trazoLeidoODP(se xml.StartElement, st odpStyle) (grosor float64, raya string) {
	grosor, raya = d.lineaODP(st)
	if se.Name.Local == "line" && (attrLocal(se, "name") != "" || !d.deAntesODP()) {
		grosor = grosorDeLinea(redondeo(d.pxODP(st.ancho), 1))
	}
	return grosor, raya
}

// lineaDeODP pone en su sitio una línea leída, con punta si la lleva uno de sus extremos.
func (d *odfDec) lineaDeODP(b *slideBox, se xml.StartElement, st odpStyle) {
	cm := func(k string) float64 { return parseLenCm(attrLocal(se, k)) }
	p, q := cpt{cm("x1"), cm("y1")}, cpt{cm("x2"), cm("y2")}
	b.Shape, b.Fill = "line", ""
	if attrLocal(se, "name") == "" && d.deAntesODP() {
		b.X, b.Y = pctOf(p.x, d.paginaW), pctOf(p.y, d.paginaH)
		b.W, b.H = pctOf(q.x-p.x, d.paginaW), pctOf(q.y-p.y, d.paginaH)
		return
	}
	if st.markEnd != "" {
		b.Shape, b.StartArrow = "arrow", st.markStart != ""
	} else if st.markStart != "" {
		b.Shape, p, q = "arrow", q, p
	}
	b.ponerExtremos(p, q, d.paginaW, d.paginaH)
}
