// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"maps"
	"slices"

	"golang.org/x/image/font/sfnt"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// Las fuentes de un documento: las que lleva dentro se ven igual en todas partes, y las que no,
// con la que tenga cada lector.

// FuenteDelDocumento es una de las que usa.
type FuenteDelDocumento struct {
	// Nombre es el suyo, sin la etiqueta de las que llevan solo unas letras. Vacío si no tiene.
	Nombre string `json:"nombre"`
	// Tipo es «Type 1», «TrueType» o «Type 3», y «(CID)» detrás si es de las compuestas.
	Tipo string `json:"tipo"`
	// Dentro: el documento lleva sus letras. Y Parte, solo las que usa.
	Dentro bool `json:"dentro"`
	Parte  bool `json:"parte,omitempty"`
	// Parecida es con la que se ve aquí la que no va dentro. Vacía si no hay ninguna.
	Parecida string `json:"parecida,omitempty"`
}

// FuentesPDF las da por orden alfabético, y una vez cada una.
func (d *PDFDoc) FuentesPDF() []FuenteDelDocumento {
	vistas := map[FuenteDelDocumento]bool{}
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	d.fuentesUsadas(func(fd pdfDict) {
		f := FuenteDelDocumento{Tipo: d.tipoDeFuente(fd), Dentro: d.fuenteTieneFichero(fd) || fd["CharProcs"] != nil}
		base, _ := d.resolver(fd["BaseFont"]).(pdfName)
		if base == "" { // las de tipo 3 lo llevan, si acaso, en su descripción
			desc, _ := d.resolver(fd["FontDescriptor"]).(pdfDict)
			base, _ = d.resolver(desc["FontName"]).(pdfName)
		}
		f.Nombre = string(enUTF8(base))
		if esSubconjunto(f.Nombre) {
			f.Nombre, f.Parte = f.Nombre[7:], f.Dentro
		}
		if !f.Dentro {
			f.Parecida = l.construir(fd).conQueSeVe()
		}
		vistas[f] = true
	})
	out := slices.AppendSeq(make([]FuenteDelDocumento, 0, len(vistas)), maps.Keys(vistas))
	slices.SortFunc(out, func(a, b FuenteDelDocumento) int {
		return cmp.Or(cmp.Compare(claveNombreFuente(a.Nombre), claveNombreFuente(b.Nombre)), cmp.Compare(a.Nombre, b.Nombre),
			cmp.Compare(a.Tipo, b.Tipo), cmp.Compare(a.Parecida, b.Parecida), cmp.Compare(siONo(a.Parte), siONo(b.Parte)))
	})
	return out
}

func siONo(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (d *PDFDoc) tipoDeFuente(fd pdfDict) string {
	tipos := map[pdfName]string{
		"Type1": "Type 1", "MMType1": "Type 1", "TrueType": "TrueType", "Type3": "Type 3",
		"CIDFontType0": "Type 1 (CID)", "CIDFontType2": "TrueType (CID)", "Type0": "CID",
	}
	sub, _ := d.resolver(fd["Subtype"]).(pdfName)
	if suyas := arrayResuelto(d, fd["DescendantFonts"]); len(suyas) > 0 {
		cid, _ := d.resolver(suyas[0]).(pdfDict)
		if s, _ := d.resolver(cid["Subtype"]).(pdfName); tipos[s] != "" {
			sub = s
		}
	}
	return tipos[sub]
}

// conQueSeVe es el nombre de la letra con la que se pinta una que no va dentro.
func (f *fuentePDF) conQueSeVe() string {
	cara, _ := f.caraSfnt()
	switch {
	case f.delSistema:
	case esSymbolNombre(f.nombreBase):
		cara = pdffuente.Symbol()
	case esZapfDingbatsNombre(f.nombreBase):
		cara = pdffuente.Dingbats().SFNT()
	case f.cjkSinIncrustar():
		cara = nil
		if suyas := carasCJK(f.coleccion); len(suyas) > 0 {
			cara = suyas[0].cara
		}
	}
	if cara == nil {
		return ""
	}
	nombre, _ := cara.Name(nil, sfnt.NameIDFull)
	return nombre
}
