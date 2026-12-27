// SPDX-License-Identifier: Apache-2.0
package pdf

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// EditOperationInput separates the optional replacement image, or the file to
// attach, from form data. The caller owns authorization and parsing; this engine
// performs no I/O.
type EditOperationInput struct {
	Fields     map[string]string
	Image      []byte
	Attachment []byte
}

// editOperationFields son los campos de `/pdf/edit`.
var editOperationFields = []string{
	"op", "pagina", "cambios", "busqueda", "division", "aplicar", "elegidas", "visibles", "marcadores", "tramos",
	"nombre", "descripcion", "cual", "x", "y", "autor", "cambio", "paginas", "rect", "idioma", "rehacer",
	"apertura", "texto", "multimedia", "transicion", "exportar", "escala",
}

// EditOperationFields lists the form fields `/pdf/edit` reads, for the service
// and the device alike: a field missing from one of them is an operation that
// works in one place and not in the other.
func EditOperationFields() []string { return slices.Clone(editOperationFields) }

// EditOperationFile names the file an edit operation takes and its size limit:
// the replacement image, or the file to attach or to play. Empty when it takes none.
func EditOperationFile(op string) (field string, limit int) {
	switch strings.TrimSpace(op) {
	case "imagen", "poner-imagen", "cambiar-multimedia":
		return "imagen", MaxOperationFileBytes
	case "adjuntar", "poner-multimedia":
		return "adjunto", MaxAttachmentBytes
	}
	return "", 0
}

// SetFile puts the file the operation takes where it belongs (EditOperationFile).
func (in *EditOperationInput) SetFile(data []byte) {
	if field, _ := EditOperationFile(in.Fields["op"]); field == "adjunto" {
		in.Attachment = data
	} else {
		in.Image = data
	}
}

type EditOperationResult struct {
	Data         []byte
	ContentType  string
	Replacements *int
	// SubstitutedLetters cuenta las letras visibles del texto nuevo que la fuente
	// del documento no tenía y se escribieron con la de sustitución (0 = ninguna):
	// la pantalla puede avisar de que esas letras salen con otra tipografía.
	SubstitutedLetters int
	// LettersAsText cuenta las que no se han podido pasar a trazados y siguen siendo texto.
	LettersAsText int
}

func editJSONResult(value any) (EditOperationResult, error) {
	raw, err := json.Marshal(value)
	return EditOperationResult{Data: raw, ContentType: "application/json"}, err
}

// ApplyEditOperation shares the existing content editor across HTTP and devices.
func ApplyEditOperation(doc *PDFDoc, input EditOperationInput) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	if doc == nil {
		return result, inputError("The PDF is missing.")
	}
	fields := input.Fields
	op := strings.TrimSpace(fields["op"])
	if editChangesSigned(op, fields) && doc.conservaFirmas() {
		return result, fmt.Errorf("%w: editing content changes a signed document", ErrInvalidaFirmas)
	}
	var err error
	switch op {
	case "", "accesibilidad", "acciones", "analizar", "articulos", "buscar-zonas", "capas-puestas", "censura-pendiente", "contar", "destinos", "espacio", "fuentes", "imagenes", "objetos", "proponer-division", "proponer-indice", "refluido", "textos":
		found, err := readForEditing(doc, op, fields)
		if err != nil {
			return result, err
		}
		return editJSONResult(found)
	case "texto":
		var changes []CambioDeTexto
		if err := DecodeOperationJSON(fields["cambios"], "cambios", &changes); err != nil {
			return result, err
		}
		var informe informeEdicion
		result.Data, informe, err = editarTexto(doc, changes)
		result.SubstitutedLetters = informe.sustituidas
	case "buscar-reemplazar":
		return applyEditSearch(doc, fields)
	case "imagen", "poner-imagen":
		return applyEditImage(doc, op, input)
	case "bloque", "poner-texto":
		return applyEditText(doc, op, fields)
	case "capas":
		return applyEditLayers(doc, fields)
	case "indice", "apertura", "cambiar-articulo", "cambiar-destino", "quitar-acciones", "rotulos":
		return applyEditCatalog(doc, op, fields)
	case "etiquetar", "etiquetas":
		return applyEditTags(doc, op, fields)
	case "adjuntar", "quitar-adjunto":
		return applyEditAttachment(doc, op, input)
	case "poner-multimedia", "cambiar-multimedia", "quitar-multimedia":
		return applyEditMedia(doc, op, input)
	case "transiciones":
		return applyEditTransitions(doc, fields)
	case "escala-pagina":
		return applyEditPageScale(doc, fields)
	case "exportar":
		return applyExport(doc, fields)
	default:
		return result, inputError(fmt.Sprintf("%q is not a valid operation. Use accesibilidad, acciones, quitar-acciones, etiquetar, etiquetas, analizar, apertura, articulos, texto, buscar-reemplazar, buscar-zonas, capas-puestas, censura-pendiente, contar, destinos, espacio, fuentes, imagenes, objetos, proponer-division, proponer-indice, refluido, imagen, poner-imagen, textos, bloque, poner-texto, capas, indice, cambiar-articulo, cambiar-destino, rotulos, adjuntar, quitar-adjunto, poner-multimedia, cambiar-multimedia, quitar-multimedia, transiciones, escala-pagina or exportar.", op))
	}
	return result, err
}

