// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ApplyPageOperation applies the shared page editor without I/O or persistence.
func ApplyPageOperation(op, pages, rotation string, docs ...*PDFDoc) ([]byte, error) {
	if op == PageCombination {
		return ApplyPageCombination("", docs...)
	}
	switch op {
	case "extraer", "borrar", "rotar", PageReversal:
	default:
		return nil, inputError(fmt.Sprintf("Unknown op: %q.", op))
	}
	if len(docs) != 1 {
		return nil, inputError(fmt.Sprintf("“%s” works on a single file.", op))
	}
	if err := pageSourcesMayBeRewritten(docs); err != nil {
		return nil, err
	}
	doc := docs[0]
	if op != "rotar" && op != PageReversal && strings.TrimSpace(pages) == "" {
		// Solo girar e invertir van sin decir cuáles, y son todas: lo que se quiere un fichero
		// tras otro.
		return nil, inputError(faltanLasPaginas)
	}
	indices, err := doc.PaginasPedidas(pages)
	if err != nil {
		return nil, err
	}
	switch op {
	case "extraer":
		return extractPages(doc, indices, rotation)
	case PageReversal:
		return ExtraerPaginasPDF(doc, alReves(doc.NumPaginas(), indices))
	case "borrar":
		selected := make(map[int]bool, len(indices))
		for _, i := range indices {
			selected[i] = true
		}
		if len(selected) == doc.NumPaginas() {
			return nil, inputError("All the pages of the document cannot be deleted.")
		}
		return BorrarPaginasPDF(doc, indices)
	default:
		degrees, err := ParsePageRotation(rotation)
		if err != nil {
			return nil, err
		}
		rotations := make(map[int]int, len(indices))
		for _, i := range indices {
			rotations[i] = degrees
		}
		return RotarPaginasPDF(doc, rotations)
	}
}

// ApplyPageCombination joins the documents in their order. names, if any, is a JSON list with the
// bookmark each one comes in with, to its first page and with its own ones inside; an empty name
// leaves the document without it.
func ApplyPageCombination(names string, docs ...*PDFDoc) ([]byte, error) {
	if len(docs) < 2 {
		return nil, inputError("Combining needs at least two files.")
	}
	if len(docs) > MaxInputFiles {
		return nil, inputError(fmt.Sprintf("Too many files in a single request (maximum %d).", MaxInputFiles))
	}
	var bookmarks []string
	if names != "" {
		if err := json.Unmarshal([]byte(names), &bookmarks); err != nil || len(bookmarks) != len(docs) {
			return nil, inputError("Give the name of the bookmark of each file, or an empty one.")
		}
	}
	if err := pageSourcesMayBeRewritten(docs); err != nil {
		return nil, err
	}
	return CombinarPDFConNombres(bookmarks, docs...)
}

// alReves da las páginas del documento con las elegidas en orden inverso, cada una en el sitio de
// otra de ellas. Las demás no se mueven.
func alReves(total int, elegidas []int) []int {
	sitios := slices.Compact(slices.Sorted(slices.Values(elegidas)))
	orden := make([]int, total)
	for i := range orden {
		orden[i] = i
	}
	for k, i := range sitios {
		orden[i] = sitios[len(sitios)-1-k]
	}
	return orden
}

const (
	// PageCombination is the combinar operation. Its marcadores field is in ApplyPageCombination.
	PageCombination = "combinar"
	// PageReversal is the invertir operation: the chosen pages, or all of them, back to front.
	PageReversal = "invertir"
	// PageInsertion is the insertar operation: blank pages, copies of the document's own
	// pages and pages of other documents, after a given page.
	PageInsertion = "insertar"
	// PageReplacement is the reemplazar operation: pages of other documents in the place
	// of some of the document's.
	PageReplacement = "reemplazar"
	// PageOfContents is the indice operation: a page listing the bookmarks, or several.
	PageOfContents = "indice"
)

// PageInsertionFields are the fields that ApplyPageInsertion reads:
//
//   - insertar: tras (0 is before the first page; empty, after the last), blancas (how many)
//     and paginas (its own pages to duplicate).
//   - reemplazar: paginas (the ones that go) and conservar ("1" keeps their form fields, links
//     and comments).
//   - both: de, the pages that come from each of the other documents; empty, all of them.
//   - indice: tras (empty, before the first page) and titulo.
var PageInsertionFields = []string{"tras", "blancas", "paginas", "de", "conservar", "titulo"}

// IsPageInsertion says whether the first document receives pages, of the others or new.
func IsPageInsertion(op string) bool {
	return op == PageInsertion || op == PageReplacement || op == PageOfContents
}

// ApplyPageInsertion runs PageInsertion, PageReplacement or PageOfContents. The first document
// receives the pages of the others.
func ApplyPageInsertion(op string, fields map[string]string, docs ...*PDFDoc) ([]byte, error) {
	if len(docs) == 0 {
		return nil, inputError("The PDF is missing.")
	}
	if len(docs) > MaxInputFiles {
		return nil, inputError(fmt.Sprintf("Too many files in a single request (maximum %d).", MaxInputFiles))
	}
	if err := pageSourcesMayBeRewritten(docs); err != nil {
		return nil, err
	}
	doc, otros := docs[0], docs[1:]
	own, err := optionalPages(fields["paginas"], doc)
	if err != nil {
		return nil, err
	}
	theirs := make([][]int, len(otros))
	for k, d := range otros {
		if theirs[k], err = optionalPages(fields["de"], d); err != nil {
			return nil, err
		}
	}
	if op == PageReplacement {
		return ReemplazarPaginasPDF(doc, Reemplazo{
			Paginas: own, Otros: otros, DeOtros: theirs, Conservar: fields["conservar"] == "1",
		})
	}
	ins := Insercion{Tras: doc.NumPaginas(), Repetidas: own, Otros: otros, DeOtros: theirs}
	if op == PageOfContents {
		ins.Tras = 0
	}
	for field, value := range map[string]*int{"tras": &ins.Tras, "blancas": &ins.Blancas} {
		raw := strings.TrimSpace(fields[field])
		if raw == "" {
			continue
		}
		n, err := strconv.Atoi(raw)
		if err != nil {
			return nil, inputError(fmt.Sprintf("%q is not a valid number.", raw))
		}
		*value = n
	}
	if op == PageOfContents {
		return PonerPaginaDeIndicePDF(doc, PaginaDeIndice{Tras: ins.Tras, Titulo: fields["titulo"]})
	}
	return InsertarPaginasPDF(doc, ins)
}

// optionalPages is PaginasPedidas, with nil for an empty selection.
func optionalPages(spec string, doc *PDFDoc) ([]int, error) {
	if strings.TrimSpace(spec) == "" {
		return nil, nil
	}
	return doc.PaginasPedidas(spec)
}

// Page assembly rewrites all object offsets; existing signatures cannot survive it.
func pageSourcesMayBeRewritten(docs []*PDFDoc) error {
	for _, doc := range docs {
		if doc == nil {
			return inputError("The PDF is missing.")
		}
		if doc.conservaFirmas() {
			return fmt.Errorf("%w: page assembly requires rewriting the document", ErrInvalidaFirmas)
		}
	}
	return nil
}

// MayBeRewritten fails with ErrInvalidaFirmas if rewriting the document would lose signatures
// nobody has agreed to lose. For what is done outside this package, like recognising text.
func MayBeRewritten(doc *PDFDoc) error { return pageSourcesMayBeRewritten([]*PDFDoc{doc}) }
