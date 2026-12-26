// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"math"
	"strconv"
	"strings"
)

// Un DOCX como la hoja: cada página es una, y cada cosa va en su sitio, en un cuadro de texto, una
// tabla flotante o una imagen. Los párrafos seguidos de una columna van en el mismo cuadro, para que
// al editarlos se empujen.

// baseEnSuLinea es a qué altura de un renglón de alto fijo ponen Word y LibreOffice el renglón base.
const baseEnSuLinea = 0.8

func (e *escritorDOCX) comoLaHoja() {
	for i := range e.d.Hojas {
		h := &e.d.Hojas[i]
		if e.marcas[h.Numero] {
			e.marca = h.Numero
		}
		var dibujos strings.Builder
		for _, p := range h.Fondo {
			dibujos.WriteString(e.suelta(&p, true))
		}
		var tablas []*Pieza
		var suyas []Pieza
		for k := range h.Piezas {
			switch p := &h.Piezas[k]; {
			case p.Clase == Tabla:
				tablas = append(tablas, p)
			case p.Clase == Figura:
				dibujos.WriteString(e.suelta(p, false))
			case p.esTexto() && len(p.Tramos) > 0:
				p := *p
				p.Relleno = "" // ya va en el fondo
				suyas = append(suyas, p)
			}
		}
		for _, c := range enCuadros(suyas) {
			dibujos.WriteString(e.cuadro(c))
		}
		for _, t := range tablas {
			izq, der := t.aire()
			e.unaTabla(t, `<w:tblpPr w:leftFromText="0" w:rightFromText="0" w:vertAnchor="page" w:horzAnchor="page" w:tblpX="`+entero(max(1, t.Caja[0]*veintePtos))+
				`" w:tblpY="`+entero(max(1, t.Caja[1]*veintePtos))+`"/><w:tblOverlap w:val="overlap"/><w:tblW w:w="`+veinteavos(t.Caja.Ancho())+`" w:type="dxa"/>`, izq, der)
			e.vacio("")
		}
		orient := ""
		if h.Ancho > h.Alto {
			orient = ` w:orient="landscape"`
		}
		m := veinteavos(min(36, h.Ancho/10, h.Alto/10))
		seccion := `<w:sectPr><w:pgSz w:w="` + veinteavos(h.Ancho) + `" w:h="` + veinteavos(h.Alto) + `"` + orient + `/><w:pgMar w:top="` + m + `" w:right="` + m +
			`" w:bottom="` + m + `" w:left="` + m + `" w:header="0" w:footer="0" w:gutter="0"/></w:sectPr>`
		f := forma{linea: 1, exacta: true}
		if i+1 < len(e.d.Hojas) {
			f.seccion = seccion
		}
		e.abrir(&f, false)
		if dibujos.Len() > 0 {
			e.b.WriteString(`<w:r>` + dibujos.String() + `</w:r>`)
		}
		e.b.WriteString(`</w:p>`)
		if i+1 == len(e.d.Hojas) {
			e.b.WriteString(seccion)
		}
	}
}

// enCuadros junta los párrafos que van uno debajo de otro en la misma columna.
func enCuadros(ps []Pieza) [][]*puesta {
	var out [][]*puesta
	for _, p := range enSuRenglon(colocadas(ps)) {
		if n := len(out); n > 0 && vanJuntas(out[n-1], p) {
			out[n-1] = append(out[n-1], p)
			continue
		}
		out = append(out, []*puesta{p})
	}
	return out
}

func vanJuntas(c []*puesta, p *puesta) bool {
	a := c[len(c)-1]
	if a.Giro != 0 || p.Giro != 0 || p.Base <= a.ultima || a.Papel != p.Papel {
		return false
	}
	alto := altoNatural * max(p.letra().Tam, a.letra().Tam)
	return p.Base-a.ultima <= 2.5*alto && p.Base-a.ultima >= 0.6*p.letra().Tam && math.Abs(p.Columna[0]-a.Columna[0]) < 2 && math.Abs(p.Columna[1]-a.Columna[1]) < 2 &&
		p.Caja[0] < a.Columna[1] && p.Caja[2] > a.Columna[0]
}

