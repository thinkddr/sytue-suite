// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Los cuadros de texto de Docus (div[data-marco]) en los ficheros. Su forma es la de docxMarco
// (import_docx_marcos.go), sale de su `style` y vuelve a él.

// xmarco es el cuadro en el que va un bloque. Los de uno mismo comparten el puntero: dos cuadros
// seguidos iguales son dos.
type xmarco struct {
	css string
	// suyo es, en el importador de .docx, que es un cuadro de Word con su borde o su fondo: no se junta con
	// el de antes por ser igual (juntarMarcos).
	suyo bool
}

// finDeMarco es dónde acaba el cuadro que empieza en blocks[i]: el primer bloque que no es suyo.
func finDeMarco(blocks []xblock, i int) int {
	j := i + 1
	for j < len(blocks) && blocks[j].marco == blocks[i].marco {
		j++
	}
	return j
}

// --- .docx ---
//
// En Word un marco es una propiedad de sus párrafos (framePr), así que su borde y su fondo también: van
// en el pBdr y el shd de cada uno, y Word junta los de los seguidos en una sola caja. El borde queda por
// fuera del texto, a lo que diga w:space, de modo que el ancho del marco es el de dentro del cuadro.

const (
	// bordeFinoDocx es el sz (octavos de punto) del borde del color del fondo que lleva el cuadro que solo
	// tiene fondo: sin borde, Word pega el color al texto. Uno de verdad mide 6 o más.
	bordeFinoDocx = 2
	pxFinoDocx    = bordeFinoDocx / 6.0
	espacioMax    = 31 // el tope de w:space en puntos (§17.3.4)
)

// espacioDocx es un relleno en px como w:space, que solo admite puntos enteros, y pxDeEspacio, su
// vuelta: el px entero del que sale. Solo pierden uno los 3, 7, 11… px, que no caben en puntos.
func espacioDocx(px float64) int { return min(int(math.Ceil(px*0.75-0.001)), espacioMax) }

func pxDeEspacio(pt float64) float64 { return math.Floor(pt/0.75 + 0.001) }

// adornado dice si el cuadro tiene borde o fondo.
func (m docxMarco) adornado() bool { return m.borde != "" || m.fondo != "" }

// canto es lo que ocupa cada lado del cuadro alrededor de su texto en un .docx, en px.
func (m docxMarco) canto() (c [4]float64) {
	if !m.adornado() {
		return c
	}
	grosor := pxFinoDocx
	if m.borde != "" {
		grosor = math.Max(2, math.Round(m.grosor()*6)) / 6
	}
	for i, px := range m.relleno {
		c[i] = pxDeEspacio(float64(espacioDocx(px))) + grosor
	}
	return c
}

// porDentro es el marco sin lo que lo adorna, con el ancho y el sitio de su texto.
func (m docxMarco) porDentro() docxMarco {
	c := m.canto()
	if m.ancho > 0 {
		m.ancho = math.Max(m.ancho-c[1]-c[3], 1)
	}
	switch {
	case m.centrado:
	case m.flota != "right":
		m.izq += c[3]
	case m.der > 0:
		m.der += c[1]
	}
	return m.desnudo()
}

// desnudo es el mismo cuadro sin borde, fondo ni relleno.
func (m docxMarco) desnudo() docxMarco {
	m.borde, m.fondo, m.relleno = "", "", [4]float64{}
	return m
}

// bordesDocx son los lados del cuadro como los lleva cada uno de sus párrafos, en el orden de CSS, y su
// sombreado.
func (m docxMarco) bordesDocx() (lados [4]string, fondo string) {
	if m.fondo != "" {
		fondo = `<w:shd w:val="clear" w:color="auto" w:fill="` + m.fondo + `"/>`
	}
	if !m.adornado() {
		return lados, fondo
	}
	for i, lado := range [4]string{"top", "right", "bottom", "left"} {
		x := `<w:` + lado + ` w:val="single" w:sz="` + strconv.Itoa(bordeFinoDocx) + `" w:space="0" w:color="` + m.fondo + `"/>`
		if m.borde != "" {
			x = bordeDocx(lado, m.borde)
		}
		lados[i] = conEspacio(x, m.relleno[i])
	}
	return lados, fondo
}

// conEspacio es un borde de Word con ese relleno, en px, hasta el texto.
func conEspacio(borde string, px float64) string {
	return strings.Replace(borde, `w:space="0"`, `w:space="`+strconv.Itoa(espacioDocx(px))+`"`, 1)
}

// aire es el relleno de un párrafo de Word, como en CSS: lo que separa del texto cada borde que lleva.
func (p *docxPPr) aire() string {
	var px [4]float64
	for i, l := range p.lados {
		if b := p.bordes[i]; b != nil && *b != "none" && l.espacio > 0 && l.espacio <= espacioMax {
			px[i] = pxDeEspacio(l.espacio)
		}
	}
	return pxAbreviado(px)
}

// bordeDeRelleno dice si un borde de Word solo está para separar el fondo del texto (bordeFinoDocx).
func (p *docxPPr) bordeDeRelleno(i int) bool {
	return p.shd != nil && *p.shd != "" && p.lados[i].sz <= bordeFinoDocx && p.lados[i].espacio > 0 &&
		strings.HasSuffix(strings.ToLower(*p.bordes[i]), "#"+strings.ToLower(*p.shd))
}