// applyEditCatalog changes how the document is gone through, not its pages: its bookmarks, what
// its pages are called and how it opens.
func applyEditCatalog(doc *PDFDoc, op string, fields map[string]string) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	var err error
	switch op {
	case "indice":
		var bookmarks []Marcador
		if strings.TrimSpace(fields["marcadores"]) != "" {
			if err := DecodeOperationJSON(fields["marcadores"], "marcadores", &bookmarks); err != nil {
				return result, err
			}
		}
		result.Data, err = EscribirIndicePDF(doc, bookmarks)
	case "apertura":
		var opening VistaInicial
		if err := DecodeOperationJSON(fields["apertura"], "apertura", &opening); err != nil {
			return result, err
		}
		result.Data, err = CambiarVistaInicialPDF(doc, opening)
	case "cambiar-articulo":
		var change CambioDeArticulo
		if err := DecodeOperationJSON(fields["cambio"], "cambio", &change); err != nil {
			return result, err
		}
		result.Data, err = CambiarArticuloPDF(doc, change)
	case "cambiar-destino":
		var change CambioDeDestino
		if err := DecodeOperationJSON(fields["cambio"], "cambio", &change); err != nil {
			return result, err
		}
		result.Data, err = CambiarDestinoPDF(doc, change)
	case "quitar-acciones":
		var change CambioDeAcciones
		if err := DecodeOperationJSON(fields["cambio"], "cambio", &change); err != nil {
			return result, err
		}
		result.Data, err = QuitarAccionesPDF(doc, change)
	default:
		var ranges []TramoDeRotulos
		if err := DecodeOperationJSON(fields["tramos"], "tramos", &ranges); err != nil {
			return result, err
		}
		result.Data, err = EscribirRotulosPDF(doc, ranges)
	}
	return result, err
}

// readForEditing answers the operations that only look: what can be edited, or where it is.
func readForEditing(doc *PDFDoc, op string, fields map[string]string) (any, error) {
	switch op {
	case "accesibilidad":
		return AccesibilidadPDF(doc), nil
	case "articulos":
		return map[string]any{"articulos": doc.ArticulosDelDocumento()}, nil
	case "buscar-zonas":
		var b BusquedaDeZonas
		if err := DecodeOperationJSON(fields["busqueda"], "busqueda", &b); err != nil {
			return nil, err
		}
		return doc.BuscarZonasPDF(b)
	case "capas-puestas":
		return map[string]any{"capas": doc.CapasPuestas()}, nil
	case "censura-pendiente":
		return map[string]any{"marcas": doc.MarcasDeCensura()}, nil
	case "contar":
		return countWords(doc.Vista(), fields)
	case "acciones":
		return doc.AccionesPDF(), nil
	case "destinos":
		return doc.DestinosConNombre(), nil
	case "espacio":
		return doc.EspacioPDF(), nil
	case "fuentes":
		return map[string]any{"fuentes": doc.FuentesPDF()}, nil
	case "proponer-division":
		var p DivisionPedida
		if err := DecodeOperationJSON(fields["division"], "division", &p); err != nil {
			return nil, err
		}
		return doc.ProponerDivision(p)
	case "proponer-indice":
		return doc.MarcadoresDeTitulos(), nil
	case "imagenes", "objetos", "refluido", "textos":
		return readPages(doc, op, fields)
	default: // analizar
		page, err := ParseOptionalInteger(fields["pagina"], 1, doc.NumPaginas())
		if err != nil {
			return nil, err
		}
		return doc.AnalizarEdicion(page - 1)
	}
}

