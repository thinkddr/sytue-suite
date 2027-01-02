// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"math"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// Las formas, los gráficos y los diagramas de Docus (office/laminas) en los ficheros que salen: en
// el PDF, el dibujo de la pantalla; en `.docx` y en `.odt`, formas y gráficos de verdad, que allí se
// pueden cambiar.

// lamina vuelca una figura en un párrafo propio y centrado. En los formatos de solo texto queda lo
// que se dice de ella.
func (b *rtBuilder) lamina(n *html.Node, l laminas.Lamina, f xrun) {
	alt := ""
	if svg := buscarSVG(n); svg != nil {
		alt = strings.TrimSpace(attr(svg, "aria-label"))
	}
	b.open(xpara{align: "center"})
	if b.office || b.imagenes {
		f.image = &ximage{lamina: &l, alt: alt}
	} else {
		f.i, f.text = true, "["+cmp.Or(alt, "figura")+"]"
	}
	b.para().runs = append(b.para().runs, f)
	b.flush()
}

// medidasLamina es lo que ocupa en un texto de ese ancho, en px: el diagrama, todo; las demás, lo
// suyo si cabe. 0 es que no se sabe.
func medidasLamina(l laminas.Lamina, texto float64) (w, h float64) {
	switch {
	case l.Forma != nil:
		w, h = float64(l.Forma.W), float64(l.Forma.H)
	case l.Grafico != nil:
		w, h = laminas.AnchoGrafico, laminas.AltoGrafico
	case l.Smart != nil:
		w, h = laminas.AnchoSmart, l.Smart.AltoSmart()
	}
	if texto > 0 && (w > texto || l.Smart != nil) {
		w, h = texto, h*texto/w
	}
	return w, h
}

// --- PDF ---

// laminaPDF es su dibujo, el de la pantalla, con sus rótulos encima.
func (p *pintorDocus) lamina(l laminas.Lamina, tinta string) *pdfdoc.Lamina {
	var svg []byte
	var rotulos []pdfdoc.Rotulo
	w, h := medidasLamina(l, 0)
	texto := func(t string, x, y, tam, ancho float64, color string, alinear pdfdoc.Alineacion) {
		if t = strings.Join(strings.Fields(t), " "); t != "" {
			rotulos = append(rotulos, pdfdoc.Rotulo{
				Fragmento: pdfdoc.Fragmento{Texto: t, Color: normalizeColor(color)}, X: x, Base: y, Tam: tam, Alinear: alinear, Ancho: ancho,
			})
		}
	}
	switch {
	case l.Forma != nil:
		svg = l.Forma.SVG()
		if l.Forma.ConTexto() {
			texto(l.Forma.Texto, w/2, h/2, l.Forma.LetraTexto(), max(w-20, 1), l.Forma.Tinta(), pdfdoc.Centro)
		}
	case l.Grafico != nil:
		var rs []figuras.Rotulo
		svg, rs = laminas.PintarGrafico(l.Grafico, "#"+tinta, "")
		for _, r := range rs {
			texto(r.Texto, r.X, r.Y, r.Tam, 0, r.Color, alineacionRotulo[r.Ancla])
		}
	case l.Smart != nil:
		nodos, con := l.Smart.Geometria()
		svg = figuras.SVGSmart(nodos, con, w, h, "#"+tinta)
		for _, n := range nodos {
			letra := figuras.LetraNodo(n)
			_, margen := figuras.RellenoNodo(n)
			t, x, y, ancho := l.Smart.Elementos[n.I].Texto, n.X+margen, n.Y+n.H/2, max(n.W-2*margen, 1)
			if l.Smart.Disposicion != "list" {
				texto(t, x+ancho/2, y, letra, ancho, tinta, pdfdoc.Centro)
				continue
			}
			texto("•", x, y, letra, ancho, tinta, pdfdoc.Izquierda)
			texto(t, x+letra*0.75, y, letra, max(ancho-letra*0.75, 1), tinta, pdfdoc.Izquierda)
		}
	}
	return &pdfdoc.Lamina{Operadores: figuras.PDF(svg, p.d), Rotulos: rotulos, Ancho: w, Alto: h}
}

var alineacionRotulo = map[figuras.Ancla]pdfdoc.Alineacion{figuras.AnclaMedio: pdfdoc.Centro, figuras.AnclaFin: pdfdoc.Derecha}

// --- Las piezas de una figura en un fichero de Office ---

// piezaLamina es una forma de Office con su sitio dentro de la figura, en px: una con nombre o, sin
// él, unas líneas.
type piezaLamina struct {
	forma          string // la del editor
	lineas         [][]cpt
	x, y, w, h     float64
	relleno, trazo string // «RRGGBB», o un degradado el relleno; "" es sin él
	grosor         float64
	texto          string
	tinta          string
	letra          float64
	izquierda      bool
}

