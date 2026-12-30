// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// Los cambios de formato sin aceptar en un .docx: Word guarda las propiedades de antes de un párrafo en
// `pPrChange` (§17.13.5.29) y las de un tramo en `rPrChange` (§17.13.5.31); el editor, el bloque entero de
// antes en `data-track-antes`. En ODF no caben: `text:format-change` solo dice quién y cuándo.

// eraDocx es cómo era un párrafo o un tramo antes de un cambio de formato, y de quién es el cambio.
type eraDocx struct {
	autor *xtrack
	p     docxPPr
}

// letraDeTramo es el rPr de un tramo: lo suyo y su estilo de carácter; era, lo de antes del cambio de `autor`.
type letraDeTramo struct {
	directo docxRPr
	estilo  string
	era     *letraDeTramo
	autor   *xtrack
}

// ---- importar ----

// leerCambioP lee un pPrChange, ya abierto.
func (h *docxHoja) leerCambioP(dec *xml.Decoder, t xml.StartElement) *eraDocx {
	out := &eraDocx{autor: revisionDocx(t)}
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if t.Name.Local == "pPrChange" {
				return out
			}
		case xml.StartElement:
			if t.Name.Local == "pPr" && out.p.cambio == nil {
				h.leerPPr(dec, &out.p)
				out.p.cambio = nil // un cambio no lleva otro dentro
				continue
			}
			_ = dec.Skip()
		}
	}
}

// leerLetra lee un rPr, ya abierto.
func (d *docxDec) leerLetra() letraDeTramo {
	var l letraDeTramo
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return l
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if t.Name.Local == "rPr" {
				return l
			}
		case xml.StartElement:
			switch t.Name.Local {
			case "rPrChange":
				l.era, l.autor = d.leerCambioR(), revisionDocx(t)
				continue
			case "rStyle":
				l.estilo = attrLocal(t, "val")
			}
			d.h().leerPropiedadR(d.dec, t, &l.directo)
		}
	}
}

// leerCambioR lee un rPrChange, ya abierto.
func (d *docxDec) leerCambioR() *letraDeTramo {
	out := &letraDeTramo{}
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if t.Name.Local == "rPrChange" {
				return out
			}
		case xml.StartElement:
			if t.Name.Local != "rPr" {
				_ = d.dec.Skip()
				continue
			}
			l := d.leerLetra()
			out.directo, out.estilo = l.directo, l.estilo
		}
	}
}

// comoEra es el párrafo antes de los cambios de formato que lleva sin aceptar, y de quién es el primero;
// nil si no lleva ninguno. p ya tiene su lista, que no se rastrea.
func (d *docxDec) comoEra(p xpara, directo docxPPr) (*xpara, *xtrack) {
	var autor *xtrack
	viejo := directo
	if c := directo.cambio; c != nil {
		autor = c.autor
		viejo = c.p
		viejo.marca, viejo.tieneMarca, viejo.cambio = directo.marca, directo.tieneMarca, nil
		viejo.marco, viejo.marcoAncla = directo.marco, directo.marcoAncla
	}
	for _, r := range p.runs {
		if autor == nil && r.letra != nil {
			autor = r.letra.autor
		}
	}
	if autor == nil || p.track != nil { // el que entra o sale entero lleva su formato con él
		return nil, nil
	}
	ahora := d.par
	defer func() { d.par = ahora }()
	d.par = docxParrafo{}
	d.empezarParrafo(viejo)
	p.runs = slices.Clone(p.runs)
	for i := range p.runs {
		r := &p.runs[i]
		l := r.letra
		r.letra = nil
		switch {
		case l != nil && l.era != nil:
			d.formatoTramo(r, l.era.directo, l.era.estilo)
		case l != nil:
			d.formatoTramo(r, l.directo, l.estilo)
		case directo.cambio != nil && r.text != "":
			d.formatoTramo(r, docxRPr{}, "")
		}
	}
	p.runs = fundirTramos(p.runs)
	d.vestirParrafo(&p, viejo)
	return &p, autor
}

// atributosDeFormato son los de un bloque importado con un cambio de formato sin aceptar. `pintar` es cómo
// se escribe el bloque.
func atributosDeFormato(p xpara, pintar func(xpara) string) string {
	if p.era == nil || p.track != nil {
		return ""
	}
	ahora := p
	ahora.era = nil
	era := pintar(*p.era)
	if era == pintar(ahora) {
		return "" // ha cambiado algo que el editor no pinta
	}
	if len(era) > maxAntes { // vuelve solo lo del párrafo
		vacio := *p.era
		vacio.runs = nil
		era = pintar(vacio)
	}
	return " " + AtributoTrackAntes + `="` + escaparAtributo.Replace(era) + `"` + autoriaDeRevision(p.cambio) +
		" " + AtributoTrackColor + `="` + strconv.Itoa(colorDeAutor(p.cambio.author)) + `"`
}