// readPages answers the ones that look at some pages, one by one.
func readPages(doc *PDFDoc, op string, fields map[string]string) (any, error) {
	if op == "refluido" {
		doc = doc.Vista()
	}
	pages, err := ParsePageSelection(fields["paginas"], doc.NumPaginas())
	if err != nil {
		return nil, err
	}
	switch op {
	case "imagenes":
		return map[string]any{op: doc.ImagenesDeLasPaginas(pages)}, nil
	case "objetos":
		return map[string]any{op: doc.ObjetosDeLasPaginas(pages)}, nil
	case "refluido":
		return map[string]any{"paginas": doc.PaginasRefluidas(pages)}, nil
	default:
		return map[string]any{op: doc.TextosDeLasPaginas(pages)}, nil
	}
}

// countWords counts the words of some pages, or of all of them, and of the selected text if any.
func countWords(doc *PDFDoc, fields map[string]string) (any, error) {
	pages, err := somePages(doc, fields)
	if err != nil {
		return nil, err
	}
	found := map[string]Recuento{"paginas": doc.ContarPalabras(pages)}
	if fields["texto"] != "" {
		found["seleccion"] = ContarTexto(fields["texto"])
	}
	return found, nil
}

// somePages are those written in `paginas`, or all of them.
func somePages(doc *PDFDoc, fields map[string]string) ([]int, error) {
	return doc.PaginasPedidas(fields["paginas"])
}

// applyEditTransitions sets how some pages come in when presenting, and how long they stay.
func applyEditTransitions(doc *PDFDoc, fields map[string]string) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	var transition Transicion
	if err := DecodeOperationJSON(fields["transicion"], "transicion", &transition); err != nil {
		return result, err
	}
	pages, err := somePages(doc, fields)
	if err != nil {
		return result, err
	}
	result.Data, err = CambiarTransicionesPDF(doc, pages, transition)
	return result, err
}

// applyEditPageScale sets or clears the /VP measurement scale on the selected pages (`paginas`
// or single 1-based `pagina`; empty = all pages). `escala` is JSON of EscalaPagina; scale <= 0
// removes /VP.
func applyEditPageScale(doc *PDFDoc, fields map[string]string) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	var ep EscalaPagina
	if err := DecodeOperationJSON(fields["escala"], "escala", &ep); err != nil {
		return result, err
	}
	var (
		pages []int
		err   error
	)
	if strings.TrimSpace(fields["paginas"]) == "" && strings.TrimSpace(fields["pagina"]) != "" {
		page, perr := ParseOptionalInteger(fields["pagina"], 1, doc.NumPaginas())
		if perr != nil {
			return result, perr
		}
		pages = []int{page - 1}
	} else {
		pages, err = somePages(doc, fields)
		if err != nil {
			return result, err
		}
	}
	result.Data, err = CambiarEscalaPaginasPDF(doc, pages, ep)
	return result, err
}

