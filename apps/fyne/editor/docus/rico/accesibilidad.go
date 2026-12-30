// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// El comprobador de accesibilidad de Docus: el gemelo de `accesibilidad.ts`, con los mismos
// vectores. Mira el HTML del folio y los colores ESCRITOS en él, no los del tema.

// TipoDeHallazgo es lo que se puede mejorar.
type TipoDeHallazgo string

// Los seis, con el nombre de su clave de traducción.
const (
	SinAlternativa   TipoDeHallazgo = "sinAlternativa"   // una imagen sin texto alternativo
	SaltoDeNivel     TipoDeHallazgo = "saltoDeNivel"     // un título que se salta un nivel
	TituloVacio      TipoDeHallazgo = "tituloVacio"      // una parada muda en el esquema
	TablaSinCabecera TipoDeHallazgo = "tablaSinCabecera" // la primera fila no es de cabecera
	EnlaceSinTexto   TipoDeHallazgo = "enlaceSinTexto"   // un enlace que no dice nada
	Contraste        TipoDeHallazgo = "contraste"        // no llega a 4,5:1 (3:1 si es grande)
)

// Hallazgo es una fila del comprobador. Texto es con lo que se reconoce.
type Hallazgo struct {
	Tipo  TipoDeHallazgo
	Texto string
	nodo  *html.Node
}

var reRGBLibre = expresion.Perezosa(`^rgba?\(\s*(\d+)[\s,]+(\d+)[\s,]+(\d+)(?:[\s,/]+([\d.]+))?\s*\)$`)

// ColorEscrito es el color opaco de una declaración.
func ColorEscrito(v string) (color.NRGBA, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if m := reRGBLibre.FindStringSubmatch(v); len(m) == 5 && m[4] == "" {
		v = "rgb(" + m[1] + "," + m[2] + "," + m[3] + ")"
	}
	c, ok := colorCSS(v)
	return c, ok && c.A == 0xff
}

