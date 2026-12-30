// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"maps"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
)

// Las imágenes, las formas, los cuadros de texto y las líneas de un dibujo de Excel, leídos con
// el lector de formas de Diapos: DrawingML es el mismo y solo cambia dónde está cada cosa, que
// en una hoja lo dice el ancla.

const (
	maxFigurasHoja = 2000
	// maxImagenesHoja es lo que pueden sumar las imágenes de una hoja al leerla, en caracteres: un
	// fichero que cita mil veces la misma foto no la mete mil veces en memoria.
	maxImagenesHoja = 48 << 20
	// letraExcelPt es el tamaño del texto de una forma que no dice el suyo, en puntos.
	letraExcelPt = 11.0
)

// temaDeLibro es el tema del libro, para los colores y los estilos que sus formas citan.
func temaDeLibro(files map[string][]byte) *pptxTheme {
	t := &pptxTheme{scheme: map[string]string{}}
	tema := files["xl/theme/theme1.xml"]
	readThemeColors(tema, t.scheme)
	t.rellenos, t.fondos, t.lineas = listasDeEstilos(tema)
	for de, a := range map[string]string{"bg1": "lt1", "tx1": "dk1", "bg2": "lt2", "tx2": "dk2"} {
		t.scheme[de] = t.scheme[a]
	}
	return t
}

type lectorFiguras struct {
	*pptxDec
	sd     sheetData
	lienzo *geometriaHoja
	ancla  anclaDibujo
	grupos []*grupoDML
}

// relsDeDibujo son las relaciones de un dibujo: las partes, con su ruta en el paquete, y los
// enlaces, tal cual.
func relsDeDibujo(files map[string][]byte, dibujo string) map[string]string {
	rels := maps.Clone(relsDe(files, dibujo))
	for id, destino := range rels {
		if htmltext.EnlaceWeb(destino) == "" {
			rels[id] = destinoRel(dibujo, destino) // openpyxl los escribe desde la raíz del paquete
		}
	}
	return rels
}

// figurasDeDibujo son las figuras de un dibujo, del fondo al frente; `faltan`, que traía alguna
// que no se ha podido leer.
func figurasDeDibujo(files map[string][]byte, dibujo string, sd sheetData) (out []sheetFigure, faltan bool) {
	raw := files[dibujo]
	if !reDibujoXlsx.Match(raw) {
		return nil, false
	}
	rels := relsDeDibujo(files, dibujo)
	dec := xml.NewDecoder(bytes.NewReader(raw))
	l := &lectorFiguras{
		pptxDec: &pptxDec{
			dec: dec, lector: dec, crudo: raw, rels: rels, files: files, dir: ".",
			wEMU: lienzoFigura, hEMU: lienzoFigura, theme: temaDeLibro(files), fondo: rgbDML{1, 1, 1, 1},
		},
		sd: sd, lienzo: geometriaDe(sd),
	}
	bytesLeidos := 0
	for {
		tok, err := dec.Token()
		if err != nil {
			return out, faltan
		}
		if l.pptxDec.grupos(tok, &l.grupos) {
			continue
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "wsDr", "AlternateContent", "Choice":
		case "oneCellAnchor", "twoCellAnchor", "absoluteAnchor":
			l.ancla, l.grupos = anclaDibujo{}, nil
		case "from":
			_ = dec.DecodeElement(&l.ancla.From, &se)
		case "to":
			_ = dec.DecodeElement(&l.ancla.To, &se)
		case "pos":
			_ = dec.DecodeElement(&l.ancla.Pos, &se)
		case "ext":
			_ = dec.DecodeElement(&l.ancla.Ext, &se)
		case "sp", "pic", "cxnSp":
			f, visible := l.leer(se.Name.Local)
			bytesLeidos += len(f.Src)
			switch {
			case !visible:
			case f.Kind == "", len(out) >= maxFigurasHoja, bytesLeidos > maxImagenesHoja:
				faltan = true
			default:
				out = append(out, f)
			}
			if bytesLeidos > maxImagenesHoja {
				return out, true
			}
		case "contentPart":
			faltan = true
			_ = dec.Skip()
		case "graphicFrame": // un gráfico, que se lee aparte, o un SmartArt
			ini := dec.InputOffset()
			_ = dec.Skip()
			faltan = faltan || bytes.Contains(raw[ini:dec.InputOffset()], []byte("relIds"))
		default: // un segmentador, el respaldo de algo ya leído…
			_ = dec.Skip()
		}
	}
}

