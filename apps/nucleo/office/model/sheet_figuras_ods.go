// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"math"
	"strconv"
	"strings"
)

// Las figuras de una hoja en ODF: las mismas formas de un .odp (export_odp.go), colgadas de la
// celda en la que caen, y su lectura.

// figurasODS añade a los marcos de la hoja sus figuras, delante de los gráficos: van al fondo.
func (o *odsStyles) figurasODS(sd sheetData, media map[string][]byte, out map[[2]int]string) {
	if len(sd.Figures) == 0 {
		return
	}
	if o.figuras == nil {
		o.figuras = &odpBuild{pw: lienzoFiguraCm, ph: lienzoFiguraCm}
	}
	b, rejilla := o.figuras, geometriaDe(sd)
	b.media = media
	propios := map[[2]int]string{}
	for i, f := range sd.Figures {
		f, ok := f.saneada()
		if !ok {
			continue
		}
		o.rayas[f.Dash] = true
		o.flecha = o.flecha || f.Shape == "arrow"
		x, y := f.X, f.Y
		if f.esLinea() {
			p, q := f.extremos()
			x, y = math.Min(p.x, q.x), math.Min(p.y, q.y)
		}
		col, fila, dx, dy := rejilla.celda(x, y)
		f.X, f.Y = f.X-x+dx, f.Y-y+dy // desde su celda
		propios[[2]int{fila + 1, col + 1}] += enlazarODP(f.caja(), o.figuraODS(b, f, i))
	}
	for celda, x := range propios {
		out[celda] = x + out[celda]
	}
}

func (o *odsStyles) figuraODS(b *odpBuild, f sheetFigure, z int) string {
	caja := f.caja()
	cab := func(estilo string) string {
		return ` draw:z-index="` + strconv.Itoa(z) + `" draw:style-name="` + estilo + `" `
	}
	if f.Kind == "image" {
		href, ok := b.imagen(f.Src)
		if !ok {
			return ""
		}
		return `<draw:frame` + cab(b.marcoODP(caja, &o.defs)) + b.pos(caja) + `><draw:image xlink:href="` + href +
			`" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/>` + odpAlt(caja) + `</draw:frame>`
	}
	valign := cmp.Or(f.VAlign, "middle")
	aire := cmStr(aireFigura / 96 * 2.54)
	if !f.esLinea() {
		return b.geometria(caja, cab(b.estiloForma(caja, &o.defs, valign, aire, aire, "")), o.textoODS(f)+odpAlt(caja))
	}
	punta := ""
	if f.Shape == "arrow" {
		punta = puntaFlechaODF
	}
	caja.Shape = "line" // sin relleno
	p, q := f.extremos()
	cm := func(c cpt) cpt { return cpt{c.x / 96 * 2.54, c.y / 96 * 2.54} }
	return lineaODF(cm(p), cm(q), cab(b.estiloForma(caja, &o.defs, valign, aire, aire, punta)), odpAlt(caja)+`<text:p/>`)
}

// textoODS es el texto de una forma: un párrafo por línea, todos con el mismo estilo.
func (o *odsStyles) textoODS(f sheetFigure) string {
	align := cmp.Or(map[string]string{"left": "start", "right": "end"}[f.Align], "center")
	props := `fo:font-size="` + numeroXML(f.letra()*puntosPorPx) + `pt" fo:color="#` + strings.ToLower(f.tinta()) + `"`
	if f.Bold {
		props += ` fo:font-weight="bold"`
	}
	clave := "pf:" + align + props
	n, ok := o.seen[clave]
	if !ok {
		o.n++
		n = "Pf" + strconv.Itoa(o.n)
		o.seen[clave] = n
		o.defs.WriteString(`<style:style style:name="` + n + `" style:family="paragraph"><style:paragraph-properties fo:text-align="` + align +
			`"/><style:text-properties ` + props + `/></style:style>`)
	}
	return strings.ReplaceAll(parrafosODS(f.Text), `<text:p>`, `<text:p text:style-name="`+n+`">`)
}

// definicionesFiguras son los trazos discontinuos y la punta de flecha que usan las figuras del
// libro: en ODF se definen en los estilos comunes.
func (o *odsStyles) definicionesFiguras() string {
	s := rayasDefinidasODP(o.rayas)
	if o.flecha {
		s += odpFlecha
	}
	if o.figuras != nil {
		s += degradadosODF(o.figuras.degradados)
	}
	return s
}

// --- Leer ---

// lectorFigurasODS lee las figuras de un .ods con los estilos de sus dos partes.
type lectorFigurasODS struct {
	odfDec
	leido bool // los estilos, que solo hacen falta si hay alguna figura
	bytes int
}

func (l *lectorFigurasODS) estilo(n *xnode) odpStyle {
	if !l.leido {
		l.leido = true
		l.look = odpLook{primaria: readOdpStyles(l.files["content.xml"]), otra: readOdpStyles(l.files["styles.xml"])}
		l.paginaW, l.paginaH = lienzoFiguraCm, lienzoFiguraCm
	}
	return l.look.resolver(n.attr("style-name"))
}

