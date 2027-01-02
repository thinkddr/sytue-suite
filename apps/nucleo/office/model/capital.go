// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// La LETRA CAPITAL de un párrafo: la primera, a la altura de varios renglones, dentro del texto o en el
// margen. En el editor es un marco que flota delante del párrafo y que lo dice en
// `--sytue-capital: drop 3` (`canvas/capital.ts`), como el framePr con dropCap de Word (§17.3.1.11). En
// un .odt, la de dentro del texto es del propio párrafo (style:drop-cap, §17.9 de ODF 1.3).

// PropCapital es la propiedad que lleva el marco de una letra capital.
const PropCapital = "--sytue-capital"

// Los dos sitios de una letra capital.
const (
	CapitalEnTexto  = "drop"
	CapitalEnMargen = "margin"
)

// Entre estos dos están los renglones de una letra capital.
const (
	RenglonesMinCapital = 2
	RenglonesMaxCapital = 10
)

const (
	aireCapital   = 6.0 // lo que la separa del texto, en px
	altoMayuscula = 0.7 // en partes del cuerpo, en la letra de la suite
)

var (
	valorCapital   = regexp.MustCompile(`^(drop|margin) (\d{1,2})$`)
	inicialCapital = regexp.MustCompile(`^\s*([\p{P}\p{S}]*[\p{L}\p{N}]\p{M}*)`)
)

// Capital es cómo es una letra capital; el valor cero, ninguna.
type Capital struct {
	Modo      string
	Renglones int
}

// ComoCapital lee «drop 3» o «margin 3».
func ComoCapital(valor string) Capital {
	m := valorCapital.FindStringSubmatch(strings.TrimSpace(valor))
	if m == nil {
		return Capital{}
	}
	n, _ := strconv.Atoi(m[2])
	return Capital{Modo: m[1], Renglones: n}
}

func (c Capital) String() string {
	if c.Modo == "" {
		return ""
	}
	return c.Modo + " " + strconv.Itoa(c.Renglones)
}

// InicialCapital es lo que se lleva la letra capital de un texto, con la comilla o el signo que la abra,
// como Word, y lo que queda. false si no empieza por una.
func InicialCapital(texto string) (letra, resto string, ok bool) {
	m := inicialCapital.FindStringSubmatch(texto)
	if m == nil {
		return "", texto, false
	}
	return m[1], texto[len(m[0]):], true
}

// Medidas son lo que miden la letra y su caja, en puntos, en un párrafo de ese cuerpo y ese renglón en
// px: de lo alto de una mayúscula del primero a la base del último, y todos los que tapa, menos un px
// para no bajar también el siguiente.
func (c Capital) Medidas(cuerpo, renglon float64) (letra, caja float64) {
	n := float64(c.Renglones)
	letra = (n-1)*renglon/altoMayuscula + cuerpo
	return math.Round(letra*0.75*2) / 2, math.Round((n*renglon-1)*0.75*20) / 20
}

// anchoCapital es el de la caja de la del margen, en px: de sobra para esas letras de ese cuerpo.
func anchoCapital(letra float64, letras string) float64 {
	return math.Ceil(letra/0.75) * float64(max(utf8.RuneCountInString(letras), 1))
}

// CSS es el estilo de su marco, con esas letras de ese cuerpo en puntos.
func (c Capital) CSS(letra float64, letras string) string {
	aire := docxNum(aireCapital) + "px;"
	flota := "float:left;margin-right:" + aire
	if c.Modo == CapitalEnMargen {
		ancho := anchoCapital(letra, letras)
		flota = "float:left;width:" + docxNum(ancho) + "px;margin-left:-" + docxNum(ancho+aireCapital) + "px;margin-right:" + aire
	}
	return flota + PropCapital + ":" + c.String() + ";"
}

// --- .docx ---

// bajadaCapital es lo que hay que bajar la letra en Word, en puntos, para que quede como en el editor. En
// un renglón exacto, Word apoya el texto a cuatro quintos de su alto, y CSS lo deja en medio.
func bajadaCapital(letra, caja float64) float64 {
	return -math.Round((altoMayuscula/2*letra-0.3*caja)*2) / 2
}

// cajaCapital es el alto de la caja de una letra capital, en puntos; 0 si no lo dice.
func cajaCapital(css string) float64 {
	v, _ := valorCSS(leerCSS(css), "line-height")
	pt, _ := ptDeCSS(v, 0)
	return pt
}

// bajarCapital les pone esa bajada a los tramos de la letra de un párrafo que va en su marco.
func (p *xpara) bajarCapital() {
	caja := cajaCapital(p.css)
	if p.marco == "" || caja <= 0 || leerMarco(p.marco).capital == (Capital{}) {
		return
	}
	p.runs = slices.Clone(p.runs)
	for i := range p.runs {
		if r := &p.runs[i]; r.posicion == 0 && r.vert == "" {
			r.posicion = bajadaCapital(cmp.Or(r.tamPt, r.conCSS(p.css, false).tamPt), caja)
		}
	}
}

