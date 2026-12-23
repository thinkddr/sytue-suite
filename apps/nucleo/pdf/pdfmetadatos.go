// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Editar las propiedades del documento: título, autor, asunto y palabras clave
// (§14.3.3, el diccionario /Info).
//
// Se leían desde el principio —`Huella` las usa para avisar antes de compartir—
// pero no se podían cambiar, y es la mitad que hace falta: un PDF exportado de
// Word sale con el título «Documento1» y el nombre de quien lo escribió, y así
// llega al cliente.
//
// No confundir con SanearMetadatosPDF, que los BORRA todos. Aquí se corrigen.
package pdf

import (
	"fmt"
	"strings"
	"time"
)

// Metadatos son las propiedades editables del documento.
//
// Un campo vacío BORRA el que hubiera; para dejarlo como está no se manda la
// clave. Es la única forma de poder quitar el nombre del autor sin tener que
// borrar todo lo demás.
type Metadatos struct {
	Titulo   *string `json:"titulo,omitempty"`
	Autor    *string `json:"autor,omitempty"`
	Asunto   *string `json:"asunto,omitempty"`
	Palabras *string `json:"palabras,omitempty"`
}

const productorSytue = "Sytue PDF"

// maxLargoMetadato acota cada campo. Un título de más de mil caracteres no es
// un título, y el /Info se lee entero en cada apertura.
const maxLargoMetadato = 1000

// EditarMetadatosPDF devuelve el documento con las propiedades cambiadas.
//
// Escribe por ANEXO, así que una firma anterior sigue verificando su rango: los
// metadatos son de lo que más se corrige justo antes de mandar algo, y
// reescribir el fichero por un título tiraría la firma.
//
// El XMP se pone al día a la vez (pdfxmp.go). `xmpViejo` dice que el documento lleva uno que
// no se ha podido cambiar —no se entiende— y que otro lector puede seguir enseñando lo de antes.
func EditarMetadatosPDF(doc *PDFDoc, m Metadatos) (salida []byte, xmpViejo bool, err error) {
	if doc == nil || len(doc.buf) == 0 {
		return nil, false, fmt.Errorf("%w: no hay fichero de partida", ErrNoIncremental)
	}
	if !doc.anexoCifrable() {
		return nil, false, fmt.Errorf("%w: está cifrado y no se tiene su clave", ErrNoIncremental)
	}
	if m.Titulo == nil && m.Autor == nil && m.Asunto == nil && m.Palabras == nil {
		return nil, false, fmt.Errorf("pdf: no se indicó ninguna propiedad que cambiar")
	}
	// El /Info sale del documento tal como llegó: la copia de uno reparado no
	// lo lleva, y cambiar el título no puede borrar la fecha de creación.
	ahora := time.Now().UTC()
	info := infoCon(doc, m, ahora)
	if doc, err = doc.paraAnexar(); err != nil {
		return nil, false, err
	}
	if doc.conservaFirmas() {
		if err := admiteAnexo(doc, anexoOtro); err != nil {
			return nil, false, err
		}
	}
	raizRef, ok := doc.trailer["Root"].(pdfRef)
	if !ok {
		return nil, false, fmt.Errorf("%w: el /Root no es una referencia", ErrNoIncremental)
	}
	xrefAnterior, err := offsetDelUltimoXref(doc.buf)
	if err != nil {
		return nil, false, err
	}

	siguiente := doc.maxObjeto() + 1
	numInfo := siguiente
	siguiente++
	nuevos := map[int]objetoSalida{numInfo: {valor: info}}

	if num, xmp, ok := doc.xmpCon(m, ahora); ok {
		nuevos[num] = xmp
	} else if raiz, ok := doc.resolver(raizRef).(pdfDict); ok {
		_, xmpViejo = raiz["Metadata"]
	}
	salida, err = escribirAnexo(doc, nuevos, siguiente, raizRef, xrefAnterior,
		pdfDict{"Info": pdfRef{Num: numInfo}})
	return salida, xmpViejo, err
}

// infoCon es el /Info de doc con los cambios de m. Se parte del que hubiera:
// cambiar el título no puede borrar la fecha de creación ni el productor. Si
// el documento se va a reescribir (paraAnexar), sus valores van directos: una
// referencia nombraría otro objeto en la copia, y lo que no es un valor simple
// no viaja.
func infoCon(doc *PDFDoc, m Metadatos, ahora time.Time) pdfDict {
	info := pdfDict{}
	if ya, ok := doc.resolver(doc.trailer["Info"]).(pdfDict); ok {
		for k, v := range ya {
			switch directo := doc.resolver(v).(type) {
			case pdfString, pdfName, int64, float64, bool:
				info[k] = directo
			default:
				if !doc.seReescribeAlAnexar() {
					info[k] = v
				}
			}
		}
	}
	aplicar := func(clave pdfName, v *string) {
		if v == nil {
			return
		}
		texto := recortarMetadato(*v)
		if texto == "" {
			delete(info, clave)
			return
		}
		info[clave] = cadenaUTF16(texto)
	}
	aplicar("Title", m.Titulo)
	aplicar("Author", m.Autor)
	aplicar("Subject", m.Asunto)
	aplicar("Keywords", m.Palabras)
	// Quien produjo la última versión del fichero es Sytue, y decirlo es lo
	// correcto: el /Producer describe la herramienta, no al autor.
	info["Producer"] = cadenaUTF16(productorSytue)
	info["ModDate"] = pdfString(fechaPDF(ahora))
	return info
}

// recortarMetadato limpia y acota un valor.
func recortarMetadato(s string) string {
	s = strings.TrimSpace(s)
	// Los controles no aportan nada en un título y sí sirven para ensuciar la
	// línea de un visor que lo pinte tal cual.
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r != 0x7f {
			b.WriteRune(r)
		}
	}
	s = strings.TrimSpace(b.String())
	if len([]rune(s)) > maxLargoMetadato {
		s = string([]rune(s)[:maxLargoMetadato])
	}
	return s
}