// cuadro es un cuadro de texto con esos párrafos.
func (e *escritorDOCX) cuadro(ps []*puesta) string {
	caja := ps[0].Caja
	renglones := 0
	for _, p := range ps {
		caja = Caja{min(caja[0], p.Caja[0]), min(caja[1], p.Caja[1]), max(caja[2], p.Caja[2]), max(caja[3], p.Caja[3])}
		renglones += p.Renglones
	}
	giro := ps[0].Giro
	columna := [2]float64{caja[0], caja[2]}
	alto := caja.Alto()
	linea := func(p *puesta) float64 {
		if p.Interlineado > 0 {
			return p.Interlineado
		}
		return altoNatural * p.letra().Tam
	}
	if giro == 0 {
		caja[1] = ps[0].Base - baseEnSuLinea*linea(ps[0])
		ult := ps[len(ps)-1]
		alto = ult.ultima + (1-baseEnSuLinea)*linea(ult) - caja[1]
		// Un poco más ancho: con otra letra, un renglón que cabía justo no salta al siguiente.
		if ps[0].Alinear == Izquierda || renglones == len(ps) {
			columna[1] += 0.03 * (columna[1] - columna[0])
		}
	}
	cuerpo := e.b
	e.b = &strings.Builder{}
	var encima *puesta
	for _, p := range ps {
		f := e.formaDe(p, columna)
		f.linea, f.exacta = linea(p), true
		if giro != 0 {
			f = forma{alinear: p.Alinear, estilo: f.estilo}
		}
		if encima != nil { // hasta su renglón base desde el de encima
			f.antes = p.Base - encima.ultima - (1-baseEnSuLinea)*linea(encima) - baseEnSuLinea*linea(p)
			if f.antes < 0 {
				f.linea, f.antes = max(1, f.linea+f.antes/baseEnSuLinea), 0
			}
		}
		e.texto(p, f)
		encima = p
	}
	dentro := e.b.String()
	e.b = cuerpo
	ancho := columna[1] - columna[0]
	x, y := caja[0], caja[1]
	vert, rot := "horz", ""
	switch {
	case giro == 0:
	case math.Abs(giro-90) < 1:
		vert = "vert"
	case math.Abs(giro+90) < 1:
		vert = "vert270"
	default:
		ancho, alto = sinGirar(caja, giro)
		x, y = (caja[0]+caja[2]-ancho)/2, (caja[1]+caja[3]-alto)/2
		rot = ` rot="` + entero(math.Mod(giro+360, 360)*60000) + `"`
	}
	corta := "square"
	if renglones == len(ps) && giro != 0 || len(ps) == 1 && renglones == 1 && ps[0].Alinear == Izquierda && len(ps[0].tabs) == 0 && ps[0].Clase != Entrada {
		corta = "none"
	}
	return e.anclado(x, y, ancho, alto, ps[0].Cruzada(), e.nombre("Texto", ""),
		`<wps:wsp><wps:cNvSpPr txBox="1"/><wps:spPr><a:xfrm`+rot+`><a:off x="0" y="0"/><a:ext cx="`+emu(ancho)+`" cy="`+emu(alto)+`"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom><a:noFill/><a:ln><a:noFill/></a:ln></wps:spPr>`+
			`<wps:txbx><w:txbxContent>`+dentro+`</w:txbxContent></wps:txbx><wps:bodyPr vert="`+vert+`" wrap="`+corta+`" lIns="0" tIns="0" rIns="0" bIns="0" anchor="t"><a:noAutofit/></wps:bodyPr></wps:wsp>`)
}

// sinGirar es lo que mide derecho un renglón que, girado, ocupa esa caja.
func sinGirar(c Caja, grados float64) (ancho, alto float64) {
	s, k := math.Sincos(grados * math.Pi / 180)
	s, k = math.Abs(s), math.Abs(k)
	d := k*k - s*s
	if math.Abs(d) < 0.05 { // a 45 grados no se sabe: lo más ancho
		return math.Hypot(c.Ancho(), c.Alto()), min(c.Ancho(), c.Alto()) / 2
	}
	return max(1, (c.Ancho()*k-c.Alto()*s)/d), max(1, (c.Alto()*k-c.Ancho()*s)/d)
}

// suelta es una imagen o un recuadro en su sitio.
func (e *escritorDOCX) suelta(p *Pieza, detras bool) string {
	ancho, alto := max(p.Caja.Ancho(), 0.1), max(p.Caja.Alto(), 0.1)
	if p.Imagen != nil {
		nombre := e.nombre("Imagen", p.Alt)
		return e.anclaje(p.Caja[0], p.Caja[1], ancho, alto, detras, nombre, e.foto(p.Imagen, ancho, alto))
	}
	if p.Relleno == "" && p.Borde.Grosor == 0 {
		return ""
	}
	pinta := `<a:noFill/>`
	if p.Relleno != "" {
		pinta = `<a:solidFill><a:srgbClr val="` + p.Relleno + `"/></a:solidFill>`
	}
	linea := `<a:ln><a:noFill/></a:ln>`
	if p.Borde.Grosor > 0 {
		linea = `<a:ln w="` + emu(p.Borde.Grosor) + `"><a:solidFill><a:srgbClr val="` + cual(p.Borde.Color, "000000") + `"/></a:solidFill></a:ln>`
	}
	return e.anclado(p.Caja[0], p.Caja[1], ancho, alto, detras, e.nombre("Fondo", ""),
		`<wps:wsp><wps:cNvSpPr/><wps:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="`+emu(ancho)+`" cy="`+emu(alto)+`"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`+pinta+linea+`</wps:spPr><wps:bodyPr/></wps:wsp>`)
}

// anclado es una forma en su sitio. Las formas son de Word 2010: se dice en una alternativa.
func (e *escritorDOCX) anclado(x, y, ancho, alto float64, detras bool, nombre, forma string) string {
	const wps = "http://schemas.microsoft.com/office/word/2010/wordprocessingShape"
	return `<mc:AlternateContent><mc:Choice Requires="wps">` + e.anclaje(x, y, ancho, alto, detras, nombre, `<a:graphic><a:graphicData uri="`+wps+`">`+forma+`</a:graphicData></a:graphic>`) + `</mc:Choice></mc:AlternateContent>`
}

func (e *escritorDOCX) anclaje(x, y, ancho, alto float64, detras bool, nombre, dibujo string) string {
	d := "0"
	if detras {
		d = "1"
	}
	return `<w:drawing><wp:anchor distT="0" distB="0" distL="0" distR="0" simplePos="0" relativeHeight="` + strconv.Itoa(e.dibujos) + `" behindDoc="` + d + `" locked="0" layoutInCell="1" allowOverlap="1">` +
		`<wp:simplePos x="0" y="0"/><wp:positionH relativeFrom="page"><wp:posOffset>` + emu(x) + `</wp:posOffset></wp:positionH><wp:positionV relativeFrom="page"><wp:posOffset>` + emu(y) + `</wp:posOffset></wp:positionV>` +
		`<wp:extent cx="` + emu(ancho) + `" cy="` + emu(alto) + `"/><wp:effectExtent l="0" t="0" r="0" b="0"/><wp:wrapNone/>` + nombre + `<wp:cNvGraphicFramePr/>` + dibujo + `</wp:anchor></w:drawing>`
}
