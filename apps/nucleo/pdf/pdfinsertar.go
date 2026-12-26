// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
)

// Insercion son las páginas que se meten en un documento.
type Insercion struct {
	// Tras es la página (desde 1) detrás de la que van; 0, delante de la primera.
	Tras int
	// Blancas son páginas vacías, del tamaño de la que tienen al lado.
	Blancas int
	// Repetidas son páginas del mismo documento (desde 0) que se duplican.
	Repetidas []int
	// Otros son los documentos de los que entran páginas, y DeOtros, cuáles de cada
	// uno (desde 0): sin nada para él, todas.
	Otros   []*PDFDoc
	DeOtros [][]int
}

// paginaDe es la página `i` (desde 0) de un documento.
type paginaDe struct {
	doc *PDFDoc
	i   int
}

// paginasDeOtros son las que entran de otros documentos, en su orden. De uno que no
// entra entero no viajan las notas de las demás páginas.
func (e *PDFEnsamblador) paginasDeOtros(otros []*PDFDoc, cuales [][]int) []paginaDe {
	var out []paginaDe
	for k, d := range otros {
		if k < len(cuales) && len(cuales[k]) > 0 {
			e.excluirAnotacionesDeOtras(d, cuales[k])
			for _, i := range cuales[k] {
				out = append(out, paginaDe{d, i})
			}
			continue
		}
		for i := range d.NumPaginas() {
			out = append(out, paginaDe{d, i})
		}
	}
	return out
}

// maxPaginasEnBlanco acota las que se añaden de una vez.
const maxPaginasEnBlanco = 100

// InsertarPaginasPDF mete páginas en `doc` y conserva todo lo demás: el documento
// sigue siendo el mismo, con sus marcadores, sus etiquetas, sus adjuntos y su
// protección, y con más páginas (pdfreparto.go). Van, por este orden, las que
// están en blanco, las repetidas y las de los otros documentos.
func InsertarPaginasPDF(doc *PDFDoc, ins Insercion) ([]byte, error) {
	total := doc.NumPaginas()
	switch {
	case total == 0:
		return nil, inputError("The document has no pages.")
	case ins.Tras < 0 || ins.Tras > total:
		return nil, inputError(fmt.Sprintf("Page %d does not exist: the document has %d.", ins.Tras, total))
	case ins.Blancas < 0 || ins.Blancas > maxPaginasEnBlanco:
		return nil, inputError(fmt.Sprintf("Between 1 and %d blank pages can be inserted at once.", maxPaginasEnBlanco))
	case ins.Blancas == 0 && len(ins.Repetidas) == 0 && len(ins.Otros) == 0:
		return nil, inputError("There is nothing to insert.")
	}
	docs := append([]*PDFDoc{doc}, ins.Otros...)
	e := NuevoEnsambladorPDF()
	e.base = doc
	if len(ins.Repetidas) > 0 {
		// Leído otra vez es otro documento: la copia de la página lleva sus propias
		// notas y sus propias etiquetas, en vez de compartir las de la original.
		var err error
		if e.repetidas, err = doc.releer(doc.buf); err != nil {
			return nil, err
		}
		docs = append(docs, e.repetidas)
	}
	e.prepararUnion(docs)
	e.reparto = repartoInsertar

	for i := range total {
		if err := e.AnadirPagina(doc, i, 0); err != nil {
			return nil, err
		}
	}
	for range ins.Blancas {
		e.anadirPaginaEnBlanco(doc, doc.paginas[max(ins.Tras-1, 0)])
	}
	if len(ins.Repetidas) > 0 {
		e.excluirAnotacionesDeOtras(e.repetidas, ins.Repetidas)
	}
	for _, i := range ins.Repetidas {
		if err := e.AnadirPagina(e.repetidas, i, 0); err != nil {
			return nil, err
		}
	}
	for _, p := range e.paginasDeOtros(ins.Otros, ins.DeOtros) {
		if err := e.AnadirPagina(p.doc, p.i, 0); err != nil {
			return nil, err
		}
	}
	// Las nuevas se añaden al final y se llevan a su sitio.
	e.paginas = llevarA(e.paginas, total, ins.Tras)
	e.pendientes = llevarA(e.pendientes, total, ins.Tras)
	return e.Bytes()
}

// llevarA pone lo que hay desde `desde` en la posición `a`.
func llevarA[T any](s []T, desde, a int) []T {
	return slices.Concat(s[:a], s[desde:], s[a:desde])
}