// applyExport writes some pages, or all of them, in an office format or as images: `exportar` says
// which one and how (pdfoficina.Opciones). The document itself is left alone.
func applyExport(doc *PDFDoc, fields map[string]string) (EditOperationResult, error) {
	var result EditOperationResult
	var how pdfoficina.Opciones
	if err := DecodeOperationJSON(fields["exportar"], "exportar", &how); err != nil {
		return result, err
	}
	if result.ContentType = pdfoficina.TipoDe(how.Formato); result.ContentType == "" {
		return result, inputError(fmt.Sprintf("%q is not a valid format. Use docx, xlsx, pptx, html, txt, png, jpg or tiff.", how.Formato))
	}
	if may := doc.PermisosDelDocumento(); may.SoloConClaveDeDueno && !may.Copiar {
		return result, ErrNoSeCopia
	}
	doc = doc.Vista()
	pages, err := somePages(doc, fields)
	if err != nil {
		return result, err
	}
	if how.Formato.EsImagen() {
		result.Data, result.ContentType, err = doc.enImagenes(pages, how)
		return result, err
	}
	read, err := doc.ParaOficina(pages, how)
	if err != nil {
		return result, err
	}
	result.Data, err = pdfoficina.Escribir(read, how)
	if errors.Is(err, pdfoficina.ErrVacio) {
		err = ErrNadaQueConvertir
	}
	return result, err
}

// editChangesSigned: the operation changes what a signature covers, so it needs
// leave to invalidate it. Reading does not; and a file attached to a page is a
// comment that, like annotating, is appended without touching the signature,
// its certification saying what is refused.
func editChangesSigned(op string, fields map[string]string) bool {
	switch op {
	case "", "accesibilidad", "acciones", "analizar", "articulos", "buscar-zonas", "capas-puestas", "censura-pendiente", "contar", "destinos", "espacio", "exportar", "fuentes", "imagenes", "objetos", "proponer-division", "proponer-indice", "refluido", "textos":
		return false
	case "buscar-reemplazar":
		return fields["aplicar"] == "1"
	case "adjuntar":
		return strings.TrimSpace(fields["pagina"]) == ""
	}
	return true
}

// applyEditTags tags a document that has no tags (`idioma`, and `rehacer=1` to replace the
// ones it has), or corrects the ones it has (`cambios`).
func applyEditTags(doc *PDFDoc, op string, fields map[string]string) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	var err error
	if op == "etiquetar" {
		result.Data, err = EtiquetarPDF(doc, OpcionesDeEtiquetado{
			Idioma: strings.TrimSpace(fields["idioma"]), Rehacer: fields["rehacer"] == "1",
		})
		return result, err
	}
	var changes CambiosDeEtiquetas
	if err := DecodeOperationJSON(fields["cambios"], "cambios", &changes); err != nil {
		return result, err
	}
	result.Data, err = CambiarEtiquetasPDF(doc, changes)
	return result, err
}

// CambioDeCapas es lo que se le hace a una o varias capas, además de verlas o no.
type CambioDeCapas struct {
	// Hacer es «borrar» (con lo que llevan), «juntar» (todas pasan a ser Con), «aplanar» (todas,
	// como se ven), «renombrar» o «mover» (Pasos puestos abajo o, si es negativo, arriba).
	Hacer  string `json:"hacer"`
	Capas  []int  `json:"capas"`
	Con    int    `json:"con"`
	Nombre string `json:"nombre"`
	Pasos  int    `json:"pasos"`
}

// applyEditLayers shows the layers listed in `visibles` and hides the rest, or does to them what
// `cambio` says (CambioDeCapas).
func applyEditLayers(doc *PDFDoc, fields map[string]string) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	var err error
	if strings.TrimSpace(fields["cambio"]) != "" {
		var change CambioDeCapas
		if err = DecodeOperationJSON(fields["cambio"], "cambio", &change); err == nil {
			result.Data, err = change.aplicar(doc)
		}
		return result, err
	}
	var visible []int
	if strings.TrimSpace(fields["visibles"]) != "" {
		if visible, err = ParseNonNegativeIndices(fields["visibles"]); err != nil {
			return result, err
		}
	}
	result.Data, err = CambiarCapasPDF(doc, visible)
	return result, err
}

