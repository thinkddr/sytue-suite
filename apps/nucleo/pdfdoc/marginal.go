// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfdoc

import "bytes"

// Marginal es un encabezado o un pie: lo de la izquierda, el centro y la derecha. Un «\n» empieza
// otro renglón.
type Marginal [3][]TextoMarginal

// TextoMarginal es un tramo con su cuerpo, en puntos.
type TextoMarginal struct {
	Fragmento
	Tam float64
}

// Marginales es lo que se escribe encima y debajo de la página n de total. inicio es la primera de lo
// que se imprime.
type Marginales func(n, total int, inicio bool) (cabecera, pie Marginal)

// margenMarginal es lo que se separan del borde del papel: los 0,3 pulgadas de Excel.
const margenMarginal = 21.6

// renglonMarginal son los trozos de una línea, cada uno con su cuerpo.
type renglonMarginal struct {
	trozos      []trozoMarginal
	ancho, alto float64
}

type trozoMarginal struct {
	linea
	tam float64
}

// marginales es el contenido final de la página i con su encabezado y su pie, que son artefactos.
func (d *Doc) marginales(i int) []byte {
	p, antes := d.pages[i], d.cur
	escrito, abierto := p.contenido.Len(), p.abierto
	d.cur = p
	d.cerrarMC()
	if p.bandas != nil {
		p.bandas(len(d.pages))
	} else {
		cabecera, pie := p.marginales(i+1, len(d.pages))
		d.marginal(cabecera, "Header")
		d.marginal(pie, "Footer")
	}
	out := bytes.Clone(p.contenido.Bytes())
	p.contenido.Truncate(escrito) // guardar otra vez no lo repite
	p.abierto, d.cur = abierto, antes
	return out
}

func (d *Doc) marginal(m Marginal, tipo string) {
	d.mudo = true
	defer func() { d.mudo = false }()
	f, b := d.cur.folio, &d.cur.contenido
	b.WriteString("/Artifact <</Type /Pagination /Subtype /" + tipo + ">> BDC\nq\n")
	for zona, ts := range m {
		rs := d.renglonesMarginales(ts)
		y := f.Alto - margenMarginal
		if tipo == "Footer" {
			y = margenMarginal
			for _, r := range rs {
				y += r.alto * interlineaRejilla
			}
		}
		for _, r := range rs {
			var x float64
			switch Alineacion(zona) {
			case Izquierda:
				x = f.Izquierda
			case Centro:
				x = (f.Izquierda + f.Ancho - f.Derecha - r.ancho) / 2
			case Derecha:
				x = f.Ancho - f.Derecha - r.ancho
			}
			for _, t := range r.trozos {
				d.pintar(t.linea, x, y-r.alto*0.95, t.tam)
				x += t.ancho
			}
			y -= r.alto * interlineaRejilla
		}
	}
	b.WriteString("Q\nEMC\n")
}

func (d *Doc) renglonesMarginales(ts []TextoMarginal) []renglonMarginal {
	if len(ts) == 0 {
		return nil
	}
	out := []renglonMarginal{{}}
	for _, t := range ts {
		trozo := trozoMarginal{tam: t.Tam}
		cerrar := func() {
			r := &out[len(out)-1]
			r.alto = max(r.alto, t.Tam)
			if len(trozo.piezas) > 0 {
				r.trozos, r.ancho = append(r.trozos, trozo), r.ancho+trozo.ancho
			}
			trozo = trozoMarginal{tam: t.Tam}
		}
		for _, p := range d.piezas([]Fragmento{t.Fragmento}, t.Tam, nil) {
			if p.salto {
				cerrar()
				out = append(out, renglonMarginal{})
				continue
			}
			trozo.piezas, trozo.ancho = append(trozo.piezas, p), trozo.ancho+p.ancho
		}
		cerrar()
	}
	return out
}
