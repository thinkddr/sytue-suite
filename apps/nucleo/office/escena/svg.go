// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"math"
	"strings"
	"unicode/utf16"
)

const (
	familia = "Inter, Helvetica, Arial, sans-serif"
	// tintaTema es la de lo que no fija color: la del sitio donde se pone el dibujo.
	tintaTema    = "currentColor"
	interlineado = 1.25
)

var escaparXML = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

func esc(s string) string {
	return escaparXML.Replace(strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0xFFFE || r == 0xFFFF {
			return -1 // no son caracteres de XML
		}
		return r
	}, s))
}

// atributos son el relleno, el trazo y la opacidad. Una forma cerrada sin color lleva la
// tinta tenue; lo abierto (líneas, trazos), sin relleno.
func atributos(e *Estilo, cerrada bool, tinta string) string {
	if e == nil {
		e = &Estilo{}
	}
	g := e.grosor()
	relleno := `fill="none"`
	if cerrada {
		relleno = `fill="` + tinta + `" fill-opacity="0.08"`
		if e.Relleno != "" {
			relleno = `fill="` + PinturaDe(e.Relleno) + `"`
		}
	}
	var trazo string
	switch {
	case g <= 0:
		trazo = `stroke="none"`
	case e.Trazo != "":
		trazo = `stroke="` + e.Trazo + `" stroke-width="` + s2(g) + `"`
	case cerrada:
		trazo = `stroke="` + tinta + `" stroke-opacity="0.5" stroke-width="` + s2(g) + `"`
	default:
		trazo = `stroke="` + tinta + `" stroke-width="` + s2(g) + `"`
	}
	extra := ""
	if e.Discontinuo && g > 0 {
		extra = ` stroke-dasharray="` + s2(g*3) + " " + s2(g*2) + `"`
	}
	if e.Opacidad != nil && *e.Opacidad != 1 {
		extra += ` opacity="` + s2(*e.Opacidad) + `"`
	}
	return relleno + " " + trazo + extra + ` stroke-linecap="round" stroke-linejoin="round"`
}

// ajustarTexto reparte el texto en líneas con la estimación de la web (0,56 em por
// carácter): el dibujo tiene que partir por el mismo sitio en los dos, sea cual sea la letra
// con la que se pinte.
func ajustarTexto(texto string, ancho, tam float64) []string {
	tope := int(max(1, math.Floor(ancho/(tam*0.56))))
	largo := func(s string) int { return len(utf16.Encode([]rune(s))) }
	var out []string
	for parrafo := range strings.SplitSeq(strings.ReplaceAll(texto, "\r\n", "\n"), "\n") {
		linea := ""
		for p := range strings.FieldsSeq(parrafo) {
			for largo(p) > tope {
				if linea != "" {
					out = append(out, linea)
					linea = ""
				}
				trozo := cortarUTF16(p, tope)
				out = append(out, trozo)
				p = p[len(trozo):]
			}
			switch {
			case linea == "":
				linea = p
			case largo(linea)+1+largo(p) <= tope:
				linea += " " + p
			default:
				out = append(out, linea)
				linea = p
			}
		}
		out = append(out, linea)
	}
	return out
}

// cortarUTF16 es cortar, pero se lleva al menos un carácter.
func cortarUTF16(s string, n int) string {
	if c := cortar(s, n); c != "" {
		return c
	}
	for i := range s {
		if i > 0 {
			return s[:i]
		}
	}
	return s
}

// rotulo es el texto de un nodo ya repartido y colocado en su sistema local.
type rotulo struct {
	lineas  []string
	x, y    float64 // el ancla y la línea base de la primera
	tam     float64
	ancla   string
	negrita bool
	color   string // vacío, la tinta
}

func rotuloDe(n *Nodo) (rotulo, bool) {
	tam := n.tam()
	if n.Tipo == Forma {
		if n.Texto == "" {
			return rotulo{}, false
		}
		lineas := ajustarTexto(n.Texto, max(1, n.W-12), tam)
		alto := float64(len(lineas)) * tam * interlineado
		y := (n.H-alto)/2 + float64(tam*interlineado)/2 + float64(tam*0.32)
		return rotulo{lineas: lineas, x: n.W / 2, y: y, tam: tam, ancla: "middle"}, true
	}
	r := rotulo{lineas: ajustarTexto(n.Texto, n.W, tam), y: tam, tam: tam, ancla: "start", negrita: n.Negrita}
	switch n.Alinear {
	case "middle":
		r.x, r.ancla = n.W/2, "middle"
	case "end":
		r.x, r.ancla = n.W, "end"
	}
	if n.Estilo != nil {
		r.color = ColorMedio(n.Estilo.Relleno)
	}
	return r, true
}