// Los grises de un diagrama: la tinta del documento con la opacidad que lleva en la pantalla.
const (
	fondoSmart = "EBEBEB"
	bordeSmart = "9D9D9D"
	codoSmart  = "989898"
	lineaSmart = "858585"
)

// piezasDeLamina son las de una forma, que es una sola, o las de un diagrama, con las líneas detrás.
func piezasDeLamina(l laminas.Lamina, w, h float64) []piezaLamina {
	if f := l.Forma; f != nil {
		p := piezaLamina{forma: f.Tipo, w: w, h: h, relleno: cmp.Or(escena.SanearDegradado(f.Relleno), normalizeColor(f.Relleno)), trazo: normalizeColor(f.Trazo), grosor: 2}
		if !f.ConTexto() {
			p.forma, p.relleno, p.grosor = "", "", grosorLinea
			p.lineas = [][]cpt{{{2, h / 2}, {w - 2, h / 2}}}
			if f.Tipo == "arrow" {
				p.lineas = append(p.lineas, []cpt{{w - 14, h/2 - 7}, {w - 2, h / 2}, {w - 14, h/2 + 7}})
			}
			return []piezaLamina{p}
		}
		p.texto, p.letra, p.tinta = strings.Join(strings.Fields(f.Texto), " "), f.LetraTexto()*w/float64(f.W), f.Tinta()
		return []piezaLamina{p}
	}
	if l.Smart == nil {
		return nil
	}
	k := w / laminas.AnchoSmart
	nodos, con := l.Smart.Geometria()
	out := make([]piezaLamina, 0, len(nodos)+len(con))
	punta := figuras.Acotar(min(laminas.AnchoSmart, l.Smart.AltoSmart())*0.03, 4, 12)
	for _, c := range con {
		p := piezaLamina{trazo: lineaSmart, grosor: 2 * k}
		if c.Codo {
			medio := (c.Y1 + c.Y2) / 2
			p.trazo, p.grosor = codoSmart, 1.5*k
			p.lineas = [][]cpt{{{c.X1, c.Y1}, {c.X1, medio}, {c.X2, medio}, {c.X2, c.Y2}}}
		} else {
			ang := math.Atan2(c.Y2-c.Y1, c.X2-c.X1)
			lado := func(a float64) cpt { return cpt{c.X2 - punta*math.Cos(a), c.Y2 - punta*math.Sin(a)} }
			p.lineas = [][]cpt{{{c.X1, c.Y1}, {c.X2, c.Y2}}, {lado(ang - math.Pi/7), {c.X2, c.Y2}, lado(ang + math.Pi/7)}}
		}
		out = append(out, p.encajada(k))
	}
	for _, n := range nodos {
		p := piezaLamina{
			forma: "roundRect", x: n.X * k, y: n.Y * k, w: n.W * k, h: n.H * k, relleno: fondoSmart, trazo: bordeSmart, grosor: 1.5 * k,
			texto: strings.Join(strings.Fields(l.Smart.Elementos[n.I].Texto), " "), letra: figuras.LetraNodo(n) * k, tinta: figuras.Paleta[0], izquierda: l.Smart.Disposicion == "list",
		}
		if n.Elipse {
			p.forma = "ellipse"
		}
		p.texto = cmp.Or(p.texto, "\u00a0") // sin texto no se sabría, al volver, que hay un elemento
		if p.izquierda {
			p.texto = vinetaSmart + p.texto
		}
		out = append(out, p)
	}
	return out
}

// encajada pone la caja de unas líneas justo alrededor de ellas, `k` veces su tamaño.
func (p piezaLamina) encajada(k float64) piezaLamina {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, l := range p.lineas {
		for _, c := range l {
			x0, y0, x1, y1 = min(x0, c.x), min(y0, c.y), max(x1, c.x), max(y1, c.y)
		}
	}
	p.x, p.y, p.w, p.h = x0*k, y0*k, (x1-x0)*k, (y1-y0)*k
	for _, l := range p.lineas {
		for i, c := range l {
			l[i] = cpt{(c.x - x0) * k, (c.y - y0) * k}
		}
	}
	return p
}

// --- ODF ---

