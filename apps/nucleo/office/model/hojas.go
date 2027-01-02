// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Las HOJAS de un documento de Docus: sus secciones con papel, encabezados y numeración propios (las
// de Word, §17.6; las protegidas son otra cosa, proteccion_secciones.go). La primera es la de la capa
// `data-sytue-page`; las demás las abre una marca vacía, hija directa del cuerpo:
//
//	<div data-sytue-hoja="pagina|impar|par" data-width data-height data-margins data-desde data-lineas></div>
//
// y lo que la sigue, hasta la siguiente, es suyo: también sus encabezados y sus pies, que pueden ser
// tres de cada (`data-doc-header`, `="first"` y `="even"`). En el modelo la marca es un xblock con
// `hoja`, el número de la que empieza en ella.

const (
	atrHoja       = "data-sytue-hoja"
	atrDesde      = "data-desde"
	atrLineas     = "data-lineas"
	atrEncabezado = "data-doc-header"
	atrPie        = "data-doc-footer"
	atrDistinta   = "data-first-page-different"
	maxDesde      = 9999
)

// Las clases de región y sus variantes, por su sitio en xhoja.regiones.
const (
	clEncabezado = iota
	clPie
)

const (
	varNormal = iota
	varPrimera
	varPares
)

// valorVariante es lo que dice el atributo de una región de cada variante.
var valorVariante = [...]string{varNormal: "", varPrimera: "first", varPares: "even"}

// Los tipos de salto con los que empieza una hoja.
const (
	saltoPagina = "pagina"
	saltoImpar  = "impar"
	saltoPar    = "par"
)

// xhoja es una sección con su papel.
type xhoja struct {
	salto  string   // cómo empieza; "" es la primera del documento
	pagina *xpagina // nil en la primera, si el documento no dice la suya: la de paginaSerie
	desde  int      // en qué número vuelve a empezar la numeración; -1, sigue la de la anterior
	// regiones son las suyas, por clase y variante; nil es que usa la de la hoja anterior.
	regiones [2][3]*xpara
	// distinta es, por clase, que su primera página lleva la de varPrimera, o ninguna.
	distinta [2]bool
}

// paginaSerie es la página de un documento que no dice la suya: la del editor (A4 y 96 px).
func paginaSerie() *xpagina {
	return &xpagina{ancho: 794, alto: 1123, margenes: [4]float64{96, 96, 96, 96}}
}

// papel es su página, siempre.
func (h *xhoja) papel() *xpagina {
	if h.pagina == nil {
		return paginaSerie()
	}
	return h.pagina
}

// leerHoja lee la marca que abre una hoja.
func leerHoja(n *html.Node) xhoja {
	h := xhoja{salto: saltoPagina, pagina: leerPagina(n), desde: -1}
	h.pagina.color = "" // el del papel es de todo el documento
	if s := attr(n, atrHoja); s == saltoImpar || s == saltoPar {
		h.salto = s
	}
	if d, err := strconv.Atoi(strings.TrimSpace(attr(n, atrDesde))); err == nil && d >= 0 && d <= maxDesde {
		h.desde = d
	}
	return h
}

// regionDeNodo dice qué región es un <div>: su clase y su variante. Una variante que no se conoce es la
// normal.
func regionDeNodo(n *html.Node) (clase, variante int, ok bool) {
	if n.DataAtom != atom.Div {
		return 0, 0, false
	}
	clave := atrEncabezado
	if !hasAttr(n, clave) {
		clase, clave = clPie, atrPie
		if !hasAttr(n, clave) {
			return 0, 0, false
		}
	}
	return clase, max(varNormal, slices.Index(valorVariante[:], attr(n, clave))), true
}

// heredada es la región de esa clase y esa variante que le toca a la hoja k: la suya o, si no la tiene,
// la de la anterior más cercana. nil si no hay ninguna.
func (d *xdoc) heredada(k, clase, variante int) *xpara {
	for ; k >= 0; k-- {
		if r := d.hojas[k].regiones[clase][variante]; r != nil {
			return r
		}
	}
	return nil
}

// regionDe es la región que sale en una página de la hoja k: en la primera o en otra, y en una par o en
// una impar. nil si no sale ninguna. La de las pares, donde no la hay, es la normal.
func (d *xdoc) regionDe(k, clase int, primera, par bool) *xpara {
	if primera && d.hojas[k].distinta[clase] {
		return d.heredada(k, clase, varPrimera)
	}
	if par {
		if r := d.heredada(k, clase, varPares); r != nil {
			return r
		}
	}
	return d.heredada(k, clase, varNormal)
}

