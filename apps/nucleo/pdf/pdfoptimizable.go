// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
)

/*
QUÉ SE PUEDE OPTIMIZAR DE UN PDF, para elegirlo sabiendo cuánto pesa cada cosa: las imágenes de
cada clase y a qué resolución se ven, las fuentes que lleva dentro, cuánto sobra de ellas, y qué
hay de lo que se puede descartar. No cambia nada (ver OptimizarPDF).
*/

// LoOptimizable es lo que hay en un documento de cada cosa.
type LoOptimizable struct {
	Bytes int `json:"bytes"`
	// Las imágenes que se ven, por cómo se tratan.
	Color  ImagenesDeUnaClase `json:"color"`
	Gris   ImagenesDeUnaClase `json:"gris"`
	Lineas ImagenesDeUnaClase `json:"lineas"`
	// Fuentes son las que van dentro, de más a menos bytes.
	Fuentes []FuenteOptimizable `json:"fuentes"`
	// Descartes es lo que hay de QueSeDescarta, en su orden; lo que no está, no sale.
	Descartes []Descartable `json:"descartes"`
}

// ImagenesDeUnaClase resume las de color, las de grises o las de un bit.
type ImagenesDeUnaClase struct {
	Cuantas int `json:"cuantas"`
	Bytes   int `json:"bytes"`
	// PPP es la mayor resolución a la que se ve alguna, y 0 si no se sabe de ninguna.
	PPP int `json:"ppp,omitempty"`
}

// FuenteOptimizable es una que el documento lleva dentro.
type FuenteOptimizable struct {
	Nombre string `json:"nombre"`
	Bytes  int    `json:"bytes"`
	// Sobran son los bytes de las letras que no se usan, y Sacable, que se puede quitar entera:
	// el documento dice qué letra es cada código y vale cualquier otra.
	Sobran  int  `json:"sobran,omitempty"`
	Sacable bool `json:"sacable,omitempty"`
}

// Descartable es algo de lo que se puede descartar.
type Descartable struct {
	Que     string `json:"que"`
	Cuantos int    `json:"cuantos"`
}

// OptimizablePDF lo mira.
func (d *PDFDoc) OptimizablePDF() LoOptimizable {
	usos := d.usosDeLasImagenes(d.nuevasLetrasEscritas())
	out := LoOptimizable{Bytes: len(d.buf), Fuentes: d.fuentesOptimizables(usos), Descartes: []Descartable{}}
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	for num := range d.xref {
		st, ok := d.resolver(pdfRef{Num: num}).(*pdfStream)
		if !ok || d.resolver(st.Dict["Subtype"]) != pdfName("Image") {
			continue
		}
		ppp, seVe := usos.ppp[num]
		if !seVe && !usos.aMedias {
			continue // no la dibuja nadie: esa no viaja
		}
		clase := &out.Color
		switch l.claseDeImagen(st) {
		case claseGrises:
			clase = &out.Gris
		case claseLineas:
			clase = &out.Lineas
		}
		clase.Cuantas++
		clase.Bytes += len(st.Raw)
		clase.PPP = max(clase.PPP, int(math.Round(min(ppp, math.MaxInt32))))
	}
	cuantos := d.descartables()
	for _, que := range QueSeDescarta {
		if n := cuantos[que]; n > 0 {
			out.Descartes = append(out.Descartes, Descartable{Que: que, Cuantos: n})
		}
	}
	return out
}

// fuentesOptimizables junta las que se llaman igual, que es como se eligen.
func (d *PDFDoc) fuentesOptimizables(usos *usosDeImagenes) []FuenteOptimizable {
	x := d.fuentesDeOptimizar(usos)
	archivo, _ := d.declaraPDFA()
	porNombre := map[string]int{}
	out := []FuenteOptimizable{}
	for num, usan := range x.porFichero {
		f := FuenteOptimizable{Nombre: usan[0].nombre(d), Bytes: len(usan[0].st.Raw)}
		if archivo.parte != "1" {
			if _, z, ok := x.conLetrasDeSobra(x.porFichero[num]); ok {
				f.Sobran = f.Bytes - len(z)
			}
		}
		f.Sacable = !slices.ContainsFunc(usan, func(u fuenteConPrograma) bool { return u.nombre(d) != f.Nombre || !x.sePuedeSacar(&u) })
		i, ya := porNombre[f.Nombre]
		if !ya {
			porNombre[f.Nombre] = len(out)
			out = append(out, f)
			continue
		}
		out[i].Bytes += f.Bytes
		out[i].Sobran += f.Sobran
		out[i].Sacable = out[i].Sacable || f.Sacable
	}
	slices.SortFunc(out, func(a, b FuenteOptimizable) int {
		return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Nombre, b.Nombre))
	})
	return out
}

// descartables cuenta lo que hay de cada cosa que se puede descartar.
func (d *PDFDoc) descartables() map[string]int {
	n := map[string]int{
		descarteAcciones: d.AccionesPDF().Total,
		descarteCapas:    len(d.CapasDelDocumento()),
		descarteAdjuntos: len(d.AdjuntosDelDocumento()),
		descarteDestinos: (&descarte{d: d}).destinosDeSobra(),
	}
	if d.arbolDeEtiquetas() != nil {
		n[descarteEtiquetas] = 1
	}
	d.nodosDelIndice(func(pdfRef, pdfDict) { n[descarteMarcadores]++ })
	for _, p := range d.paginas {
		if p.dict["Thumb"] != nil {
			n[descarteMiniaturas]++
		}
		for _, a := range arrayResuelto(d, p.dict["Annots"]) {
			switch sub, _ := d.resolver(comoDict(d, a)["Subtype"]).(pdfName); sub {
			case "Widget":
				n[descarteFormulario]++
			case "Link":
				n[descarteEnlaces]++
			case "Screen", "RichMedia", "Movie", "Sound", "3D":
				n[descarteMultimedia]++
			case "Popup": // es de otro
			default:
				if tiposDeComentario[sub] {
					n[descarteComentarios]++
				}
			}
		}
	}
	for num := range d.xref {
		if st, ok := d.resolver(pdfRef{Num: num}).(*pdfStream); ok && st.Dict["Alternates"] != nil {
			n[descarteMiniaturas]++
		}
	}
	return n
}