// Luminancia es la relativa de WCAG, de 0 a 1.
func Luminancia(c color.NRGBA) float64 {
	canal := func(x uint8) float64 {
		v := float64(x) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*canal(c.R) + 0.7152*canal(c.G) + 0.0722*canal(c.B)
}

// RazonDeContraste es el contraste de WCAG 2.x entre dos colores, de 1 a 21.
func RazonDeContraste(a, b color.NRGBA) float64 {
	x, y := Luminancia(a), Luminancia(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// fueraDeRevision dice si n no es texto del autor: las capas de la página, el índice y los
// bloques atómicos.
func fueraDeRevision(n *html.Node) bool {
	return capaDecorativa(n) || n.DataAtom == atom.Script || n.DataAtom == atom.Style || n.Data == "svg" ||
		n.DataAtom == atom.Nav && tieneAtributo(n, "data-toc") || tieneAtributo(n, "data-embed")
}

// muestraDe es el texto como se reconoce en la lista: en una línea y sin pasarse.
func muestraDe(n *html.Node) string {
	var b strings.Builder
	var ir func(n *html.Node, prof int)
	ir = func(n *html.Node, prof int) {
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)
			return
		case n.Type != html.ElementNode || invisibles[n.DataAtom] || prof > profundidadMax:
			return
		}
		corta := deBloque[n.DataAtom] || n.DataAtom == atom.Br
		if corta {
			b.WriteByte('\n')
		}
		for h := n.FirstChild; h != nil; h = h.NextSibling {
			ir(h, prof+1)
		}
		if corta {
			b.WriteByte('\n')
		}
	}
	ir(n, 0)
	s := strings.Join(strings.Fields(b.String()), " ")
	if r := []rune(s); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}

var rePuntos = expresion.Perezosa(`^([\d.]+)(pt|px)$`)

// esGrande es «grande» para WCAG: 18 pt, o 14 pt en negrita. Los títulos 1 y 2 ya lo son.
func esGrande(n *html.Node) bool {
	talla, negrita, conPeso := 0.0, false, false
	pesa := func(v bool) {
		if !conPeso {
			negrita, conPeso = v, true
		}
	}
	for ; n != nil && n.DataAtom != atom.Body; n = n.Parent {
		if m := rePuntos.FindStringSubmatch(declaracion(n, "font-size")); m != nil && talla == 0 {
			talla, _ = strconv.ParseFloat(m[1], 64)
			if m[2] == "px" {
				talla *= 0.75
			}
		}
		if p := declaracion(n, "font-weight"); p != "" {
			pesa(slices.Contains([]string{"bold", "600", "700", "800", "900"}, p))
		}
		if n.DataAtom == atom.B || n.DataAtom == atom.Strong || n.DataAtom == atom.Th {
			pesa(true)
		}
		if v := nivelDe(n); v == 1 || v == 2 {
			if talla == 0 {
				talla = 18
			}
		}
		if v := nivelDe(n); v >= 1 && v <= 3 {
			pesa(true)
		}
	}
	return talla >= 18 || talla >= 14 && negrita
}

// atomosContraste son los bloques por los que se agrupa el aviso de contraste.
var atomosContraste = append([]atom.Atom{atom.P, atom.Li, atom.Td, atom.Th, atom.Blockquote, atom.Div}, atomosTitulo...)

// RevisarAccesibilidad es todo lo que se puede mejorar, en el orden del documento.
func (d *Documento) RevisarAccesibilidad() []Hallazgo {
	r := revisorAcceso{}
	if p := d.capa(esPaginaDoc); p != nil {
		r.papel, r.conPapel = ColorEscrito(atributo(p, "data-color"))
	}
	var ir func(n *html.Node, prof int)
	ir = func(n *html.Node, prof int) {
		for h := n.FirstChild; h != nil && prof <= profundidadMax; h = h.NextSibling {
			switch {
			case h.Type == html.TextNode:
				r.texto(h)
			case h.Type == html.ElementNode && !fueraDeRevision(h):
				r.elemento(h)
				ir(h, prof+1)
			}
		}
	}
	ir(d.raiz, 0)
	return r.out
}

type revisorAcceso struct {
	out      []Hallazgo
	nivel    int
	papel    color.NRGBA
	conPapel bool
	avisado  *html.Node // un aviso de contraste por bloque, no por palabra
}

func (r *revisorAcceso) apuntar(t TipoDeHallazgo, n *html.Node, texto string) {
	r.out = append(r.out, Hallazgo{Tipo: t, Texto: texto, nodo: n})
}

func (r *revisorAcceso) elemento(n *html.Node) {
	imagen := func(conAlt bool) bool {
		return slices.ContainsFunc(elementosDe(n, atom.Img), func(i *html.Node) bool { return !conAlt || atributo(i, "alt") != "" })
	}
	switch {
	case n.DataAtom == atom.Img:
		if strings.TrimSpace(atributo(n, "alt")) == "" && atributo(n, "role") != "presentation" {
			r.apuntar(SinAlternativa, n, "")
		}
	case nivelDe(n) > 0:
		texto := muestraDe(n)
		if texto == "" && !imagen(false) {
			r.apuntar(TituloVacio, n, "")
			return
		}
		// El primer título puede ser de cualquier nivel: el del documento no es suyo.
		if r.nivel > 0 && nivelDe(n) > r.nivel+1 {
			r.apuntar(SaltoDeNivel, n, texto)
		}
		r.nivel = nivelDe(n)
	case n.DataAtom == atom.Table:
		// Una tabla de una fila maqueta, no tabula.
		if fs := filasDe(n); len(fs) > 1 && len(celdasDe(fs[0])) > 0 && !filaDeCabecera(fs[0]) {
			r.apuntar(TablaSinCabecera, n, muestraDe(fs[0]))
		}
	case n.DataAtom == atom.A && tieneAtributo(n, "href"):
		if muestraDe(n) == "" && !imagen(true) {
			r.apuntar(EnlaceSinTexto, n, atributo(n, "href"))
		}
	}
}

func (r *revisorAcceso) texto(t *html.Node) {
	el := t.Parent
	if strings.TrimSpace(t.Data) == "" || el == nil {
		return
	}
	bloque := subirA(el, atomosContraste...)
	if bloque == nil {
		bloque = el
	}
	if bloque == r.avisado {
		return
	}
	var tinta, fondo color.NRGBA
	conTinta, conFondo := false, false
	trazo := "" // el contorno de la letra: una hueca se lee por él
	for n := el; n != nil && n.DataAtom != atom.Body; n = n.Parent {
		if !conTinta {
			if tinta, conTinta = ColorEscrito(declaracion(n, "color")); !conTinta {
				tinta, conTinta = ColorEscrito(atributo(n, "color"))
			}
		}
		if !conFondo {
			fondo, conFondo = ColorEscrito(declaracion(n, "background-color"))
		}
		trazo = cmp.Or(trazo, declaracion(n, efectos.PropContorno))
	}
	// Sin ningún color escrito no hay nada que haya decidido quien escribe.
	if !conTinta && !conFondo && !r.conPapel {
		return
	}
	if !conTinta {
		tinta = Tinta
	}
	if !conFondo {
		if fondo = Papel; r.conPapel {
			fondo = r.papel
		}
	}
	minimo := 4.5
	if esGrande(el) {
		minimo = 3
	}
	razon := RazonDeContraste(tinta, fondo)
	if c, _ := efectos.LeerContorno(trazo); c.Color != "" {
		borde, _ := ColorEscrito("#" + c.Color)
		razon = max(razon, RazonDeContraste(borde, fondo))
	}
	if razon < minimo {
		r.avisado = bloque
		r.apuntar(Contraste, bloque, muestraDe(bloque))
	}
}

// Lugar es el bloque de texto del hallazgo, y si es una imagen, su sitio en él.
func (h Hallazgo) Lugar(d *Documento) (l Lugar, pos int, ok bool) {
	for _, b := range d.Bloques() {
		pos = 0
		for _, t := range b.Tramos {
			if t.nodo == h.nodo && h.nodo.DataAtom == atom.Img {
				return b.Lugar, pos, true
			}
			if slices.Contains(t.cadena, h.nodo) {
				return b.Lugar, pos, true
			}
			if pos += len([]rune(t.Texto)); t.Salto || t.Objeto != "" {
				pos++
			}
		}
	}
	l, ok = d.primeroDesde(h.nodo)
	return l, 0, ok
}
