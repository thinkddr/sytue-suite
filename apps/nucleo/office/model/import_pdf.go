// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// importPDF abre un PDF como documento editable: se convierte a Word como en «Exportar a…», y entra
// por la misma puerta que cualquier Word, con sus títulos, listas, tablas, imágenes y cabeceras.
func importPDF(data []byte, p *presupuesto) (Kind, string, error) {
	doc, err := LeerPDF(data)
	if err != nil {
		return "", "", fmt.Errorf("%w: %w", ErrInvalidFormat, err)
	}
	// Las páginas que se ven: las de un formulario XFA dinámico salen de su
	// plantilla, no de la hoja de «espere» que trae el fichero.
	op := pdfoficina.Opciones{Formato: pdfoficina.DOCX}
	leido, err := doc.Vista().ParaOficina(nil, op)
	if err != nil && !errors.Is(err, pdf.ErrNadaQueConvertir) {
		return "", "", fmt.Errorf("%w: %w", ErrInvalidFormat, err)
	}
	if !dicenAlgo(leido.Hojas) {
		// Un escaneo sin reconocer: decirlo es mejor que abrir un documento de fotos o vacío.
		return "", "", fmt.Errorf("%w: el PDF no tiene texto que recuperar "+
			"(puede ser un escaneo; hará falta OCR)", ErrInvalidFormat)
	}
	word, err := pdfoficina.Escribir(leido, op)
	if err != nil {
		return "", "", fmt.Errorf("%w: %w", ErrInvalidFormat, err)
	}
	kind, contenido, _, err := importDocxComments(word, false, p)
	return kind, contenido, err
}

// dicenAlgo dice si en alguna hoja hay algo escrito, también en una tabla.
func dicenAlgo(hojas []pdfoficina.Hoja) bool {
	return slices.ContainsFunc(hojas, func(h pdfoficina.Hoja) bool {
		return slices.ContainsFunc(h.Piezas, func(p pdfoficina.Pieza) bool {
			return p.Clase == pdfoficina.Tabla || strings.TrimSpace(p.Texto()) != ""
		})
	})
}

var reImg = expresion.Perezosa(`<img\b[^>]*>`)

// caberElPDF deja lo convertido como está, o con las imágenes reducidas, si así cabe. Si no,
// lo recorta.
func caberElPDF(content, idioma string) (string, bool, error) {
	if cabenLasLetras(content) {
		if out, err := caberEnElDocumento(content); err == nil {
			return out, false, nil
		}
	}
	return recortarPDF(content, idioma)
}

// recortarPDF abre lo que cabe de un PDF que no cabe entero, con el aviso delante: todo lo escrito,
// aunque sea sin su letra o sin las imágenes, y si ni así, lo primero.
func recortarPDF(content, idioma string) (string, bool, error) {
	content = sinEstilos(content)
	if conAviso := avisoRecortadoHTML(idioma) + content; cabenLasLetras(conAviso) {
		if out, err := caberEnElDocumento(conAviso); err == nil {
			return out, true, nil
		}
	}
	return recortarDocx(reImg.ReplaceAllLiteralString(content, ""), idioma)
}

// sinEstilos quita los estilos escritos en cada párrafo y en cada letra, que son la mitad de un
// documento largo. Quedan los títulos, la negrita, las listas, las tablas y los enlaces, y el estilo
// de lo que sin él no está en su sitio: una imagen, una cabecera.
func sinEstilos(content string) string {
	z := html.NewTokenizer(strings.NewReader(content))
	var b strings.Builder
	var quitados []bool // de cada <span> abierto, si no se ha escrito
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return b.String()
		}
		crudo := string(z.Raw())
		t := z.Token()
		switch {
		case tt == html.EndTagToken && t.Data == "span" && len(quitados) > 0:
			fuera := quitados[len(quitados)-1]
			quitados = quitados[:len(quitados)-1]
			if fuera {
				continue
			}
		case tt == html.StartTagToken && t.Data != "img":
			con := len(t.Attr)
			if !slices.ContainsFunc(t.Attr, func(a html.Attribute) bool { return strings.HasPrefix(a.Key, "data-") }) {
				t.Attr = slices.DeleteFunc(t.Attr, func(a html.Attribute) bool { return a.Key == "style" })
			}
			if t.Data == "span" {
				quitados = append(quitados, len(t.Attr) == 0)
				if len(t.Attr) == 0 {
					continue
				}
			}
			if len(t.Attr) != con {
				crudo = t.String()
			}
		}
		b.WriteString(crudo)
	}
}
