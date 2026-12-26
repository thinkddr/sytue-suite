// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La firma en varias páginas. Con certificado es UNA sola: su campo va en la primera de las
// elegidas y en las demás hay una copia de su dibujo, en la misma revisión y por tanto cubierta
// por ella.

package pdf

import (
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// paginasDeFirma son las de `spec` (todas, si no dice cuáles), una vez y en el orden del documento.
func (d *PDFDoc) paginasDeFirma(spec string) ([]int, error) {
	paginas, err := d.PaginasPedidas(spec)
	return slices.Compact(slices.Sorted(slices.Values(paginas))), err
}

// sitioDeFirma es dónde cae en la página `en` una firma puesta en `de`: con la misma parte del
// hueco que le sobra a cada lado, vista la hoja derecha, y más pequeña solo si no cabe.
func sitioDeFirma(de, en PDFPagina, r [4]float64) [4]float64 {
	inv, ok := aSuVista(en).inversa()
	if !ok || de.Caja == en.Caja && de.Rotacion == en.Rotacion {
		return r
	}
	v := rectEn(aSuVista(de), r)
	w, h := v[2]-v[0], v[3]-v[1]
	escala := min(1, en.Ancho/w, en.Alto/h)
	libre := func(desde, sobra, sobraAhora float64) float64 {
		if sobra <= 0 {
			return 0
		}
		return min(max(desde/sobra, 0), 1) * sobraAhora
	}
	x := libre(v[0], de.Ancho-w, en.Ancho-w*escala)
	y := libre(v[1], de.Alto-h, en.Alto-h*escala)
	return rectEn(inv, [4]float64{x, y, x + w*escala, y + h*escala})
}

func (o OpcionesFirma) visible() bool {
	return o.Rect[2]-o.Rect[0] > 1 && o.Rect[3]-o.Rect[1] > 1
}

// lugarDeFirma es una página con su recuadro y la rúbrica dentro de él.
type lugarDeFirma struct {
	pagina int
	rect   [4]float64
	trazos [][][2]float64
}

func (o OpcionesFirma) en(l lugarDeFirma) OpcionesFirma {
	o.Pagina, o.Rect, o.Trazos = l.pagina, l.rect, l.trazos
	return o
}

// conCopias lleva la firma a la primera de las páginas pedidas y apunta en copias las demás.
// En un campo del documento, o sin recuadro, no hay nada que repetir.
func (d *PDFDoc) conCopias(o OpcionesFirma) (OpcionesFirma, error) {
	if !o.TodasLasPaginas || !o.visible() || o.Campo != "" || o.Pagina < 0 || o.Pagina >= d.NumPaginas() {
		return o, nil
	}
	paginas, err := d.paginasDeFirma(o.Paginas)
	if err != nil {
		return o, err
	}
	lugares := make([]lugarDeFirma, len(paginas))
	for i, n := range paginas {
		r := sitioDeFirma(d.paginas[o.Pagina], d.paginas[n], o.Rect)
		// Sin girar, que de eso se ocupa aparienciaDerecha.
		lugares[i] = lugarDeFirma{n, r, Firma{Rect: o.Rect, Trazos: o.Trazos}.trazosEn(r, 0)}
	}
	o = o.en(lugares[0])
	o.copias = lugares[1:]
	return o, nil
}

// dibujosDeFirma escribe la apariencia una vez por tamaño y giro: lleva la letra incrustada, y
// repetida en un contrato de cien páginas serían megas.
type dibujosDeFirma struct {
	reservar func() int
	poner    func(num int, o objetoSalida)
	letra    pdffuente.Escritor
	hechos   map[string]pdfRef
}

func (d *dibujosDeFirma) de(o OpcionesFirma, giro int) pdfRef {
	clave := numPDF(o.Rect[2]-o.Rect[0]) + " " + numPDF(o.Rect[3]-o.Rect[1]) + " " + strconv.Itoa(giro)
	ref, ok := d.hechos[clave]
	if !ok {
		ref = pdfRef{Num: d.reservar()}
		d.poner(ref.Num, aparienciaDerecha(o, giro, d.letra))
		if d.hechos == nil {
			d.hechos = map[string]pdfRef{}
		}
		d.hechos[clave] = ref
	}
	return ref
}

// copiaDeFirma es un sello con el dibujo de la firma del campo `campo`. No es otra firma, y lo dice.
func copiaDeFirma(o OpcionesFirma, campo string, dibujo pdfRef) pdfDict {
	return pdfDict{
		"Type":     pdfName("Annot"),
		"Subtype":  pdfName("Stamp"),
		"Rect":     rectPDF(o.Rect),
		"F":        int64(4 | 128 | 512), // se imprime, y ni ella ni su texto se tocan
		"M":        pdfString(fechaPDF(o.Fecha)),
		"Contents": cadenaUTF16("Copia de la firma " + campo + ": " + firmadoPor + o.Nombre),
		"AP":       pdfDict{"N": dibujo},
	}
}
