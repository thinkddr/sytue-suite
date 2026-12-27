// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Operation limits are shared by authorized devices and the legacy HTTP adapter.
const (
	MaxOperationJSONBytes = 8 << 20
	MaxOperationFileBytes = 256 << 10
)

// FormOperationInput contains only caller-supplied operation data. The caller
// owns authorization and PDF parsing; this engine performs no I/O or storage.
type FormOperationInput struct {
	Fields       map[string]string
	Filename     string
	Data         []byte
	DataProvided bool
}

// FormOperationResult retains the existing PDF/JSON/XFDF response contract.
type FormOperationResult struct {
	Data           []byte
	ContentType    string
	ImportedFields int
	// Comments dice qué se hizo con cada comentario, tras `importar-comentarios`.
	Comments *ComentariosImportados
	// Report dice qué entró y qué no, tras `reunir` y `repartir` (ApplyFormSheet).
	Report *InformeDeDatos
}

// DecodeOperationJSON preserves strict field validation and input limits across
// native and HTTP operations. More than one JSON value is never an edit request.
func DecodeOperationJSON(raw, field string, destination any) error {
	if strings.TrimSpace(raw) == "" {
		return inputError(fmt.Sprintf("The %q field is missing.", field))
	}
	if len(raw) > MaxOperationJSONBytes {
		return &OperationFailure{Status: 413, Code: "payload_too_large", Message: "The file is larger than the maximum allowed size."}
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return inputError(fmt.Sprintf("The %q field is not valid JSON: %v", field, err))
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return inputError(fmt.Sprintf("The %q field must contain a single JSON value.", field))
	}
	return nil
}