// leer lee la forma, la imagen o la línea que se acaba de abrir. Sin `Kind`, no se ha podido;
// visible es falso si Excel tampoco la enseña.
func (l *lectorFiguras) leer(tag string) (f sheetFigure, visible bool) {
	ini := l.lector.InputOffset()
	var b slideBox
	ok := true
	switch tag {
	case "sp":
		b, _, ok = l.readSp()
	case "pic":
		b, _, ok = l.readPic()
	default:
		c, _, _, _, _ := l.readCxnSp()
		b = slideBox{Kind: "shape", Shape: "line", Stroke: c.Stroke, Dash: c.Dash}
	}
	var n xnode
	dentro := l.crudo[ini:l.lector.InputOffset()]
	dentro = dentro[:max(bytes.LastIndex(dentro, []byte("</")), 0)]
	if xml.Unmarshal([]byte("<x>"+string(dentro)+"</x>"), &n) != nil {
		return f, true
	}
	if nv := n.first("cNvPr"); nv != nil {
		if verdadero(nv.attr("hidden")) {
			return f, false
		}
		f.Alt = altDiapo(nv.attr("descr"))
		if h := nv.kid("hlinkClick"); h != nil {
			f.Link = htmltext.EnlaceWeb(l.rels[h.attr("id")])
		}
	}
	if !ok {
		return f, true
	}
	pr := n.kid("spPr")
	if pr == nil {
		pr = &xnode{}
	}
	alReves := false
	f.ID, f.Kind, f.Rot, f.FlipH, f.FlipV, f.Opacity, f.Shadow = idNuevo(), "image", b.Rot, b.FlipH, b.FlipV, b.Opacity, b.Shadow
	f.Glow, f.Soft, f.Reflect, f.Inner, f.Bevel = b.Glow, b.Soft, b.Reflect, b.Inner, b.Bevel
	if b.Kind == "image" {
		f.Src, f.Crop, f.Tone = b.Src, b.Crop, b.Tone
	} else {
		f.Kind, f.Shape = "shape", b.Shape
		f.Fill, f.Stroke, f.Dash = b.Fill, b.Stroke, b.Dash
		alReves = l.formaXlsx(&f, &n, pr, tag)
	}
	l.colocar(&f, pr, alReves)
	f.redondear()
	return f, true
}

// formaXlsx completa lo que una forma de una hoja dice distinto de la de una diapositiva: sin
// relleno o sin trazo no se pinta, el grosor va en px y el texto es llano. alReves es que la punta
// de una flecha la lleva su principio.
func (l *lectorFiguras) formaXlsx(f *sheetFigure, n, pr *xnode, tag string) (alReves bool) {
	prst := ""
	if g := pr.kid("prstGeom"); g != nil {
		prst = g.attr("prst")
	}
	if f.Shape == "" {
		f.Shape = "rect"
	}
	if tag == "cxnSp" || prst == "line" || prst == "straightConnector1" {
		f.Shape = "line"
		if ln := pr.kid("ln"); ln != nil {
			punta := func(k string) bool {
				e := ln.kid(k)
				return e != nil && e.attr("type") != "" && e.attr("type") != "none"
			}
			if punta("tailEnd") {
				f.Shape = "arrow"
			} else if punta("headEnd") {
				f.Shape, alReves = "arrow", true
			}
		}
	} else {
		if f.Fill == "" {
			f.Fill = "transparent"
		}
		if f.Stroke == "" {
			f.Stroke = "transparent"
		}
	}
	f.StrokeWidth = l.grosorXlsx(n, pr)
	l.textoDeXlsx(f, n)
	return alReves
}

// grosorXlsx es el del trazo en px: el suyo o el de su estilo.
func (l *lectorFiguras) grosorXlsx(n, pr *xnode) float64 {
	w := 0.0
	if ln := pr.kid("ln"); ln != nil {
		w = coordenada(ln.attr("w"))
	}
	if st := n.kid("style"); w == 0 && st != nil {
		if ref := st.kid("lnRef"); ref != nil {
			if i := atoiDefault(ref.attr("idx"), 0); i > 0 && i <= len(l.theme.lineas) {
				var ln xnode
				if xml.Unmarshal(l.theme.lineas[i-1], &ln) == nil {
					w = coordenada(ln.attr("w"))
				}
			}
		}
	}
	if w == 0 {
		w = emuPorPx
	}
	return redondeo(w/emuPorPx, 2)
}