func (r rotulo) base(i int) float64 { return r.y + float64(float64(i)*r.tam*interlineado) }

func (r rotulo) svg() string {
	var b strings.Builder
	b.WriteString(`<text font-family="` + familia + `" font-size="` + s2(r.tam) + `"`)
	if r.negrita {
		b.WriteString(` font-weight="700"`)
	}
	tinta := r.color
	if tinta == "" {
		tinta = tintaTema
	}
	b.WriteString(` text-anchor="` + r.ancla + `" fill="` + tinta + `">`)
	for i, l := range r.lineas {
		b.WriteString(`<tspan x="` + s2(r.x) + `" y="` + s2(r.base(i)) + `">` + esc(l) + `</tspan>`)
	}
	return b.String() + `</text>`
}

// figura es el dibujo de una forma, sin su texto, con su degradado por delante si lo lleva.
func figura(n *Nodo, tinta string) string {
	defs := ""
	if n.Estilo != nil {
		defs = DefsDegradado(n.Estilo.Relleno)
	}
	return defs + contornoSVG(n, tinta)
}

func contornoSVG(n *Nodo, tinta string) string {
	at := atributos(n.Estilo, true, tinta)
	switch n.Forma {
	case "rect":
		return `<rect x="0" y="0" width="` + s2(n.W) + `" height="` + s2(n.H) + `" rx="` + s2(min(6, min(n.W, n.H)/6)) + `" ` + at + `/>`
	case "ellipse":
		return `<ellipse cx="` + s2(n.W/2) + `" cy="` + s2(n.H/2) + `" rx="` + s2(n.W/2) + `" ry="` + s2(n.H/2) + `" ` + at + `/>`
	case "cylinder":
		cuerpo, costura := Cilindro(0, 0, n.W, n.H)
		return `<path d="` + cuerpo + `" ` + at + `/><path d="` + costura + `" ` + atributos(n.Estilo, false, tinta) + `/>`
	}
	if cuerpo, lineas, ok := TrazadoDeForma(n.Forma, n.W, n.H); ok {
		out := ""
		if cuerpo != "" {
			out = `<path d="` + cuerpo + `" ` + at + `/>`
		}
		if lineas != "" {
			out += `<path d="` + lineas + `" ` + atributos(n.Estilo, false, tinta) + `/>`
		}
		return out
	}
	pts := Poligono(n.Forma, n.W, n.H)
	partes := make([]string, len(pts))
	for i, p := range pts {
		partes[i] = s2(p.X) + "," + s2(p.Y)
	}
	return `<polygon points="` + strings.Join(partes, " ") + `" ` + at + `/>`
}

// caminoTrazo es el de un trazo a mano alzada: cuadráticas por los puntos medios, suave sin
// tocar los datos. Un punto suelto es un punto redondo.
func caminoTrazo(puntos []float64) string {
	p := paresDe(puntos)
	if len(p) == 0 {
		return ""
	}
	var d strings.Builder
	d.WriteString("M " + p[0].svg())
	for i := 1; i < len(p)-1; i++ {
		m := Punto{(p[i].X + p[i+1].X) / 2, (p[i].Y + p[i+1].Y) / 2}
		d.WriteString(" Q " + p[i].svg() + " " + m.svg())
	}
	return d.String() + " L " + p[len(p)-1].svg()
}

// trazado son los caminos de lo que no tiene caja —línea, conector o trazo— con sus flechas.
func trazado(e *Escena, n *Nodo) []string {
	var r Ruta
	switch n.Tipo {
	case Trazo:
		return []string{caminoTrazo(n.Puntos)}
	case Conector:
		r = RutaDe(e, n)
	default:
		a, b := Punto{n.X1, n.Y1}, Punto{n.X2, n.Y2}
		g := rumbo(a, b)
		r = Ruta{"M " + a.svg() + " L " + b.svg(), Remate{a, g + math.Pi}, Remate{b, g}}
	}
	caminos := []string{r.D}
	tam := 8 + float64(n.GrosorTrazo()*2)
	if n.FlechaIni {
		caminos = append(caminos, flecha(r.Ini.Punto, r.Ini.Angulo, tam))
	}
	if n.FlechaFin {
		caminos = append(caminos, flecha(r.Fin.Punto, r.Fin.Angulo, tam))
	}
	return caminos
}