// numeroDe es el formato y el comienzo del número de página de la hoja k: lo del primer campo de las
// regiones que le valen. El comienzo solo cuenta en la primera; en las demás lo dice su marca.
func (d *xdoc) numeroDe(k int) numeracion.Pagina {
	for clase := range d.hojas[k].regiones {
		for variante := range valorVariante {
			if variante == varPrimera && !d.hojas[k].distinta[clase] {
				continue
			}
			r := d.heredada(k, clase, variante)
			if r == nil {
				continue
			}
			if i := slices.IndexFunc(r.runs, func(x xrun) bool { return x.field == "PAGE" }); i >= 0 {
				return numeracion.LeerPagina(r.runs[i].pagina)
			}
		}
	}
	return numeracion.PaginaCorriente
}

// comienzoDe es el número con el que empieza la hoja k; -1 si sigue la cuenta de la anterior. El de la
// primera lo dice su campo, y el uno, que es el de siempre, no se escribe si el formato también lo es.
func (d *xdoc) comienzoDe(k int) int {
	if k > 0 {
		return d.hojas[k].desde
	}
	if n := d.numeroDe(0); n.Valor() != "" {
		return n.Desde
	}
	return -1
}

// conPares dice si alguna hoja tiene región para las páginas pares.
func (d *xdoc) conPares() bool {
	return slices.ContainsFunc(d.hojas, func(h xhoja) bool {
		return h.regiones[clEncabezado][varPares] != nil || h.regiones[clPie][varPares] != nil
	})
}

// conRegiones dice si tiene algún encabezado o algún pie.
func (d *xdoc) conRegiones() bool {
	return slices.ContainsFunc(d.hojas, func(h xhoja) bool { return h.regiones != [2][3]*xpara{} })
}

// hoja es la que se está leyendo.
func (b *rtBuilder) hoja() *xhoja {
	if len(b.hojas) == 0 {
		b.hojas = []xhoja{{desde: -1}}
	}
	return &b.hojas[len(b.hojas)-1]
}

// abrirHoja lee una marca de sección, si n lo es. Dentro de otro elemento no abre nada, y tampoco es
// texto.
func (b *rtBuilder) abrirHoja(n *html.Node) bool {
	if !hasAttr(n, atrHoja) {
		return false
	}
	if n.Parent != nil {
		return true
	}
	b.flush()
	b.hoja() // la de antes de la primera marca, si no se había dicho nada
	b.hojas = append(b.hojas, leerHoja(n))
	b.blocks = append(b.blocks, xblock{hoja: len(b.hojas) - 1})
	return true
}

// paraLeer deja las regiones de un documento como las quiere quien lo lee seguido y no por páginas (el
// texto, Markdown, HTML y el PDF corriente): un encabezado y un pie, los normales primeros. Con varias
// hojas, el pie va escrito delante del texto: aquí, al final. ok es que ha cambiado algo.
func paraLeer(nodos []*html.Node) (out []*html.Node, ok bool) {
	varias := slices.ContainsFunc(nodos, func(n *html.Node) bool { return hasAttr(n, atrHoja) })
	var vistas [2]bool
	var pie *html.Node
	for _, n := range nodos {
		clase, variante, region := regionDeNodo(n)
		switch {
		case !region || !varias && variante == varNormal:
			out = append(out, n)
		case variante != varNormal || vistas[clase]:
			ok = true
		case clase == clPie:
			vistas[clase], ok, pie = true, true, n
		default:
			vistas[clase] = true
			out = append(out, n)
		}
	}
	if pie != nil {
		i := len(out)
		if notas := slices.IndexFunc(out, func(n *html.Node) bool { return hasAttr(n, "data-footnotes") }); notas >= 0 {
			i = notas
		}
		out = slices.Insert(out, i, pie)
	}
	return out, ok
}

// htmlParaLeer es paraLeer sobre el HTML; el que no tiene nada que cambiar sale tal cual.
func htmlParaLeer(fragment string) string {
	if !strings.Contains(fragment, atrHoja) && !strings.Contains(fragment, atrEncabezado) && !strings.Contains(fragment, atrPie) {
		return fragment
	}
	nodos, err := html.ParseFragment(strings.NewReader(fragment), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return fragment
	}
	nodos, ok := paraLeer(nodos)
	if !ok {
		return fragment
	}
	var b strings.Builder
	for _, n := range nodos {
		_ = html.Render(&b, n) // un strings.Builder no falla
	}
	return b.String()
}
