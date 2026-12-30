// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"cmp"
	"encoding/json"
	"fmt"
	"image/color"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// La PORTADA de un documento, el gemelo de `canvas/portada.ts`: texto corriente en la primera página y un
// salto que dice que lo es. Los vectores son los de la web (docus-portadas.json).

const acentoDePortada = "#1e40af"

// enElTexto dice si un hijo del folio es de lo escrito: ni una capa, ni las notas, ni un encabezado o un pie.
func enElTexto(n *html.Node) bool {
	return n.Type != html.ElementNode || !capaDecorativa(n) && !esNotasAlPie(n) && regionDe(n) == ""
}

func (d *Documento) saltoDePortada() *html.Node {
	return d.capa(func(n *html.Node) bool { return tieneAtributo(n, model.AtributoPortada) })
}

// TienePortada dice si el documento lleva una.
func (d *Documento) TienePortada() bool { return d.saltoDePortada() != nil }

// acento es el color de sus títulos, que es el de su tema.
func (d *Documento) acento() string {
	hallado := ""
	var ir func(n *html.Node)
	ir = func(n *html.Node) {
		for h := n.FirstChild; h != nil && hallado == ""; h = h.NextSibling {
			if slices.Contains([]atom.Atom{atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6}, h.DataAtom) {
				if c, ok := colorCSS(declaracion(h, "color")); ok && c.A == 0xff {
					hallado = fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
					return
				}
			}
			ir(h)
		}
	}
	ir(d.raiz)
	return cmp.Or(hallado, acentoDePortada)
}

// quitarPortada quita lo de delante de su salto, y el salto.
func (d *Documento) quitarPortada(salto *html.Node) {
	for n := d.raiz.FirstChild; n != nil; {
		sig := n.NextSibling
		if enElTexto(n) {
			d.raiz.RemoveChild(n)
		}
		if n == salto {
			return
		}
		n = sig
	}
}

// PonerPortada pone la que dice el valor (`{"id":"banda","titulo":"…"}`), en lugar de la que hubiera; vacío,
// la quita. Devuelve dónde queda el cursor.
func (d *Documento) PonerPortada(valor string) (Lugar, bool) {
	antes := d.saltoDePortada()
	if valor == "" {
		if antes == nil {
			return Lugar{}, false
		}
		d.quitarPortada(antes)
		d.empezarPrimera(false)
		d.numerarPrimera(1)
		d.Asegurar()
		return d.primeroDelTexto(), true
	}
	var v map[string]string
	if json.Unmarshal([]byte(valor), &v) != nil {
		return Lugar{}, false
	}
	i := slices.IndexFunc(office.Portadas(), func(p office.Portada) bool { return p.ID == v["id"] })
	if i < 0 {
		return Lugar{}, false
	}
	if antes != nil {
		d.quitarPortada(antes)
	}
	acento := d.acento()
	huecos := map[string]string{"acento": acento, "tinta": "#ffffff"}
	if c, _ := colorCSS(acento); RazonDeContraste(c, color.NRGBA{R: 255, G: 255, B: 255, A: 255}) < 4.5 {
		huecos["tinta"] = "#0a0a0a"
	}
	for _, k := range office.TextosDePortada {
		huecos[k] = cmp.Or(strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(v[k]), "<br>")
	}
	hoja := d.SeccionesDeHoja()[0].Pagina
	cuerpoHTML := office.Portadas()[i].Escribir(huecos, float64(hoja.Alto-hoja.Margenes[0]-hoja.Margenes[2]))
	nodos, err := html.ParseFragment(strings.NewReader(cuerpoHTML+model.HTMLSaltoDePortada), cuerpo())
	if err != nil {
		return Lugar{}, false
	}
	en := d.raiz.FirstChild
	for en != nil && !enElTexto(en) {
		en = en.NextSibling
	}
	for _, n := range nodos {
		d.raiz.InsertBefore(n, en)
	}
	d.empezarPrimera(true)
	d.numerarPrimera(0)
	return d.primeroDelTexto(), true
}

// primeroDelTexto es el primer bloque con texto, sin contar encabezados ni pies.
func (d *Documento) primeroDelTexto() Lugar {
	for _, b := range d.Bloques() {
		if b.Tipo.EsTexto() && b.Region == "" {
			return b.Lugar
		}
	}
	return Lugar{}
}

// empezarPrimera deja la primera página del documento sin el encabezado ni el pie de las demás, o con ellos
// otra vez; si tiene escritos los suyos, se quedan.
func (d *Documento) empezarPrimera(distinta bool) {
	s := d.SeccionesDeHoja()[0]
	for c := range clases {
		if n := s.propias[c][dePrimera]; n != nil && !regionVacia(n) {
			return
		}
	}
	for c := range clases {
		n, primera := s.propias[c][corriente], s.propias[c][dePrimera]
		switch {
		case distinta && n != nil:
			ponerAtributo(n, "data-first-page-different", "")
		case !distinta && n != nil:
			quitarAtributo(n, "data-first-page-different")
		}
		if !distinta && primera != nil {
			d.raiz.RemoveChild(primera)
		}
	}
}

// numerarPrimera hace que el documento empiece a contar en el 0 o en el 1, si empezaba en el otro.
func (d *Documento) numerarPrimera(desde int) {
	s := d.SeccionesDeHoja()[0]
	cs := s.campos()
	if len(cs) == 0 {
		cs = camposDe(d.raiz)
	}
	if len(cs) == 0 {
		return
	}
	if f := LeerFormatoPagina(atributo(cs[0], "data-page-field")); f.Desde == 1-desde {
		f.Desde = desde
		d.Numerar(0, f.Valor())
	}
}