func caminosSVG(caminos []string, atributos string) string {
	var b strings.Builder
	for _, d := range caminos {
		b.WriteString(`<path d="` + d + `" ` + atributos + `/>`)
	}
	return b.String()
}

func (e *Escena) nodoSVG(b *strings.Builder, n *Nodo, marcas bool) {
	b.WriteString("<g")
	if marcas {
		b.WriteString(` data-id="` + esc(n.ID) + `"`)
	}
	if n.EsCaja() {
		b.WriteString(` transform="` + MatrizDe(n).svg() + `"`)
	}
	b.WriteString(">")
	if n.Nombre != "" {
		b.WriteString("<title>" + esc(n.Nombre) + "</title>")
	}
	switch n.Tipo {
	case Grupo:
		for _, h := range n.Hijos {
			e.nodoSVG(b, h, marcas)
		}
	case Imagen:
		href := esc(n.Href)
		b.WriteString(`<image href="` + href + `" xlink:href="` + href + `" x="0" y="0" width="` + s2(n.W) + `" height="` + s2(n.H) +
			`" preserveAspectRatio="xMidYMid meet" role="img" aria-label="` + esc(n.Alt) + `"`)
		if n.Estilo != nil && n.Estilo.Opacidad != nil {
			b.WriteString(` opacity="` + s2(*n.Estilo.Opacidad) + `"`)
		}
		b.WriteString("/>")
	case Forma, Texto:
		if n.Tipo == Forma {
			b.WriteString(figura(n, tintaTema))
		}
		if r, ok := rotuloDe(n); ok {
			b.WriteString(r.svg())
		}
	default:
		b.WriteString(caminosSVG(trazado(e, n), atributos(n.Estilo, false, tintaTema)))
	}
	b.WriteString("</g>")
}

// Opciones de [SVG].
type Opciones struct {
	// Responsivo es a todo lo ancho y con el alto automático: el del bloque del documento. Si
	// no, a su tamaño: el de un fichero suelto.
	Responsivo bool
	// Etiqueta es el nombre accesible si la escena no tiene título.
	Etiqueta string
	// Marcas pone en cada nodo su `data-id`.
	Marcas bool
}

// SVG es la escena entera, autónoma, igual que la que escribe la web (`aSvg`): lo que no fija
// color, con `currentColor`.
func SVG(e *Escena, o Opciones) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 ` + s2(e.Ancho) + " " + s2(e.Alto) + `" `)
	if o.Responsivo {
		b.WriteString(`width="100%" style="display:block;height:auto"`)
	} else {
		b.WriteString(`width="` + s2(e.Ancho) + `" height="` + s2(e.Alto) + `"`)
	}
	etiqueta := e.Titulo
	if etiqueta == "" {
		etiqueta = o.Etiqueta
	}
	if etiqueta != "" {
		b.WriteString(` role="img" aria-label="` + esc(etiqueta) + `"`)
	}
	b.WriteString(">")
	if e.Titulo != "" {
		b.WriteString("<title>" + esc(e.Titulo) + "</title>")
	}
	if e.Descripcion != "" {
		b.WriteString("<desc>" + esc(e.Descripcion) + "</desc>")
	}
	if e.Fondo != "" {
		b.WriteString(`<rect x="0" y="0" width="` + s2(e.Ancho) + `" height="` + s2(e.Alto) + `" fill="` + e.Fondo + `"/>`)
	}
	for _, c := range e.Capas {
		if !c.Visible {
			continue
		}
		b.WriteString("<g")
		if o.Marcas {
			b.WriteString(` data-capa="` + esc(c.ID) + `"`)
		}
		b.WriteString(` role="group" aria-label="` + esc(c.Nombre) + `">`)
		for _, n := range c.Nodos {
			e.nodoSVG(&b, n, o.Marcas)
		}
		b.WriteString("</g>")
	}
	return b.String() + "</svg>"
}