// figura es la de un elemento de dibujo (y lo que lleva dentro, `crudo`), con su posición desde la
// celda de la que cuelga; falso si no se sabe leer.
func (l *lectorFigurasODS) figura(n *xnode, crudo []byte) (sheetFigure, bool) {
	st := l.estilo(n)
	f := sheetFigure{ID: idNuevo(), Kind: "shape", Shape: "rect", Link: l.enlace, Fill: cmp.Or(st.relleno(), "transparent"), Stroke: cmp.Or(st.trazo(), "transparent")}
	titulo, desc := n.kid("title"), n.kid("desc")
	switch {
	case titulo != nil && strings.TrimSpace(titulo.Text) != "":
		f.Alt = altDiapo(titulo.Text)
	case desc != nil:
		f.Alt = altDiapo(desc.Text)
	}
	switch n.XMLName.Local {
	case "line", "connector":
		return l.linea(f, n, st)
	case "ellipse", "circle":
		f.Shape = "ellipse"
	case "rect":
	case "custom-shape":
		if g := n.kid("enhanced-geometry"); g != nil {
			f.Shape = odpShapeOf(g.attr("type"), g.attr("modifiers"), g.attr("enhanced-path"), g.attr("viewBox"))
		}
	case "frame":
		if img := n.kid("image"); img != nil && n.kid("text-box") == nil {
			f.Kind, f.Shape, f.Fill, f.Stroke, f.Src = "image", "", "", "", dataURLFromZip(img.attr("href"), l.files)
			l.bytes += len(f.Src)
			if f.Src == "" || l.bytes > maxImagenesHoja {
				return f, false
			}
		} else if n.kid("text-box") == nil {
			return f, false
		}
	default:
		return f, false
	}
	caja := slideBox{
		Kind: f.Kind, X: odpPct(n.attr("x"), l.paginaW), Y: odpPct(n.attr("y"), l.paginaH),
		W: odpPct(n.attr("width"), l.paginaW), H: odpPct(n.attr("height"), l.paginaH),
	}
	leerTransformODP(&caja, n.attr("transform"), parseLenCm(n.attr("width")), parseLenCm(n.attr("height")), l.paginaW, l.paginaH)
	l.ponerAspectoODP(&caja, st)
	f.X, f.Y, f.W, f.H = caja.X*pxPorCiento, caja.Y*pxPorCiento, caja.W*pxPorCiento, caja.H*pxPorCiento
	f.Rot, f.FlipH, f.FlipV, f.Opacity, f.Shadow, f.Crop = caja.Rot, caja.FlipH, caja.FlipV, caja.Opacity, caja.Shadow, caja.Crop
	f.Tone, f.Glow, f.Soft = caja.Tone, caja.Glow, caja.Soft
	if f.Kind == "shape" {
		f.StrokeWidth, f.Dash = l.trazo(st)
		l.texto(&f, crudo, st)
	}
	return f, true
}

// trazo es el grosor, en px, y el tipo del trazo de un estilo.
func (l *lectorFigurasODS) trazo(st odpStyle) (float64, string) {
	_, raya := l.lineaODP(st)
	w := redondeo(l.pxODP(st.ancho), 1)
	if w == 0 { // «0cm» es la línea más fina
		w = 1
	}
	return w, raya
}

// linea es una línea o un conector: de punta a punta, y con flecha si uno de los extremos la
// lleva.
func (l *lectorFigurasODS) linea(f sheetFigure, n *xnode, st odpStyle) (sheetFigure, bool) {
	px := func(k string) float64 { return parseLenCm(n.attr(k)) / 2.54 * 96 }
	a, b := cpt{px("x1"), px("y1")}, cpt{px("x2"), px("y2")}
	f.Shape, f.Fill = "line", ""
	if st.markEnd != "" {
		f.Shape = "arrow"
	} else if st.markStart != "" {
		f.Shape, a, b = "arrow", b, a
	}
	f.StrokeWidth, f.Dash = l.trazo(st)
	caja := slideBox{Kind: "shape"}
	l.ponerAspectoODP(&caja, st)
	f.Opacity, f.Shadow, f.Glow, f.Soft = caja.Opacity, caja.Shadow, caja.Glow, caja.Soft
	f.ponerExtremos(a, b)
	return f, a != b
}

// texto lee los párrafos de una forma, con la letra de lo primero que la dice. `crudo` es la forma
// por dentro.
func (l *lectorFigurasODS) texto(f *sheetFigure, crudo []byte, st odpStyle) {
	f.VAlign = map[string]string{"": "top", "top": "top", "bottom": "bottom"}[st.valign]
	dec := xml.NewDecoder(bytes.NewReader(crudo))
	var lineas []string
	var linea strings.Builder
	letra, dentro := st, 0
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.CharData:
			if dentro > 0 {
				linea.WriteString(blancosODF.Replace(string(t)))
			}
		case xml.StartElement:
			switch t.Name.Local {
			case "p", "h", "span":
				if len(lineas) == 0 && linea.Len() == 0 {
					letra = letra.sobre(l.look.resolver(attrLocal(t, "style-name")))
				}
				if t.Name.Local != "span" {
					dentro++
				}
			case "s":
				linea.WriteString(strings.Repeat(" ", min(repeticionesODS(attrLocal(t, "c")), 1024)))
			case "tab":
				linea.WriteByte('\t')
			case "line-break":
				linea.WriteByte('\n')
			case "title", "desc", "enhanced-geometry", "event-listeners":
				_ = dec.Skip()
			}
		case xml.EndElement:
			if (t.Name.Local == "p" || t.Name.Local == "h") && dentro > 0 {
				dentro--
				lineas = append(lineas, linea.String())
				linea.Reset()
			}
		}
	}
	f.Text = strings.TrimRight(strings.Join(lineas, "\n"), "\n")
	f.letraODS(letra)
}

// letraODS pone la letra y la alineación de un estilo.
func (f *sheetFigure) letraODS(letra odpStyle) {
	f.Align = "left"
	switch atributoODF(letra.parrafo, "text-align") {
	case "center":
		f.Align = ""
	case "end", "right":
		f.Align = "right"
	}
	peso := atributoODF(letra.texto, "font-weight")
	f.Bold = peso == "bold" || atoiDefault(peso, 0) >= 600
	f.Size = longitudPx(atributoODF(letra.texto, "font-size"))
	f.Color = cmp.Or(colorHash(normalizeColor(letra.color)), "#000000")
}