func (c CambioDeCapas) aplicar(doc *PDFDoc) ([]byte, error) {
	switch c.Hacer {
	case "borrar":
		return BorrarCapasPDF(doc, c.Capas)
	case "juntar":
		return JuntarCapasPDF(doc, c.Capas, c.Con)
	case "aplanar":
		return AplanarCapasPDF(doc)
	case "renombrar", "mover":
		if len(c.Capas) != 1 {
			return nil, inputError("Choose one layer.")
		}
		if c.Hacer == "mover" {
			return MoverCapaPDF(doc, c.Capas[0], c.Pasos)
		}
		return RenombrarCapaPDF(doc, c.Capas[0], c.Nombre)
	}
	return nil, inputError(fmt.Sprintf("%q can't be done to a layer. Use borrar, juntar, aplanar, renombrar or mover.", c.Hacer))
}

// applyEditAttachment adds the file sent as `adjunto`, or removes the attachment
// named by `nombre` and `cual` (as listed and extracted).
func applyEditAttachment(doc *PDFDoc, op string, input EditOperationInput) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	var err error
	if op == "adjuntar" {
		if len(input.Attachment) == 0 {
			return result, inputError(`Send the "adjunto" file to attach.`)
		}
		f := input.Fields
		if strings.TrimSpace(f["pagina"]) == "" {
			result.Data, err = AdjuntarFicheroPDF(doc, f["nombre"], input.Attachment, f["descripcion"])
			return result, err
		}
		donde, err := attachmentPlace(doc, f)
		if err != nil {
			return result, err
		}
		result.Data, err = AdjuntarFicheroEnPaginaPDF(doc, f["nombre"], input.Attachment, f["descripcion"], donde)
		return result, err
	}
	name, which, err := attachmentChoice(input.Fields)
	if err != nil {
		return result, err
	}
	result.Data, err = QuitarAdjuntoPDF(doc, name, which)
	return result, err
}

// applyEditMedia puts the video or the sound sent as `adjunto` in the `rect` of a page, or
// changes or removes the one listed with the id `multimedia`: its place and its picture (the
// file `imagen`).
func applyEditMedia(doc *PDFDoc, op string, input EditOperationInput) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	f := input.Fields
	var rect *[4]float64
	if strings.TrimSpace(f["rect"]) != "" {
		rect = &[4]float64{}
		if err := DecodeOperationJSON(f["rect"], "rect", rect); err != nil {
			return result, err
		}
	}
	var err error
	switch op {
	case "poner-multimedia":
		page, err := ParseOptionalInteger(f["pagina"], 1, doc.NumPaginas())
		if err != nil {
			return result, err
		}
		if len(input.Attachment) == 0 || rect == nil {
			return result, inputError(`Send the "adjunto" file and the "rect" it goes in.`)
		}
		result.Data, err = PonerMultimediaPDF(doc, MedioNuevo{Pagina: page - 1, Rect: *rect, Nombre: f["nombre"], Datos: input.Attachment})
		return result, err
	case "cambiar-multimedia":
		if len(input.Image) > MaxOperationFileBytes {
			return result, inputError(`The "imagen" file is too large.`)
		}
		result.Data, err = CambiarMultimediaPDF(doc, f["multimedia"], rect, input.Image)
	default:
		result.Data, err = QuitarMultimediaPDF(doc, f["multimedia"])
	}
	return result, err
}

