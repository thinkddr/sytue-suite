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
)

// ToolOperationResult preserves the PDF/JSON result and compression summary
// shared by authorized devices and the HTTP adapter.
type ToolOperationResult struct {
	Data        []byte
	ContentType string
	Compression *ResultadoCompresion
	// StillColored are the pages («1-3,7») where converting to grayscale left something as it was.
	StillColored string
	// Scans tells what was done to the scanned pages; nil in any other operation.
	Scans *ImprovedScans
	// NewDocument: the result is not the given document changed but another one, so nothing
	// is said about what the given one declared.
	NewDocument bool
}

// ImprovedScans are the scanned pages, the ones straightened and the ones with a cleaned
// image, each written as «1-3,7».
type ImprovedScans struct{ Scanned, Straightened, Cleaned string }

// ParseMargins reads the existing left,bottom,right,top selection in points.
func ParseMargins(raw string) ([4]float64, error) {
	var margins [4]float64
	parts := strings.Split(raw, ",")
	if len(parts) != 4 {
		return margins, inputError(`Give four margins in points: "left,bottom,right,top".`)
	}
	for i, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 10000 {
			return margins, inputError(fmt.Sprintf("%q is not a valid margin.", part))
		}
		margins[i] = value
	}
	return margins, nil
}

// ToolFields are the fields that ApplyToolOperation reads. «paginas» limits recortar, which puts
// the box in «caja», and its «margenes» can be «auto», the white margins of each page, or «quitar»
// (recortarDesdeCampos). comprimir takes «web» ("1") to write
// it so that it can be seen while it downloads (ComprimirParaLaWebPDF) and, for its level «a-medida»,
// «cambio», the JSON of OpcionesDeOptimizar. resumir-comentarios takes «agrupar»,
// «conpaginas» ("1"), «paginas» and «rotulos», a JSON object with its words (OpcionesResumen).
// texto-marcado takes those two, «formato» (txt, csv or md), «idioma», which decides the separator, and
// «lista»: with "comentarios", the answer is the sheet with all of them (ComentariosEnHojaPDF). escaneos
// takes «paginas», «enderezar» ("1"), and «papel» and «motas», from "0" to "3" (MejoraDeEscaneos).
// comprobar-imprenta and imprenta take the ones from «ppp» on: see revisarImprentaDesdeCampos and
// prepararImprentaDesdeCampos, which takes the name of the file in «nombre»; and tintas,
// «pagina», «escala», «sobreimpresion» and some of those (tintasDesdeCampos). tamano takes
// «paginas», «papel» ("width,height" in points), «orientacion», «contenido», «margen» and
// «posicion» (TamanoDePagina).
var ToolFields = []string{
	"op", "nivel", "web", "cambio", "margenes", "caja", "paginas", "idioma", "titulo", "nombre", "autor", "agrupar", "conpaginas", "rotulos", "formato", "lista",
	"enderezar", "papel", "motas", "orientacion", "contenido", "posicion",
	"ppp", "ppplinea", "sangre", "margen", "tinta", "condicion", "perfil", "marcas", "anotaciones",
	"pagina", "escala", "sobreimpresion",
}

