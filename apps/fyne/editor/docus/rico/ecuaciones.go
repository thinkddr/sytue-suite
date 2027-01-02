// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strings"
	"sync"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Las ECUACIONES del documento (`ecuaciones.ts`): un `<span>` de una pieza con su LaTeX, y dentro cómo
// se lee. Ocupa UNA runa; la maqueta y la pinta `apps/nucleo/office/ecuacion`.

// Ecuacion es una, ya compuesta. No se cambia: la comparten todas las que dicen lo mismo.
type Ecuacion struct {
	Latex  string
	Aparte bool
	Caja   *ecuacion.Caja // en em
	Lineal string         // cómo se lee
}

func esEcuacion(n *html.Node) bool {
	return n != nil && n.DataAtom == atom.Span && n.Namespace == "" && tieneAtributo(n, ecuacion.Atributo)
}

// compuestas guarda las ya compuestas: los bloques se releen en cada tecla.
var compuestas = struct {
	mu sync.Mutex
	m  map[string]*Ecuacion
}{m: map[string]*Ecuacion{}}

// Componer lee y maqueta una ecuación. Una vacía es un hueco por rellenar.
func Componer(latex string, aparte bool) *Ecuacion {
	clave := latex
	if aparte {
		clave = "\x00" + latex
	}
	compuestas.mu.Lock()
	defer compuestas.mu.Unlock()
	if e := compuestas.m[clave]; e != nil {
		return e
	}
	n, _ := ecuacion.Leer(latex)
	e := &Ecuacion{Latex: latex, Aparte: aparte, Lineal: n.Lineal()}
	if strings.TrimSpace(latex) == "" {
		n, _ = ecuacion.Leer(ecuacion.Hueco)
	}
	e.Caja = n.Maquetar(aparte)
	if len(compuestas.m) > 512 {
		compuestas.m = map[string]*Ecuacion{}
	}
	compuestas.m[clave] = e
	return e
}

func ecuacionDe(n *html.Node) *Ecuacion {
	return Componer(atributo(n, ecuacion.Atributo), atributo(n, ecuacion.AtributoAparte) == ecuacion.AparteSi)
}

// TextoLeido es el texto entre dos runas del bloque con cada ecuación como se lee; de los demás
// objetos no queda nada.
func (b Bloque) TextoLeido(desde, hasta int) string {
	var s strings.Builder
	p := 0
	pon := func(texto string, runas int) {
		if p >= desde && p < hasta {
			s.WriteString(texto)
		}
		p += runas
	}
	for _, t := range b.Tramos {
		if t.Salto {
			pon("\n", 1)
		}
		if t.Ecuacion != nil {
			pon(t.Ecuacion.Lineal, 1)
		} else if t.Objeto != "" {
			pon("", 1)
		}
		for _, r := range t.Texto {
			pon(string(r), 1)
		}
	}
	return s.String()
}

// nodoEcuacion es el `<span>` de una, como lo escribe `ecuacionHtml`.
func nodoEcuacion(latex string, aparte bool) *html.Node {
	span := elemento("span", html.Attribute{Key: ecuacion.Atributo, Val: latex})
	if aparte {
		span.Attr = append(span.Attr, html.Attribute{Key: ecuacion.AtributoAparte, Val: ecuacion.AparteSi})
	}
	span.Attr = append(span.Attr, html.Attribute{Key: "contenteditable", Val: "false"})
	span.AppendChild(&html.Node{Type: html.TextNode, Data: Componer(latex, aparte).Lineal})
	return span
}

// InsertarEcuacion pone una en pos, en la línea.
func (e *Edicion) InsertarEcuacion(pos int, latex string, aparte bool) {
	e.insertarFicha(pos, nodoEcuacion(latex, aparte))
}

// InsertarEcuacionRastreada es InsertarEcuacion como un cambio de a. Con vieja, la que ocupa la runa de
// justo antes, lleva su color y su cuerpo.
func (e *Edicion) InsertarEcuacionRastreada(pos int, latex string, aparte, vieja bool, a Autor, ts int64) {
	n := nodoEcuacion(latex, aparte)
	if vieja && pos > 0 {
		if css := atributo(e.objeto(pos-1), "style"); css != "" {
			ponerAtributo(n, "style", css)
		}
	}
	marcaEntera(n, "ins", a, ts)
	e.insertarFicha(pos, n)
}

// CambiarEcuacion le da a la que ocupa la runa pos otro LaTeX y otro sitio; su color y su cuerpo se
// quedan.
func (e *Edicion) CambiarEcuacion(pos int, latex string, aparte bool) {
	n := e.objeto(pos)
	if !esEcuacion(n) {
		return
	}
	nueva := nodoEcuacion(latex, aparte)
	for _, a := range n.Attr {
		if a.Key == "style" || a.Key != model.AtributoTrackAntes && atributoDeMarca(n, a, nil) {
			nueva.Attr = append(nueva.Attr, a)
		}
	}
	n.Attr = nueva.Attr
	ponerTexto(n, Componer(latex, aparte).Lineal)
	e.reescribir()
}

// AislarEcuacion deja la que ocupa la runa pos del bloque i sola en su párrafo, centrado: lo de delante
// y lo de detrás, en los suyos (`aislar` de canvas/ecuaciones.ts). Devuelve el lugar del párrafo de la
// ecuación. En una lista, en una celda o en una región se queda donde está: false.
func (d *Documento) AislarEcuacion(bloques []Bloque, i, pos int) (Lugar, bool) {
	b := bloques[i]
	e := b.Editar()
	n := e.objeto(pos)
	if !esEcuacion(n) || b.Celda != nil || b.Region != "" || b.Marca != "" || !e.cubre() || b.cont.DataAtom == atom.Li {
		return Lugar{}, false
	}
	suya := clonar(n) // con lo que la envuelve, que puede darle el color
	for _, fuera := range slices.Backward(e.sinObjeto(pos)) {
		w := &html.Node{Type: fuera.Type, Data: fuera.Data, DataAtom: fuera.DataAtom, Attr: slices.Clone(fuera.Attr)}
		w.AppendChild(suya)
		suya = w
	}
	p := elemento("p", html.Attribute{Key: "style", Val: "text-align: center;"})
	p.AppendChild(suya)
	var s strings.Builder
	if html.Render(&s, p) != nil {
		return Lugar{}, false
	}
	if pos == e.Largo()-1 && (i+1 == len(bloques) || bloques[i+1].Region != "") {
		s.WriteString("<p><br></p>") // dónde seguir escribiendo
	}
	e.Sustituir(pos, pos+1, "")
	return d.InsertarHTML(d.Bloques(), i, pos, s.String())
}