// lamina escribe la figura en el renglón de un `.odt`.
func (w *odtWriter) lamina(dst *strings.Builder, img *ximage) {
	ancho, alto := medidasLamina(*img.lamina, w.anchoTexto)
	b := &odpBuild{pw: lienzoFiguraCm, ph: lienzoFiguraCm, media: w.media, nG: w.nLamina, nObj: w.nObj, degradados: w.degradados}
	enRenglon := func(x, tag string) string {
		return strings.Replace(x, `<`+tag+` `, `<`+tag+` text:anchor-type="as-char" `, 1)
	}
	if g := img.lamina.Grafico; g != nil {
		caja := slideBox{Kind: "chart", W: ancho / pxPorCiento, H: alto / pxPorCiento, Alt: img.alt, Chart: graficoDeFigura(g)}
		dst.WriteString(enRenglon(b.graficoODP(1000+w.nObj, caja, &w.styles), "draw:frame"))
		w.nObj = b.nObj
		return
	}
	piezas := piezasDeLamina(*img.lamina, ancho, alto)
	var out strings.Builder
	for _, p := range piezas {
		nombre, alt := "", ""
		if f := img.lamina.Forma; f != nil {
			nombre, alt = nombreDeForma(f.Tipo), img.alt
		}
		out.WriteString(w.piezaODF(b, p, nombre, alt))
	}
	w.nLamina = b.nG
	if img.lamina.Forma != nil {
		x := out.String()
		dst.WriteString(enRenglon(x, x[1:strings.IndexByte(x, ' ')]))
		return
	}
	dst.WriteString(`<draw:g text:anchor-type="as-char" draw:name="` + nombreSmart(*img.lamina.Smart) + `">` + odpAlt(slideBox{Alt: img.alt}) + out.String() + `</draw:g>`)
}

// piezaODF es la forma de una pieza; con nombre, si va sola.
func (w *odtWriter) piezaODF(b *odpBuild, p piezaLamina, nombre, alt string) string {
	transparente := func(c string) string {
		return cmp.Or(escena.SanearDegradado(c), enHex(c), "transparent")
	}
	caja := sheetFigure{
		Kind: "shape", Shape: p.forma, X: p.x, Y: p.y, W: p.w, H: p.h, Fill: transparente(p.relleno), Stroke: transparente(p.trazo), StrokeWidth: p.grosor,
	}.caja()
	cab := ` draw:style-name="` + b.estiloForma(caja, &w.styles, "middle", cmPx(6*puntosPorPx), cmPx(10*puntosPorPx), "") + `" `
	dentro := ""
	if nombre != "" {
		cab += `draw:name="` + nombre + `" `
		dentro = odpAlt(slideBox{Alt: alt})
	}
	if p.forma == "" {
		mil := func(px float64) string { return strconv.Itoa(int(math.Round(px / 96 * 2540))) }
		var d []string
		for _, l := range p.lineas {
			for i, c := range l {
				d = append(d, map[bool]string{true: "M", false: "L"}[i == 0], mil(c.x), mil(c.y))
			}
			d = append(d, "N")
		}
		return `<draw:custom-shape` + cab + b.pos(caja) + `>` + dentro + `<draw:enhanced-geometry svg:viewBox="0 0 ` + mil(p.w) + " " + mil(p.h) +
			`" draw:type="non-primitive" draw:enhanced-path="` + strings.Join(d, " ") + `"/></draw:custom-shape>`
	}
	if p.texto != "" {
		dentro += `<text:p text:style-name="` + w.estiloLamina(p) + `">` + espaciosODF(p.texto) + `</text:p>`
	}
	return b.geometria(caja, cab, dentro)
}

// estiloLamina es el estilo de párrafo del texto de una pieza.
func (w *odtWriter) estiloLamina(p piezaLamina) string {
	alinear := "center"
	if p.izquierda {
		alinear = "start"
	}
	letra := numeroXML(redondeo(p.letra*puntosPorPx, 1))
	clave := "lamina:" + alinear + letra + p.tinta
	n, ok := w.paraSty[clave]
	if !ok {
		n = "Lamina" + strconv.Itoa(len(w.paraSty))
		w.paraSty[clave] = n
		w.styles.WriteString(`<style:style style:name="` + n + `" style:family="paragraph"><style:paragraph-properties fo:text-align="` + alinear +
			`" fo:margin-top="0cm" fo:margin-bottom="0cm" fo:line-height="120%"/><style:text-properties fo:font-size="` + letra + `pt" fo:color="` +
			strings.ToLower(p.tinta) + `"/></style:style>`)
	}
	return n
}

// nombreSmart es el nombre con el que viaja un diagrama: dice su disposición y los niveles de sus
// elementos, que es lo que no se ve en sus formas.
func nombreSmart(sa laminas.SmartArt) string {
	n := prefijoSmart + sa.Disposicion
	for _, e := range sa.Elementos {
		n += " " + strconv.Itoa(e.Nivel)
	}
	return n
}

// Los nombres con los que una figura de Docus viaja en un fichero y por los que se la reconoce.
const (
	prefijoForma = "Sytue forma "
	prefijoSmart = "Sytue diagrama "
	vinetaSmart  = "• "
)