// UploadedDocumentName retains the informational file name, without exposing a
// caller's local path in exported XFDF. It never resolves a filesystem location.
func UploadedDocumentName(name string) string {
	if index := strings.LastIndexAny(name, `/\`); index >= 0 {
		return name[index+1:]
	}
	return name
}

// changeFieldsOperation changes the fields themselves, not what they hold.
func changeFieldsOperation(doc *PDFDoc, operation string, input FormOperationInput) (FormOperationResult, error) {
	if doc.conservaFirmas() {
		return FormOperationResult{}, fmt.Errorf("%w: creating, changing or flattening fields changes a signed document", ErrInvalidaFirmas)
	}
	switch operation {
	case "crear":
		return fieldsOperation(doc, input, AnadirCamposPDF)
	case "cambiar":
		return fieldsOperation(doc, input, CambiarCamposPDF)
	case "ordenar":
		return fieldsOperation(doc, input, OrdenarCamposPDF)
	case "duplicar":
		return fieldsOperation(doc, input, DuplicarCamposPDF)
	}
	data, err := AplanarFormularioPDF(doc)
	return formPDFResult(data), err
}

// FormFields are the fields that ApplyFormOperation reads.
var FormFields = []string{"op", "pagina", "campos", "valores", "ocultar", "imagenes", "restablecer", "formato", "idioma"}

// ApplyFormOperation is the single dispatcher for the form operations and for taking
// comments in and out, which travel in the same formats. It calls the maintained PDF editor and XFDF codec directly.
func ApplyFormOperation(doc *PDFDoc, input FormOperationInput) (FormOperationResult, error) {
	if doc == nil {
		return FormOperationResult{}, inputError("The PDF is missing.")
	}
	operation := strings.TrimSpace(input.Fields["op"])
	switch operation {
	case "", "leer":
		return formJSONResult(map[string]any{"campos": conAvisos(doc.CamposDelFormulario()), "xfa": doc.FormularioXFA()})
	case "detectar":
		page, err := ParseOptionalInteger(input.Fields["pagina"], 1, doc.NumPaginas())
		if err != nil {
			return FormOperationResult{}, err
		}
		proposals, err := doc.DetectarCamposPDF(page - 1)
		if err != nil {
			return FormOperationResult{}, err
		}
		return formJSONResult(map[string]any{"propuestas": proposals})
	case "exportar-datos":
		return exportFormData(doc, input)
	case "exportar-comentarios", "importar-comentarios":
		return commentsOperation(doc, operation, input)
	case "crear", "cambiar", "ordenar", "duplicar", "aplanar":
		return changeFieldsOperation(doc, operation, input)
	case "rellenar", "calcular":
		return valuesOperation(doc, operation, input.Fields)
	case "importar-datos":
		return importFormOperation(doc, input)
	case "restablecer":
		// Sin «restablecer» son todos los campos, como el menú de Acrobat; con él,
		// lo que diga la acción ResetForm de un botón.
		var reset Restablecimiento
		if strings.TrimSpace(input.Fields["restablecer"]) != "" {
			if err := DecodeOperationJSON(input.Fields["restablecer"], "restablecer", &reset); err != nil {
				return FormOperationResult{}, err
			}
		}
		data, err := RestablecerFormularioPDF(doc, reset)
		return formPDFResult(data), err
	default:
		return FormOperationResult{}, inputError(fmt.Sprintf("%q is not a valid operation. Use leer, detectar, crear, cambiar, ordenar, duplicar, rellenar, calcular, aplanar, restablecer, exportar-datos, importar-datos, exportar-comentarios or importar-comentarios.", operation))
	}
}

// valuesOperation fills the form, hides (true) or shows (false) the fields in `ocultar` and puts
// in each field of `imagenes` its image file in base64, or takes it away if empty. With
// `calcular` it only says what its totals would be.
func valuesOperation(doc *PDFDoc, operation string, fields map[string]string) (FormOperationResult, error) {
	var values map[string]string
	if err := DecodeOperationJSON(fields["valores"], "valores", &values); err != nil {
		return FormOperationResult{}, err
	}
	var hidden map[string]bool
	if strings.TrimSpace(fields["ocultar"]) != "" {
		if err := DecodeOperationJSON(fields["ocultar"], "ocultar", &hidden); err != nil {
			return FormOperationResult{}, err
		}
	}
	var images map[string][]byte
	if strings.TrimSpace(fields["imagenes"]) != "" {
		if err := DecodeOperationJSON(fields["imagenes"], "imagenes", &images); err != nil {
			return FormOperationResult{}, err
		}
	}
	if operation == "calcular" {
		preview, err := doc.CalcularFormulario(values)
		if err != nil {
			return FormOperationResult{}, err
		}
		return formJSONResult(preview)
	}
	data, err := rellenarTodo(doc, loRellenado{valores: values, ocultos: hidden, imagenes: images})
	return formPDFResult(data), err
}

// exportFormData exports form field values in XFDF (default), FDF, JSON or CSV.
func exportFormData(doc *PDFDoc, input FormOperationInput) (FormOperationResult, error) {
	switch f := strings.ToLower(strings.TrimSpace(input.Fields["formato"])); f {
	case "", "xfdf", "fdf":
		return exchangeExport(input, doc.ExportarXFDF, doc.ExportarFDF)
	case "json":
		data, err := doc.ExportarDatosJSON()
		return FormOperationResult{Data: data, ContentType: "application/json"}, err
	case "csv":
		data, err := doc.ExportarDatosCSV(input.Fields["idioma"])
		return FormOperationResult{Data: data, ContentType: "text/csv; charset=utf-8"}, err
	default:
		return FormOperationResult{}, inputError(fmt.Sprintf("%q is not a valid format. Use xfdf, fdf, json or csv.", f))
	}
}

// exchangeExport writes XFDF, or FDF when the caller asks for it.
func exchangeExport(input FormOperationInput, xfdf, fdf func(string) ([]byte, error)) (FormOperationResult, error) {
	export, contentType := xfdf, "application/vnd.adobe.xfdf"
	if strings.EqualFold(strings.TrimSpace(input.Fields["formato"]), "fdf") {
		export, contentType = fdf, "application/vnd.fdf"
	}
	data, err := export(UploadedDocumentName(input.Filename))
	return FormOperationResult{Data: data, ContentType: contentType}, err
}

func commentsOperation(doc *PDFDoc, operation string, input FormOperationInput) (FormOperationResult, error) {
	if operation == "exportar-comentarios" {
		return exchangeExport(input, doc.ExportarComentariosXFDF, doc.ExportarComentariosFDF)
	}
	if !input.DataProvided {
		return FormOperationResult{}, inputError(`The "datos" file is missing.`)
	}
	data, comments, err := ImportarComentariosPDF(doc, input.Data)
	result := formPDFResult(data)
	result.Comments = &comments
	return result, err
}

func formJSONResult(value any) (FormOperationResult, error) {
	data, err := json.Marshal(value)
	return FormOperationResult{Data: data, ContentType: "application/json"}, err
}

func formPDFResult(data []byte) FormOperationResult {
	return FormOperationResult{Data: data, ContentType: "application/pdf"}
}

func importFormOperation(doc *PDFDoc, input FormOperationInput) (FormOperationResult, error) {
	if !input.DataProvided {
		return FormOperationResult{}, inputError(`The "datos" file is missing.`)
	}
	if len(input.Data) > MaxOperationFileBytes {
		return FormOperationResult{}, inputError(`The "datos" file is too large.`)
	}
	importar := ImportarXFDF
	if EsFDF(input.Data) {
		importar = ImportarFDF
	}
	values, err := importar(input.Data)
	if err != nil {
		return FormOperationResult{}, err
	}
	data, err := RellenarFormularioPDF(doc, values)
	result := formPDFResult(data)
	result.ImportedFields = len(values)
	return result, err
}

// MaxFormDataBytes is the limit of the uploaded "datos" file: comments travel with their
// stamps and attachments, form values do not.
func MaxFormDataBytes(operation string) int {
	if strings.TrimSpace(operation) == "importar-comentarios" {
		return maxBytesComentarios
	}
	return MaxOperationFileBytes
}

// FormCommentsHeader is the outcome of `importar-comentarios` as JSON, or empty.
func FormCommentsHeader(result FormOperationResult) string {
	if result.Comments == nil {
		return ""
	}
	data, err := json.Marshal(result.Comments)
	if err != nil {
		return ""
	}
	return string(data)
}

// FormImportedFieldsHeader is present only for a successful import operation.
func FormImportedFieldsHeader(result FormOperationResult) string {
	if result.ImportedFields == 0 {
		return ""
	}
	return strconv.Itoa(result.ImportedFields)
}

// fieldsOperation creates or changes the fields listed in "campos".
func fieldsOperation[T any](doc *PDFDoc, input FormOperationInput, apply func(*PDFDoc, []T) ([]byte, error)) (FormOperationResult, error) {
	var fields []T
	if err := DecodeOperationJSON(input.Fields["campos"], "campos", &fields); err != nil {
		return FormOperationResult{}, err
	}
	data, err := apply(doc, fields)
	return formPDFResult(data), err
}