// marcoDeCeldas es el marco que llevan los párrafos de las tablas de un cuadro: el borde y el fondo son
// de los párrafos de fuera de ellas y, si no hay ninguno, no los lleva nadie.
func marcoDeCeldas(blocks []xblock, i int) string {
	de := i
	for de > 0 && blocks[de-1].marco == blocks[i].marco {
		de--
	}
	m := leerMarco(blocks[i].marco.css)
	if slices.ContainsFunc(blocks[de:finDeMarco(blocks, de)], func(b xblock) bool { return b.para != nil }) {
		return m.porDentro().css()
	}
	return m.desnudo().css()
}

// separaDocx es el párrafo que impide que Word haga uno de dos cuadros seguidos: el que lo lee sabe que
// no es del documento (xpara.separa).
const separaDocx = `<w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="20" w:lineRule="exact"/><w:rPr><w:sz w:val="2"/></w:rPr></w:pPr></w:p>`

// seFunden dice si Word haría uno de dos cuadros que van seguidos.
func seFunden(a, b *xmarco) bool {
	return a != nil && b != nil && a != b && framePrDocx(a.css, 0) == framePrDocx(b.css, 0)
}

// recuadroDocx es el borde y el sombreado de un párrafo que va en un marco, que pueden ser los de él.
type recuadroDocx struct {
	borde   string // "" si no son iguales los cuatro lados
	fino    bool   // de bordeFinoDocx o menos
	relleno [4]float64
	fondo   string
}

// recuadroDe es el de un párrafo con esas propiedades.
func recuadroDe(pp docxPPr) recuadroDocx {
	var r recuadroDocx
	if pp.shd != nil {
		r.fondo = *pp.shd
	}
	if !pp.encajado() || *pp.bordes[0] != *pp.bordes[1] || *pp.bordes[1] != *pp.bordes[2] || *pp.bordes[2] != *pp.bordes[3] {
		return r
	}
	r.borde, r.fino = *pp.bordes[0], true
	for i, l := range pp.lados {
		if l.espacio > 0 && l.espacio <= espacioMax {
			r.relleno[i] = pxDeEspacio(l.espacio)
		}
		r.fino = r.fino && l.sz <= bordeFinoDocx
	}
	return r
}

// encajado dice si el párrafo tiene borde por los cuatro lados.
func (p *docxPPr) encajado() bool {
	return !slices.ContainsFunc(p.bordes[:], func(b *string) bool { return b == nil || *b == "none" })
}

// subirRecuadros pasa a cada marco el borde y el fondo que comparten sus párrafos.
func subirRecuadros(blocks []xblock) {
	for i, b := range blocks {
		if b.marco == nil {
			continue
		}
		var ps []*xpara
		for _, otro := range blocks[i+1:] {
			if otro.raw == cerrarMarco.raw {
				break
			}
			if otro.para != nil {
				ps = append(ps, otro.para)
			}
		}
		if css := subirRecuadro(leerMarco(b.marco.css), ps); css != "" {
			blocks[i] = abrirMarco(css)
		}
	}
}

func subirRecuadro(m docxMarco, ps []*xpara) string {
	if len(ps) == 0 {
		return ""
	}
	r := recuadroComun(ps)
	if r.borde == "" && r.fondo == "" {
		return ""
	}
	m.fondo = r.fondo
	if r.borde != "" {
		m.relleno = r.relleno
		if !r.fino || r.fondo == "" || !strings.HasSuffix(r.borde, "#"+r.fondo) {
			m.borde = strings.ToLower(r.borde)
		}
		c := m.canto()
		if m.ancho > 0 {
			m.ancho += c[1] + c[3]
		}
		switch {
		case m.centrado:
		case m.flota != "right":
			m.izq -= c[3]
		case m.der > 0:
			m.der = math.Max(m.der-c[1], 0)
		}
	}
	for _, p := range ps {
		p.css = sinDeclaraciones(p.css, func(d [2]string) bool {
			return r.borde != "" && (strings.HasPrefix(d[0], "border") || d[0] == "padding") || d[0] == "background-color" && d[1] == "#"+cmp.Or(r.fondo, "-")
		})
	}
	return m.css()
}

// recuadroComun es el que comparten esos párrafos. Uno con su propio fondo no se lo quita al cuadro, que es
// el de los demás.
func recuadroComun(ps []*xpara) recuadroDocx {
	r := ps[0].recuadro
	cuantos := map[string]int{}
	for _, p := range ps {
		cuantos[p.recuadro.fondo]++
		if p.recuadro.borde != r.borde || p.recuadro.relleno != r.relleno {
			r.borde = ""
		}
	}
	r.fondo = ""
	for _, p := range ps {
		if cuantos[""] == 0 && cuantos[p.recuadro.fondo] > cuantos[r.fondo] {
			r.fondo = p.recuadro.fondo
		}
	}
	return r
}

func sinDeclaraciones(css string, sobra func([2]string) bool) string {
	var out docxCSS
	for _, d := range declaracionesCSS(css) {
		if !sobra(d) {
			out.add(d[0], d[1])
		}
	}
	return out.String()
}
