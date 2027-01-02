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

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// Los efectos del texto decorativo (`office/efectos`) en Word y en PowerPoint. Los dos los dicen en
// DrawingML: Word con sus propios elementos (w14), que un programa que no los conozca se salta, y
// PowerPoint dentro del `a:rPr`.

const nsW14 = "http://schemas.microsoft.com/office/word/2010/wordml"

func emuDe(px, emu float64) string { return strconv.Itoa(int(math.Round(px * emu))) }

// grosorVisible es lo que asoma de un contorno: la otra mitad queda debajo de la letra, y Office lo
// mide entero.
func (r xrun) grosorVisible() float64 { return r.contorno.Px / 2 }

func (r xrun) colorDeContorno() string { return cmp.Or(r.contorno.Color, r.color, "000000") }

// caida es la sombra en polares: a cuánto y hacia dónde, en sesentamilésimas de grado.
func caida(s efectos.Sombra, emu float64) (dist, dir string) {
	grados := math.Mod(math.Atan2(s.Y, s.X)*180/math.Pi+360, 360)
	return emuDe(math.Hypot(s.X, s.Y), emu), strconv.Itoa(int(math.Round(grados * 60000)))
}

// efectosW14 van al final de un `w:rPr`, en el orden de su esquema.
func efectosW14(r xrun) string {
	color := func(hex string) string { return `<w14:srgbClr w14:val="` + hex + `"/>` }
	out := ""
	switch s := r.sombra; {
	case s.EsResplandor():
		out = `<w14:glow w14:rad="` + emuDe(s.Desenfoque, emuPorPx) + `">` + color(s.Color) + `</w14:glow>`
	case s.Color != "":
		dist, dir := caida(s, emuPorPx)
		out = `<w14:shadow w14:blurRad="` + emuDe(s.Desenfoque, emuPorPx) + `" w14:dist="` + dist + `" w14:dir="` + dir +
			`" w14:sx="100000" w14:sy="100000" w14:kx="0" w14:ky="0" w14:algn="tl">` + color(s.Color) + `</w14:shadow>`
	}
	if r.contorno.Px > 0 {
		out += `<w14:textOutline w14:w="` + emuDe(r.grosorVisible(), emuPorPx) + `" w14:cap="flat" w14:cmpd="sng" w14:algn="ctr">` +
			`<w14:solidFill>` + color(r.colorDeContorno()) + `</w14:solidFill><w14:prstDash w14:val="solid"/><w14:round/></w14:textOutline>`
	}
	return out
}

// conW14 declara el espacio de nombres de los efectos en la raíz de una parte que los lleva.
func conW14(parte string) string {
	i := strings.Index(parte, "<w:")
	if i < 0 || !strings.Contains(parte, "<w14:") {
		return parte
	}
	fin := i + strings.IndexByte(parte[i:], '>')
	raiz := parte[i:fin]
	if strings.Contains(raiz, "xmlns:w14=") {
		return parte
	}
	if !strings.Contains(raiz, "xmlns:mc=") {
		raiz += ` xmlns:mc="` + nsMC + `"`
	}
	return parte[:i] + raiz + ` xmlns:w14="` + nsW14 + `" mc:Ignorable="w14"` + parte[fin:]
}

// emuPorEscenario es lo que mide un px del escenario en una diapositiva de ese ancho.
func emuPorEscenario(ancho float64) float64 { return emuPorPunto / escalaTexto(ancho) }

// contornoDML es el primer hijo de un `a:rPr`; sombraDML va detrás de su color.
func (pb *pptxBuild) contornoDML(r xrun) string {
	if r.contorno.Px <= 0 {
		return ""
	}
	return `<a:ln w="` + emuDe(r.grosorVisible(), emuPorEscenario(float64(pb.w))) + `"><a:solidFill><a:srgbClr val="` + r.colorDeContorno() + `">` + pb.alfa +
		`</a:srgbClr></a:solidFill></a:ln>`
}

func (pb *pptxBuild) sombraDML(r xrun) string {
	s, emu := r.sombra, emuPorEscenario(float64(pb.w))
	if s.Color == "" {
		return ""
	}
	color := `<a:srgbClr val="` + s.Color + `">` + pb.alfa + `</a:srgbClr>`
	if s.EsResplandor() {
		return `<a:effectLst><a:glow rad="` + emuDe(s.Desenfoque, emu) + `">` + color + `</a:glow></a:effectLst>`
	}
	dist, dir := caida(s, emu)
	return `<a:effectLst><a:outerShdw blurRad="` + emuDe(s.Desenfoque, emu) + `" dist="` + dist + `" dir="` + dir +
		`" algn="tl" rotWithShape="0">` + color + `</a:outerShdw></a:effectLst>`
}

// lectorDeEfectos los lee de un `rPr` de Word (w14) o de PowerPoint.
type lectorDeEfectos struct {
	dec     *xml.Decoder
	emu     float64 // lo que mide un px
	esquema func(string) string
	deWord  bool // su alfa dice lo que se transparenta, y no lo que cubre
	opaca   bool // la opacidad es la de la caja: el color va sin ella
}

// hijos recorre los del elemento abierto: `lee` consume el que entiende.
func (l lectorDeEfectos) hijos(se xml.StartElement, lee func(xml.StartElement) bool) {
	for {
		tok, err := l.dec.Token()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if !lee(t) {
				_ = l.dec.Skip()
			}
		case xml.EndElement:
			if t.Name.Local == se.Name.Local {
				return
			}
		}
	}
}