// ApplyToolOperation transforms only the supplied in-memory document. Image
// import uses ImagenesAPDF directly, since it has no input PDF to parse.
func ApplyToolOperation(doc *PDFDoc, fields map[string]string) (ToolOperationResult, error) {
	result := ToolOperationResult{ContentType: "application/pdf"}
	if doc == nil {
		return result, inputError("The PDF is missing.")
	}
	op := strings.TrimSpace(fields["op"])
	if answer, reads, err := readWithTool(doc, op, fields); reads {
		if err == nil {
			result.ContentType = "application/json"
			result.Data, err = json.Marshal(answer)
		}
		return result, err
	}
	if slices.Contains([]string{"comprimir", "recortar", "archivo"}, op) {
		if err := MayBeRewritten(doc); err != nil {
			return result, err
		}
	}
	var err error
	switch op {
	case "comprimir":
		var summary ResultadoCompresion
		result.Data, summary, err = comprimirDesdeCampos(doc, fields)
		result.Compression = &summary
	case "recortar":
		result.Data, err = recortarDesdeCampos(doc, fields)
	case "tamano":
		result.Data, err = tamanoDesdeCampos(doc, fields)
	case "grises":
		var left []int
		result.Data, left, err = PasarAGrisesPDF(doc)
		result.StillColored = tramosDePaginas(left)
	case "escaneos":
		result.Data, result.Scans, err = mejorarEscaneosDesdeCampos(doc, fields)
	case "archivo":
		level := PDFA2B
		if strings.TrimSpace(fields["nivel"]) == "2A" {
			level = PDFA2A
		}
		result.Data, err = PrepararArchivoPDF(doc, OpcionesArchivo{Nivel: level, Idioma: strings.TrimSpace(fields["idioma"]), Titulo: strings.TrimSpace(fields["titulo"]), Autor: strings.TrimSpace(fields["autor"])})
		if _, known := errors.AsType[*OperationFailure](err); err != nil && !known {
			return result, &OperationFailure{Status: 400, Code: "pdf_archive_not_possible", Message: err.Error()}
		}
	case "resumir-comentarios":
		options := OpcionesResumen{Agrupar: strings.TrimSpace(fields["agrupar"]), ConPaginas: fields["conpaginas"] == "1"}
		if err := options.leer(doc, fields); err != nil {
			return result, err
		}
		result.NewDocument = true
		result.Data, err = ResumirComentariosPDF(doc, options)
	case "imprenta":
		result.Data, err = prepararImprentaDesdeCampos(doc, fields)
	default:
		return result, inputError(fmt.Sprintf("%q is not a valid operation.", op))
	}
	return result, err
}

// readWithTool answers the operations that only look at the document; reads is false for
// the others.
func readWithTool(doc *PDFDoc, op string, fields map[string]string) (answer any, reads bool, err error) {
	switch op {
	case "comprobar-imprenta":
		answer, err = revisarImprentaDesdeCampos(doc, fields)
	case "tintas":
		answer, err = tintasDesdeCampos(doc, fields)
	case "texto-marcado":
		var options OpcionesResumen
		if err := options.leer(doc, fields); err != nil {
			return nil, true, err
		}
		if fields["lista"] == "comentarios" {
			answer, err = ComentariosEnHojaPDF(doc, fields["idioma"], options)
		} else {
			answer, err = TextoMarcadoPDF(doc, strings.TrimSpace(fields["formato"]), fields["idioma"], options)
		}
	case "comprobar-archivo":
		answer = doc.ComprobarArchivo()
	case "optimizable":
		answer = doc.OptimizablePDF()
	case "texto-paginas":
		paginas, err := TextoPorPaginaPDF(doc)
		if err != nil {
			return nil, true, err
		}
		answer = map[string]any{"paginas": paginas}
	default:
		return nil, false, nil
	}
	return answer, true, err
}

func (o *OpcionesResumen) leer(doc *PDFDoc, fields map[string]string) (err error) {
	if o.Paginas, err = optionalPages(fields["paginas"], doc); err != nil {
		return err
	}
	return o.leerRotulos(fields["rotulos"])
}

func (o *OpcionesResumen) leerRotulos(raw string) error {
	if raw == "" {
		return nil
	}
	return DecodeOperationJSON(raw, "rotulos", &o.Rotulos)
}

// ToolOperationHeaders retains the existing informational response names.
func ToolOperationHeaders(result ToolOperationResult) map[string]string {
	headers := map[string]string{}
	if c := result.Compression; c != nil {
		headers["X-Sytue-Bytes-Antes"], headers["X-Sytue-Bytes-Despues"], headers["X-Sytue-Ahorro"] = strconv.Itoa(c.Antes), strconv.Itoa(c.Despues), strconv.Itoa(c.Ahorro())
	}
	if result.StillColored != "" {
		headers["X-Sytue-Con-Color"] = result.StillColored
	}
	if s := result.Scans; s != nil {
		headers["X-Sytue-Escaneadas"], headers["X-Sytue-Enderezadas"], headers["X-Sytue-Limpias"] = s.Scanned, s.Straightened, s.Cleaned
	}
	return headers
}