// deCapital acaba el marco de una letra capital recién leída: la del margen no dice lo que mide, y la
// bajada de bajarCapital no es del documento.
func (p *xpara) deCapital() {
	m := leerMarco(p.marco)
	if m.capital == (Capital{}) {
		return
	}
	letra, caja := 0.0, cajaCapital(p.css)
	for i := range p.runs {
		ds := leerCSS(p.runs[i].css)
		v, _ := valorCSS(ds, "font-size")
		if v == "" {
			v, _ = valorCSS(leerCSS(p.css), "font-size")
		}
		pt, _ := ptDeCSS(v, 12)
		letra = max(letra, pt)
		if v, ok := valorCSS(ds, "vertical-align"); ok && v == docxNum(bajadaCapital(pt, caja))+"pt" {
			p.runs[i].css = escribirCSS(slices.DeleteFunc(ds, func(d DeclaracionCSS) bool { return d[0] == "vertical-align" }))
		}
	}
	if m.capital.Modo == CapitalEnMargen && letra > 0 {
		m.ancho = anchoCapital(letra, p.plain())
		m.izq = -(m.ancho + m.der)
		p.marco = m.css()
		p.align = cmp.Or(p.align, "right")
	}
}

// --- .odt ---

// nombreCapitalODF es el del marco de una letra capital del margen, que en ODF no hay: «Capital margin 3 1».
const nombreCapitalODF = "Capital "

// conCapitales devuelve al párrafo su letra capital, si es de las de dentro del texto: en un .odt es suya.
func conCapitales(blocks []xblock) []xblock {
	out := blocks[:0:0]
	for i := 0; i < len(blocks); i++ {
		b := blocks[i]
		if b.marco != nil && b.para != nil && i+1 < len(blocks) && finDeMarco(blocks, i) == i+1 && blocks[i+1].para != nil && blocks[i+1].marco == nil {
			if c := leerMarco(b.marco.css).capital; c.Modo == CapitalEnTexto {
				p := *blocks[i+1].para
				letra := slices.Clone(b.para.runs)
				for k := range letra {
					letra[k].tamPt, letra[k].tam = 0, 0
				}
				p.css = conDeclaracion(p.css, PropCapital, c.String()+" "+strconv.Itoa(utf8.RuneCountInString(b.para.plain())))
				p.runs = append(letra, p.runs...)
				b, i = blocks[i+1], i+1
				b.para = &p
			}
		}
		out = append(out, b)
	}
	return out
}

// capitalODF es el style:drop-cap de un párrafo de conCapitales.
func capitalODF(css string) string {
	v, _ := valorCSS(leerCSS(css), PropCapital)
	c := strings.Fields(v)
	if len(c) != 3 {
		return ""
	}
	return `<style:drop-cap style:lines="` + c[1] + `" style:length="` + c[2] + `" style:distance="` + ptPx(aireCapital) + `"/>`
}

// odfCapital es un style:drop-cap.
type odfCapital struct {
	Renglones string `xml:"lines,attr"`
	Letras    string `xml:"length,attr"`
}

// capital es la del estilo de un párrafo, o de los que tiene encima, y las letras que coge.
func (p odfPropios) capital(nombre string) (Capital, int) {
	s := p.auto("paragraph", nombre)
	if s == nil {
		s = p.comun[nombre]
	}
	for range len(p.orden) + 2 {
		if s == nil {
			break
		}
		if q := s.Parrafo.Capital; q != nil {
			n := min(atoiDefault(q.Renglones, 0), RenglonesMaxCapital)
			letras := atoiDefault(q.Letras, 1) // «word», la primera palabra, se queda en su letra
			if n < RenglonesMinCapital || letras < 1 {
				break
			}
			return Capital{CapitalEnTexto, n}, letras
		}
		s = p.comun[s.Padre]
	}
	return Capital{}, 0
}

// letraYRenglon son el cuerpo y el renglón de un párrafo que empieza por ese tramo, en px.
func letraYRenglon(parrafo, tramo string) (cuerpo, renglon float64) {
	de := func(css, prop string) string { v, _ := valorCSS(leerCSS(css), prop); return v }
	cuerpo, ok := pxDeCSS(cmp.Or(de(tramo, "font-size"), de(parrafo, "font-size")), 12)
	if !ok || cuerpo <= 0 {
		cuerpo = 16
	}
	v := de(parrafo, "line-height")
	if veces, err := strconv.ParseFloat(v, 64); err == nil {
		return cuerpo, veces * cuerpo
	}
	if px, ok := pxDeCSS(v, cuerpo*0.75); ok {
		return cuerpo, px
	}
	return cuerpo, 1.5 * cuerpo
}

// partirCapital saca la letra capital de un párrafo recién leído a su marco, como en el editor.
func partirCapital(p *xpara, c Capital, letras int) []xblock {
	if c == (Capital{}) || p.style != "" || p.list != "" {
		return nil
	}
	k := slices.IndexFunc(p.runs, func(r xrun) bool { return r.text != "" || r.raw != "" || r.brk || r.image != nil })
	if k < 0 || p.runs[k].raw != "" || p.runs[k].text == "" || p.runs[k].eq != "" || p.runs[k].field != "" {
		return nil
	}
	letra, resto, ok := InicialCapital(p.runs[k].text)
	if n := []rune(p.runs[k].text); letras > utf8.RuneCountInString(letra) && letras <= len(n) {
		letra, resto = string(n[:letras]), string(n[letras:])
	}
	if !ok {
		return nil
	}
	pt, caja := c.Medidas(letraYRenglon(p.css, p.runs[k].css))
	suya := p.runs[k]
	suya.text = letra
	suya.css = escribirCSS(slices.DeleteFunc(leerCSS(suya.css), func(d DeclaracionCSS) bool { return d[0] == "font-size" }))
	marco := xpara{runs: []xrun{suya}, css: "font-size:" + docxNum(pt) + "pt;line-height:" + docxNum(caja) + "pt"}
	p.runs = slices.Clone(p.runs[k:])
	if p.runs[0].text = resto; resto == "" {
		p.runs = p.runs[1:]
	}
	return []xblock{abrirMarco(c.CSS(pt, letra)), {para: &marco}, cerrarMarco}
}