// attachmentPlace reads where a file attached to a page goes: `pagina` (from 1)
// and, optionally, `x` and `y`, the top left corner of its icon in page points,
// moved inside the page if it falls off an edge. Without them it goes in the
// top left corner of the page, inside the margin.
func attachmentPlace(doc *PDFDoc, f map[string]string) (AdjuntoEnPagina, error) {
	page, err := ParseOptionalInteger(f["pagina"], 1, doc.NumPaginas())
	if err != nil {
		return AdjuntoEnPagina{}, err
	}
	caja := doc.paginas[page-1].Caja
	donde := AdjuntoEnPagina{Pagina: page - 1, X: caja[0] + 24, Y: caja[3] - 24, Autor: f["autor"]}
	for _, c := range []struct {
		campo    string
		v        *float64
		min, max float64
	}{{"x", &donde.X, caja[0], caja[2] - ladoDelClip}, {"y", &donde.Y, caja[1] + ladoDelClip, caja[3]}} {
		s := strings.TrimSpace(f[c.campo])
		if s == "" {
			continue
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || !(v >= c.min-ladoDelClip && v <= c.max+ladoDelClip) { // «!(…)»: NaN no cabe
			return AdjuntoEnPagina{}, inputError(fmt.Sprintf("%q is not a position on page %d.", s, page))
		}
		*c.v = math.Min(math.Max(v, c.min), c.max)
	}
	return donde, nil
}

func applyEditSearch(doc *PDFDoc, fields map[string]string) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	var search BusquedaReemplazo
	if err := DecodeOperationJSON(fields["busqueda"], "busqueda", &search); err != nil {
		return result, err
	}
	if fields["aplicar"] != "1" {
		matches, err := doc.BuscarParaReemplazar(search)
		if err != nil {
			return result, err
		}
		return editJSONResult(map[string]any{"coincidencias": matches})
	}
	var selected []Coincidencia
	if fields["elegidas"] != "" {
		if err := DecodeOperationJSON(fields["elegidas"], "elegidas", &selected); err != nil {
			return result, err
		}
	}
	data, count, informe, err := reemplazarEnDocumento(doc, search, selected)
	return EditOperationResult{
		Data: data, ContentType: "application/pdf", Replacements: &count,
		SubstitutedLetters: informe.sustituidas,
	}, err
}

// applyEditText changes the blocks of text named in `cambio`, or adds the one it describes.
func applyEditText(doc *PDFDoc, op string, fields map[string]string) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	if op == "poner-texto" {
		var text TextoNuevo
		err := DecodeOperationJSON(fields["cambio"], "cambio", &text)
		if err != nil {
			return result, err
		}
		result.Data, err = PonerTextoPDF(doc, text)
		return result, err
	}
	var change CambioDeTextoPuesto
	if err := DecodeOperationJSON(fields["cambio"], "cambio", &change); err != nil {
		return result, err
	}
	data, informe, err := cambiarTextoPuesto(doc, change)
	result.Data, result.SubstitutedLetters, result.LettersAsText = data, informe.sustituidas, informe.comoTexto
	return result, err
}

// applyEditImage changes the images named in `cambio`, or puts a new one on `paginas`.
func applyEditImage(doc *PDFDoc, op string, input EditOperationInput) (EditOperationResult, error) {
	result := EditOperationResult{ContentType: "application/pdf"}
	if len(input.Image) > MaxOperationFileBytes {
		return result, inputError(`The "imagen" file is too large.`)
	}
	if op == "imagen" {
		var change CambioDeObjeto
		if err := DecodeOperationJSON(input.Fields["cambio"], "cambio", &change); err != nil {
			return result, err
		}
		change.Fichero = input.Image
		data, count, err := CambiarObjetoPDF(doc, change)
		result.Data, result.Replacements = data, &count
		return result, err
	}
	if len(input.Image) == 0 {
		return result, inputError("The image to add is missing.")
	}
	var rect [4]float64
	if err := DecodeOperationJSON(input.Fields["rect"], "rect", &rect); err != nil {
		return result, err
	}
	pages, err := ParsePageSelection(input.Fields["paginas"], doc.NumPaginas())
	if err != nil {
		return result, err
	}
	at, err := ParseOptionalInteger(input.Fields["pagina"], pages[0]+1, doc.NumPaginas())
	if err != nil {
		return result, err
	}
	result.Data, err = PonerImagenPDF(doc, pages, at-1, rect, input.Image)
	return result, err
}

func EditOperationHeaders(result EditOperationResult) map[string]string {
	headers := map[string]string{}
	if result.Replacements != nil {
		headers["X-Sytue-Reemplazos"] = strconv.Itoa(*result.Replacements)
	}
	if result.SubstitutedLetters > 0 {
		headers["X-Sytue-Letras-Sustituidas"] = strconv.Itoa(result.SubstitutedLetters)
	}
	if result.LettersAsText > 0 {
		headers["X-Sytue-Letras-Como-Texto"] = strconv.Itoa(result.LettersAsText)
	}
	return headers
}