// color es uno como se ve sobre el papel: en CSS estos efectos van opacos.
func (l lectorDeEfectos) color(c rgbDML) string {
	switch {
	case l.opaca:
		c.a = 1
	case l.deWord && c.a < 1:
		c.a = 1 - c.a
	}
	return c.sobre(rgbDML{1, 1, 1, 1}).hex()
}

// contorno lee un `w14:textOutline` o el `a:ln` de una letra.
func (l lectorDeEfectos) contorno(se xml.StartElement) efectos.Contorno {
	pintura := pinturaDML{}
	l.hijos(se, func(t xml.StartElement) bool {
		es := slices.Contains([]string{"solidFill", "gradFill", "pattFill", "noFill"}, t.Name.Local)
		if es {
			pintura = rellenoDML(l.dec, t, l.esquema)
		}
		return es
	})
	if !pintura.hay {
		return efectos.Contorno{}
	}
	ancho := float64(atoiDefault(attrLocal(se, "w"), emuPorPx))
	return efectos.Contorno{Px: redondeo(2*ancho/l.emu, 2), Color: l.color(pintura.color)}
}

// sombra lee una sombra o un resplandor.
func (l lectorDeEfectos) sombra(se xml.StartElement) efectos.Sombra {
	px := func(n float64) float64 { return redondeo(n/l.emu, 2) + 0 } // sin -0
	n := func(nombre string) float64 { return float64(atoiDefault(attrLocal(se, nombre), 0)) }
	c, ok := colorHijo(l.dec, se, l.esquema)
	if !ok {
		c.a = 1
	}
	s := efectos.Sombra{Color: l.color(c)}
	if se.Name.Local == "glow" {
		s.Desenfoque = px(n("rad"))
		return s
	}
	seno, coseno := math.Sincos(n("dir") / 60000 * math.Pi / 180)
	s.X, s.Y, s.Desenfoque = px(n("dist")*coseno), px(n("dist")*seno), px(n("blurRad"))
	return s
}

// lista lee el `a:effectLst` de una letra: una sombra o, si no la hay, su resplandor.
func (l lectorDeEfectos) lista(se xml.StartElement) (out efectos.Sombra) {
	l.hijos(se, func(t xml.StartElement) bool {
		es := t.Name.Local == "outerShdw" || t.Name.Local == "glow"
		if es {
			if s := l.sombra(t); out.Color == "" || !s.EsResplandor() {
				out = s
			}
		}
		return es
	})
	return out
}

// efectosDeLetra le pone al tramo el `a:ln` o el `a:effectLst` de su `a:rPr`.
func (p *pptxDec) efectosDeLetra(r *xrun, t xml.StartElement) {
	l := lectorDeEfectos{dec: p.dec, emu: emuPorEscenario(p.wEMU), esquema: p.esquema, opaca: p.opaca}
	if t.Name.Local == "ln" {
		r.css = cssEfectos(r.css, l.contorno(t), efectos.Sombra{})
	} else {
		r.css = cssEfectos(r.css, efectos.Contorno{}, l.lista(t))
	}
}

// cssEfectos son las declaraciones de los que lleva un tramo.
func cssEfectos(css string, c efectos.Contorno, s efectos.Sombra) string {
	if c.Px > 0 {
		css = conDeclaracion(css, efectos.PropContorno, c.CSS())
	}
	if s.Color != "" {
		css = conDeclaracion(css, efectos.PropSombra, s.CSS())
	}
	return css
}

// efectoR lee uno de los de Word en un `w:rPr`; false si el elemento no es de ellos.
func (h *docxHoja) efectoR(dec *xml.Decoder, t xml.StartElement, r *docxRPr) bool {
	if t.Name.Space != nsW14 {
		return false
	}
	l := lectorDeEfectos{dec: dec, emu: emuPorPx, deWord: true, esquema: func(nombre string) string {
		return cmp.Or(h.tema.colores[nombre], h.tema.colores[map[string]string{"tx1": "dk1", "tx2": "dk2", "bg1": "lt1", "bg2": "lt2"}[nombre]])
	}}
	switch t.Name.Local {
	case "textOutline":
		c := l.contorno(t)
		r.contorno = &c
	case "shadow", "glow":
		if s := l.sombra(t); r.sombra == nil || r.sombra.Color == "" || !s.EsResplandor() {
			r.sombra = &s
		}
	default:
		return false
	}
	return true
}

// conEfectos le añade a unas declaraciones las de los efectos que lleva.
func (r *docxRPr) conEfectos(css string) string {
	var c efectos.Contorno
	var s efectos.Sombra
	if r.contorno != nil {
		c = *r.contorno
	}
	if r.sombra != nil {
		s = *r.sombra
	}
	return cssEfectos(css, c, s)
}

// ahuecar es el «Contorno» de los Word de siempre (`w:outline`): la letra se vacía y su color pasa a su
// borde.
func (r *docxRPr) ahuecar() {
	if r.hueca == nil || !*r.hueca || r.contorno != nil {
		return
	}
	tinta, papel := "000000", "FFFFFF"
	if r.color != nil {
		tinta = cmp.Or(*r.color, tinta)
	}
	r.contorno, r.color = &efectos.Contorno{Px: 2, Color: tinta}, &papel
}
