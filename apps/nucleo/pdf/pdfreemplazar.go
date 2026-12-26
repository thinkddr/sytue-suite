// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
)

// Reemplazo son las páginas de un documento que se cambian por las de otros.
type Reemplazo struct {
	// Paginas son las que se quitan (desde 0). La primera la ocupa la primera de las
	// nuevas, y así; si no hay tantas de unas como de otras, tienen que ir seguidas.
	Paginas []int
	// Otros son los documentos de los que salen las nuevas, y DeOtros, cuáles de cada
	// uno, como en Insercion.
	Otros   []*PDFDoc
	DeOtros [][]int
	// Conservar deja en su sitio los campos, los enlaces y los comentarios de las que
	// se quitan: es cambiar el papel de debajo.
	Conservar bool
}

// ErrPaginasQueNoCasan: hay que dar tantas páginas nuevas como se quitan, o quitar unas
// que vayan seguidas; y tantas, siempre, si se conserva lo que llevan puesto.
var ErrPaginasQueNoCasan = &OperationFailure{
	Status: 422, Code: "pdf_pages_mismatch",
	Message: "Give as many new pages as pages are replaced, or replace consecutive pages.",
}

// ReemplazarPaginasPDF cambia páginas de `doc` por las de otros documentos. El documento
// sigue siendo el mismo (pdfreparto.go), y lo que llevaba a una página quitada —un
// marcador, un enlace, un destino con nombre, el rótulo— lleva a la que ocupa su sitio.
// De los otros solo viajan las páginas, con sus notas, sus enlaces y sus campos: ni sus
// marcadores ni sus adjuntos.
func ReemplazarPaginasPDF(doc *PDFDoc, r Reemplazo) ([]byte, error) {
	donde, err := r.puestos(doc.NumPaginas())
	if err != nil {
		return nil, err
	}
	total := doc.NumPaginas()
	e := NuevoEnsambladorPDF()
	e.base = doc
	e.prepararUnion(append([]*PDFDoc{doc}, r.Otros...))
	e.reparto = repartoReemplazar
	nuevas := e.paginasDeOtros(r.Otros, r.DeOtros)
	if len(nuevas) == 0 {
		return nil, inputError("The PDF with the new pages has none.")
	}
	iguales := len(nuevas) == len(r.Paginas)
	if !iguales && (r.Conservar || !seguidas(r.Paginas)) {
		return nil, ErrPaginasQueNoCasan
	}
	nums := e.apartarReemplazo(doc, r.Paginas, nuevas)
	if !r.Conservar {
		quedan := make([]int, 0, total)
		for i := range total {
			if _, quitada := donde[i]; !quitada {
				quedan = append(quedan, i)
			}
		}
		e.excluirAnotacionesDeOtras(doc, quedan)
	}

	// anadir pone la nueva `k` en el sitio de la página `vieja` del documento, o detrás
	// de las que ya van si es una de más (-1).
	anadir := func(k, vieja int) error {
		if err := e.anadirPagina(nuevas[k].doc, nuevas[k].i, 0, opcionesPagina{num: nums[k]}); err != nil {
			return err
		}
		pp := e.ultimaPendiente()
		pp.sustituye = vieja + 1
		if r.Conservar {
			e.conservarAnotaciones(doc, doc.paginas[vieja], pp)
		}
		return nil
	}
	for i := range total {
		k, quitada := donde[i]
		var err error
		switch {
		case !quitada:
			err = e.AnadirPagina(doc, i, 0)
		case k < len(nuevas):
			err = anadir(k, i)
		}
		// Las que sobran, detrás de la última de las quitadas, que van seguidas.
		if quitada && k == len(r.Paginas)-1 {
			for x := len(r.Paginas); x < len(nuevas) && err == nil; x++ {
				err = anadir(x, -1)
			}
		}
		if err != nil {
			return nil, err
		}
	}
	return e.Bytes()
}

// puestos comprueba las páginas que se quitan y dice el puesto de cada una en la lista.
func (r Reemplazo) puestos(total int) (map[int]int, error) {
	switch {
	case total == 0:
		return nil, inputError("The document has no pages.")
	case len(r.Paginas) == 0:
		return nil, inputError(`Give the pages, for example "1,3,5-8".`)
	case len(r.Otros) == 0:
		return nil, inputError("The PDF with the new pages is missing.")
	}
	donde := make(map[int]int, len(r.Paginas))
	for k, i := range r.Paginas {
		if _, dos := donde[i]; dos || i < 0 || i >= total {
			return nil, inputError(fmt.Sprintf("Page %d cannot be replaced twice, or does not exist.", i+1))
		}
		donde[i] = k
	}
	return donde, nil
}

// seguidas dice si las páginas van una detrás de otra.
func seguidas(paginas []int) bool {
	for k := 1; k < len(paginas); k++ {
		if paginas[k] != paginas[k-1]+1 {
			return false
		}
	}
	return true
}

// apartarReemplazo aparta el número de cada página nueva y apunta con él la que quita:
// quien la nombre —un enlace de otra página, un marcador, el /P de una nota suya— acaba
// en la nueva. Si hay menos nuevas que quitadas, las de más van a la última.
func (e *PDFEnsamblador) apartarReemplazo(doc *PDFDoc, quitadas []int, nuevas []paginaDe) []int {
	nums := make([]int, len(nuevas))
	for k, n := range nuevas {
		nums[k] = e.reservar()
		if num := n.doc.paginas[n.i].num; num != 0 {
			if _, ya := e.copiados[origenObj{n.doc, num}]; !ya {
				e.copiados[origenObj{n.doc, num}] = nums[k]
			}
		}
	}
	e.sustituidas = make(map[int]bool, len(quitadas))
	for k, i := range quitadas {
		e.sustituidas[i] = true
		if num := doc.paginas[i].num; num != 0 {
			e.copiados[origenObj{doc, num}] = nums[min(k, len(nums)-1)]
		}
	}
	// El mismo objeto puede ser dos páginas: si una se queda, sigue siendo ella.
	for i, p := range doc.paginas {
		if !e.sustituidas[i] {
			delete(e.copiados, origenObj{doc, p.num})
		}
	}
	return nums
}

// conservarAnotaciones pone en la página nueva `pp` las anotaciones de la que quita, detrás
// de las suyas. Se quedan donde estaban, y sin su etiqueta de accesibilidad: el árbol de la
// página quitada se va con su texto.
func (e *PDFEnsamblador) conservarAnotaciones(doc *PDFDoc, vieja PDFPagina, pp *paginaPendiente) {
	anots, _ := doc.resolver(vieja.dict["Annots"]).(pdfArray)
	copia, _ := e.copiarValor(doc, anots).(pdfArray)
	if len(copia) == 0 {
		return
	}
	for _, a := range copia {
		if dict, ok := e.deSalida(a).(pdfDict); ok {
			delete(dict, "StructParent")
		}
	}
	pp.dict["Annots"] = append(e.arrayDeSalida(pp.dict["Annots"]), copia...)
	e.reserializarPendiente(pp)
}