// textoDeXlsx lee el texto de la forma con la letra de su primer tramo.
func (l *lectorFiguras) textoDeXlsx(f *sheetFigure, n *xnode) {
	cuerpo := n.kid("txBody")
	if cuerpo == nil {
		return
	}
	f.VAlign = "top"
	if b := cuerpo.kid("bodyPr"); b != nil {
		f.VAlign = map[string]string{"": "top", "t": "top", "b": "bottom"}[b.attr("anchor")]
	}
	var lineas []string
	var letra *xnode
	for i := range cuerpo.Kids {
		p := &cuerpo.Kids[i]
		if p.XMLName.Local != "p" {
			continue
		}
		if len(lineas) == 0 {
			f.Align = alineacionDML(p.kid("pPr"))
		}
		linea, suya := parrafoDML(p)
		if letra == nil || letra.XMLName.Local == "endParaRPr" && suya != nil && suya.XMLName.Local == "rPr" {
			letra = suya
		}
		lineas = append(lineas, linea)
	}
	f.Text = strings.TrimRight(strings.Join(lineas, "\n"), "\n")
	pt := letraExcelPt
	l.opaca = f.Opacity != nil // su transparencia es la de la forma entera
	defer func() { l.opaca = false }()
	if letra != nil {
		if v, err := strconv.ParseFloat(letra.attr("sz"), 64); err == nil && v > 0 {
			pt = v / 100
		}
		f.Bold = verdadero(letra.attr("b"))
		f.Color = hexColor(l.colorDeLetra(letra))
	}
	f.Size = pt / puntosPorPx
	if f.Color == "" {
		f.Color = cmp.Or(l.tintaDeEstilo(n.kid("style")), "#000000")
	}
}

// alineacionDML es la de un párrafo, como la dice la figura.
func alineacionDML(pPr *xnode) string {
	algn := ""
	if pPr != nil {
		algn = pPr.attr("algn")
	}
	switch algn {
	case "ctr":
		return ""
	case "r":
		return "right"
	}
	return "left"
}

// parrafoDML es el texto de un párrafo y su primera letra (la del final, si no lleva texto).
func parrafoDML(p *xnode) (texto string, letra *xnode) {
	var b strings.Builder
	for i := range p.Kids {
		h := &p.Kids[i]
		switch h.XMLName.Local {
		case "br":
			b.WriteByte('\n')
		case "r", "fld":
			if t := h.kid("t"); t != nil {
				b.WriteString(t.Text)
			}
			if letra == nil {
				letra = h.kid("rPr")
			}
		case "endParaRPr":
			if letra == nil {
				letra = h
			}
		}
	}
	return b.String(), letra
}

// tintaDeEstilo es el color de letra que pone el estilo de una forma; "" si no lo dice.
func (l *lectorFiguras) tintaDeEstilo(st *xnode) string {
	if st == nil {
		return ""
	}
	ref := st.kid("fontRef")
	if ref == nil {
		return ""
	}
	if dec, se, ok := decDeNodo(ref); ok {
		if c, ok := colorHijo(dec, se, l.esquema); ok {
			return "#" + c.hex()
		}
	}
	return ""
}

// colocar pone la figura en su sitio de la hoja. Lo que mide y lo que gira lo dice ella; dónde
// está, el ancla, que Excel mantiene al día y la forma no.
func (l *lectorFiguras) colocar(f *sheetFigure, pr *xnode, alReves bool) {
	var off, ext cpt
	var rot float64
	volteoH, volteoV := false, false
	if x := pr.kid("xfrm"); x != nil {
		rot = coordenada(x.attr("rot"))
		volteoH, volteoV = verdadero(x.attr("flipH")), verdadero(x.attr("flipV"))
		if o := x.kid("off"); o != nil {
			off = cpt{coordenada(o.attr("x")), coordenada(o.attr("y"))}
		}
		if e := x.kid("ext"); e != nil {
			ext = cpt{coordenada(e.attr("cx")), coordenada(e.attr("cy"))}
		}
	}
	if ext.x <= 0 && ext.y <= 0 && len(l.grupos) == 0 { // quien no la mide aquí la mide en el ancla
		w, h := l.ancla.tamano(l.sd)
		if deLado(rot / unidadesGiroDML) {
			w, h = h, w
		}
		ext = cpt{w * emuPorPx, h * emuPorPx}
	}
	base := off
	switch {
	case len(l.grupos) > 0:
		base = l.grupos[0].off
	case deLado(rot / unidadesGiroDML):
		base = cpt{off.x + (ext.x-ext.y)/2, off.y + (ext.y-ext.x)/2}
	}
	x0, y0 := l.ancla.sitio(l.lienzo)
	enHoja := func(c cpt) cpt {
		c = enGrupos(l.grupos, c)
		return cpt{x0 + (c.x-base.x)/emuPorPx, y0 + (c.y-base.y)/emuPorPx}
	}
	if f.esLinea() {
		a, b := cxnEnds(off, ext, rot, volteoH, volteoV)
		if alReves {
			a, b = b, a
		}
		f.FlipH, f.FlipV = false, false
		f.ponerExtremos(enHoja(a), enHoja(b))
		return
	}
	a, b := enHoja(off), enHoja(cpt{off.x + ext.x, off.y + ext.y})
	f.X, f.Y, f.W, f.H = math.Min(a.x, b.x), math.Min(a.y, b.y), math.Abs(b.x-a.x), math.Abs(b.y-a.y)
}