// ---- exportar ----

// comoEra es el bloque de `data-track-antes`, leído donde está n, y de quién es el cambio.
func (b *rtBuilder) comoEra(n *html.Node, f xrun) (*xpara, *xtrack) {
	antes := attr(n, AtributoTrackAntes)
	if !b.office || antes == "" || b.track != nil {
		return nil, nil
	}
	viejo := BloqueDe(antes, n.Parent)
	if viejo == nil {
		return nil, nil
	}
	if n.Parent != nil {
		sinHijos(n.Parent).AppendChild(viejo) // un <li> mira en qué lista está
	}
	c := *b
	c.blocks, c.cur, c.listas, c.marks = nil, nil, slices.Clone(b.listas), map[string]bool{}
	c.element(viejo, f)
	c.flush()
	for _, blk := range c.blocks {
		if era := blk.para; era != nil {
			for era.era != nil { // dos cambios en uno: vale el más viejo
				era = era.era
			}
			return era, autorDeFormato(n)
		}
	}
	return nil, nil
}

func autorDeFormato(n *html.Node) *xtrack {
	ts, _ := strconv.ParseInt(attr(n, "data-ts"), 10, 64)
	return &xtrack{author: attr(n, "data-author"), ts: ts}
}

// celdaDeAntes le pone a la celda leída de n, si es un texto suelto, el que tenía antes de su cambio de
// formato.
func (b *rtBuilder) celdaDeAntes(n *html.Node, xc *xcell, depth int) {
	antes := attr(n, AtributoTrackAntes)
	if !b.office || antes == "" || len(xc.paras) != 1 {
		return
	}
	viejo := BloqueDe(antes, n.Parent)
	if viejo == nil {
		return
	}
	if era := parseTableCell(viejo, depth, b, nil); len(era.paras) == 1 {
		xc.paras[0].era, xc.paras[0].cambio = &era.paras[0], autorDeFormato(n)
	}
}

// conLetraDeAntes parte los tramos de un párrafo por donde cambiaba su letra y le pone a cada uno la que
// tenía. Lo insertado desde entonces no tiene, y con otro texto no se sabe.
func conLetraDeAntes(runs, eran []xrun, autor *xtrack) []xrun {
	eran = slices.DeleteFunc(slices.Clone(eran), insertado)
	if textoSinInsertar(runs) != textoSinInsertar(eran) {
		return runs
	}
	var out []xrun
	i, usado := 0, 0
	for _, r := range runs {
		if insertado(r) {
			out = append(out, r)
			continue
		}
		for resto := textoDePieza(r); resto != ""; {
			viejo := eran[i]
			trozo := textoDePieza(viejo)[usado:]
			if len(trozo) > len(resto) {
				trozo = resto
			}
			resto = resto[len(trozo):]
			if usado += len(trozo); usado == len(textoDePieza(viejo)) {
				i, usado = i+1, 0
			}
			q := r
			if q.text != "" && textoDePieza(r) == r.text {
				q.text = trozo
			}
			q.era, q.cambio = &viejo, autor
			out = append(out, q)
		}
	}
	return out
}

func insertado(r xrun) bool { return r.track != nil && r.track.kind == "ins" }

// textoDePieza es el de un tramo; una imagen, un salto, una nota o un campo son una pieza.
func textoDePieza(r xrun) string {
	if r.brk || r.image != nil || r.note != nil || r.field != "" || r.eq != "" {
		return objetoDeHoja
	}
	return r.text
}

func textoSinInsertar(runs []xrun) string {
	var b strings.Builder
	for _, r := range runs {
		if !insertado(r) {
			b.WriteString(textoDePieza(r))
		}
	}
	return b.String()
}

// letraDocx son las propiedades de un tramo, con las de antes de su cambio de formato.
func (w *docxWriter) letraDocx(r xrun, enlace bool) string {
	rPr := rPrDocx(r, enlace)
	if r.era != nil {
		rPr += w.cambioDocx("rPr", r.cambio, rPrDocx(*r.era, enlace), rPr)
	}
	return rPr
}

// cambioDocx es el pPrChange o el rPrChange que guarda `era`; "" si las propiedades son las mismas.
func (w *docxWriter) cambioDocx(kind string, autor *xtrack, era, ahora string) string {
	if era == ahora {
		return ""
	}
	tag := `w:` + kind
	return w.revisionOpen(&xtrack{kind: kind + "Change", author: autor.author, ts: autor.ts}) +
		`<` + tag + `>` + era + `</` + tag + `></` + tag + `Change>`
}
