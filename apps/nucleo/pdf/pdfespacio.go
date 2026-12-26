// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

// En qué se va el tamaño de un fichero: lo que se mira antes de comprimirlo, porque si pesa
// por los adjuntos o por las fuentes, comprimir las imágenes no lo arregla.

// EspacioDelDocumento es lo que ocupa cada cosa, en bytes del fichero.
type EspacioDelDocumento struct {
	Total     int `json:"total"`
	Imagenes  int `json:"imagenes"`
	Fuentes   int `json:"fuentes"`
	Contenido int `json:"contenido"` // lo que dibujan las páginas
	Adjuntos  int `json:"adjuntos"`
	// Otros es el resto: la estructura, los metadatos, las versiones anteriores que el fichero
	// lleve dentro.
	Otros int `json:"otros"`
}

// EspacioPDF lo mide.
func (d *PDFDoc) EspacioPDF() EspacioDelDocumento {
	out := EspacioDelDocumento{Total: len(d.buf)}
	de := map[int]*int{} // de qué son los flujos que no lo dicen ellos
	apuntar := func(que *int, vs ...pdfObj) {
		for _, v := range vs {
			if r, ok := v.(pdfRef); ok {
				de[r.Num] = que
			}
		}
	}
	for _, p := range d.paginas {
		apuntar(&out.Contenido, p.dict["Contents"])
		apuntar(&out.Contenido, arrayResuelto(d, p.dict["Contents"])...)
	}
	for n := range d.xref {
		switch v := d.resolver(pdfRef{Num: n}).(type) {
		case pdfDict:
			// El programa de una fuente, sus tablas y, en una de tipo 3, sus dibujos.
			apuntar(&out.Fuentes, v["FontFile"], v["FontFile2"], v["FontFile3"], v["ToUnicode"], v["CIDToGIDMap"], v["CIDSet"])
			if d.resolver(v["Type"]) == pdfName("Font") {
				apuntar(&out.Fuentes, v["Encoding"])
				dibujos, _ := d.resolver(v["CharProcs"]).(pdfDict)
				for _, x := range dibujos {
					apuntar(&out.Fuentes, x)
				}
			}
			fichero, _ := d.resolver(v["EF"]).(pdfDict)
			for _, x := range fichero {
				apuntar(&out.Adjuntos, x)
			}
		case *pdfStream:
			parametros, _ := d.resolver(v.Dict["DecodeParms"]).(pdfDict)
			apuntar(&out.Imagenes, parametros["JBIG2Globals"])
		}
	}
	for n := range d.xref {
		st, ok := d.resolver(pdfRef{Num: n}).(*pdfStream)
		if !ok {
			continue
		}
		que := de[n] // si no lo dice él, según quien lo usa
		switch subtipo, _ := d.resolver(st.Dict["Subtype"]).(pdfName); {
		case subtipo == "Image":
			que = &out.Imagenes
		case subtipo == "Form" || st.Dict["PatternType"] != nil:
			que = &out.Contenido
		case d.resolver(st.Dict["Type"]) == pdfName("EmbeddedFile"):
			que = &out.Adjuntos
		}
		if que != nil {
			*que += len(st.Raw)
		}
	}
	// Dos objetos pueden compartir los bytes en un fichero roto: nunca más de lo que hay.
	out.Otros = max(out.Total-out.Imagenes-out.Fuentes-out.Contenido-out.Adjuntos, 0)
	return out
}
